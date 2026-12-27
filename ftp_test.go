//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const (
	wumHost = "igs.gnsswhu.cn"
	wumPath = "/pub/gps/products/mgex/2430/WUM0MGXNRT_20262150500_02D_05M_ORB.SP3.gz"
)

func wumRequest() CatalogRequest {
	return CatalogRequest{Center: "wum_nrt", Family: ProductFamilySP3, Date: time.Date(2026, 8, 3, 0, 0, 0, 0, time.UTC), Issue: "0500"}
}

// ftpStub plays the archive of wum_nrt. answers replaces the reply to a command,
// by its verb; an empty answer leaves the command unanswered.
type ftpStub struct {
	greeting string
	files    map[string][]byte
	answers  map[string]string
	// afterData is the reply that follows the data; empty for "226 done".
	afterData string
	// sendData replaces the sending of a file.
	sendData func(net.Conn, []byte)

	listener net.Listener
	mu       sync.Mutex
	commands []string
	dialed   []string
	open     map[net.Conn]bool
	serving  sync.WaitGroup
}

func newFTPStub(t *testing.T, stub *ftpStub) *ftpStub {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	stub.listener, stub.open = listener, map[net.Conn]bool{}
	stub.serving.Add(1)
	go func() {
		defer stub.serving.Done()
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			stub.serving.Add(1)
			go func() {
				defer stub.serving.Done()
				stub.serve(conn)
			}()
		}
	}()
	t.Cleanup(func() {
		cleanupTestResource(t, listener.Close)
		stub.mu.Lock()
		for conn := range stub.open {
			_ = conn.Close()
		}
		stub.mu.Unlock()
		stub.serving.Wait()
	})
	return stub
}

func (stub *ftpStub) track(conn net.Conn) func() {
	stub.mu.Lock()
	stub.open[conn] = true
	stub.mu.Unlock()
	return func() {
		_ = conn.Close()
		stub.mu.Lock()
		delete(stub.open, conn)
		stub.mu.Unlock()
	}
}

func (stub *ftpStub) serve(control net.Conn) {
	defer stub.track(control)()
	say := func(text string) { _, _ = io.WriteString(control, text+"\r\n") }
	greeting := stub.greeting
	if greeting == "" {
		greeting = "220-Welcome\r\n221 is not the end\r\n 220 nor is this\r\n220 ready"
	}
	say(greeting)
	var data net.Listener
	defer func() {
		if data != nil {
			_ = data.Close()
		}
	}()
	lines := bufio.NewScanner(control)
	for lines.Scan() {
		verb, path, _ := strings.Cut(lines.Text(), " ")
		stub.mu.Lock()
		stub.commands = append(stub.commands, lines.Text())
		stub.mu.Unlock()
		if answer, stated := stub.answers[verb]; stated {
			if answer != "" {
				say(answer)
			}
			continue
		}
		switch verb {
		case "USER":
			say("331 password")
		case "PASS":
			say("230-hello\r\n230 in")
		case "TYPE":
			say("200 type")
		case "PASV", "EPSV":
			var err error
			if data, err = net.Listen("tcp", "127.0.0.1:0"); err != nil {
				return
			}
			port := data.Addr().(*net.TCPAddr).Port
			if verb == "EPSV" {
				say(fmt.Sprintf("229 extended (|||%d|)", port))
			} else {
				// Another host, which the client has to ignore.
				say(fmt.Sprintf("227 passive (192,0,2,1,%d,%d)", port>>8, port&0xff))
			}
		case "RETR", "LIST":
			conn, err := data.Accept()
			if err != nil {
				return
			}
			done := stub.track(conn)
			file, found := stub.files[path]
			if !found {
				say("550 no such file")
				done()
				continue
			}
			say("150 data")
			if stub.sendData != nil {
				stub.sendData(conn, file)
			} else {
				_, _ = conn.Write(file)
			}
			done()
			if stub.afterData != "" {
				say(stub.afterData)
			} else {
				say("226 done")
			}
		case "QUIT":
			say("221 bye")
			return
		}
	}
}

// acquirer returns an acquirer that reaches the stub under the archive's name
// and no other host.
func (stub *ftpStub) acquirer() *HTTPAcquirer {
	acquirer := NewHTTPAcquirer(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("an FTP address went to the HTTP client")
	})})
	acquirer.Backoff = time.Millisecond
	acquirer.FTPDialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		stub.mu.Lock()
		stub.dialed = append(stub.dialed, address)
		stub.mu.Unlock()
		host, port, err := net.SplitHostPort(address)
		if err != nil || host != wumHost {
			return nil, fmt.Errorf("connection to another host: %s", address)
		}
		if port == "21" {
			address = stub.listener.Addr().String()
		} else {
			address = net.JoinHostPort("127.0.0.1", port)
		}
		return (&net.Dialer{}).DialContext(ctx, network, address)
	}
	return acquirer
}

func (stub *ftpStub) sent(verb string) []string {
	stub.mu.Lock()
	defer stub.mu.Unlock()
	return slices.DeleteFunc(slices.Clone(stub.commands), func(line string) bool {
		return verb != "" && line != verb && !strings.HasPrefix(line, verb+" ")
	})
}

func (stub *ftpStub) connections() int {
	stub.mu.Lock()
	defer stub.mu.Unlock()
	return len(slices.DeleteFunc(slices.Clone(stub.dialed), func(address string) bool { return !strings.HasSuffix(address, ":21") }))
}

func TestFTPDownload(t *testing.T) {
	product := bytes.Repeat([]byte("orbit\r\n"), 20_000)
	archive := gzipBytes(t, product)
	for name, answers := range map[string]map[string]string{
		"passive":                          nil,
		"extended passive after a refusal": {"PASV": "502 not here"},
		"extended passive after a 550":     {"PASV": "550 not here"},
		"no password":                      {"USER": "230 in"},
	} {
		t.Run(name, func(t *testing.T) {
			stub := newFTPStub(t, &ftpStub{files: map[string][]byte{wumPath: archive}, answers: answers})
			got, err := stub.acquirer().Acquire(context.Background(), AcquireRequest{CatalogRequest: wumRequest(), Source: DistributionSourceDirect})
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got.Bytes, product) {
				t.Fatalf("%d bytes, want %d", len(got.Bytes), len(product))
			}
			address := "ftp://" + wumHost + wumPath
			if p := got.Provenance; p.OriginalURL != address || p.FinalURL != address || p.ArchiveByteLength != len(archive) || p.ResolvedIdentity.SolutionClass != SolutionClassNearRealTime {
				t.Errorf("provenance %+v", p)
			}
			want := []string{"USER anonymous", "PASS anonymous@", "TYPE I", "PASV", "EPSV", "RETR " + wumPath}
			if answers["USER"] != "" {
				want = slices.Delete(want, 1, 2)
			}
			if answers["PASV"] == "" {
				want = slices.DeleteFunc(want, func(line string) bool { return line == "EPSV" })
			}
			if sent := stub.sent(""); len(sent) < len(want) || !slices.Equal(sent[:len(want)], want) {
				t.Errorf("commands %q, want %q", sent, want)
			}
		})
	}
}

func TestFTPLatestProduct(t *testing.T) {
	product := []byte("orbit")
	folder := wumPath[:strings.LastIndex(wumPath, "/")+1]
	line := "-r--r--r--    1 0        0         1865742 Aug 04 06:30 " + wumPath[len(folder):] + "\r\n"
	stub := newFTPStub(t, &ftpStub{files: map[string][]byte{folder: []byte(line), wumPath: gzipBytes(t, product)}})
	request := wumRequest()
	request.Issue = "0600"
	got, err := stub.acquirer().AcquireLatest(context.Background(), request, DistributionSourceDirect)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got.Bytes, product) || got.Provenance.ResolvedIdentity.Issue != "0500" || got.Provenance.RequestedIdentity.Issue != "0600" {
		t.Fatalf("latest product %+v", got.Provenance)
	}
	if lists := stub.sent("LIST"); !slices.Equal(lists, []string{"LIST " + folder}) {
		t.Errorf("listings %q", lists)
	}
}

// The server lists the directory of a new GPS week, which does not exist yet,
// without a line or an error. The product is in that of the week before.
func TestFTPLatestProductAtTheChangeOfTheWeek(t *testing.T) {
	const newWeek, oldWeek = "/pub/gps/products/mgex/2431/", "/pub/gps/products/mgex/2430/"
	const newest = "WUM0MGXNRT_20262202300_02D_05M_ORB.SP3.gz"
	request := wumRequest()
	request.Date, request.Issue = time.Date(2026, 8, 9, 0, 0, 0, 0, time.UTC), "0000"
	line := []byte("-r--r--r--    1 0        0         1865742 Aug 08 23:50 " + newest + "\r\n")
	for name, test := range map[string]struct {
		files map[string][]byte
		check func(error) bool
	}{
		"empty":      {map[string][]byte{newWeek: nil, oldWeek: line}, nil},
		"empty line": {map[string][]byte{newWeek: []byte("\r\n"), oldWeek: line}, nil},
		"refused":    {map[string][]byte{oldWeek: line}, nil},
		"both empty": {map[string][]byte{newWeek: nil, oldWeek: nil}, func(err error) bool { return errors.Is(err, ErrProductNotPublished) }},
		"empty and refused": {map[string][]byte{newWeek: nil}, func(err error) bool {
			var status *HTTPStatusError
			return errors.As(err, &status) && status.Status == http.StatusNotFound
		}},
	} {
		t.Run(name, func(t *testing.T) {
			test.files[oldWeek+newest] = gzipBytes(t, []byte("orbit"))
			stub := newFTPStub(t, &ftpStub{files: test.files})
			got, err := stub.acquirer().AcquireLatest(context.Background(), request, DistributionSourceDirect)
			if test.check != nil {
				if err == nil || !test.check(err) {
					t.Errorf("error %v", err)
				}
			} else if err != nil || string(got.Bytes) != "orbit" || got.Provenance.ResolvedIdentity.Issue != "2300" {
				t.Errorf("latest product %+v, %v", got.Provenance, err)
			}
			if lists := stub.sent("LIST"); !slices.Equal(lists, []string{"LIST " + newWeek, "LIST " + oldWeek}) {
				t.Errorf("listings %q", lists)
			}
		})
	}
}

// Only a listing that is not there leads to the week before. After any other
// failure a product of that week could be older than the newest one.
func TestLatestProductAfterAFailedListing(t *testing.T) {
	const page = `<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<html><head><title>Index of /listing</title></head><body><h1>Index of /listing</h1>
<pre><hr><a href="GFZ0OPSULT_20262150000_02D_05M_ORB.SP3.gz">GFZ0OPSULT_20262150000_02D_05M_ORB.SP3.gz</a> 2026-08-04 04:26 1.3M<hr></pre></body></html>`
	status := func(code int) func(error) bool {
		return func(err error) bool {
			var refusal *HTTPStatusError
			return errors.As(err, &refusal) && refusal.Status == code
		}
	}
	answer := func(code int) func(http.ResponseWriter) {
		return func(response http.ResponseWriter) { response.WriteHeader(code) }
	}
	for name, test := range map[string]struct {
		first func(http.ResponseWriter)
		check func(error) bool
	}{
		"404": {answer(http.StatusNotFound), nil},
		"410": {answer(http.StatusGone), nil},
		"400": {answer(http.StatusBadRequest), status(http.StatusBadRequest)},
		"401": {answer(http.StatusUnauthorized), status(http.StatusUnauthorized)},
		"403": {answer(http.StatusForbidden), status(http.StatusForbidden)},
		"429": {answer(http.StatusTooManyRequests), status(http.StatusTooManyRequests)},
		"503": {answer(http.StatusServiceUnavailable), status(http.StatusServiceUnavailable)},
		"redirect": {func(response http.ResponseWriter) {
			response.Header().Set("Location", "https://example.test/")
			response.WriteHeader(http.StatusFound)
		}, func(err error) bool {
			var refusal *RedirectPolicyError
			return errors.As(err, &refusal)
		}},
		"no connection": {func(http.ResponseWriter) { panic(http.ErrAbortHandler) }, func(err error) bool { return errors.Is(err, io.EOF) }},
		"timeout": {nil, func(err error) bool {
			var timeout *HTTPTimeoutError
			return errors.As(err, &timeout)
		}},
	} {
		t.Run(name, func(t *testing.T) {
			var listings atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
				switch {
				case strings.Contains(request.URL.Path, "GFZ0OPSULT"):
					writeTestResponse(t, response, gzipBytes(t, []byte("orbit")))
				case listings.Add(1) > 1:
					writeTestResponse(t, response, []byte(page))
				case test.first == nil:
					<-request.Context().Done()
				default:
					test.first(response)
				}
			}))
			defer server.Close()
			acquirer := NewHTTPAcquirer(routedClient(server, new([]string)))
			acquirer.Retries = 1
			if test.first == nil {
				acquirer.Timeout = 200 * time.Millisecond
			}
			got, err := acquirer.AcquireLatest(context.Background(), gfzUltraRequest(), DistributionSourceDirect)
			want := int32(1)
			if test.check == nil {
				want = 2
				if err != nil || string(got.Bytes) != "orbit" {
					t.Errorf("latest product %+v, %v", got.Provenance, err)
				}
			} else if err == nil || !test.check(err) || got.Bytes != nil {
				t.Errorf("latest product %+v, error %v", got.Provenance, err)
			}
			if listings.Load() != want {
				t.Errorf("%d listings, want %d", listings.Load(), want)
			}
		})
	}
}

// An FTP server that refuses the login has not said that the directory is empty.
func TestFTPLatestProductAfterARefusal(t *testing.T) {
	folder := wumPath[:strings.LastIndex(wumPath, "/")+1]
	stub := newFTPStub(t, &ftpStub{files: map[string][]byte{folder: nil}, answers: map[string]string{"PASS": "530 no"}})
	_, err := stub.acquirer().AcquireLatest(context.Background(), wumRequest(), DistributionSourceDirect)
	var refusal *FTPReplyError
	if !errors.As(err, &refusal) || refusal.Code != 530 || stub.connections() != 1 {
		t.Fatalf("%d connections, error %v", stub.connections(), err)
	}
}

// Reply 550 says that the folder is not there only as the answer to LIST.
func TestFTPLatestProductAfterReply550(t *testing.T) {
	folder := wumPath[:strings.LastIndex(wumPath, "/")+1]
	for name, stub := range map[string]*ftpStub{
		"greeting": {greeting: "550 no"},
		"USER":     {answers: map[string]string{"USER": "550 no"}},
		"PASS":     {answers: map[string]string{"PASS": "550 no"}},
		"TYPE":     {answers: map[string]string{"TYPE": "550 no"}},
		"EPSV":     {answers: map[string]string{"PASV": "550 no", "EPSV": "550 no"}},
		"data":     {files: map[string][]byte{folder: []byte("half a listing")}, afterData: "550 broken"},
	} {
		newFTPStub(t, stub)
		_, err := stub.acquirer().AcquireLatest(context.Background(), wumRequest(), DistributionSourceDirect)
		want := AcquisitionFailure{Type: "transport_failure", Detail: "ftp_perm", URL: "ftp://" + wumHost + folder}
		if got := describe(t, err); got != want || stub.connections() != 1 {
			t.Errorf("%s: %d connections, %v is %+v", name, stub.connections(), err, got)
		}
	}
	stub := newFTPStub(t, &ftpStub{answers: map[string]string{"LIST": "550 no"}})
	_, err := stub.acquirer().AcquireLatest(context.Background(), wumRequest(), DistributionSourceDirect)
	if got := describe(t, err); got.Type != "product_not_published" || got.HTTPStatus != http.StatusNotFound || stub.connections() != 2 {
		t.Errorf("LIST: %d connections, %v is %+v", stub.connections(), err, got)
	}
}

// An empty page of an HTTP archive is not a listing.
func TestHTTPLatestProductRefusesAnEmptyListing(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer server.Close()
	_, err := NewHTTPAcquirer(routedClient(server, new([]string))).AcquireLatest(context.Background(), gfzUltraRequest(), DistributionSourceDirect)
	if err == nil || errors.Is(err, ErrProductNotPublished) || !strings.Contains(err.Error(), "empty") {
		t.Fatalf("error %v", err)
	}
}

// Every failure of an FTP download: the error, and how often it is tried.
func TestFTPFailures(t *testing.T) {
	archive := gzipBytes(t, bytes.Repeat([]byte("orbit"), 1000))
	file := map[string][]byte{wumPath: archive}
	notThere := func(err error) bool {
		var status *HTTPStatusError
		return errors.As(err, &status) && status.Status == http.StatusNotFound && status.URL == "ftp://"+wumHost+wumPath
	}
	reply := func(code int) func(error) bool {
		return func(err error) bool {
			var refusal *FTPReplyError
			return errors.As(err, &refusal) && refusal.Code == code && refusal.URL == "ftp://"+wumHost+wumPath
		}
	}
	contains := func(text string) func(error) bool {
		return func(err error) bool { return strings.Contains(err.Error(), text) }
	}
	for name, test := range map[string]struct {
		stub     *ftpStub
		check    func(error) bool
		attempts int
	}{
		"no such file":               {&ftpStub{}, notThere, 1},
		"no such file, late":         {&ftpStub{answers: map[string]string{"RETR": "200 wait\r\n550 no"}}, notThere, 1},
		"550 to USER":                {&ftpStub{files: file, answers: map[string]string{"USER": "550 no"}}, reply(550), 1},
		"550 to PASS":                {&ftpStub{files: file, answers: map[string]string{"PASS": "550 no"}}, reply(550), 1},
		"550 to TYPE":                {&ftpStub{files: file, answers: map[string]string{"TYPE": "550 no"}}, reply(550), 1},
		"550 to EPSV":                {&ftpStub{files: file, answers: map[string]string{"PASV": "502 no", "EPSV": "550 no"}}, reply(550), 1},
		"550 after the data":         {&ftpStub{files: file, afterData: "550 gone"}, reply(550), 1},
		"busy at the greeting":       {&ftpStub{greeting: "421 too many"}, reply(421), 3},
		"refused greeting":           {&ftpStub{greeting: "550 no"}, reply(550), 1},
		"refused login":              {&ftpStub{answers: map[string]string{"PASS": "530 no"}}, reply(530), 1},
		"account asked for":          {&ftpStub{answers: map[string]string{"PASS": "332 account"}}, reply(332), 3},
		"refused type":               {&ftpStub{answers: map[string]string{"TYPE": "504 no"}}, reply(504), 1},
		"no passive mode":            {&ftpStub{answers: map[string]string{"PASV": "502 no", "EPSV": "502 no"}}, reply(502), 1},
		"passive mode without port":  {&ftpStub{answers: map[string]string{"PASV": "227 (127,0,0,1,300,1)"}}, contains("named no port"), 3},
		"extended mode without port": {&ftpStub{answers: map[string]string{"PASV": "502 no", "EPSV": "229 (|||99999|)"}}, contains("named no port"), 3},
		"no data connection":         {&ftpStub{files: file, answers: map[string]string{"RETR": "425 no"}}, reply(425), 3},
		"broken off":                 {&ftpStub{files: file, afterData: "426 broken"}, reply(426), 3},
		"disk error":                 {&ftpStub{files: file, afterData: "551 broken"}, reply(551), 1},
		"not a reply":                {&ftpStub{greeting: "hello"}, contains("malformed FTP reply"), 3},
		"reply line without end":     {&ftpStub{greeting: strings.Repeat("2", maxFTPLineBytes+1)}, contains("line is too long"), 3},
		"reply without end":          {&ftpStub{greeting: "220-" + strings.Repeat("\r\n and more", maxFTPReplyBytes/8)}, contains("reply is too long"), 3},
	} {
		t.Run(name, func(t *testing.T) {
			stub := newFTPStub(t, test.stub)
			got, err := stub.acquirer().Acquire(context.Background(), AcquireRequest{CatalogRequest: wumRequest(), Source: DistributionSourceDirect})
			if err == nil || !test.check(err) || got.Bytes != nil {
				t.Errorf("error %v, %d bytes", err, len(got.Bytes))
			}
			if attempts := stub.connections(); attempts != test.attempts {
				t.Errorf("%d attempts, want %d", attempts, test.attempts)
			}
		})
	}
}

func TestFTPBrokenConnection(t *testing.T) {
	stub := newFTPStub(t, &ftpStub{files: map[string][]byte{wumPath: gzipBytes(t, []byte("orbit"))}})
	var once sync.Once
	stub.sendData = func(conn net.Conn, file []byte) {
		broken := false
		once.Do(func() { broken = true })
		if !broken {
			_, _ = conn.Write(file)
			return
		}
		_, _ = conn.Write(file[:len(file)/2])
		_ = conn.(*net.TCPConn).SetLinger(0)
		stub.mu.Lock()
		defer stub.mu.Unlock()
		for control := range stub.open {
			if control != conn {
				_ = control.Close()
			}
		}
	}
	got, err := stub.acquirer().Acquire(context.Background(), AcquireRequest{CatalogRequest: wumRequest(), Source: DistributionSourceDirect})
	if err != nil || string(got.Bytes) != "orbit" {
		t.Fatalf("second attempt: %q, %v", got.Bytes, err)
	}
	if attempts := stub.connections(); attempts != 2 {
		t.Errorf("%d attempts, want 2", attempts)
	}
}

func TestFTPSizeLimit(t *testing.T) {
	stub := newFTPStub(t, &ftpStub{files: map[string][]byte{wumPath: make([]byte, 1<<20)}})
	acquirer := stub.acquirer()
	acquirer.MaxArchiveBytes = 1024
	_, err := acquirer.Acquire(context.Background(), AcquireRequest{CatalogRequest: wumRequest(), Source: DistributionSourceDirect})
	var size *SizeLimitError
	if !errors.As(err, &size) || size.Limit != 1024 || stub.connections() != 1 {
		t.Fatalf("%d attempts, error %v", stub.connections(), err)
	}
}

// A server that falls silent, at each step of a download.
func ftpSilence() map[string]*ftpStub {
	wait := func(conn net.Conn, file []byte) {
		_, _ = conn.Write(file[:1])
		_, _ = conn.Read(make([]byte, 1)) // until the client closes
	}
	file := map[string][]byte{wumPath: []byte("orbit")}
	return map[string]*ftpStub{
		"login": {answers: map[string]string{"USER": ""}},
		"file":  {files: file, answers: map[string]string{"RETR": ""}},
		"data":  {files: file, sendData: wait},
	}
}

func TestFTPTimeout(t *testing.T) {
	for name, stub := range ftpSilence() {
		t.Run(name, func(t *testing.T) {
			acquirer := newFTPStub(t, stub).acquirer()
			acquirer.Timeout, acquirer.Retries = 100*time.Millisecond, 2
			_, err := acquirer.Acquire(context.Background(), AcquireRequest{CatalogRequest: wumRequest(), Source: DistributionSourceDirect})
			var timeout *HTTPTimeoutError
			if !errors.As(err, &timeout) || timeout.Limit != acquirer.Timeout || timeout.URL != "ftp://"+wumHost+wumPath || stub.connections() != 2 {
				t.Fatalf("%d attempts, error %v", stub.connections(), err)
			}
		})
	}
}

// A server from which a part arrives now and then never falls silent.
func TestTotalTimeout(t *testing.T) {
	drip := func(conn net.Conn, _ []byte) {
		for {
			if _, err := conn.Write([]byte("x")); err != nil {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	for name, test := range map[string]struct {
		stub     *ftpStub
		attempts int
	}{
		"transfer": {&ftpStub{files: map[string][]byte{wumPath: []byte("orbit")}, sendData: drip}, 1},
		"attempts": {&ftpStub{greeting: "421 too many"}, 2},
	} {
		t.Run(name, func(t *testing.T) {
			acquirer := newFTPStub(t, test.stub).acquirer()
			acquirer.TotalTimeout = 400 * time.Millisecond
			acquirer.Backoff, acquirer.HasBackoff = 0, true
			if test.attempts > 1 {
				acquirer.Backoff = 300 * time.Millisecond // the third attempt is due after 0.9 s
			}
			_, err := acquirer.Acquire(context.Background(), AcquireRequest{CatalogRequest: wumRequest(), Source: DistributionSourceDirect})
			var timeout *HTTPTimeoutError
			if !errors.As(err, &timeout) || !timeout.Total || timeout.Limit != acquirer.TotalTimeout || timeout.URL != "ftp://"+wumHost+wumPath || test.stub.connections() != test.attempts {
				t.Fatalf("%d attempts, error %v", test.stub.connections(), err)
			}
			if got := describe(t, err); got.Type != "transport_failure" || got.Detail != "timeout" {
				t.Errorf("described as %+v", got)
			}
		})
	}
	// The end of the caller's context stays the caller's.
	acquirer := newFTPStub(t, &ftpStub{files: map[string][]byte{wumPath: []byte("orbit")}, sendData: drip}).acquirer()
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	if _, err := acquirer.Acquire(ctx, AcquireRequest{CatalogRequest: wumRequest(), Source: DistributionSourceDirect}); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("error %v", err)
	}
}

func TestFTPSlowServer(t *testing.T) {
	archive := gzipBytes(t, []byte("orbit"))
	stub := newFTPStub(t, &ftpStub{files: map[string][]byte{wumPath: archive}, sendData: func(conn net.Conn, file []byte) {
		for _, part := range file {
			time.Sleep(100 * time.Millisecond)
			_, _ = conn.Write([]byte{part})
		}
	}})
	acquirer := stub.acquirer()
	// Less than the whole transfer takes, and far more than one part.
	acquirer.Timeout, acquirer.Retries = 2*time.Second, 1
	if len(archive)*100 <= 2000 {
		t.Fatalf("the archive of %d bytes is too short for this test", len(archive))
	}
	if _, err := acquirer.Acquire(context.Background(), AcquireRequest{CatalogRequest: wumRequest(), Source: DistributionSourceDirect}); err != nil {
		t.Fatal(err)
	}
}

func TestFTPCancellation(t *testing.T) {
	for name, stub := range ftpSilence() {
		t.Run(name, func(t *testing.T) {
			acquirer := newFTPStub(t, stub).acquirer()
			acquirer.HasTimeout, acquirer.Timeout = true, 0
			ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
			defer cancel()
			_, err := acquirer.Acquire(ctx, AcquireRequest{CatalogRequest: wumRequest(), Source: DistributionSourceDirect})
			if !errors.Is(err, context.DeadlineExceeded) || stub.connections() > 1 {
				t.Fatalf("%d attempts, error %v", stub.connections(), err)
			}
			// Both connections are closed when the stub has nothing left to serve.
			for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(time.Millisecond) {
				stub.mu.Lock()
				open := len(stub.open)
				stub.mu.Unlock()
				if open == 0 {
					break
				}
				if time.Now().After(deadline) {
					t.Fatalf("%d connections are still open", open)
				}
			}
		})
	}
}

// lateContext has a deadline and does not report its end.
type lateContext struct {
	context.Context
	deadline time.Time
}

func (c lateContext) Deadline() (time.Time, bool) { return c.deadline, true }

// A connection can report the deadline of the context before the context does.
func TestDeadlineReportedByTheConnection(t *testing.T) {
	timeout := &net.OpError{Op: "dial", Net: "tcp", Err: os.ErrDeadlineExceeded}
	for name, test := range map[string]struct {
		left     time.Duration
		ended    bool
		attempts int
	}{
		"deadline passed": {-time.Second, true, 1},
		"time left":       {time.Hour, false, 3},
	} {
		t.Run(name, func(t *testing.T) {
			attempts := 0
			acquirer := NewHTTPAcquirer(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				attempts++
				return nil, timeout
			})})
			acquirer.Backoff = time.Millisecond
			acquirer.FTPDialContext = func(context.Context, string, string) (net.Conn, error) {
				attempts++
				return nil, timeout
			}
			ctx := lateContext{Context: context.Background(), deadline: time.Now().Add(test.left)}
			for _, request := range []CatalogRequest{wumRequest(), gfzUltraRequest()} {
				attempts = 0
				_, err := acquirer.Acquire(ctx, AcquireRequest{CatalogRequest: request, Source: DistributionSourceDirect})
				if !errors.Is(err, os.ErrDeadlineExceeded) || errors.Is(err, context.DeadlineExceeded) != test.ended || attempts != test.attempts {
					t.Errorf("%s: %d attempts, error %v", request.Center, attempts, err)
				}
			}
		})
	}
}

// Without FTPDialContext the data comes from the address of the control connection.
func TestFTPDirectConnection(t *testing.T) {
	for name, answers := range map[string]map[string]string{"passive": nil, "extended": {"PASV": "502 no"}} {
		t.Run(name, func(t *testing.T) {
			stub := newFTPStub(t, &ftpStub{files: map[string][]byte{"/a": []byte("orbit")}, answers: answers})
			acquirer, err := NewHTTPAcquirer(nil).normalized()
			if err != nil {
				t.Fatal(err)
			}
			body, _, err := acquirer.fetch(context.Background(), DistributionSourceDirect, "ftp://"+stub.listener.Addr().String()+"/a", false)
			if err != nil || string(body) != "orbit" {
				t.Fatalf("%q, %v", body, err)
			}
		})
	}
}

func TestFTPAddresses(t *testing.T) {
	stub := newFTPStub(t, &ftpStub{})
	acquirer, err := stub.acquirer().normalized()
	if err != nil {
		t.Fatal(err)
	}
	for _, address := range []string{
		"ftp://" + wumHost + "/a%0d%0aDELE%20b", "ftp://" + wumHost + "/a%0Ab", "ftp://" + wumHost + "/a%00", "ftp://" + wumHost,
		"ftp://somebody:secret@" + wumHost + "/a", "ftp:///a", "file:///a", "ftps://" + wumHost + "/a",
	} {
		if _, _, err := acquirer.fetch(context.Background(), DistributionSourceDirect, address, false); err == nil {
			t.Errorf("%q was fetched", address)
		}
	}
	if _, _, err := acquirer.fetch(context.Background(), DistributionSourceNASACDDIS, "ftp://"+wumHost+"/a", false); err == nil {
		t.Error("CDDIS was asked over FTP")
	}

	// No redirect leads to FTP, not even to the archive of the catalog.
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		redirectTo(response, "ftp://"+wumHost+wumPath)
	}))
	defer server.Close()
	acquirer.Client = routedClient(server, new([]string))
	_, err = acquirer.Acquire(context.Background(), AcquireRequest{CatalogRequest: gfzUltraRequest(), Source: DistributionSourceDirect})
	var redirect *RedirectPolicyError
	if !errors.As(err, &redirect) {
		t.Errorf("redirect to FTP: %v", err)
	}
	if stub.connections() != 0 {
		t.Errorf("%d FTP connections", stub.connections())
	}
}
