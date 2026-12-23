package sidereon

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const earthdataLoginHost = "urs.earthdata.nasa.gov"

// EarthdataAuth states the credential for downloads from NASA CDDIS. The bearer
// token goes to the CDDIS archive and to Earthdata Login, the user name and
// password of a netrc file only to Earthdata Login and only without a token.
// Both go over https only and to no other host. Without either the downloads
// carry only the cookies of the login. String and GoString show no credential.
type EarthdataAuth struct {
	// BearerToken is an Earthdata Login user token.
	BearerToken string
	// UseNetrc reads the user name and password of urs.earthdata.nasa.gov from a netrc file.
	UseNetrc bool
	// NetrcPath is the netrc file; empty selects .netrc in the home directory.
	NetrcPath string
}

// String describes the kind of credential without its value.
func (auth EarthdataAuth) String() string {
	switch {
	case auth.BearerToken != "":
		return "EarthdataAuth(bearer token)"
	case auth.UseNetrc:
		return "EarthdataAuth(netrc)"
	default:
		return "EarthdataAuth(none)"
	}
}

// GoString returns the same text as String.
func (auth EarthdataAuth) GoString() string { return auth.String() }

// EarthdataAuthError reports an unusable Earthdata credential. Its text holds no
// credential and no path.
type EarthdataAuthError struct {
	// Reason says what is wrong.
	Reason string
}

// Error describes the unusable credential.
func (e *EarthdataAuthError) Error() string {
	return "sidereon: Earthdata credential: " + e.Reason
}

func (auth EarthdataAuth) validate() error {
	for i := 0; i < len(auth.BearerToken); i++ {
		if character := auth.BearerToken[i]; character <= ' ' || character >= 0x7f {
			return &EarthdataAuthError{Reason: "the bearer token contains a character that a header cannot carry"}
		}
	}
	return nil
}

func (auth EarthdataAuth) authorize(request *http.Request, scope ProductCredentialScope) error {
	switch scope {
	case ProductCredentialScopeEarthdataArchive, ProductCredentialScopeEarthdataLogin:
	default:
		return nil
	}
	if auth.BearerToken != "" {
		request.Header.Set("Authorization", "Bearer "+auth.BearerToken)
		return nil
	}
	if scope != ProductCredentialScopeEarthdataLogin || !auth.UseNetrc {
		return nil
	}
	login, password, err := auth.netrc()
	if err != nil {
		return err
	}
	request.SetBasicAuth(login, password)
	return nil
}

func (auth EarthdataAuth) netrc() (login, password string, err error) {
	path := auth.NetrcPath
	if path == "" {
		home, homeErr := os.UserHomeDir()
		if homeErr != nil {
			return "", "", &EarthdataAuthError{Reason: "there is no home directory to look for a netrc file"}
		}
		path = filepath.Join(home, ".netrc")
	}
	data, readErr := os.ReadFile(path)
	if readErr != nil {
		return "", "", &EarthdataAuthError{Reason: "the netrc file cannot be read"}
	}
	fields := strings.Fields(string(data))
	for i := 0; i+1 < len(fields); i++ {
		if fields[i] != "machine" || fields[i+1] != earthdataLoginHost {
			continue
		}
		for i += 2; i+1 < len(fields) && fields[i] != "machine" && fields[i] != "default"; i += 2 {
			switch fields[i] {
			case "login":
				login = fields[i+1]
			case "password":
				password = fields[i+1]
			}
		}
		break
	}
	if login == "" || password == "" {
		return "", "", &EarthdataAuthError{Reason: "the netrc file has no login and password for " + earthdataLoginHost}
	}
	return login, password, nil
}

// fetchEarthdata makes one attempt at a CDDIS download. Every address comes from
// the engine's redirect rule, and every request gets new headers.
func (a *HTTPAcquirer) fetchEarthdata(ctx context.Context, client http.Client, rawURL string, progress func()) (*http.Response, error) {
	target, err := ProductRequestTargetFor(DistributionSourceNASACDDIS, rawURL)
	if err != nil {
		return nil, &RedirectPolicyError{URL: addressWithoutSecrets(rawURL), Err: err}
	}
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}
	client.Jar = jar
	var location string
	client.Transport = locationTransport{next: client.Transport, taken: &location}
	for followed := 0; ; followed++ {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, target.URL, nil)
		if err != nil {
			return nil, errors.New("sidereon: the checked address cannot be requested")
		}
		if err := a.Earthdata.authorize(request, target.Credentials); err != nil {
			return nil, err
		}
		response, err := client.Do(request)
		if err != nil {
			return response, err
		}
		progress()
		switch response.StatusCode {
		case http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther, http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
		default:
			return response, nil
		}
		if err := closeResponseBody(response); err != nil {
			return nil, err
		}
		next, err := ResolveProductRedirect(DistributionSourceNASACDDIS, target.URL, location, followed)
		if err != nil {
			return nil, &RedirectPolicyError{URL: addressWithoutSecrets(location), Err: err}
		}
		target = next
	}
}

// locationTransport takes the Location out of each response, so that the client
// neither follows it nor puts it into the text of an error. Without taken it
// refuses only an address that the client could not read.
type locationTransport struct {
	next  http.RoundTripper
	taken *string
}

// RoundTrip forwards the request and takes the Location of its response.
func (t locationTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	next := t.next
	if next == nil {
		next = http.DefaultTransport
	}
	response, err := next.RoundTrip(request)
	if err != nil || response == nil {
		return response, err
	}
	location := response.Header.Get("Location")
	if t.taken != nil {
		*t.taken = location
		response.Header.Del("Location")
		return response, nil
	}
	if _, parseErr := url.Parse(location); parseErr != nil && response.StatusCode >= 300 && response.StatusCode < 400 {
		return nil, errors.Join(&RedirectPolicyError{}, closeResponseBody(response))
	}
	return response, nil
}

// addressWithoutSecrets returns an address without its query, fragment, user
// name and password, which can hold login codes, or nothing if it cannot be read.
func addressWithoutSecrets(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Opaque != "" {
		return ""
	}
	return urlWithoutSecrets(parsed)
}

func urlWithoutSecrets(value *url.URL) string {
	if value == nil {
		return ""
	}
	clean := *value
	clean.User, clean.RawQuery, clean.ForceQuery, clean.Fragment, clean.RawFragment = nil, "", false, "", ""
	return clean.String()
}

// errorWithoutSecrets replaces the address in an error of net/http.
func errorWithoutSecrets(err error) error {
	var transport *url.Error
	if err == nil || !errors.As(err, &transport) {
		return err
	}
	return &url.Error{Op: transport.Op, URL: addressWithoutSecrets(transport.URL), Err: transport.Err}
}

// HTTPTimeoutError reports that an archive sent nothing for the timeout of the HTTPAcquirer.
type HTTPTimeoutError struct {
	// URL is the requested address without its query.
	URL string
	// Limit is the timeout.
	Limit time.Duration
}

// Error returns the address and the timeout.
func (e *HTTPTimeoutError) Error() string {
	return fmt.Sprintf("sidereon: no data from %s for %s", e.URL, e.Limit)
}

// Timeout reports that the error is a timeout.
func (e *HTTPTimeoutError) Timeout() bool { return true }
