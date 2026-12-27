//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// earthdataStub plays cddis.nasa.gov and urs.earthdata.nasa.gov over TLS. A
// second listener takes every other connection and only counts them.
type earthdataStub struct {
	client *http.Client
	mu     sync.Mutex
	seen   []*http.Request
	others atomic.Int32
	dialed []string
}

func newEarthdataStub(t *testing.T, answer func(http.ResponseWriter, *http.Request)) *earthdataStub {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		DNSNames: []string{"cddis.nasa.gov", "urs.earthdata.nasa.gov"}, IsCA: true, BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	certificate, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	roots.AddCert(certificate)

	stub := &earthdataStub{}
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		stub.mu.Lock()
		stub.seen = append(stub.seen, request.Clone(context.Background()))
		stub.mu.Unlock()
		answer(response, request)
	}))
	server.TLS = &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}, MinVersion: tls.VersionTLS12}
	server.StartTLS()
	t.Cleanup(server.Close)
	other, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cleanupTestResource(t, other.Close) })
	go func() {
		for {
			conn, err := other.Accept()
			if err != nil {
				return
			}
			stub.others.Add(1)
			_ = conn.Close()
		}
	}()
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12},
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			stub.mu.Lock()
			stub.dialed = append(stub.dialed, address)
			stub.mu.Unlock()
			target := other.Addr().String()
			if address == "cddis.nasa.gov:443" || address == "urs.earthdata.nasa.gov:443" {
				target = server.Listener.Addr().String()
			}
			return (&net.Dialer{}).DialContext(ctx, network, target)
		},
	}
	t.Cleanup(transport.CloseIdleConnections)
	stub.client = &http.Client{Transport: transport}
	return stub
}

func (stub *earthdataStub) requests() []*http.Request {
	stub.mu.Lock()
	defer stub.mu.Unlock()
	return slices.Clone(stub.seen)
}

func (stub *earthdataStub) checkNoOtherConnection(t *testing.T) {
	t.Helper()
	if count := stub.others.Load(); count != 0 {
		t.Errorf("%d connections to other hosts or ports, dialed %q", count, stub.dialed)
	}
}

func redirectTo(response http.ResponseWriter, location string) {
	response.Header().Set("Location", location)
	response.WriteHeader(http.StatusFound)
}

func earthdataAcquirer(stub *earthdataStub, auth EarthdataAuth) *HTTPAcquirer {
	acquirer := NewHTTPAcquirer(stub.client)
	acquirer.Earthdata, acquirer.Backoff = &auth, time.Millisecond
	return acquirer
}

func earthdataRequest() AcquireRequest {
	return AcquireRequest{CatalogRequest: gfzUltraRequest(), Source: DistributionSourceNASACDDIS}
}

const (
	stubToken    = "token-of-the-stub"
	stubPassword = "password-of-the-stub"
	stubCode     = "code-of-the-stub"
)

func stubNetrc(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "netrc")
	text := "machine example.org login other password wrong\nmachine urs.earthdata.nasa.gov\n  login somebody\n  password " + stubPassword + "\nmachine example.net login other password wrong\n"
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func checkNoSecret(t *testing.T, name, text string) {
	t.Helper()
	for _, secret := range []string{stubToken, stubPassword, stubCode, "session-", "client_id", "?"} {
		if strings.Contains(text, secret) {
			t.Errorf("%s holds %q: %s", name, secret, text)
		}
	}
}

// earthdataLogin answers like the archive: login, callback over http, product.
func earthdataLogin(t *testing.T) func(http.ResponseWriter, *http.Request) {
	return func(response http.ResponseWriter, request *http.Request) {
		archiveSession, _ := request.Cookie("archive")
		switch {
		case request.Host == "urs.earthdata.nasa.gov":
			http.SetCookie(response, &http.Cookie{Name: "login", Value: "session-login", Path: "/"})
			redirectTo(response, "http://cddis.nasa.gov/proxyauth?code="+stubCode)
		case request.URL.Path == "/proxyauth":
			http.SetCookie(response, &http.Cookie{Name: "archive", Value: "session-archive", Path: "/"})
			redirectTo(response, "http://cddis.nasa.gov/archive/product.gz?file=1")
		case archiveSession == nil:
			redirectTo(response, "https://urs.earthdata.nasa.gov/oauth/authorize?client_id=1")
		default:
			writeTestResponse(t, response, gzipBytes(t, []byte("the product")))
		}
	}
}

func TestEarthdataLogin(t *testing.T) {
	netrc := stubNetrc(t)
	for name, tc := range map[string]struct {
		auth           EarthdataAuth
		archive, login string
	}{
		"token":           {EarthdataAuth{BearerToken: stubToken}, "Bearer " + stubToken, "Bearer " + stubToken},
		"netrc":           {EarthdataAuth{UseNetrc: true, NetrcPath: netrc}, "", "Basic"},
		"token and netrc": {EarthdataAuth{BearerToken: stubToken, UseNetrc: true, NetrcPath: netrc}, "Bearer " + stubToken, "Bearer " + stubToken},
		"no credential":   {EarthdataAuth{}, "", ""},
	} {
		t.Run(name, func(t *testing.T) {
			stub := newEarthdataStub(t, earthdataLogin(t))
			product, err := earthdataAcquirer(stub, tc.auth).Acquire(context.Background(), earthdataRequest())
			if err != nil {
				t.Fatal(err)
			}
			if string(product.Bytes) != "the product" {
				t.Fatalf("bytes = %q", product.Bytes)
			}
			if product.Provenance.FinalURL != "https://cddis.nasa.gov/archive/product.gz" || product.Provenance.Source != DistributionSourceNASACDDIS {
				t.Errorf("provenance = %+v", product.Provenance)
			}
			checkNoSecret(t, "provenance", fmt.Sprintf("%+v", product.Provenance))
			hosts := []string{"cddis.nasa.gov", "urs.earthdata.nasa.gov", "cddis.nasa.gov", "cddis.nasa.gov"}
			cookies := []string{"", "", "", "archive=session-archive"}
			requests := stub.requests()
			if len(requests) != len(hosts) {
				t.Fatalf("%d requests", len(requests))
			}
			for i, request := range requests {
				want := tc.archive
				if hosts[i] == "urs.earthdata.nasa.gov" {
					want = tc.login
				}
				got := request.Header.Get("Authorization")
				if want == "Basic" {
					if login, password, ok := request.BasicAuth(); !ok || login != "somebody" || password != stubPassword {
						t.Errorf("request %d has the credential %q", i, got)
					}
				} else if got != want {
					t.Errorf("request %d has the credential %q, want %q", i, got, want)
				}
				if request.Host != hosts[i] || request.TLS == nil || request.Header.Get("Cookie") != cookies[i] || request.Header.Get("Referer") != "" {
					t.Errorf("request %d: host %s, headers %v", i, request.Host, request.Header)
				}
			}
			stub.checkNoOtherConnection(t)
		})
	}
}

// One login serves the attempts of a call, and no other call.
func TestEarthdataLoginOncePerCall(t *testing.T) {
	answer := earthdataLogin(t)
	var logins, busy, expired int
	stub := newEarthdataStub(t, func(response http.ResponseWriter, request *http.Request) {
		session, _ := request.Cookie("archive")
		switch {
		case request.Host == "urs.earthdata.nasa.gov":
			logins++
		case session != nil && request.URL.Path != "/proxyauth" && busy > 0:
			busy--
			if expired > 0 {
				expired--
				http.SetCookie(response, &http.Cookie{Name: "archive", Path: "/", MaxAge: -1})
			}
			response.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		answer(response, request)
	})
	auth := EarthdataAuth{UseNetrc: true, NetrcPath: stubNetrc(t)}
	acquirer := earthdataAcquirer(stub, auth)
	jar := &countingJar{}
	acquirer.Client.Jar = jar
	for _, tc := range []struct {
		name                string
		busy, expired, want int
	}{
		{"first attempt", 0, 0, 1},
		{"third attempt", 2, 0, 1},
		{"session that ends", 2, 1, 2},
		{"next call", 0, 0, 1},
	} {
		logins, busy, expired = 0, tc.busy, tc.expired
		product, err := acquirer.Acquire(context.Background(), earthdataRequest())
		if err != nil || string(product.Bytes) != "the product" {
			t.Fatalf("%s: %q, %v", tc.name, product.Bytes, err)
		}
		if logins != tc.want {
			t.Errorf("%s: %d logins, want %d", tc.name, logins, tc.want)
		}
	}
	busy = 3
	_, err := acquirer.Acquire(context.Background(), earthdataRequest())
	var status *HTTPStatusError
	if !errors.As(err, &status) || status.Status != http.StatusServiceUnavailable {
		t.Fatalf("three failed attempts = %v", err)
	}
	checkNoSecret(t, "error", fmt.Sprintf("%v %+v %#v", err, err, err))
	checkNoSecret(t, "acquirer", fmt.Sprintf("%+v", *acquirer))
	if acquirer.session != nil || jar.used {
		t.Errorf("the acquirer keeps the session: %t, the Jar of Client is used: %t", acquirer.session != nil, jar.used)
	}
	stub.checkNoOtherConnection(t)
}

// countingJar notes that a client used it.
type countingJar struct{ used bool }

func (j *countingJar) SetCookies(*url.URL, []*http.Cookie) { j.used = true }

func (j *countingJar) Cookies(*url.URL) []*http.Cookie {
	j.used = true
	return nil
}

func TestEarthdataRefusedRedirects(t *testing.T) {
	for name, location := range map[string]string{
		"foreign https": "https://example.org/callback?code=" + stubCode,
		"foreign http":  "http://example.org/callback?code=" + stubCode,
		"other port":    "https://cddis.nasa.gov:8443/callback?code=" + stubCode,
		"user":          "https://somebody:" + stubPassword + "@cddis.nasa.gov/a",
		"no location":   "",
		"unreadable":    "https://cddis.nasa.gov/%zz?code=" + stubCode + "\\",
	} {
		t.Run(name, func(t *testing.T) {
			stub := newEarthdataStub(t, func(response http.ResponseWriter, request *http.Request) {
				if location != "" {
					response.Header().Set("Location", location)
				}
				response.WriteHeader(http.StatusFound)
			})
			acquirer := earthdataAcquirer(stub, EarthdataAuth{BearerToken: stubToken})
			acquirer.OnTransportDiagnostic = func(diagnostic HTTPTransportDiagnostic) {
				checkNoSecret(t, "diagnostic", fmt.Sprintf("%+v", diagnostic))
			}
			_, err := acquirer.Acquire(context.Background(), earthdataRequest())
			var refused *RedirectPolicyError
			var reason *ProductRequestError
			if !errors.As(err, &refused) || !errors.As(err, &reason) {
				t.Fatalf("error = %v", err)
			}
			checkNoSecret(t, "error", fmt.Sprintf("%v %+v", err, refused))
			if count := len(stub.requests()); count != 1 {
				t.Errorf("%d requests, want 1", count)
			}
			stub.checkNoOtherConnection(t)
		})
	}
}

func TestEarthdataRedirectLoopEnds(t *testing.T) {
	stub := newEarthdataStub(t, func(response http.ResponseWriter, request *http.Request) {
		http.SetCookie(response, &http.Cookie{Name: "loop", Value: "session-loop", Path: "/"})
		redirectTo(response, "http://cddis.nasa.gov/loop?code="+stubCode)
	})
	_, err := earthdataAcquirer(stub, EarthdataAuth{BearerToken: stubToken}).Acquire(context.Background(), earthdataRequest())
	var reason *ProductRequestError
	if !errors.As(err, &reason) || reason.Kind != "too_many_redirects" {
		t.Fatalf("error = %v", err)
	}
	checkNoSecret(t, "error", err.Error())
	requests := stub.requests()
	if len(requests) != MaxProductRedirects+1 {
		t.Errorf("%d requests, want %d", len(requests), MaxProductRedirects+1)
	}
	// The cookie is not marked Secure; it is still sent over https only.
	for i, request := range requests {
		if request.TLS == nil || (i > 0) != (request.Header.Get("Cookie") == "loop=session-loop") {
			t.Errorf("request %d: TLS %t, cookie %q", i, request.TLS != nil, request.Header.Get("Cookie"))
		}
	}
	stub.checkNoOtherConnection(t)
}

func TestEarthdataErrorsHoldNoSecret(t *testing.T) {
	stub := newEarthdataStub(t, func(response http.ResponseWriter, request *http.Request) {
		if request.Host == "cddis.nasa.gov" {
			redirectTo(response, "https://urs.earthdata.nasa.gov/oauth/authorize?client_id=1&code="+stubCode)
			return
		}
		response.WriteHeader(http.StatusUnauthorized)
	})
	_, err := earthdataAcquirer(stub, EarthdataAuth{BearerToken: stubToken}).Acquire(context.Background(), earthdataRequest())
	var status *HTTPStatusError
	if !errors.As(err, &status) || status.Status != http.StatusUnauthorized || status.URL != "https://urs.earthdata.nasa.gov/oauth/authorize" {
		t.Fatalf("error = %v", err)
	}
	checkNoSecret(t, "error", err.Error())

	failing := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		if request.URL.Host == "cddis.nasa.gov" {
			return &http.Response{StatusCode: http.StatusFound, Header: http.Header{"Location": {"https://urs.earthdata.nasa.gov/o?code=" + stubCode}}, Body: io.NopCloser(strings.NewReader("")), Request: request}, nil
		}
		return nil, errors.New("the connection failed")
	})}
	acquirer := earthdataAcquirer(&earthdataStub{client: failing}, EarthdataAuth{BearerToken: stubToken})
	_, err = acquirer.Acquire(context.Background(), earthdataRequest())
	if err == nil || !strings.Contains(err.Error(), "the connection failed") {
		t.Fatalf("error = %v", err)
	}
	checkNoSecret(t, "transport error", err.Error())

	missing := filepath.Join(t.TempDir(), "not-there")
	empty := filepath.Join(t.TempDir(), "empty")
	if err := os.WriteFile(empty, []byte("machine urs.earthdata.nasa.gov login somebody\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, auth := range map[string]EarthdataAuth{
		"missing netrc":      {UseNetrc: true, NetrcPath: missing},
		"incomplete netrc":   {UseNetrc: true, NetrcPath: empty},
		"token with newline": {BearerToken: stubToken + "\nX: y"},
	} {
		stub := newEarthdataStub(t, earthdataLogin(t))
		_, err := earthdataAcquirer(stub, auth).Acquire(context.Background(), earthdataRequest())
		var refused *EarthdataAuthError
		if !errors.As(err, &refused) || strings.Contains(err.Error(), missing) || strings.Contains(err.Error(), empty) {
			t.Errorf("%s: %v", name, err)
			continue
		}
		checkNoSecret(t, name, err.Error())
		if count := len(stub.requests()); count > 2 {
			t.Errorf("%s: %d requests", name, count)
		}
	}
	for _, auth := range []EarthdataAuth{{BearerToken: stubToken}, {UseNetrc: true, NetrcPath: missing}, {}} {
		text := fmt.Sprintf("%v %+v %#v %s", auth, &auth, auth, auth)
		if strings.Contains(text, stubToken) || strings.Contains(text, missing) {
			t.Errorf("printed credential: %s", text)
		}
	}
}

// Without the Earthdata option a CDDIS download follows only the catalog host.
func TestCDDISWithoutTheEarthdataOption(t *testing.T) {
	stub := newEarthdataStub(t, earthdataLogin(t))
	stub.client.Transport = &http.Transport{
		TLSClientConfig: stub.client.Transport.(*http.Transport).TLSClientConfig,
		DialContext:     stub.client.Transport.(*http.Transport).DialContext,
	}
	_, err := NewHTTPAcquirer(stub.client).Acquire(context.Background(), earthdataRequest())
	var refused *RedirectPolicyError
	if !errors.As(err, &refused) || refused.Err != nil || refused.URL != "https://urs.earthdata.nasa.gov/oauth/authorize" {
		t.Fatalf("error = %v", err)
	}
	if requests := stub.requests(); len(requests) != 1 || requests[0].Header.Get("Authorization") != "" {
		t.Errorf("%d requests", len(requests))
	}
	stub.client.CloseIdleConnections()

	// The credential goes to no other source.
	var headers []http.Header
	acquirer := NewHTTPAcquirer(&http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		headers = append(headers, request.Header.Clone())
		return &http.Response{StatusCode: http.StatusNotFound, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("")), Request: request}, nil
	})})
	acquirer.Earthdata = &EarthdataAuth{BearerToken: stubToken}
	if _, err := acquirer.Acquire(context.Background(), AcquireRequest{CatalogRequest: gfzUltraRequest(), Source: DistributionSourceDirect}); err == nil {
		t.Fatal("status 404 was accepted")
	}
	if len(headers) != 1 || headers[0].Get("Authorization") != "" {
		t.Errorf("headers for the direct source: %v", headers)
	}
}

func stubResponse(request *http.Request, status int, body io.ReadCloser) *http.Response {
	return &http.Response{StatusCode: status, Header: http.Header{}, Body: body, Request: request}
}

func TestHTTPAcquirerAttempts(t *testing.T) {
	direct := AcquireRequest{CatalogRequest: gfzUltraRequest(), Source: DistributionSourceDirect}
	for _, tc := range []struct {
		status, retries, want int
	}{
		{http.StatusRequestTimeout, 0, 3},
		{http.StatusTooManyRequests, 0, 3},
		{http.StatusBadGateway, 0, 3},
		{http.StatusNotFound, 0, 1},
		{http.StatusForbidden, 0, 1},
		{http.StatusBadGateway, 1, 1},
		{http.StatusBadGateway, 5, 5},
		{0, 0, 3},
	} {
		requests := 0
		acquirer := &HTTPAcquirer{Retries: tc.retries, HasBackoff: true, Client: &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
			requests++
			if tc.status == 0 {
				return nil, errors.New("the connection failed")
			}
			return stubResponse(request, tc.status, io.NopCloser(strings.NewReader(""))), nil
		})}}
		if _, err := acquirer.Acquire(context.Background(), direct); err == nil {
			t.Errorf("status %d was accepted", tc.status)
		}
		if requests != tc.want {
			t.Errorf("status %d with %d attempts stated: %d requests, want %d", tc.status, tc.retries, requests, tc.want)
		}
	}

	for name, acquirer := range map[string]*HTTPAcquirer{"empty": {}, "constructor": NewHTTPAcquirer(nil), "nil": nil} {
		value, err := acquirer.normalized()
		if err != nil {
			t.Fatal(err)
		}
		if value.Retries != 3 || value.Backoff != 500*time.Millisecond || value.Timeout != 30*time.Second || value.TotalTimeout != 15*time.Minute {
			t.Errorf("%s: %d attempts, delay %s, timeout %s", name, value.Retries, value.Backoff, value.Timeout)
		}
	}
	if value, err := (&HTTPAcquirer{HasBackoff: true, HasTimeout: true, HasTotalTimeout: true}).normalized(); err != nil || value.Backoff != 0 || value.Timeout != 0 || value.TotalTimeout != 0 {
		t.Errorf("stated zeros: %+v, %v", value, err)
	}
	if _, err := (&HTTPAcquirer{Timeout: -1}).normalized(); err == nil {
		t.Error("a negative timeout was accepted")
	}
	if _, err := (&HTTPAcquirer{TotalTimeout: -1}).normalized(); err == nil {
		t.Error("a negative total timeout was accepted")
	}
}

// slowBody delivers one byte for each pause, then waits for its request to end.
type slowBody struct {
	ctx    context.Context
	pause  time.Duration
	chunks int
}

func (b *slowBody) Read(buffer []byte) (int, error) {
	if b.chunks == 0 {
		<-b.ctx.Done()
		return 0, b.ctx.Err()
	}
	b.chunks--
	time.Sleep(b.pause)
	buffer[0] = 'x'
	return 1, nil
}

func (b *slowBody) Close() error { return nil }

func TestHTTPAcquirerTimeout(t *testing.T) {
	direct := AcquireRequest{CatalogRequest: gfzUltraRequest(), Source: DistributionSourceDirect}
	const limit = 200 * time.Millisecond
	for name, answer := range map[string]func(*http.Request) (*http.Response, error){
		"no answer": func(request *http.Request) (*http.Response, error) {
			<-request.Context().Done()
			return nil, request.Context().Err()
		},
		// The body takes longer than the limit in all, but no part of it does.
		"stopped body": func(request *http.Request) (*http.Response, error) {
			return stubResponse(request, http.StatusOK, &slowBody{ctx: request.Context(), pause: limit / 4, chunks: 6}), nil
		},
	} {
		requests := 0
		acquirer := &HTTPAcquirer{Retries: 2, HasBackoff: true, Timeout: limit, Client: &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
			requests++
			return answer(request)
		})}}
		start := time.Now()
		_, err := acquirer.Acquire(context.Background(), direct)
		var timeout *HTTPTimeoutError
		if !errors.As(err, &timeout) || timeout.Limit != limit || !timeout.Timeout() || requests != 2 {
			t.Errorf("%s: %v after %d requests", name, err, requests)
		}
		if name == "stopped body" && time.Since(start) < 2*limit*3/2 {
			t.Errorf("%s: ended after %s, before the arriving parts", name, time.Since(start))
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), limit/4)
	defer cancel()
	acquirer := &HTTPAcquirer{Timeout: time.Minute, Client: &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		<-request.Context().Done()
		return nil, request.Context().Err()
	})}}
	if _, err := acquirer.Acquire(ctx, direct); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("the deadline of the caller = %v", err)
	}
}

// Of two servers the second one is silent, before its answer or within its body.
func TestHTTPTimeoutNamesTheSilentAddress(t *testing.T) {
	const login = "https://urs.earthdata.nasa.gov/oauth/authorize"
	for name, send := range map[string]func(http.ResponseWriter){
		"no answer": func(http.ResponseWriter) {},
		"stopped body": func(response http.ResponseWriter) {
			writeTestResponse(t, response, []byte("half"))
			response.(http.Flusher).Flush()
		},
	} {
		t.Run(name, func(t *testing.T) {
			silent := newEarthdataStub(t, func(response http.ResponseWriter, request *http.Request) {
				send(response)
				<-request.Context().Done()
			})
			archive := newEarthdataStub(t, func(response http.ResponseWriter, _ *http.Request) {
				redirectTo(response, login+"?code="+stubCode)
			})
			client := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
				if request.URL.Host == "cddis.nasa.gov" {
					return archive.client.Transport.RoundTrip(request)
				}
				return silent.client.Transport.RoundTrip(request)
			})}
			acquirer := earthdataAcquirer(&earthdataStub{client: client}, EarthdataAuth{BearerToken: stubToken})
			acquirer.Timeout, acquirer.Retries = 500*time.Millisecond, 1
			_, err := acquirer.Acquire(context.Background(), earthdataRequest())
			var timeout *HTTPTimeoutError
			if !errors.As(err, &timeout) || timeout.URL != login || timeout.Limit != acquirer.Timeout {
				t.Fatalf("error = %v", err)
			}
			checkNoSecret(t, "error", err.Error())
			if got := describe(t, err); got != (AcquisitionFailure{Type: "transport_failure", Detail: "timeout", URL: login}) {
				t.Errorf("%+v", got)
			}
			if len(archive.requests()) != 1 || len(silent.requests()) != 1 {
				t.Errorf("%d and %d requests", len(archive.requests()), len(silent.requests()))
			}
		})
	}
}

type readerFunc func([]byte) (int, error)

func (f readerFunc) Read(buffer []byte) (int, error) { return f(buffer) }

// The body ends without an error, but only after the attempt has ended. The part
// that has arrived is no product.
func TestHTTPAcquirerRefusesABodyCutByTheEndOfTheAttempt(t *testing.T) {
	const address = "https://navigation-office.esa.int/products/listing"
	fetch := func(ctx context.Context, timeout time.Duration, silent func()) ([]byte, error) {
		client := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
			started := false
			body := readerFunc(func(buffer []byte) (int, error) {
				if !started {
					started = true
					return copy(buffer, "half"), nil
				}
				silent()
				<-request.Context().Done()
				return 0, io.EOF
			})
			return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(body), Request: request}, nil
		})}
		acquirer := NewHTTPAcquirer(client)
		acquirer.Timeout, acquirer.Retries = timeout, 1
		body, _, err := acquirer.fetch(ctx, DistributionSourceDirect, address, true)
		return body, err
	}

	body, err := fetch(context.Background(), 20*time.Millisecond, func() {})
	var timeout *HTTPTimeoutError
	if body != nil || !errors.As(err, &timeout) || timeout.URL != address {
		t.Errorf("timeout: %q, %v", body, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if body, err := fetch(ctx, 0, cancel); body != nil || !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled: %q, %v", body, err)
	}
}

func TestHTTPAcquirerRefusesAnUnreadableRedirect(t *testing.T) {
	requests := 0
	acquirer := NewHTTPAcquirer(&http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		requests++
		response := stubResponse(request, http.StatusFound, io.NopCloser(strings.NewReader("")))
		response.Header.Set("Location", "https://example.org/%zz?code="+stubCode)
		return response, nil
	})})
	_, err := acquirer.Acquire(context.Background(), AcquireRequest{CatalogRequest: gfzUltraRequest(), Source: DistributionSourceDirect})
	var refused *RedirectPolicyError
	if !errors.As(err, &refused) || requests != 1 {
		t.Fatalf("error = %v after %d requests", err, requests)
	}
	checkNoSecret(t, "error", err.Error())
}

// TestDirectDownloadRedirects plays the redirects of a direct source: they
// follow the engine's rule and carry nothing from one request to the next.
func TestDirectDownloadRedirects(t *testing.T) {
	request := AcquireRequest{CatalogRequest: CatalogRequest{Center: "cod_rap", Family: ProductFamilyIONEX, Date: time.Date(2024, 1, 5, 0, 0, 0, 0, time.UTC)}, Source: DistributionSourceDirect}
	location := orbitalResult[DistributionLocation](t)(DistributionLocationFor(request.CatalogRequest, request.Source))
	const store = "https://aiub.s3.cloud.switch.ch/download/product?signature=" + stubCode
	for name, tc := range map[string]struct {
		hops   []string
		reason string
		sent   int
	}{
		"object store":               {hops: []string{store}, sent: 2},
		"same host":                  {hops: []string{"/moved/product?signature=" + stubCode, store}, sent: 3},
		"foreign host":               {hops: []string{"https://example.org/product?signature=" + stubCode}, reason: "host", sent: 1},
		"http":                       {hops: []string{"http://aiub.s3.cloud.switch.ch/product?signature=" + stubCode}, reason: "insecure_scheme", sent: 1},
		"back from the object store": {hops: []string{store, location.OriginalURL}, reason: "host", sent: 2},
	} {
		var requests []*http.Request
		acquirer := NewHTTPAcquirer(&http.Client{Transport: roundTripFunc(func(sent *http.Request) (*http.Response, error) {
			requests = append(requests, sent)
			if len(requests) <= len(tc.hops) {
				response := stubResponse(sent, http.StatusFound, io.NopCloser(strings.NewReader("")))
				response.Header.Set("Location", tc.hops[len(requests)-1])
				return response, nil
			}
			return stubResponse(sent, http.StatusOK, io.NopCloser(strings.NewReader(string(gzipBytes(t, []byte("product")))))), nil
		})})
		product, err := acquirer.Acquire(context.Background(), request)
		if len(requests) != tc.sent {
			t.Errorf("%s: %d requests", name, len(requests))
		}
		for _, sent := range requests {
			if sent.URL.Scheme != "https" || sent.Header.Get("Referer") != "" || sent.Header.Get("Authorization") != "" || sent.Header.Get("Cookie") != "" {
				t.Errorf("%s: request to %s with %v", name, sent.URL.Host, sent.Header)
			}
		}
		if tc.reason == "" {
			if err != nil || string(product.Bytes) != "product" || strings.Contains(product.Provenance.FinalURL, "?") {
				t.Errorf("%s: %+v, %v", name, product.Provenance, err)
			}
			continue
		}
		var refused *RedirectPolicyError
		var cause *ProductRequestError
		if !errors.As(err, &refused) || !errors.As(err, &cause) || cause.Kind != tc.reason {
			t.Errorf("%s: %v", name, err)
			continue
		}
		checkNoSecret(t, name, err.Error())
	}
}

// TestCredentialsWithoutAScope pins that no credential goes to an address whose
// scope is none, even if the engine should allow such an address.
func TestCredentialsWithoutAScope(t *testing.T) {
	auth := EarthdataAuth{BearerToken: stubToken, UseNetrc: true, NetrcPath: "/nonexistent"}
	for _, scope := range []ProductCredentialScope{ProductCredentialScopeNone, ProductCredentialScope(99)} {
		request := orbitalResult[*http.Request](t)(http.NewRequest(http.MethodGet, "https://example.org/product", nil))
		if err := auth.authorize(request, scope); err != nil || len(request.Header) != 0 {
			t.Errorf("scope %d: headers %v, %v", scope, request.Header, err)
		}
	}
}

func TestHTTPAcquirerFollowsEightRedirects(t *testing.T) {
	for redirects, ok := range map[int]bool{MaxProductRedirects: true, MaxProductRedirects + 1: false} {
		requests := 0
		acquirer := NewHTTPAcquirer(&http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
			requests++
			if requests <= redirects {
				response := stubResponse(request, http.StatusFound, io.NopCloser(strings.NewReader("")))
				response.Header.Set("Location", fmt.Sprintf("/%d?step=1", requests))
				return response, nil
			}
			return stubResponse(request, http.StatusOK, io.NopCloser(strings.NewReader(string(gzipBytes(t, []byte("product")))))), nil
		})})
		product, err := acquirer.Acquire(context.Background(), AcquireRequest{CatalogRequest: gfzUltraRequest(), Source: DistributionSourceDirect})
		var refused *RedirectPolicyError
		if ok && (err != nil || strings.Contains(product.Provenance.FinalURL, "?")) || !ok && !errors.As(err, &refused) {
			t.Errorf("%d redirects: %+v, %v", redirects, product.Provenance, err)
		}
		if err != nil && strings.Contains(err.Error(), "step=1") {
			t.Errorf("the error holds the query: %v", err)
		}
		if requests != MaxProductRedirects+1 {
			t.Errorf("%d redirects: %d requests", redirects, requests)
		}
	}
}
