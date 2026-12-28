//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

func quickReconnect(limit int) NTRIPReconnectPolicy {
	return NTRIPReconnectPolicy{Initial: time.Millisecond, Max: 2 * time.Millisecond, MaxReconnects: limit}
}

func TestNTRIPRunConnectsAgain(t *testing.T) {
	const refused = "HTTP/1.1 401 Unauthorized\r\n\r\n"
	config := NTRIPConfig{Host: "caster.example.test", Mountpoint: "MOUNT", Version: NTRIPVersionRev2}
	for _, tc := range []struct {
		name    string
		answers []string
		policy  NTRIPReconnectPolicy
		dialed  int
		payload string
		fails   bool
	}{
		{"until the caster refuses", []string{rev2Stream, "", rev2Stream, refused}, quickReconnect(0), 4, "abcabc", false},
		{"up to the limit", []string{rev2Stream, rev2Stream, rev2Stream}, quickReconnect(2), 3, "abcabcabc", false},
		{"up to the limit, no connection", []string{rev2Stream}, quickReconnect(2), 3, "abc", true},
		{"not at all", []string{rev2Stream, rev2Stream}, NTRIPReconnectPolicy{Disabled: true}, 1, "abc", false},
		{"not after a refusal", []string{refused, rev2Stream}, quickReconnect(0), 1, "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dialer, dialed, _ := casterAnswers(t, tc.answers...)
			var payload strings.Builder
			client := NTRIPClient{Config: config, Dialer: dialer, Timeout: 10 * time.Second, Reconnect: tc.policy}
			err := client.Run(context.Background(), func(event NTRIPEvent) error {
				payload.Write(event.Payload)
				return nil
			})
			if (err != nil) != tc.fails || int(dialed.Load()) != tc.dialed || payload.String() != tc.payload {
				t.Fatalf("%d connections, payload %q, error %v", dialed.Load(), payload.String(), err)
			}
		})
	}
}

func TestNTRIPRunEndsWithCallbackAndContext(t *testing.T) {
	config := NTRIPConfig{Host: "caster.example.test", Mountpoint: "MOUNT", Version: NTRIPVersionRev2}
	stop := errors.New("enough")
	dialer, dialed, _ := casterAnswers(t, rev2Stream, rev2Stream)
	client := NTRIPClient{Config: config, Dialer: dialer, Reconnect: quickReconnect(0)}
	if err := client.Run(context.Background(), func(NTRIPEvent) error { return stop }); !errors.Is(err, stop) || dialed.Load() != 1 {
		t.Fatalf("%d connections, error %v", dialed.Load(), err)
	}
	// The end of the context cuts the wait before the next connection short.
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	refusals := 0
	client = NTRIPClient{Config: config, Dialer: func(context.Context, string, string) (net.Conn, error) {
		refusals++
		return nil, errors.New("no route")
	}, Reconnect: NTRIPReconnectPolicy{Initial: time.Hour}}
	if err := client.Run(ctx, func(NTRIPEvent) error { return nil }); !errors.Is(err, context.DeadlineExceeded) || refusals != 1 {
		t.Fatalf("%d connections, error %v", refusals, err)
	}
}

// A caster that says nothing more ends the connection after Timeout.
func TestNTRIPRunLeavesASilentStream(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer cleanupTestResource(t, listener.Close)
	client := NTRIPClient{
		Config:    NTRIPConfig{Host: "caster.example.test", Mountpoint: "MOUNT", Version: NTRIPVersionRev2},
		Timeout:   50 * time.Millisecond,
		Reconnect: quickReconnect(1),
	}
	dialed := 0
	client.Dialer = func(ctx context.Context, _, _ string) (net.Conn, error) {
		dialed++
		return (&net.Dialer{}).DialContext(ctx, "tcp", listener.Addr().String())
	}
	if err := client.Run(context.Background(), func(NTRIPEvent) error { return nil }); !errors.Is(err, os.ErrDeadlineExceeded) || dialed != 2 {
		t.Fatalf("%d connections, error %v", dialed, err)
	}
}

func TestNTRIPReconnectPolicy(t *testing.T) {
	policy, err := NTRIPReconnectPolicy{}.completed()
	if err != nil {
		t.Fatal(err)
	}
	for before, want := range []time.Duration{1, 2, 4, 8, 16, 32, 60, 60} {
		if got := policy.wait(before); got != want*time.Second {
			t.Errorf("wait %d = %s", before, got)
		}
	}
	if got := policy.wait(1 << 20); got != time.Minute {
		t.Errorf("late wait = %s", got)
	}
	for _, refused := range []NTRIPReconnectPolicy{
		{Initial: -1}, {Factor: 0.5}, {Initial: time.Minute, Max: time.Second}, {MaxReconnects: -1}, {Disabled: true, MaxReconnects: 1},
	} {
		client := NTRIPClient{Config: NTRIPConfig{Host: "caster.example.test", Mountpoint: "MOUNT"}, Reconnect: refused}
		requireStatusCode(t, "reconnect policy", client.Run(context.Background(), func(NTRIPEvent) error { return nil }), StatusInvalidArgument)
	}
	for want, client := range map[time.Duration]*NTRIPClient{30 * time.Second: {}, 0: {HasTimeout: true}, time.Second: {Timeout: time.Second}} {
		if got := client.limit(); got != want {
			t.Errorf("limit = %s, want %s", got, want)
		}
	}
}

// A wait that would reach the end of the total time is not begun, and no
// attempt follows it.
func TestNoAttemptAfterTheTotalTime(t *testing.T) {
	requests := 0
	acquirer := &HTTPAcquirer{
		Client: &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			requests++
			return nil, errors.New("the connection failed")
		})},
		Retries: 5, Backoff: time.Hour, TotalTimeout: time.Minute,
	}
	started := time.Now()
	_, err := acquirer.Acquire(context.Background(), AcquireRequest{CatalogRequest: CatalogRequest{Center: "igs", Family: ProductFamilySP3, Date: time.Date(2020, 6, 24, 0, 0, 0, 0, time.UTC)}, Source: DistributionSourceNASACDDIS})
	var timeout *HTTPTimeoutError
	if !errors.As(err, &timeout) || !timeout.Total || timeout.Limit != time.Minute || requests != 1 {
		t.Errorf("HTTP: %d requests, error %v", requests, err)
	}
	stub := &ftpStub{greeting: "421 too many"}
	ftp := newFTPStub(t, stub).acquirer()
	ftp.Retries, ftp.Backoff, ftp.TotalTimeout = 5, time.Hour, time.Minute
	_, err = ftp.Acquire(context.Background(), AcquireRequest{CatalogRequest: wumRequest(), Source: DistributionSourceDirect})
	timeout = nil
	if !errors.As(err, &timeout) || !timeout.Total || stub.connections() != 1 {
		t.Errorf("FTP: %d connections, error %v", stub.connections(), err)
	}
	if waited := time.Since(started); waited > 30*time.Second {
		t.Errorf("the calls took %s", waited)
	}
}
