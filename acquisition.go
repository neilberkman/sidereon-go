package sidereon

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"strings"
	"time"
	"unicode"

	"sidereon.dev/go/v4/internal/native"
)

const (
	defaultMaxArchiveBytes = 64 << 20
	defaultMaxProductBytes = 500 << 20
	maxHTTPRetries         = native.ProductRequestAttemptsMax
	defaultHTTPAttempts    = native.ProductRequestAttemptsDefault
	defaultHTTPBackoff     = native.ProductRetryWaitMSDefault * time.Millisecond
	defaultHTTPTimeout     = native.ProductStallTimeoutMSDefault * time.Millisecond
	defaultTotalTimeout    = native.ProductTotalTimeoutMSDefault * time.Millisecond
)

// AcquireRequest combines an exact catalog query with a distribution source
// that has a network address.
type AcquireRequest struct {
	CatalogRequest
	Source DistributionSource
}

// AcquisitionProvenance records only Go-owned, secret-free acquisition facts.
// RequestedIdentity is the exact identity derived from the caller's query
// before any publication-listing selection. ResolvedIdentity is the exact
// C-catalog identity used to obtain the returned bytes. They are equal for
// Acquire and may differ for AcquireLatest.
type AcquisitionProvenance struct {
	RequestedIdentity ProductIdentity
	ResolvedIdentity  ProductIdentity
	Source            DistributionSource
	// OfficialFilename is the provider's canonical product filename.
	OfficialFilename string
	// OriginalURL is the URL requested from the provider.
	OriginalURL string
	// FinalURL is the final URL after redirects, without its query.
	FinalURL string
	// RetrievedAt is the UTC time at which the product bytes were retrieved.
	RetrievedAt time.Time
	ByteLength  int
	// SHA256 is the lowercase SHA-256 digest of the returned product bytes.
	SHA256             string
	ArchiveCompression ArchiveCompression
	ArchiveByteLength  int
	// ArchiveSHA256 is the lowercase SHA-256 digest of the compressed archive bytes.
	ArchiveSHA256 string
}

// AcquiredProduct contains decompressed product bytes and their provenance.
// Bytes are independent of any response body and may be retained by callers.
type AcquiredProduct struct {
	Bytes      []byte
	Provenance AcquisitionProvenance
}

// HTTPAcquirer owns HTTP transport policy. The supplied Client is cloned for
// each operation. Its CheckRedirect is not used: each address, the first one and
// each redirect, has to pass the engine's rule for the source, which allows only
// https and the hosts of the source.
//
// A catalog address of an FTP archive, as that of the center wum_nrt, is fetched
// over anonymous FTP in passive mode, with the same bounds, attempts, delays and
// timeout. Client and OnTransportDiagnostic have no part in it. No redirect
// leads to an FTP address.
type HTTPAcquirer struct {
	// Client is the HTTP client to clone for requests; nil uses http.DefaultClient.
	Client *http.Client
	// OnTransportDiagnostic, when non-nil, observes RoundTripper errors and
	// panics with bounded type and function-name metadata only. The observer
	// receives no request, response, URL, error, panic value, or source location.
	// Calls may be concurrent. An observer panic is ignored; a transport panic
	// is re-panicked unchanged and returned transport errors keep their normal
	// retry and error-wrapping behavior.
	OnTransportDiagnostic func(HTTPTransportDiagnostic)
	// MaxArchiveBytes is the maximum archive size in bytes.
	MaxArchiveBytes int64
	// MaxProductBytes is the maximum extracted product size in bytes.
	MaxProductBytes int64
	// Retries is the number of attempts for each address, at most 32; zero
	// selects 3 and 1 makes a single attempt. A failed or timed-out connection,
	// the HTTP statuses 408, 429 and 5xx and FTP replies below 500 lead to
	// another attempt.
	Retries int
	// Backoff is the delay before the second attempt, doubled before each later
	// one; zero selects 0.5 s unless HasBackoff is set.
	Backoff time.Duration
	// HasBackoff states Backoff when it is zero, for attempts without a delay.
	HasBackoff bool
	// Timeout is the longest time to wait for the answer to a request and for
	// each further part of its body; zero selects 30 s unless HasTimeout is set.
	Timeout time.Duration
	// HasTimeout states Timeout when it is zero, for no limit.
	HasTimeout bool
	// TotalTimeout is the longest time for the download of one address, with all
	// its attempts, redirects and waits, even if data still arrives; zero selects
	// 15 minutes unless HasTotalTimeout is set. No attempt starts after this time:
	// a download whose next attempt would be due then ends at once with an
	// HTTPTimeoutError that has Total set. An archive can be slow enough to need
	// more than two minutes for one file, so a short time can make a download fail
	// that would have succeeded.
	TotalTimeout time.Duration
	// HasTotalTimeout states TotalTimeout when it is zero, for no limit.
	HasTotalTimeout bool
	// Earthdata, when non-nil, follows the login of NASA CDDIS downloads: each
	// request goes over https to cddis.nasa.gov or urs.earthdata.nasa.gov, with
	// the stated credential. One login serves a whole call with all its attempts:
	// its cookies live in memory until the call ends. The call logs in again when
	// CDDIS ends the session. The Jar of Client is not used for them. With nil such
	// a download may be redirected only within the host of the catalog address.
	Earthdata *EarthdataAuth
	// Now supplies the retry/retrieval clock; nil defaults to time.Now.
	Now func() time.Time
	// FTPDialContext opens the connections to an FTP archive, for example through
	// a proxy; nil dials directly. It gets the host of the catalog address for
	// the control and the data connection and has to return when ctx ends.
	FTPDialContext func(ctx context.Context, network, address string) (net.Conn, error)

	// session holds the cookies of the Earthdata login of one call. normalized
	// makes a new one for each call.
	session http.CookieJar
}

// NewHTTPAcquirer creates an acquirer with bounded archive/product reads, 3
// attempts, a delay of 0.5 s before the second one, a timeout of 30 s and 15
// minutes in total for each address. A nil client uses http.DefaultClient's transport settings.
func NewHTTPAcquirer(client *http.Client) *HTTPAcquirer {
	return &HTTPAcquirer{Client: client, MaxArchiveBytes: defaultMaxArchiveBytes, MaxProductBytes: defaultMaxProductBytes, Retries: defaultHTTPAttempts, Backoff: defaultHTTPBackoff, Timeout: defaultHTTPTimeout, TotalTimeout: defaultTotalTimeout, Now: time.Now}
}

// HTTPStatusError reports a non-success HTTP status. An FTP archive without the
// file is reported with status 404.
type HTTPStatusError struct {
	Status int
	// URL is the URL whose HTTP status caused the error, without its query.
	URL string
	// CredentialsStated says that HTTPAcquirer.Earthdata stated credentials for
	// the source. Status 401 then means that the login failed.
	CredentialsStated bool
}

// Error returns the HTTP status code and rejected URL.
func (e *HTTPStatusError) Error() string {
	if e == nil {
		return "sidereon: HTTP status refused"
	}
	return fmt.Sprintf("sidereon: HTTP status %d for %s", e.Status, e.URL)
}

// SizeLimitError reports an archive or decompressed product exceeding a bound.
type SizeLimitError struct {
	// Kind identifies the resource whose byte limit was exceeded.
	Kind string
	// Limit is the byte limit that was exceeded.
	Limit int64
}

// Error returns the limited resource kind and maximum byte count.
func (e *SizeLimitError) Error() string {
	if e == nil {
		return "sidereon: size limit exceeded"
	}
	return fmt.Sprintf("sidereon: %s exceeds %d bytes", e.Kind, e.Limit)
}

// WebPageError reports a web page in the place of a product, such as an error page
// or the login page of urs.earthdata.nasa.gov.
type WebPageError struct {
	// URL is the address of the page without its query.
	URL string
	// ContentType is the media type that the server stated, or empty if it stated
	// another one and only the content is that of a web page.
	ContentType string
}

// Error returns the address and what shows that it is a web page.
func (e *WebPageError) Error() string {
	if e == nil {
		return "sidereon: a web page and not a product"
	}
	if e.ContentType != "" {
		return fmt.Sprintf("sidereon: %s is a web page and not a product: content type %s", e.URL, e.ContentType)
	}
	return fmt.Sprintf("sidereon: %s is a web page and not a product", e.URL)
}

// DecompressionError reports an archive that cannot be decompressed.
type DecompressionError struct{ Err error }

// Error returns the reason.
func (e *DecompressionError) Error() string {
	if e == nil || e.Err == nil {
		return "sidereon: decompression failed"
	}
	return e.Err.Error()
}

// Unwrap returns the reason.
func (e *DecompressionError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// ListingError reports a publication listing with content that AcquireLatest
// cannot use.
type ListingError struct {
	// URL is the address of the listing.
	URL string
	Err error
}

// Error returns the reason.
func (e *ListingError) Error() string {
	if e == nil || e.Err == nil {
		return "sidereon: unreadable listing"
	}
	return e.Err.Error()
}

// Unwrap returns the reason.
func (e *ListingError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// RedirectPolicyError reports an address that the engine's rule for the source
// refuses, or a CDDIS download that leads to the login without
// HTTPAcquirer.Earthdata.
type RedirectPolicyError struct {
	// URL is the refused address without its query, user name and password.
	URL string
	// Err is the ProductRequestError with the reason, or nil for a login that
	// was not asked for.
	Err error
	// From is the address that redirected to URL, without its query, and Status the
	// HTTP status of that redirect. Both are zero for a refused first address.
	From   string
	Status int
}

// Error returns the refused address and the reason.
func (e *RedirectPolicyError) Error() string {
	if e == nil {
		return "sidereon: refused redirect"
	}
	if e.Err != nil {
		return fmt.Sprintf("sidereon: refused redirect target %q: %v", e.URL, e.Err)
	}
	return fmt.Sprintf("sidereon: the download leads to a login, and HTTPAcquirer.Earthdata is not set: %s", e.URL)
}

// Unwrap returns the reason of a refused address.
func (e *RedirectPolicyError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// UnsupportedHTTPSourceError reports a C-approved source that the acquirer
// cannot serve, such as a local file.
type UnsupportedHTTPSourceError struct {
	Source DistributionSource
}

// Error returns the unsupported distribution source.
func (e *UnsupportedHTTPSourceError) Error() string {
	if e == nil {
		return "sidereon: not an HTTP source"
	}
	return fmt.Sprintf("sidereon: source %s is not an HTTP source", e.Source)
}

// ErrProductNotPublished is returned when all C-approved listing URLs are
// readable but contain no matching published product.
var ErrProductNotPublished = errors.New("sidereon: product is not published")

func (a *HTTPAcquirer) normalized() (*HTTPAcquirer, error) {
	if a == nil {
		a = NewHTTPAcquirer(nil)
	}
	copy := *a
	if copy.Client == nil {
		copy.Client = http.DefaultClient
	}
	if copy.MaxArchiveBytes == 0 {
		copy.MaxArchiveBytes = defaultMaxArchiveBytes
	}
	if copy.MaxProductBytes == 0 {
		copy.MaxProductBytes = defaultMaxProductBytes
	}
	if copy.MaxArchiveBytes < 0 || copy.MaxProductBytes < 0 {
		return nil, errors.New("sidereon: byte bounds must not be negative")
	}
	if copy.Retries == 0 {
		copy.Retries = defaultHTTPAttempts
	}
	if copy.Retries < 0 {
		return nil, errors.New("sidereon: retries must not be negative")
	}
	if copy.Retries > maxHTTPRetries {
		return nil, fmt.Errorf("sidereon: retries must not exceed %d", maxHTTPRetries)
	}
	if copy.Backoff < 0 {
		return nil, errors.New("sidereon: backoff must not be negative")
	}
	if copy.Backoff == 0 && !copy.HasBackoff {
		copy.Backoff = defaultHTTPBackoff
	}
	if copy.Timeout < 0 {
		return nil, errors.New("sidereon: timeout must not be negative")
	}
	if copy.Timeout == 0 && !copy.HasTimeout {
		copy.Timeout = defaultHTTPTimeout
	}
	if copy.TotalTimeout < 0 {
		return nil, errors.New("sidereon: total timeout must not be negative")
	}
	if copy.TotalTimeout == 0 && !copy.HasTotalTimeout {
		copy.TotalTimeout = defaultTotalTimeout
	}
	if copy.Earthdata != nil {
		auth := *copy.Earthdata
		if err := auth.validate(); err != nil {
			return nil, err
		}
		copy.Earthdata = &auth
		session, err := cookiejar.New(nil)
		if err != nil {
			return nil, err
		}
		copy.session = session
	}
	if copy.Now == nil {
		copy.Now = time.Now
	}
	return &copy, nil
}

// Acquire resolves the exact identity and URL through C before making any
// request, then downloads, bounds, decompresses, and returns Go-owned bytes.
func (a *HTTPAcquirer) Acquire(ctx context.Context, request AcquireRequest) (AcquiredProduct, error) {
	if ctx == nil {
		return AcquiredProduct{}, errors.New("sidereon: nil context")
	}
	acquirer, err := a.normalized()
	if err != nil {
		return AcquiredProduct{}, err
	}
	identity, err := ResolveProductIdentity(request.CatalogRequest)
	if err != nil {
		return AcquiredProduct{}, err
	}
	location, err := DistributionLocationFor(request.CatalogRequest, request.Source)
	if err != nil {
		return AcquiredProduct{}, err
	}
	if request.Source != DistributionSourceDirect && request.Source != DistributionSourceNASACDDIS {
		return AcquiredProduct{}, &UnsupportedHTTPSourceError{Source: request.Source}
	}
	return acquirer.acquireAt(ctx, request.Source, identity, identity, location)
}

// AcquireLatest obtains at most the bounded listing URL set returned by C,
// parses each body through C, and then downloads only the selected C-catalog
// identity. It never polls or guesses a neighboring date.
//
// The listings are those of the GPS week of the request and of the week before.
// The second one is asked only when the first one names no such product or is not
// there: HTTP status 404 or 410, or an empty FTP directory. Any other failure of
// a listing, such as status 401, 403 or 5xx, a refused redirect, a failed
// connection or a timeout, ends the call with its error, because a newer product
// may stand in the listing that could not be read.
func (a *HTTPAcquirer) AcquireLatest(ctx context.Context, request CatalogRequest, source DistributionSource) (AcquiredProduct, error) {
	if ctx == nil {
		return AcquiredProduct{}, errors.New("sidereon: nil context")
	}
	acquirer, err := a.normalized()
	if err != nil {
		return AcquiredProduct{}, err
	}
	urls, err := PublicationListingURLs(request)
	if err != nil {
		return AcquiredProduct{}, err
	}
	if source != DistributionSourceDirect && source != DistributionSourceNASACDDIS {
		return AcquiredProduct{}, &UnsupportedHTTPSourceError{Source: source}
	}
	requested, err := ResolveProductIdentity(request)
	if err != nil {
		return AcquiredProduct{}, err
	}
	if len(urls) > 2 {
		return AcquiredProduct{}, errors.New("sidereon: C returned more than two listing URLs")
	}
	for _, value := range urls {
		if _, err := catalogURL(value); err != nil {
			return AcquiredProduct{}, err
		}
	}
	var lastErr error
	for _, listingURL := range urls {
		body, _, fetchErr := acquirer.fetch(ctx, DistributionSourceDirect, listingURL, true)
		var status *HTTPStatusError
		if errors.As(fetchErr, &status) && (status.Status == http.StatusNotFound || status.Status == http.StatusGone) {
			lastErr = fetchErr
			continue
		}
		if fetchErr != nil {
			return AcquiredProduct{}, fetchErr
		}
		if strings.HasPrefix(listingURL, "ftp://") && len(bytes.TrimSpace(body)) == 0 {
			// FTP servers list a directory that does not exist, such as that of a
			// new GPS week, as an empty one.
			continue
		}
		published, parseErr := NewestPublishedProduct(request.Center, request.Family, body)
		if parseErr != nil {
			return AcquiredProduct{}, &ListingError{URL: listingURL, Err: parseErr}
		}
		if published == nil {
			continue
		}
		candidate := request
		candidate.Date = published.Date
		candidate.Issue = published.Issue
		identity, identityErr := ResolveProductIdentity(candidate)
		if identityErr != nil {
			return AcquiredProduct{}, identityErr
		}
		if identity.OfficialFilename != published.Filename {
			return AcquiredProduct{}, &ListingError{URL: listingURL, Err: fmt.Errorf("sidereon: listing filename %q is not the C-catalog filename %q", published.Filename, identity.OfficialFilename)}
		}
		location, locationErr := DistributionLocationFor(candidate, source)
		if locationErr != nil {
			return AcquiredProduct{}, locationErr
		}
		return acquirer.acquireAt(ctx, source, requested, identity, location)
	}
	if lastErr != nil {
		return AcquiredProduct{}, lastErr
	}
	return AcquiredProduct{}, ErrProductNotPublished
}

func (a *HTTPAcquirer) acquireAt(ctx context.Context, source DistributionSource, requested, resolved ProductIdentity, location DistributionLocation) (AcquiredProduct, error) {
	if location.OriginalURL == "" {
		return AcquiredProduct{}, &UnsupportedHTTPSourceError{Source: source}
	}
	body, finalURL, err := a.fetch(ctx, source, location.OriginalURL, false)
	if err != nil {
		return AcquiredProduct{}, err
	}
	content, err := decompressArchive(body, location.Compression, a.MaxProductBytes)
	if err != nil {
		return AcquiredProduct{}, err
	}
	now := a.Now().UTC()
	archiveDigest := sha256.Sum256(body)
	productDigest := sha256.Sum256(content)
	return AcquiredProduct{Bytes: append([]byte(nil), content...), Provenance: AcquisitionProvenance{
		RequestedIdentity:  requested,
		ResolvedIdentity:   resolved,
		Source:             source,
		OfficialFilename:   resolved.OfficialFilename,
		OriginalURL:        location.OriginalURL,
		FinalURL:           finalURL,
		RetrievedAt:        now,
		ByteLength:         len(content),
		SHA256:             hex.EncodeToString(productDigest[:]),
		ArchiveCompression: location.Compression,
		ArchiveByteLength:  len(body),
		ArchiveSHA256:      hex.EncodeToString(archiveDigest[:]),
	}}, nil
}

// fetch returns the body and the last address without its query. source selects
// the hosts that the download may reach. Only a listing may be a web page. The
// download with all its attempts ends after the total timeout.
func (a *HTTPAcquirer) fetch(ctx context.Context, source DistributionSource, address string, listing bool) ([]byte, string, error) {
	if a.TotalTimeout <= 0 {
		return a.fetchAttempts(ctx, source, address, listing, nil)
	}
	end := time.Now().Add(a.TotalTimeout)
	timeout := &HTTPTimeoutError{URL: addressWithoutSecrets(address), Limit: a.TotalTimeout, Total: true}
	whole, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	timer := time.AfterFunc(a.TotalTimeout, func() { cancel(timeout) })
	defer timer.Stop()
	body, finalURL, err := a.fetchAttempts(whole, source, address, listing, func(wait time.Duration) error {
		if wait >= time.Until(end) {
			return timeout
		}
		return nil
	})
	if err != nil && ctx.Err() == nil && context.Cause(whole) == error(timeout) {
		return nil, "", timeout
	}
	return body, finalURL, err
}

// fetchAttempts asks until an attempt succeeds or no further one may help. over
// returns the error of the total timeout when a wait would reach its end; nil
// stands for no total timeout.
func (a *HTTPAcquirer) fetchAttempts(ctx context.Context, source DistributionSource, address string, listing bool, over func(wait time.Duration) error) ([]byte, string, error) {
	target, err := catalogURL(address)
	if err != nil {
		return nil, "", err
	}
	if target.Scheme == "ftp" && source != DistributionSourceDirect {
		return nil, "", &UnsupportedHTTPSourceError{Source: source}
	}
	client := *a.Client
	if a.OnTransportDiagnostic != nil {
		transport := client.Transport
		if transport == nil {
			transport = http.DefaultTransport
		}
		client.Transport = diagnosticRoundTripper{
			next: transport, observer: a.OnTransportDiagnostic,
		}
	}
	for attempt := 0; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, "", err
		}
		asked := address
		body, finalURL, err := a.fetchOnce(ctx, &asked, func(attempt context.Context, progress func()) ([]byte, string, error) {
			if target.Scheme == "ftp" {
				return a.fetchFTP(attempt, target, progress)
			}
			return a.fetchHTTP(attempt, client, source, &asked, listing, progress)
		})
		err = transportErrorAt(address, err)
		if err == nil {
			return body, finalURL, nil
		}
		if ended := contextEnd(ctx, err); ended != nil {
			return nil, "", errors.Join(ended, err)
		}
		if attempt+1 >= a.Retries || !anotherAttemptMayHelp(err) {
			return nil, "", err
		}
		if over != nil {
			if timeout := over(retryDelay(a.Backoff, attempt)); timeout != nil {
				return nil, "", timeout
			}
		}
		if waitErr := waitContext(ctx, a.Backoff, attempt); waitErr != nil {
			return nil, "", errors.Join(err, waitErr)
		}
		if over != nil {
			if timeout := over(0); timeout != nil {
				return nil, "", timeout
			}
		}
	}
}

// contextEnd returns the error of a context that has ended. A connection has the
// deadline of its context too and can report it a moment before the context does.
func contextEnd(ctx context.Context, err error) error {
	if ended := ctx.Err(); ended != nil {
		return ended
	}
	if deadline, stated := ctx.Deadline(); stated && errors.Is(err, os.ErrDeadlineExceeded) && !time.Now().Before(deadline) {
		return context.DeadlineExceeded
	}
	return nil
}

// anotherAttemptMayHelp reports whether err is a transport failure, or an HTTP
// status or FTP reply that can pass.
func anotherAttemptMayHelp(err error) bool {
	var status *HTTPStatusError
	if errors.As(err, &status) {
		return status.Status > 0 && status.Status <= math.MaxUint16 && native.IsRetryableProductStatus(uint16(status.Status))
	}
	var reply *FTPReplyError
	if errors.As(err, &reply) {
		return reply.Code < 500
	}
	var redirect *RedirectPolicyError
	var credential *EarthdataAuthError
	var size *SizeLimitError
	var page *WebPageError
	return !errors.As(err, &redirect) && !errors.As(err, &credential) && !errors.As(err, &size) && !errors.As(err, &page)
}

// fetchOnce makes one attempt with transfer, which calls progress whenever the
// server sends something and has to end with its context. asked is the address of
// the current request, which a redirect changes.
func (a *HTTPAcquirer) fetchOnce(ctx context.Context, asked *string, transfer func(context.Context, func()) ([]byte, string, error)) (body []byte, finalURL string, err error) {
	attempt, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	progress := func() {}
	if a.Timeout > 0 {
		timeout := &HTTPTimeoutError{Limit: a.Timeout}
		timer := time.AfterFunc(a.Timeout, func() { cancel(timeout) })
		defer timer.Stop()
		progress = func() { timer.Reset(a.Timeout) }
		defer func() {
			if err != nil && ctx.Err() == nil && context.Cause(attempt) == error(timeout) {
				body, finalURL, err = nil, "", &HTTPTimeoutError{URL: addressWithoutSecrets(*asked), Limit: a.Timeout}
			}
		}()
	}
	body, finalURL, err = transfer(attempt, progress)
	if ended := context.Cause(attempt); err == nil && ended != nil {
		// A server that notices the end of the attempt can close its answer in due
		// form before the connection is gone, and the part of the body that has
		// arrived looks complete.
		body, finalURL, err = nil, "", ended
	}
	return body, finalURL, err
}

func (a *HTTPAcquirer) fetchHTTP(ctx context.Context, client http.Client, source DistributionSource, asked *string, listing bool, progress func()) ([]byte, string, error) {
	response, err := a.request(ctx, client, source, asked, progress)
	if err != nil {
		if closeErr := closeResponseBody(response); closeErr != nil {
			err = errors.Join(err, closeErr)
		}
		return nil, "", errorWithoutSecrets(err)
	}
	progress()
	finalURL := addressWithoutSecrets(*asked)
	if response.Request != nil {
		finalURL = urlWithoutSecrets(response.Request.URL)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		statusErr := &HTTPStatusError{Status: response.StatusCode, URL: finalURL, CredentialsStated: source == DistributionSourceNASACDDIS && a.Earthdata.stated()}
		if closeErr := closeResponseBody(response); closeErr != nil {
			return nil, "", errors.Join(statusErr, closeErr)
		}
		return nil, "", statusErr
	}
	var reader io.Reader
	if response.Body != nil {
		reader = progressReader{reader: response.Body, progress: progress}
	}
	body, err := readBounded(reader, a.MaxArchiveBytes, "archive")
	if closeErr := closeResponseBody(response); closeErr != nil {
		err = errors.Join(err, closeErr)
	}
	if err != nil {
		return nil, "", transportErrorAt(finalURL, errorWithoutSecrets(err))
	}
	if !listing {
		if err := refuseWebPage(finalURL, response.Header.Get("Content-Type"), body); err != nil {
			return nil, "", err
		}
	}
	return body, finalURL, nil
}

func refuseWebPage(address, contentType string, body []byte) error {
	mediaType, _, _ := strings.Cut(contentType, ";")
	mediaType = strings.ToLower(strings.TrimSpace(mediaType))
	if mediaType == "text/html" || mediaType == "application/xhtml+xml" {
		return &WebPageError{URL: address, ContentType: mediaType}
	}
	start := bytes.ToLower(bytes.TrimLeft(body[:min(len(body), 512)], " \t\r\n\v\f"))
	for _, tag := range []string{"<!doctype html", "<html", "<head", "<body"} {
		if bytes.HasPrefix(start, []byte(tag)) {
			return &WebPageError{URL: address}
		}
	}
	return nil
}

// progressReader restarts the timeout with every part of a body that arrives.
type progressReader struct {
	reader   io.Reader
	progress func()
}

// Read forwards to the body.
func (r progressReader) Read(buffer []byte) (int, error) {
	n, err := r.reader.Read(buffer)
	if n > 0 {
		r.progress()
	}
	return n, err
}

func closeResponseBody(response *http.Response) error {
	if response == nil || response.Body == nil {
		return nil
	}
	return response.Body.Close()
}

// catalogURL reads an address of the catalog. FTP is allowed for these alone.
func catalogURL(raw string) (*url.URL, error) {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" || parsed.User != nil {
		return nil, fmt.Errorf("sidereon: catalog returned an unusable URL %q", raw)
	}
	switch parsed.Scheme {
	case "http", "https":
		return parsed, nil
	case "ftp":
		// A line break in the path would end the command and start another one.
		if parsed.Path != "" && !strings.ContainsFunc(parsed.Path, unicode.IsControl) {
			return parsed, nil
		}
	}
	return nil, fmt.Errorf("sidereon: catalog returned an unusable URL %q", raw)
}

func waitContext(ctx context.Context, delay time.Duration, attempt int) error {
	if delay <= 0 {
		return nil
	}
	timer := time.NewTimer(retryDelay(delay, attempt))
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return ctx.Err()
	}
}

const maxDuration = time.Duration(1<<63 - 1)

func retryDelay(delay time.Duration, attempt int) time.Duration {
	if delay <= 0 || attempt <= 0 {
		return delay
	}
	if attempt >= 63 {
		return maxDuration
	}
	multiplier := time.Duration(1) << uint(attempt)
	if delay > maxDuration/multiplier {
		return maxDuration
	}
	return delay * multiplier
}

func readBounded(reader io.Reader, limit int64, kind string) ([]byte, error) {
	if reader == nil {
		return nil, errors.New("sidereon: response has no body")
	}
	if limit < 0 {
		return nil, errors.New("sidereon: byte bound must not be negative")
	}
	data := make([]byte, 0, minInt64(limit, 32<<10))
	buffer := make([]byte, 32<<10)
	for int64(len(data)) < limit {
		readBuffer := buffer
		remaining := limit - int64(len(data))
		if remaining < int64(len(readBuffer)) {
			readBuffer = readBuffer[:int(remaining)]
		}
		n, err := reader.Read(readBuffer)
		if n < 0 || n > len(readBuffer) {
			return nil, io.ErrShortBuffer
		}
		if n > 0 {
			data = append(data, readBuffer[:n]...)
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				return data, nil
			}
			return data, err
		}
		if n == 0 {
			return nil, io.ErrNoProgress
		}
	}
	var probe [1]byte
	n, probeErr := reader.Read(probe[:])
	if n > 0 {
		return nil, &SizeLimitError{Kind: kind, Limit: limit}
	}
	if n < 0 || n > len(probe) {
		return nil, io.ErrShortBuffer
	}
	if probeErr != nil && !errors.Is(probeErr, io.EOF) {
		return nil, probeErr
	}
	if n == 0 && probeErr == nil {
		return nil, io.ErrNoProgress
	}
	return data, nil
}

func decompressArchive(archive []byte, compression ArchiveCompression, limit int64) ([]byte, error) {
	content, err := decompress(archive, compression, limit)
	var size *SizeLimitError
	if err != nil && !errors.As(err, &size) {
		return nil, &DecompressionError{Err: err}
	}
	return content, err
}

func decompress(archive []byte, compression ArchiveCompression, limit int64) (result []byte, err error) {
	if limit < 0 {
		return nil, errors.New("sidereon: product byte bound must not be negative")
	}
	switch compression {
	case ArchiveCompressionNone:
		if int64(len(archive)) > limit {
			return nil, &SizeLimitError{Kind: "product", Limit: limit}
		}
		return append([]byte(nil), archive...), nil
	case ArchiveCompressionGZIP:
		reader, err := gzip.NewReader(bytes.NewReader(archive))
		if err != nil {
			return nil, fmt.Errorf("sidereon: gzip decompression: %w", err)
		}
		result, err = readBounded(reader, limit, "decompressed product")
		if closeErr := reader.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("sidereon: gzip close: %w", closeErr))
		}
		return result, err
	case ArchiveCompressionUnixCompress:
		return decompressUnixCompress(archive, limit)
	default:
		return nil, fmt.Errorf("sidereon: unsupported archive compression %d", compression)
	}
}

// decompressUnixCompress decodes the classic .Z LZW stream. The decoder is
// deliberately here, beside the Go-owned HTTP/archive transport, rather than
// in the catalog ABI. Output is checked before every append so a corrupt or
// adversarial archive cannot grow past the caller's product bound.
func decompressUnixCompress(archive []byte, limit int64) ([]byte, error) {
	if limit < 0 {
		return nil, errors.New("sidereon: product byte bound must not be negative")
	}
	if len(archive) < 3 || archive[0] != 0x1f || archive[1] != 0x9d {
		return nil, errors.New("sidereon: invalid Unix-compress header")
	}
	flags := archive[2]
	maxBits := int(flags & 0x1f)
	if maxBits < 9 || maxBits > 16 {
		return nil, fmt.Errorf("sidereon: invalid Unix-compress code width %d", maxBits)
	}
	blockMode := flags&0x80 != 0
	maxEntries := 1 << maxBits
	const initialBits = 9
	const clearCode = 256

	prefix := make([]int, maxEntries)
	suffix := make([]byte, maxEntries)
	stack := make([]byte, maxEntries)
	for i := range prefix {
		prefix[i] = -1
	}

	bitOffset := 24
	nBits := initialBits
	maxCode := (1 << nBits) - 1
	freeEntry := 256
	alignmentOrigin := bitOffset
	if blockMode {
		freeEntry++
	}
	readCode := func() (int, bool) {
		if bitOffset+nBits > len(archive)*8 {
			return 0, false
		}
		byteOffset := bitOffset / 8
		shift := uint(bitOffset % 8)
		value := uint64(archive[byteOffset])
		if byteOffset+1 < len(archive) {
			value |= uint64(archive[byteOffset+1]) << 8
		}
		if byteOffset+2 < len(archive) {
			value |= uint64(archive[byteOffset+2]) << 16
		}
		code := int((value >> shift) & uint64((1<<nBits)-1))
		bitOffset += nBits
		return code, true
	}
	appendBytes := func(output *[]byte, data []byte) error {
		if int64(len(data)) > limit-int64(len(*output)) {
			return &SizeLimitError{Kind: "decompressed product", Limit: limit}
		}
		*output = append(*output, data...)
		return nil
	}

	oldCode, ok := readCode()
	if !ok || oldCode > 255 {
		return nil, errors.New("sidereon: Unix-compress stream has no initial literal")
	}
	finChar := byte(oldCode)
	output := make([]byte, 0, minInt64(limit, 32<<10))
	if err := appendBytes(&output, []byte{finChar}); err != nil {
		return nil, err
	}

	for {
		if freeEntry > maxCode && nBits < maxBits {
			bitOffset = alignUnixCompressBlock(bitOffset, alignmentOrigin, nBits)
			nBits++
			maxCode = (1 << nBits) - 1
			alignmentOrigin = bitOffset
		}
		code, ok := readCode()
		if !ok {
			break
		}
		if blockMode && code == clearCode {
			clearWidth := nBits
			for i := clearCode + 1; i < len(prefix); i++ {
				prefix[i] = -1
			}
			bitOffset = alignUnixCompressBlock(bitOffset, alignmentOrigin, clearWidth)
			nBits = initialBits
			maxCode = (1 << nBits) - 1
			freeEntry = clearCode
			alignmentOrigin = bitOffset
			continue
		}

		inputCode := code
		stackLen := 0
		if code >= freeEntry {
			if code != freeEntry || stackLen == len(stack) {
				return nil, errors.New("sidereon: invalid Unix-compress code")
			}
			stack[stackLen] = finChar
			stackLen++
			code = oldCode
		}
		for code >= 256 {
			if code >= freeEntry || code >= len(prefix) || stackLen == len(stack) {
				return nil, errors.New("sidereon: invalid Unix-compress dictionary reference")
			}
			stack[stackLen] = suffix[code]
			stackLen++
			code = prefix[code]
			if code < 0 {
				return nil, errors.New("sidereon: invalid Unix-compress dictionary chain")
			}
		}
		if code > 255 || stackLen == len(stack) {
			return nil, errors.New("sidereon: invalid Unix-compress literal")
		}
		finChar = byte(code)
		stack[stackLen] = finChar
		stackLen++
		for left, right := 0, stackLen-1; left < right; left, right = left+1, right-1 {
			stack[left], stack[right] = stack[right], stack[left]
		}
		if err := appendBytes(&output, stack[:stackLen]); err != nil {
			return nil, err
		}
		if freeEntry < maxEntries {
			prefix[freeEntry] = oldCode
			suffix[freeEntry] = finChar
			freeEntry++
		}
		oldCode = inputCode
	}
	return output, nil
}

// alignUnixCompressBlock advances a compressed code-stream offset to the next
// complete block of eight codes at the current width. alignmentOrigin is 24
// for the initial stream after the three-byte header and becomes the aligned
// start after each width transition or CLEAR reset. Byte alignment is not
// sufficient when a CLEAR code lands at an arbitrary bit position.
func alignUnixCompressBlock(bitOffset, alignmentOrigin, nBits int) int {
	blockBits := 8 * nBits
	blockBitsUsed := bitOffset - alignmentOrigin
	if remainder := blockBitsUsed % blockBits; remainder != 0 {
		bitOffset += blockBits - remainder
	}
	return bitOffset
}

func minInt64(value int64, maximum int) int {
	if value < int64(maximum) {
		return int(value)
	}
	return maximum
}
