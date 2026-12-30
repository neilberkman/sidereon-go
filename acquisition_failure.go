package sidereon

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net"
	"net/url"
	"os"
	"reflect"
	"strings"
	"syscall"

	"sidereon.dev/go/v4/internal/native"
)

// AcquisitionFailureKind says why the attempt at one source gave no product.
type AcquisitionFailureKind uint32

const (
	// AcquisitionFailureAuthenticationRequired is HTTP status 401 and no
	// credentials were stated, or the stated ones have no entry for the login host.
	AcquisitionFailureAuthenticationRequired AcquisitionFailureKind = 0
	// AcquisitionFailureAuthenticationFailed is HTTP status 401 although
	// credentials were stated, or the stated ones could not be read.
	AcquisitionFailureAuthenticationFailed AcquisitionFailureKind = 1
	// AcquisitionFailureAuthorizationDenied is HTTP status 403.
	AcquisitionFailureAuthorizationDenied AcquisitionFailureKind = 2
	// AcquisitionFailureProductNotPublished says that the source does not have the
	// product (yet): HTTP status 404 or FTP 550.
	AcquisitionFailureProductNotPublished AcquisitionFailureKind = 3
	// AcquisitionFailureRetiredEndpoint says that the source has withdrawn the
	// product or its location: HTTP status 410.
	AcquisitionFailureRetiredEndpoint AcquisitionFailureKind = 4
	// AcquisitionFailureRedirectPolicyFailure says that a redirect was refused.
	AcquisitionFailureRedirectPolicyFailure AcquisitionFailureKind = 5
	// AcquisitionFailureMalformedURL says that the address cannot be requested.
	AcquisitionFailureMalformedURL AcquisitionFailureKind = 6
	// AcquisitionFailureTransport says that there was no usable answer, see
	// TransportFailureKind.
	AcquisitionFailureTransport AcquisitionFailureKind = 7
	// AcquisitionFailureHTTPClient says that the HTTP client of the caller failed
	// or gave no valid answer.
	AcquisitionFailureHTTPClient AcquisitionFailureKind = 8
	// AcquisitionFailureHTTPStatus is any other HTTP status from 100 to 599.
	AcquisitionFailureHTTPStatus AcquisitionFailureKind = 9
	// AcquisitionFailureInvalidContentType says that the content type is that of a
	// web page and not of a product.
	AcquisitionFailureInvalidContentType AcquisitionFailureKind = 10
	// AcquisitionFailureErrorDocument says that the body is an error page and not a
	// product.
	AcquisitionFailureErrorDocument AcquisitionFailureKind = 11
	// AcquisitionFailureContentLengthMismatch says that the body does not have the
	// length that the header states.
	AcquisitionFailureContentLengthMismatch AcquisitionFailureKind = 12
	// AcquisitionFailureDownloadSizeExceeded says that the archive or the product is
	// larger than the limit of the caller.
	AcquisitionFailureDownloadSizeExceeded AcquisitionFailureKind = 13
	// AcquisitionFailureChecksumMismatch says that the bytes do not have the
	// expected checksum.
	AcquisitionFailureChecksumMismatch AcquisitionFailureKind = 14
	// AcquisitionFailureDecompression says that the archive cannot be decompressed.
	AcquisitionFailureDecompression AcquisitionFailureKind = 15
	// AcquisitionFailureProductValidation says that the content is not the requested
	// product.
	AcquisitionFailureProductValidation AcquisitionFailureKind = 16
	// AcquisitionFailureCacheRead says that an entry of the cache or a local file
	// cannot be read.
	AcquisitionFailureCacheRead AcquisitionFailureKind = 17
	// AcquisitionFailureCacheWrite says that an entry of the cache cannot be locked
	// or written.
	AcquisitionFailureCacheWrite AcquisitionFailureKind = 18
	// AcquisitionFailureOfflineCacheMiss says that the cache does not hold the
	// product and network access was not allowed.
	AcquisitionFailureOfflineCacheMiss AcquisitionFailureKind = 19
	// AcquisitionFailureUnsupportedDistribution says that the catalog has no
	// location for the product at this source.
	AcquisitionFailureUnsupportedDistribution AcquisitionFailureKind = 20
	// AcquisitionFailureUnclassified is any other failure.
	AcquisitionFailureUnclassified AcquisitionFailureKind = 21
)

// Code returns the engine's stable name of the failure. The reason of an absent
// center has the same name, see CenterAbsenceReasonFromFailure.
func (kind AcquisitionFailureKind) Code() (string, error) {
	code, err := native.AcquisitionFailureKindCode(uint32(kind))
	return code, publicError(err)
}

// IsOwnHost reports whether the cause is on the caller's own host: the cache
// cannot be read, locked or written. Such a failure ends the whole fetch, also
// with CenterFailureRecord. It says nothing about a center.
func (kind AcquisitionFailureKind) IsOwnHost() (bool, error) {
	own, err := native.AcquisitionFailureKindIsOwnHost(uint32(kind))
	return own, publicError(err)
}

// AcquisitionFailureKindFromCode reads a failure from its name. The second result
// is false for a text that is no name.
func AcquisitionFailureKindFromCode(code string) (AcquisitionFailureKind, bool, error) {
	kind, present, err := native.AcquisitionFailureKindFromCode(code)
	return AcquisitionFailureKind(kind), present, publicError(err)
}

// AcquisitionFailureKindFromStatus returns the failure that a final HTTP status
// is. The second result is false for 200 to 299. credentialsStated says whether
// the caller stated credentials. A status from 300 to 399 is final only if its
// redirect was refused. A number outside 100 to 599 is no HTTP status; the failure
// is then AcquisitionFailureTransport with TransportFailureInvalidStatus.
func AcquisitionFailureKindFromStatus(status int, credentialsStated bool) (AcquisitionFailureKind, bool, error) {
	if status < 0 || status > math.MaxUint16 {
		status = 0
	}
	kind, present, err := native.AcquisitionFailureKindFromStatus(uint16(status), credentialsStated)
	return AcquisitionFailureKind(kind), present, publicError(err)
}

// TransportFailureKind says why a request got no usable answer.
type TransportFailureKind uint32

const (
	// TransportFailureTimeout says that there was no data within the time limit.
	TransportFailureTimeout TransportFailureKind = 0
	// TransportFailureConnection says that the connection could not be made or ended
	// early, or that an FTP server gave a reply below 500 that is no success.
	TransportFailureConnection TransportFailureKind = 1
	// TransportFailureFTPRefused says that an FTP server refused for good, with a
	// reply from 500 other than the 550 for a missing file.
	TransportFailureFTPRefused TransportFailureKind = 2
	// TransportFailureInvalidStatus says that the answer had a number that is no
	// HTTP status from 100 to 599.
	TransportFailureInvalidStatus TransportFailureKind = 3
	// TransportFailureOther is any other failure of the transport.
	TransportFailureOther TransportFailureKind = 4
)

// Code returns the engine's stable name: "timeout", "connection", "ftp_perm",
// "http_<number>" or "other". number is read for TransportFailureInvalidStatus only.
func (kind TransportFailureKind) Code(number int) (string, error) {
	code, err := native.TransportFailureKindCode(uint32(kind), int64(number))
	return code, publicError(err)
}

// AcquisitionFailure is a failed download in the names that the reports of a
// fetch use, the same in every interface of the engine.
type AcquisitionFailure struct {
	// Type is the name of the failure, see AcquisitionFailureKind.Code.
	Type string
	// Detail is the name of the TransportFailureKind for "transport_failure" and the
	// text of the error for "unclassified_failure". It is empty for any other type.
	// The text is taken as it is: an error that the caller made can hold an address
	// with a query, user name or password, which URL never does.
	Detail string
	// URL is the address that failed, without its query, user name and password, or
	// empty if the error names none. For a refused redirect it is the address that
	// redirected.
	URL string
	// HTTPStatus is the HTTP status of the last answer, or zero. A missing file on an
	// FTP server has 404.
	HTTPStatus int
}

// Outcome returns how the failed attempt at source counts for the next source
// (ProductSourceOutcome.Action) and the next candidate (NextCandidateWalkStep).
func (failure AcquisitionFailure) Outcome(source DistributionSource) (ProductSourceOutcome, error) {
	kind, present, err := native.AcquisitionFailureKindFromCode(failure.Type)
	if err != nil {
		return ProductSourceRejected, publicError(err)
	}
	if !present {
		return ProductSourceRejected, fmt.Errorf("sidereon: %q is not the name of an acquisition failure", failure.Type)
	}
	transport := uint32(TransportFailureOther)
	if AcquisitionFailureKind(kind) == AcquisitionFailureTransport {
		if value, _, present, err := native.TransportFailureKindFromCode(failure.Detail); err != nil {
			return ProductSourceRejected, publicError(err)
		} else if present {
			transport = value
		}
	}
	var status uint16
	if failure.HTTPStatus > 0 && failure.HTTPStatus <= math.MaxUint16 {
		status = uint16(failure.HTTPStatus)
	}
	outcome, err := native.AcquisitionFailureOutcome(kind, native.DistributionSource(source), status, transport, failure.URL)
	if err != nil {
		return ProductSourceRejected, publicError(err)
	}
	return ProductSourceOutcome(outcome), nil
}

// DescribeAcquisitionError names the failure that an error of HTTPAcquirer, of
// the exact product cache or of the catalog stands for. It also finds an error
// that is wrapped or joined with others. If err holds several, the answer of the
// archive comes before the end of the context that stopped further attempts.
//
// An end of the caller's own context is "transport_failure" with "timeout" for a
// deadline and "unclassified_failure" for a cancellation. A nil err gives the zero
// value.
func DescribeAcquisitionError(err error) (AcquisitionFailure, error) {
	if err == nil {
		return AcquisitionFailure{}, nil
	}
	found, classifyErr := classifyAcquisitionError(newErrorChain(err))
	if classifyErr != nil {
		return AcquisitionFailure{}, classifyErr
	}
	name, codeErr := found.kind.Code()
	if codeErr != nil {
		return AcquisitionFailure{}, codeErr
	}
	failure := AcquisitionFailure{Type: name, URL: addressWithoutSecrets(found.url), HTTPStatus: found.status}
	switch found.kind {
	case AcquisitionFailureTransport:
		if failure.Detail, codeErr = found.transport.Code(found.number); codeErr != nil {
			return AcquisitionFailure{}, codeErr
		}
	case AcquisitionFailureUnclassified:
		failure.Detail = fmt.Sprint(err) // some nil pointers have no text of their own
	}
	return failure, nil
}

// errorChain holds an error and everything it wraps, in the order of errors.As.
// Nil pointers in it are left out, because their methods can panic.
type errorChain []error

func newErrorChain(err error) errorChain {
	if err == nil {
		return nil
	}
	if value := reflect.ValueOf(err); value.Kind() == reflect.Pointer && value.IsNil() {
		return nil
	}
	chain := errorChain{err}
	switch wrapper := err.(type) {
	case interface{ Unwrap() error }:
		chain = append(chain, newErrorChain(wrapper.Unwrap())...)
	case interface{ Unwrap() []error }:
		for _, wrapped := range wrapper.Unwrap() {
			chain = append(chain, newErrorChain(wrapped)...)
		}
	}
	return chain
}

// has works as errors.Is.
func (chain errorChain) has(target error) bool {
	for _, err := range chain {
		if err == target {
			return true
		}
		if is, ok := err.(interface{ Is(error) bool }); ok && is.Is(target) {
			return true
		}
	}
	return false
}

// findError works as errors.As.
func findError[T error](chain errorChain) (found T, ok bool) {
	for _, err := range chain {
		if found, ok = err.(T); ok {
			return found, true
		}
		if as, isAs := err.(interface{ As(any) bool }); isAs && as.As(&found) {
			return found, true
		}
	}
	return found, false
}

// classifiedFailure is an AcquisitionFailure before it gets its names.
type classifiedFailure struct {
	kind      AcquisitionFailureKind
	transport TransportFailureKind
	number    int
	url       string
	status    int
}

func classifyAcquisitionError(chain errorChain) (classifiedFailure, error) {
	if status, ok := findError[*HTTPStatusError](chain); ok {
		return classifyStatus(status)
	}
	if found, ok := classifyDownloadError(chain); ok {
		return found, nil
	}
	if kind, ok := classifyCacheError(chain); ok {
		return classifiedFailure{kind: kind}, nil
	}
	if found, ok := classifyTransportError(chain); ok {
		return found, nil
	}
	return classifiedFailure{kind: classifyEngineError(chain)}, nil
}

func classifyStatus(err *HTTPStatusError) (classifiedFailure, error) {
	kind, present, kindErr := AcquisitionFailureKindFromStatus(err.Status, err.CredentialsStated)
	if kindErr != nil {
		return classifiedFailure{}, kindErr
	}
	found := classifiedFailure{kind: kind, url: err.URL, status: err.Status}
	switch {
	case !present:
		found.kind = AcquisitionFailureUnclassified
	case kind == AcquisitionFailureTransport:
		found.transport, found.number, found.status = TransportFailureInvalidStatus, err.Status, 0
	}
	return found, nil
}

// classifyDownloadError reads the other error types of HTTPAcquirer.
func classifyDownloadError(chain errorChain) (classifiedFailure, bool) {
	if reply, ok := findError[*FTPReplyError](chain); ok {
		transport := TransportFailureConnection
		if reply.Code >= 500 {
			transport = TransportFailureFTPRefused
		}
		return classifiedFailure{kind: AcquisitionFailureTransport, transport: transport, url: reply.URL}, true
	}
	if redirect, ok := findError[*RedirectPolicyError](chain); ok {
		switch {
		case redirect.Err == nil:
			// The address is that of the login, whose answer was not asked for.
			return classifiedFailure{kind: AcquisitionFailureAuthenticationRequired, url: redirect.URL}, true
		case redirect.Status == 0:
			return classifiedFailure{kind: AcquisitionFailureMalformedURL, url: redirect.URL}, true
		}
		return classifiedFailure{kind: AcquisitionFailureRedirectPolicyFailure, url: redirect.From, status: redirect.Status}, true
	}
	if credential, ok := findError[*EarthdataAuthError](chain); ok {
		kind := AcquisitionFailureAuthenticationFailed
		if credential.Missing {
			kind = AcquisitionFailureAuthenticationRequired
		}
		return classifiedFailure{kind: kind, url: "https://" + earthdataLoginHost + "/"}, true
	}
	if page, ok := findError[*WebPageError](chain); ok {
		kind := AcquisitionFailureErrorDocument
		if page.ContentType != "" {
			kind = AcquisitionFailureInvalidContentType
		}
		return classifiedFailure{kind: kind, url: page.URL}, true
	}
	if _, ok := findError[*SizeLimitError](chain); ok {
		return classifiedFailure{kind: AcquisitionFailureDownloadSizeExceeded}, true
	}
	if _, ok := findError[*DecompressionError](chain); ok {
		return classifiedFailure{kind: AcquisitionFailureDecompression}, true
	}
	if listing, ok := findError[*ListingError](chain); ok {
		return classifiedFailure{kind: AcquisitionFailureProductValidation, url: listing.URL}, true
	}
	if _, ok := findError[*UnsupportedHTTPSourceError](chain); ok {
		return classifiedFailure{kind: AcquisitionFailureUnsupportedDistribution}, true
	}
	if chain.has(ErrProductNotPublished) {
		return classifiedFailure{kind: AcquisitionFailureProductNotPublished}, true
	}
	return classifiedFailure{}, false
}

func classifyCacheError(chain errorChain) (AcquisitionFailureKind, bool) {
	if _, ok := findError[*CacheFormatError](chain); ok {
		return AcquisitionFailureCacheRead, true
	}
	_, lock := findError[*CacheLockTimeoutError](chain)
	_, flight := findError[*CacheSingleFlightTimeoutError](chain)
	if lock || flight {
		return AcquisitionFailureCacheWrite, true
	}
	engine, ok := findError[*EngineError](chain)
	if !ok || engine.Family != EngineErrorFamilyExactCache {
		return 0, false
	}
	switch engine.Kind {
	case "identity", "invalid_commit":
		return AcquisitionFailureCacheRead, true
	case "lock_timeout", "single_flight_timeout", "single_flight_ownership_lost":
		return AcquisitionFailureCacheWrite, true
	case "io":
		var fields struct {
			Operation string `json:"operation"`
		}
		if json.Unmarshal(engine.Fields, &fields) == nil && strings.HasPrefix(fields.Operation, "read ") {
			return AcquisitionFailureCacheRead, true
		}
		return AcquisitionFailureCacheWrite, true
	}
	return 0, false
}

func classifyTransportError(chain errorChain) (classifiedFailure, bool) {
	found := classifiedFailure{kind: AcquisitionFailureTransport}
	request, named := findError[*url.Error](chain)
	if named {
		found.url = request.URL
	}
	if silent, ok := findError[*HTTPTimeoutError](chain); ok {
		found.url = silent.URL
		return found, true
	}
	if chain.has(context.Canceled) {
		return classifiedFailure{}, false
	}
	network, isNetwork := findError[net.Error](chain)
	if chain.has(context.DeadlineExceeded) || chain.has(os.ErrDeadlineExceeded) || isNetwork && network.Timeout() {
		return found, true
	}
	_, operation := findError[*net.OpError](chain)
	_, name := findError[*net.DNSError](chain)
	_, number := findError[syscall.Errno](chain)
	ended := chain.has(io.EOF) || chain.has(io.ErrUnexpectedEOF)
	switch {
	case operation, name, named && (ended || number):
		found.transport = TransportFailureConnection
	case named:
		found.transport = TransportFailureOther
	default:
		return classifiedFailure{}, false
	}
	return found, true
}

// classifyEngineError reads the refusals of the catalog, of the rule for
// addresses and of the exact SP3 validation.
func classifyEngineError(chain errorChain) AcquisitionFailureKind {
	if content, ok := findError[*SP3Error](chain); ok && content.Kind == SP3ErrorKindExactValidation {
		return AcquisitionFailureProductValidation
	}
	engine, ok := findError[*EngineError](chain)
	if !ok {
		return AcquisitionFailureUnclassified
	}
	switch {
	case engine.Family == EngineErrorFamilyProductRequest && engine.Operation == "sidereon_resolve_product_redirect":
		return AcquisitionFailureRedirectPolicyFailure
	case engine.Family == EngineErrorFamilyProductRequest:
		return AcquisitionFailureMalformedURL
	case engine.Family != EngineErrorFamilyCatalog:
		return AcquisitionFailureUnclassified
	}
	switch engine.Kind {
	case "unsupported_distribution", "unsupported_distribution_era", "no_open_mirror":
		return AcquisitionFailureUnsupportedDistribution
	case "unrecognized_archive_listing":
		return AcquisitionFailureProductValidation
	}
	return AcquisitionFailureUnclassified
}

// transportErrorAt states the address in an error of the transport that names none.
func transportErrorAt(address string, err error) error {
	if err == nil {
		return nil
	}
	chain := newErrorChain(err)
	_, typed := classifyDownloadError(chain)
	_, status := findError[*HTTPStatusError](chain)
	_, silent := findError[*HTTPTimeoutError](chain)
	_, request := findError[*url.Error](chain)
	if typed || status || silent || request {
		return err
	}
	return &url.Error{Op: "Get", URL: addressWithoutSecrets(address), Err: err}
}
