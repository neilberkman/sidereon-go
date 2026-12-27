package sidereon

import (
	"context"
	"errors"
	"fmt"
	"net/http"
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
	// Missing says that the netrc file has no entry for urs.earthdata.nasa.gov.
	// Otherwise the stated credential cannot be read or used.
	Missing bool
}

// Error describes the unusable credential.
func (e *EarthdataAuthError) Error() string {
	return "sidereon: Earthdata credential: " + e.Reason
}

// stated reports whether there is a credential to send.
func (auth *EarthdataAuth) stated() bool {
	return auth != nil && (auth.BearerToken != "" || auth.UseNetrc)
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
	fields, found := strings.Fields(string(data)), false
	for i := 0; i+1 < len(fields); i++ {
		if fields[i] != "machine" || fields[i+1] != earthdataLoginHost {
			continue
		}
		found = true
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
		return "", "", &EarthdataAuthError{Reason: "the netrc file has no login and password for " + earthdataLoginHost, Missing: !found}
	}
	return login, password, nil
}

// request makes one attempt at a download. Every address comes from the
// engine's rule for the source, and every request gets new headers. asked holds
// the first address and then that of each request.
func (a *HTTPAcquirer) request(ctx context.Context, client http.Client, source DistributionSource, asked *string, progress func()) (*http.Response, error) {
	target, err := ProductRequestTargetFor(source, *asked)
	if err != nil {
		return nil, &RedirectPolicyError{URL: addressWithoutSecrets(*asked), Err: err}
	}
	login := a.Earthdata != nil && source == DistributionSourceNASACDDIS
	if login {
		client.Jar = a.session
	}
	archive := target.Host
	var location string
	client.Transport = locationTransport{next: client.Transport, location: &location}
	for followed := 0; ; followed++ {
		*asked = target.URL
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, target.URL, nil)
		if err != nil {
			return nil, errors.New("sidereon: the checked address cannot be requested")
		}
		if login {
			if err := a.Earthdata.authorize(request, target.Credentials); err != nil {
				return nil, err
			}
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
		next, err := ResolveProductRedirect(source, target.URL, location, followed)
		if err != nil {
			return nil, &RedirectPolicyError{URL: addressWithoutSecrets(location), Err: err, From: addressWithoutSecrets(target.URL), Status: response.StatusCode}
		}
		if source == DistributionSourceNASACDDIS && !login && next.Host != archive {
			// The login page is not the product.
			return nil, &RedirectPolicyError{URL: addressWithoutSecrets(location), From: addressWithoutSecrets(target.URL), Status: response.StatusCode}
		}
		target = next
	}
}

// locationTransport takes the Location out of each response, so that the client
// neither follows it nor puts it into the text of an error.
type locationTransport struct {
	next     http.RoundTripper
	location *string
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
	*t.location = response.Header.Get("Location")
	response.Header.Del("Location")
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

// HTTPTimeoutError reports that an archive sent nothing for the timeout of the
// HTTPAcquirer, or that a download did not end within its total timeout.
type HTTPTimeoutError struct {
	// URL is the address that was silent, without its query. After a redirect it is
	// the address that the redirect led to. For the total timeout it is the address
	// of the download.
	URL string
	// Limit is the timeout.
	Limit time.Duration
	// Total says that Limit is the total timeout.
	Total bool
}

// Error returns the address and the timeout.
func (e *HTTPTimeoutError) Error() string {
	if e.Total {
		return fmt.Sprintf("sidereon: the download of %s did not end within %s", e.URL, e.Limit)
	}
	return fmt.Sprintf("sidereon: no data from %s for %s", e.URL, e.Limit)
}

// Timeout reports that the error is a timeout.
func (e *HTTPTimeoutError) Timeout() bool { return true }
