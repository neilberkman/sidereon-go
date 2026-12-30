//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func describe(t *testing.T, err error) AcquisitionFailure {
	t.Helper()
	failure, describeErr := DescribeAcquisitionError(err)
	if describeErr != nil {
		t.Fatalf("%v: %v", err, describeErr)
	}
	return failure
}

func TestAcquisitionFailureNames(t *testing.T) {
	names := []string{
		"authentication_required", "authentication_failed", "authorization_denied", "product_not_published",
		"retired_endpoint", "redirect_policy_failure", "malformed_url", "transport_failure", "http_client_failure",
		"http_status", "invalid_content_type", "error_document", "content_length_mismatch", "download_size_exceeded",
		"checksum_mismatch", "decompression_failure", "product_validation_failure", "cache_read_failure",
		"cache_write_failure", "offline_cache_miss", "unsupported_distribution", "unclassified_failure",
	}
	if len(names) != int(AcquisitionFailureUnclassified)+1 {
		t.Fatalf("%d names", len(names))
	}
	for i, name := range names {
		kind := AcquisitionFailureKind(i)
		code, err := kind.Code()
		if err != nil || code != name {
			t.Errorf("kind %d has the name %q, %v, want %q", i, code, err, name)
		}
		if read, present, err := AcquisitionFailureKindFromCode(name); err != nil || !present || read != kind {
			t.Errorf("%s is read as %d, %t, %v", name, read, present, err)
		}
		own, err := kind.IsOwnHost()
		if err != nil || own != strings.HasPrefix(name, "cache_") {
			t.Errorf("%s is a failure of the own host: %t, %v", name, own, err)
		}
		reason, present, err := CenterAbsenceReasonFromFailure(kind)
		if err != nil || present == own {
			t.Errorf("%s has a reason: %t, %v", name, present, err)
		}
		if present {
			if code, err := reason.Code(); err != nil || code != name {
				t.Errorf("the reason of %s has the code %q, %v", name, code, err)
			}
		}
	}
	unknown := AcquisitionFailureKind(len(names))
	if _, err := unknown.Code(); err == nil {
		t.Error("an unknown failure has a name")
	}
	if _, err := unknown.IsOwnHost(); err == nil {
		t.Error("an unknown failure has a host")
	}
	if _, _, err := CenterAbsenceReasonFromFailure(unknown); err == nil {
		t.Error("an unknown failure has a reason")
	}
	for _, text := range []string{"", "later", "transport"} {
		if _, present, err := AcquisitionFailureKindFromCode(text); err != nil || present {
			t.Errorf("%q is a name: %t, %v", text, present, err)
		}
		if _, present, err := CenterAbsenceReasonFromCode(text); err != nil || present {
			t.Errorf("%q is a reason: %t, %v", text, present, err)
		}
	}
	for kind, want := range map[TransportFailureKind]string{
		TransportFailureTimeout: "timeout", TransportFailureConnection: "connection", TransportFailureFTPRefused: "ftp_perm",
		TransportFailureInvalidStatus: "http_999", TransportFailureOther: "other",
	} {
		if code, err := kind.Code(999); err != nil || code != want {
			t.Errorf("transport failure %d has the name %q, %v, want %q", kind, code, err, want)
		}
	}
	if _, err := TransportFailureKind(5).Code(0); err == nil {
		t.Error("an unknown transport failure has a name")
	}
}

// Every error type, alone, wrapped, and joined with an error that says nothing.
func TestDescribeAcquisitionError(t *testing.T) {
	const address = "https://example.org/a"
	_, badTarget := ProductRequestTargetFor(DistributionSourceNASACDDIS, "https://example.org/a?code="+stubCode)
	_, badRedirect := ResolveProductRedirect(DistributionSourceNASACDDIS, "https://cddis.nasa.gov/a", "https://example.org/b", 0)
	_, badListing := NewestPublishedProduct("gfz_ult", ProductFamilySP3, []byte("no listing"))
	unsupported := gfzUltraRequest()
	unsupported.Center = "wum_nrt"
	unsupported.Issue = "0500"
	_, noLocation := DistributionLocationFor(unsupported, DistributionSourceNASACDDIS)
	if badTarget == nil || badRedirect == nil || badListing == nil || noLocation == nil {
		t.Fatalf("no refusal: %v, %v, %v, %v", badTarget, badRedirect, badListing, noLocation)
	}
	status := func(code int, credentials bool) error {
		return &HTTPStatusError{Status: code, URL: address, CredentialsStated: credentials}
	}
	refused := &net.OpError{Op: "dial", Net: "tcp", Err: os.NewSyscallError("connect", errors.New("refused"))}
	for name, test := range map[string]struct {
		err  error
		want AcquisitionFailure
	}{
		"401 without credentials": {status(401, false), AcquisitionFailure{Type: "authentication_required", URL: address, HTTPStatus: 401}},
		"401 with credentials":    {status(401, true), AcquisitionFailure{Type: "authentication_failed", URL: address, HTTPStatus: 401}},
		"403":                     {status(403, true), AcquisitionFailure{Type: "authorization_denied", URL: address, HTTPStatus: 403}},
		"404":                     {status(404, false), AcquisitionFailure{Type: "product_not_published", URL: address, HTTPStatus: 404}},
		"410":                     {status(410, false), AcquisitionFailure{Type: "retired_endpoint", URL: address, HTTPStatus: 410}},
		"304":                     {status(304, false), AcquisitionFailure{Type: "redirect_policy_failure", URL: address, HTTPStatus: 304}},
		"503":                     {status(503, false), AcquisitionFailure{Type: "http_status", URL: address, HTTPStatus: 503}},
		"999":                     {status(999, false), AcquisitionFailure{Type: "transport_failure", Detail: "http_999", URL: address}},
		"70000":                   {status(70000, false), AcquisitionFailure{Type: "transport_failure", Detail: "http_70000", URL: address}},
		"FTP 421":                 {&FTPReplyError{Code: 421, URL: "ftp://example.org/a"}, AcquisitionFailure{Type: "transport_failure", Detail: "connection", URL: "ftp://example.org/a"}},
		"FTP 530":                 {&FTPReplyError{Code: 530, URL: "ftp://example.org/a"}, AcquisitionFailure{Type: "transport_failure", Detail: "ftp_perm", URL: "ftp://example.org/a"}},
		"redirect":                {&RedirectPolicyError{URL: "https://example.net/b", Err: badRedirect, From: address, Status: 302}, AcquisitionFailure{Type: "redirect_policy_failure", URL: address, HTTPStatus: 302}},
		"first address":           {&RedirectPolicyError{URL: address, Err: badTarget}, AcquisitionFailure{Type: "malformed_url", URL: address}},
		"login not asked for":     {&RedirectPolicyError{URL: address, From: "https://cddis.nasa.gov/a", Status: 302}, AcquisitionFailure{Type: "authentication_required", URL: address}},
		"no entry":                {&EarthdataAuthError{Reason: "none", Missing: true}, AcquisitionFailure{Type: "authentication_required", URL: "https://urs.earthdata.nasa.gov/"}},
		"unreadable credential":   {&EarthdataAuthError{Reason: "unreadable"}, AcquisitionFailure{Type: "authentication_failed", URL: "https://urs.earthdata.nasa.gov/"}},
		"web page by type":        {&WebPageError{URL: address, ContentType: "text/html"}, AcquisitionFailure{Type: "invalid_content_type", URL: address}},
		"web page by content":     {&WebPageError{URL: address}, AcquisitionFailure{Type: "error_document", URL: address}},
		"size":                    {&SizeLimitError{Kind: "archive", Limit: 1}, AcquisitionFailure{Type: "download_size_exceeded"}},
		"decompression":           {&DecompressionError{Err: io.ErrUnexpectedEOF}, AcquisitionFailure{Type: "decompression_failure"}},
		"listing":                 {&ListingError{URL: address, Err: badListing}, AcquisitionFailure{Type: "product_validation_failure", URL: address}},
		"parsed listing":          {badListing, AcquisitionFailure{Type: "product_validation_failure"}},
		"no HTTP source":          {&UnsupportedHTTPSourceError{Source: DistributionSourceLocalFile}, AcquisitionFailure{Type: "unsupported_distribution"}},
		"no location":             {noLocation, AcquisitionFailure{Type: "unsupported_distribution"}},
		"not published":           {ErrProductNotPublished, AcquisitionFailure{Type: "product_not_published"}},
		"silent server":           {&HTTPTimeoutError{URL: address, Limit: time.Second}, AcquisitionFailure{Type: "transport_failure", Detail: "timeout", URL: address}},
		"no connection":           {&url.Error{Op: "Get", URL: address + "?code=" + stubCode, Err: refused}, AcquisitionFailure{Type: "transport_failure", Detail: "connection", URL: address}},
		"no such host":            {&url.Error{Op: "Get", URL: address, Err: &net.DNSError{Name: "example.org"}}, AcquisitionFailure{Type: "transport_failure", Detail: "connection", URL: address}},
		"broken connection":       {&url.Error{Op: "Get", URL: address, Err: io.ErrUnexpectedEOF}, AcquisitionFailure{Type: "transport_failure", Detail: "connection", URL: address}},
		"other transport failure": {&url.Error{Op: "Get", URL: address, Err: errors.New("other")}, AcquisitionFailure{Type: "transport_failure", Detail: "other", URL: address}},
		"deadline":                {&url.Error{Op: "Get", URL: address, Err: context.DeadlineExceeded}, AcquisitionFailure{Type: "transport_failure", Detail: "timeout", URL: address}},
		"cache content":           {&CacheFormatError{Err: io.ErrUnexpectedEOF}, AcquisitionFailure{Type: "cache_read_failure"}},
		"cache lock":              {&CacheLockTimeoutError{Err: errors.New("locked")}, AcquisitionFailure{Type: "cache_write_failure"}},
		"cache owner":             {&CacheSingleFlightTimeoutError{Err: errors.New("busy")}, AcquisitionFailure{Type: "cache_write_failure"}},
		"refused address":         {badTarget, AcquisitionFailure{Type: "malformed_url"}},
		"refused redirect":        {badRedirect, AcquisitionFailure{Type: "redirect_policy_failure"}},
	} {
		for form, err := range map[string]error{
			"alone":   test.err,
			"wrapped": fmt.Errorf("the download of today: %w", test.err),
			"joined":  errors.Join(errors.New("closing failed"), fmt.Errorf("again: %w", test.err)),
		} {
			if got := describe(t, err); got != test.want {
				t.Errorf("%s, %s: %+v, want %+v", name, form, got, test.want)
			}
		}
	}

	if got := describe(t, nil); got != (AcquisitionFailure{}) {
		t.Errorf("no error is %+v", got)
	}
	for _, err := range []error{errors.New("something else"), &url.Error{Op: "Get", URL: address, Err: context.Canceled}, status(204, false), ErrClosed} {
		if got := describe(t, err); got.Type != "unclassified_failure" || got.Detail != err.Error() {
			t.Errorf("%v is %+v", err, got)
		}
	}
	// A nil pointer in an error is passed over.
	empties := []error{
		(*HTTPStatusError)(nil), (*FTPReplyError)(nil), (*RedirectPolicyError)(nil), (*EarthdataAuthError)(nil), (*WebPageError)(nil),
		(*SizeLimitError)(nil), (*DecompressionError)(nil), (*ListingError)(nil), (*UnsupportedHTTPSourceError)(nil), (*HTTPTimeoutError)(nil),
		(*CacheFormatError)(nil), (*CacheLockTimeoutError)(nil), (*CacheSingleFlightTimeoutError)(nil), (*StatusError)(nil), (*EngineError)(nil),
		(*SP3Error)(nil), (*net.OpError)(nil), (*net.DNSError)(nil),
	}
	// The text of this one takes a recovered access violation, which can damage the
	// memory of a Go program on Windows.
	if runtime.GOOS != "windows" {
		empties = append(empties, (*url.Error)(nil))
	}
	for _, empty := range empties {
		for form, err := range map[string]error{"alone": empty, "wrapped": fmt.Errorf("again: %w", empty), "joined": errors.Join(empty)} {
			if got := describe(t, err); got.Type != "unclassified_failure" || got.Detail == "" || got.URL != "" || got.HTTPStatus != 0 {
				t.Errorf("nil %T, %s: %+v", empty, form, got)
			}
		}
		if got := describe(t, errors.Join(empty, status(404, false))); got.Type != "product_not_published" {
			t.Errorf("404 after a nil %T: %+v", empty, got)
		}
	}
	// The answer of the archive says more than the deadline after it.
	if got := describe(t, errors.Join(context.DeadlineExceeded, status(503, false))); got.Type != "http_status" || got.HTTPStatus != 503 {
		t.Errorf("status before the deadline: %+v", got)
	}
}

func TestAcquisitionFailureOutcome(t *testing.T) {
	const login = "https://urs.earthdata.nasa.gov/oauth/authorize"
	for _, test := range []struct {
		failure AcquisitionFailure
		source  DistributionSource
		want    ProductSourceOutcome
	}{
		{AcquisitionFailure{Type: "authentication_failed", HTTPStatus: 401}, DistributionSourceNASACDDIS, ProductSourceLoginFailed},
		{AcquisitionFailure{Type: "authentication_failed", HTTPStatus: 401}, DistributionSourceDirect, ProductSourceRejected},
		{AcquisitionFailure{Type: "invalid_content_type", URL: login}, DistributionSourceNASACDDIS, ProductSourceLoginFailed},
		{AcquisitionFailure{Type: "invalid_content_type", URL: "https://cddis.nasa.gov/a"}, DistributionSourceNASACDDIS, ProductSourceRejected},
		{AcquisitionFailure{Type: "product_not_published", HTTPStatus: 404}, DistributionSourceDirect, ProductSourceNotPublished},
		{AcquisitionFailure{Type: "retired_endpoint", HTTPStatus: 410}, DistributionSourceDirect, ProductSourceRetired},
		{AcquisitionFailure{Type: "offline_cache_miss"}, DistributionSourceDirect, ProductSourceOfflineMiss},
		{AcquisitionFailure{Type: "unsupported_distribution"}, DistributionSourceDirect, ProductSourceNotCarried},
		{AcquisitionFailure{Type: "http_status", HTTPStatus: 503}, DistributionSourceDirect, ProductSourceUnavailable},
		{AcquisitionFailure{Type: "http_status", HTTPStatus: 400}, DistributionSourceDirect, ProductSourceRejected},
		{AcquisitionFailure{Type: "transport_failure", Detail: "timeout"}, DistributionSourceDirect, ProductSourceUnavailable},
		{AcquisitionFailure{Type: "transport_failure"}, DistributionSourceDirect, ProductSourceUnavailable},
		{AcquisitionFailure{Type: "transport_failure", Detail: "ftp_perm"}, DistributionSourceDirect, ProductSourceRejected},
		{AcquisitionFailure{Type: "transport_failure", Detail: "http_999"}, DistributionSourceDirect, ProductSourceRejected},
		{AcquisitionFailure{Type: "cache_read_failure"}, DistributionSourceNASACDDIS, ProductSourceCacheFailed},
		{AcquisitionFailure{Type: "cache_write_failure"}, DistributionSourceDirect, ProductSourceCacheFailed},
	} {
		if got, err := test.failure.Outcome(test.source); err != nil || got != test.want {
			t.Errorf("%+v at source %d counts as %d, %v, want %d", test.failure, test.source, got, err, test.want)
		}
	}
	for _, failure := range []AcquisitionFailure{{}, {Type: "later"}} {
		if got, err := failure.Outcome(DistributionSourceDirect); err == nil || got != ProductSourceRejected {
			t.Errorf("%+v counts as %d, %v", failure, got, err)
		}
	}
	if got, err := (AcquisitionFailure{Type: "http_status"}).Outcome(DistributionSource(99)); err == nil || got != ProductSourceRejected {
		t.Errorf("an unknown source counts as %d, %v", got, err)
	}
}

// The failures of real downloads: name, address, status, and how the attempt counts.
func TestDescribeFailedDownloads(t *testing.T) {
	const login = "https://urs.earthdata.nasa.gov/oauth/authorize"
	const page = "\r\n<!DOCTYPE html>\n<html><body>Earthdata Login</body></html>"
	noEntry := filepath.Join(t.TempDir(), "other")
	if err := os.WriteFile(noEntry, []byte("machine example.org login other password wrong\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	location, err := DistributionLocationFor(gfzUltraRequest(), DistributionSourceNASACDDIS)
	if err != nil {
		t.Fatal(err)
	}
	archive := location.OriginalURL
	atLogin := func(answer func(http.ResponseWriter)) func(http.ResponseWriter, *http.Request) {
		return func(response http.ResponseWriter, request *http.Request) {
			if request.Host == "cddis.nasa.gov" {
				redirectTo(response, login+"?client_id=1&code="+stubCode)
				return
			}
			answer(response)
		}
	}
	unauthorized := atLogin(func(response http.ResponseWriter) { response.WriteHeader(http.StatusUnauthorized) })
	send := func(contentType, body string) func(http.ResponseWriter) {
		return func(response http.ResponseWriter) {
			response.Header().Set("Content-Type", contentType)
			writeTestResponse(t, response, []byte(body))
		}
	}
	always := func(answer func(http.ResponseWriter)) func(http.ResponseWriter, *http.Request) {
		return func(response http.ResponseWriter, _ *http.Request) { answer(response) }
	}
	token := &EarthdataAuth{BearerToken: stubToken}
	for name, test := range map[string]struct {
		answer  func(http.ResponseWriter, *http.Request)
		auth    *EarthdataAuth
		want    AcquisitionFailure
		outcome ProductSourceOutcome
	}{
		"refused token":       {unauthorized, token, AcquisitionFailure{Type: "authentication_failed", URL: login, HTTPStatus: 401}, ProductSourceLoginFailed},
		"no credential":       {unauthorized, &EarthdataAuth{}, AcquisitionFailure{Type: "authentication_required", URL: login, HTTPStatus: 401}, ProductSourceLoginFailed},
		"no Earthdata option": {unauthorized, nil, AcquisitionFailure{Type: "authentication_required", URL: login}, ProductSourceLoginFailed},
		"no netrc entry":      {unauthorized, &EarthdataAuth{UseNetrc: true, NetrcPath: noEntry}, AcquisitionFailure{Type: "authentication_required", URL: "https://urs.earthdata.nasa.gov/"}, ProductSourceLoginFailed},
		"no netrc file":       {unauthorized, &EarthdataAuth{UseNetrc: true, NetrcPath: noEntry + "-not-there"}, AcquisitionFailure{Type: "authentication_failed", URL: "https://urs.earthdata.nasa.gov/"}, ProductSourceLoginFailed},
		"login page":          {atLogin(send("text/HTML; charset=utf-8", page)), token, AcquisitionFailure{Type: "invalid_content_type", URL: login}, ProductSourceLoginFailed},
		"login page unnamed":  {atLogin(send("application/octet-stream", page)), token, AcquisitionFailure{Type: "error_document", URL: login}, ProductSourceLoginFailed},
		"page of the archive": {always(send("text/html", page)), token, AcquisitionFailure{Type: "invalid_content_type", URL: archive}, ProductSourceRejected},
		"foreign redirect":    {always(func(response http.ResponseWriter) { redirectTo(response, "https://example.org/?code="+stubCode) }), token, AcquisitionFailure{Type: "redirect_policy_failure", URL: archive, HTTPStatus: 302}, ProductSourceRejected},
		"damaged archive":     {always(send("application/gzip", "not an archive")), token, AcquisitionFailure{Type: "decompression_failure"}, ProductSourceRejected},
		"broken connection":   {always(func(http.ResponseWriter) { panic(http.ErrAbortHandler) }), token, AcquisitionFailure{Type: "transport_failure", Detail: "connection", URL: archive}, ProductSourceUnavailable},
		"broken body": {always(func(response http.ResponseWriter) {
			response.Header().Set("Content-Length", "100")
			writeTestResponse(t, response, []byte("half"))
		}), token, AcquisitionFailure{Type: "transport_failure", Detail: "connection", URL: archive}, ProductSourceUnavailable},
		"broken body after a redirect": {atLogin(func(response http.ResponseWriter) {
			response.Header().Set("Content-Length", "100")
			writeTestResponse(t, response, []byte("half"))
		}), token, AcquisitionFailure{Type: "transport_failure", Detail: "connection", URL: login}, ProductSourceUnavailable},
	} {
		t.Run(name, func(t *testing.T) {
			stub := newEarthdataStub(t, test.answer)
			acquirer := NewHTTPAcquirer(stub.client)
			acquirer.Earthdata, acquirer.Backoff = test.auth, time.Millisecond
			got, err := acquirer.Acquire(context.Background(), earthdataRequest())
			if err == nil || got.Bytes != nil {
				t.Fatalf("%d bytes, error %v", len(got.Bytes), err)
			}
			checkNoSecret(t, "error", err.Error())
			failure := describe(t, err)
			if failure != test.want {
				t.Errorf("%v is %+v, want %+v", err, failure, test.want)
			}
			if outcome, err := failure.Outcome(DistributionSourceNASACDDIS); err != nil || outcome != test.outcome {
				t.Errorf("counts as %d, %v, want %d", outcome, err, test.outcome)
			}
			if count := len(stub.requests()); test.outcome != ProductSourceUnavailable && count > 2 {
				t.Errorf("%d requests", count)
			}
			stub.checkNoOtherConnection(t)
		})
	}

	const file = "ftp://" + wumHost + wumPath
	for name, test := range map[string]struct {
		stub *ftpStub
		want AcquisitionFailure
	}{
		"no such file":  {&ftpStub{}, AcquisitionFailure{Type: "product_not_published", URL: file, HTTPStatus: 404}},
		"refused login": {&ftpStub{answers: map[string]string{"PASS": "530 no"}}, AcquisitionFailure{Type: "transport_failure", Detail: "ftp_perm", URL: file}},
		"busy":          {&ftpStub{greeting: "421 too many"}, AcquisitionFailure{Type: "transport_failure", Detail: "connection", URL: file}},
		"not a reply":   {&ftpStub{greeting: "hello"}, AcquisitionFailure{Type: "transport_failure", Detail: "other", URL: file}},
	} {
		_, err := newFTPStub(t, test.stub).acquirer().Acquire(context.Background(), AcquireRequest{CatalogRequest: wumRequest(), Source: DistributionSourceDirect})
		if got := describe(t, err); got != test.want {
			t.Errorf("FTP, %s: %v is %+v, want %+v", name, err, got, test.want)
		}
	}
}

func TestDescribeCacheErrors(t *testing.T) {
	identity := exactCacheTestIdentity(t)
	path := exactCacheTestPath(t, identity)
	cache, err := NewExactProductCache(path, identity, DistributionSourceDirect)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { cleanupTestResource(t, cache.Close) }()
	_, err = OpenExactProductCache(path, identity, DistributionSourceDirect, 5*time.Millisecond)
	if err == nil {
		t.Fatal("the locked cache was opened")
	}
	if got := describe(t, err); got != (AcquisitionFailure{Type: "cache_write_failure"}) {
		t.Errorf("%v is %+v", err, got)
	}

	// The owner of a flight whose marker is gone.
	owned := exactCacheTestPath(t, identity)
	opened, err := OpenExactCacheSingleFlight(owned, identity, DistributionSourceDirect, nil)
	if err != nil {
		t.Fatal(err)
	}
	if opened.Owner == nil {
		t.Fatal("the empty cache has no owner")
		return
	}
	defer func() { _ = opened.Owner.Close() }()
	control := filepath.Join(filepath.Dir(owned), ExactCacheControlDirectory)
	if err := os.Rename(control, control+"-moved"); err != nil {
		t.Fatal(err)
	}
	_, err = opened.Owner.Publish([]byte("product"), []byte("archive"), []byte("{}"))
	if err == nil || !strings.Contains(err.Error(), "own") {
		t.Fatalf("a lost flight published: %v", err)
	}
	lost := describe(t, err)
	if lost != (AcquisitionFailure{Type: "cache_write_failure"}) {
		t.Errorf("%v is %+v", err, lost)
	}
	kind, _, err := AcquisitionFailureKindFromCode(lost.Type)
	if err != nil {
		t.Fatal(err)
	}
	if own, err := kind.IsOwnHost(); err != nil || !own {
		t.Errorf("a lost flight is a failure of the own host: %t, %v", own, err)
	}

	// A file in the place of a folder.
	blocked := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocked, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	_, err = NewExactProductCache(filepath.Join(blocked, "product"), identity, DistributionSourceDirect)
	if err == nil {
		t.Fatal("a cache below a file was opened")
	}
	if got := describe(t, err); got != (AcquisitionFailure{Type: "cache_write_failure"}) {
		t.Errorf("%v is %+v", err, got)
	}
}

func TestNextCandidateWalkStep(t *testing.T) {
	absent, unavailable := ProductSourceNotPublished, ProductSourceUnavailable
	failed := func(candidate, source int, outcome ProductSourceOutcome) CandidateAttempt {
		return CandidateAttempt{Candidate: candidate, Source: source, Outcome: outcome}
	}
	for name, test := range map[string]struct {
		attempts []CandidateAttempt
		want     CandidateWalkStep
	}{
		"start":           {nil, CandidateWalkStep{}},
		"second source":   {[]CandidateAttempt{failed(0, 0, absent)}, CandidateWalkStep{Source: 1}},
		"after a login":   {[]CandidateAttempt{failed(0, 0, absent), failed(0, 1, ProductSourceLoginFailed)}, CandidateWalkStep{Candidate: 1}},
		"not asked again": {[]CandidateAttempt{failed(0, 0, unavailable), failed(0, 1, absent)}, CandidateWalkStep{Candidate: 1, Source: 1}},
		"first failure": {
			[]CandidateAttempt{failed(0, 0, absent), failed(0, 1, ProductSourceLoginFailed), failed(1, 0, absent)},
			CandidateWalkStep{Kind: CandidateWalkExhausted, HasAttempt: true, Attempt: 1},
		},
		"no source answers": {
			[]CandidateAttempt{failed(0, 0, unavailable), failed(0, 1, ProductSourceLoginFailed)},
			CandidateWalkStep{Kind: CandidateWalkStopped, HasAttempt: true},
		},
		// A rejected attempt goes on to the older candidate only after a source that
		// does not have the newer one, and both sources are asked there.
		"rejected": {
			[]CandidateAttempt{failed(0, 0, absent), failed(0, 1, ProductSourceRejected)},
			CandidateWalkStep{Candidate: 1},
		},
		"rejected, second source again": {
			[]CandidateAttempt{failed(0, 0, absent), failed(0, 1, ProductSourceRejected), failed(1, 0, absent)},
			CandidateWalkStep{Candidate: 1, Source: 1},
		},
		"rejected twice": {
			[]CandidateAttempt{failed(0, 0, absent), failed(0, 1, ProductSourceRejected), failed(1, 0, absent), failed(1, 1, ProductSourceRejected)},
			CandidateWalkStep{Kind: CandidateWalkExhausted, HasAttempt: true, Attempt: 1},
		},
		"rejected offline": {
			[]CandidateAttempt{failed(0, 0, ProductSourceOfflineMiss), failed(0, 1, ProductSourceRejected)},
			CandidateWalkStep{Candidate: 1},
		},
		"rejected first": {
			[]CandidateAttempt{failed(0, 0, ProductSourceRejected)},
			CandidateWalkStep{Kind: CandidateWalkStopped, HasAttempt: true},
		},
		"rejected after a failure": {
			[]CandidateAttempt{failed(0, 0, unavailable), failed(0, 1, ProductSourceRejected)},
			CandidateWalkStep{Kind: CandidateWalkStopped, HasAttempt: true, Attempt: 1},
		},
		"own cache": {
			[]CandidateAttempt{failed(0, 0, absent), failed(0, 1, ProductSourceCacheFailed)},
			CandidateWalkStep{Kind: CandidateWalkStopped, HasAttempt: true, Attempt: 1},
		},
		"absent": {
			[]CandidateAttempt{failed(0, 0, absent), failed(0, 1, absent), failed(1, 0, absent), failed(1, 1, absent)},
			CandidateWalkStep{Kind: CandidateWalkExhausted},
		},
		// No step says that the product is there.
		"delivered":          {[]CandidateAttempt{{Delivered: true, Outcome: 99}}, CandidateWalkStep{Candidate: 1}},
		"last one delivered": {[]CandidateAttempt{{Delivered: true}, {Candidate: 1, Delivered: true}}, CandidateWalkStep{Kind: CandidateWalkExhausted}},
	} {
		if got, err := NextCandidateWalkStep(2, 2, test.attempts); err != nil || got != test.want {
			t.Errorf("%s: %+v, %v, want %+v", name, got, err, test.want)
		}
	}
	for name, test := range map[string]struct {
		candidates, sources int
		attempts            []CandidateAttempt
	}{
		"other source":      {2, 2, []CandidateAttempt{failed(0, 1, absent)}},
		"unknown outcome":   {2, 2, []CandidateAttempt{failed(0, 0, 8)}},
		"no source":         {2, 0, nil},
		"negative number":   {-1, 2, nil},
		"negative position": {2, 2, []CandidateAttempt{failed(-1, 0, absent)}},
	} {
		if _, err := NextCandidateWalkStep(test.candidates, test.sources, test.attempts); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}
