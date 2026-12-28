//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// casterAnswers dials a caster that gives one answer for each connection and
// then ends it, and records the requests.
func casterAnswers(t *testing.T, answers ...string) (NTRIPDialer, *atomic.Int32, chan []byte) {
	t.Helper()
	requests := make(chan []byte, len(answers)+1)
	var dialed atomic.Int32
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cleanupTestResource(t, listener.Close) })
	return func(ctx context.Context, _, _ string) (net.Conn, error) {
		number := int(dialed.Add(1))
		if number > len(answers) {
			return nil, errors.New("no further connection is expected")
		}
		go func() {
			server, err := listener.Accept()
			if err != nil {
				return
			}
			defer func() { _ = server.Close() }()
			var request []byte
			buffer := make([]byte, 4096)
			for !bytes.Contains(request, []byte("\r\n\r\n")) {
				n, err := server.Read(buffer)
				if err != nil {
					return
				}
				request = append(request, buffer[:n]...)
			}
			requests <- request
			_, _ = io.WriteString(server, answers[number-1])
		}()
		return (&net.Dialer{}).DialContext(ctx, "tcp", listener.Addr().String())
	}, &dialed, requests
}

const rev2Stream = "HTTP/1.1 200 OK\r\nContent-Type: gnss/data\r\n\r\nabc"

func TestNTRIPClientVersion(t *testing.T) {
	config := func(version NTRIPVersion) NTRIPConfig {
		return NTRIPConfig{Host: "caster.example.test", Mountpoint: "MOUNT", Version: version}
	}
	requestOf := func(version NTRIPVersion) []byte {
		return orbitalResult[[]byte](t)(NTRIPRequestBytes(config(version)))
	}
	rev1, rev2 := requestOf(NTRIPVersionRev1), requestOf(NTRIPVersionRev2)
	if bytes.Equal(rev1, rev2) || !bytes.Equal(requestOf(NTRIPVersionAuto), rev2) {
		t.Fatal("a request without a stated revision is not a revision 2 request")
	}
	for _, tc := range []struct {
		name     string
		version  NTRIPVersion
		answers  []string
		requests [][]byte
		payload  string
		rejected bool
	}{
		{"auto, revision 2 caster", NTRIPVersionAuto, []string{rev2Stream}, [][]byte{rev2}, "abc", false},
		{"auto, revision 1 answer", NTRIPVersionAuto, []string{"ICY 200 OK\r\n\r\nabc"}, [][]byte{rev2}, "abc", false},
		{"auto, no answer", NTRIPVersionAuto, []string{"", "ICY 200 OK\r\n\r\nabc"}, [][]byte{rev2, rev1}, "abc", false},
		{"auto, cut answer", NTRIPVersionAuto, []string{"HTTP/1.1 200 OK\r\nContent", "ICY 200 OK\r\n\r\nabc"}, [][]byte{rev2, rev1}, "abc", false},
		{"auto, foreign answer", NTRIPVersionAuto, []string{"what?\r\n", "ICY 200 OK\r\n\r\nabc"}, [][]byte{rev2, rev1}, "abc", false},
		{"auto, foreign answer twice", NTRIPVersionAuto, []string{"what?\r\n", "what?\r\n"}, [][]byte{rev2, rev1}, "", true},
		{"auto, refused login", NTRIPVersionAuto, []string{"HTTP/1.1 401 Unauthorized\r\n\r\n"}, [][]byte{rev2}, "", true},
		{"revision 2, no answer", NTRIPVersionRev2, []string{""}, [][]byte{rev2}, "", false},
		{"revision 2, foreign answer", NTRIPVersionRev2, []string{"what?\r\n"}, [][]byte{rev2}, "", true},
		{"revision 1", NTRIPVersionRev1, []string{"ICY 200 OK\r\n\r\nabc"}, [][]byte{rev1}, "abc", false},
	} {
		for _, readSize := range []int{0, 3} {
			t.Run(tc.name, func(t *testing.T) {
				dialer, dialed, requests := casterAnswers(t, tc.answers...)
				var payload strings.Builder
				rejected := false
				client := NTRIPClient{Config: config(tc.version), Dialer: dialer, ReadSize: readSize, Timeout: 10 * time.Second, Reconnect: NTRIPReconnectPolicy{Disabled: true}}
				err := client.Run(context.Background(), func(event NTRIPEvent) error {
					payload.Write(event.Payload)
					rejected = rejected || event.Kind == NTRIPEventRejected
					return nil
				})
				if err != nil {
					t.Fatal(err)
				}
				if payload.String() != tc.payload || rejected != tc.rejected || int(dialed.Load()) != len(tc.requests) {
					t.Errorf("payload %q, rejected %t, %d connections", payload.String(), rejected, dialed.Load())
				}
				for i, want := range tc.requests {
					if got := <-requests; !bytes.Equal(got, want) {
						t.Errorf("request %d = %q, want %q", i, got, want)
					}
				}
			})
		}
	}
}

func TestNTRIPClientSecondConnectionFails(t *testing.T) {
	config := NTRIPConfig{Host: "caster.example.test", Mountpoint: "MOUNT"}
	first, _, _ := casterAnswers(t, "")
	dialed := 0
	opening := make(chan struct{})
	client := NTRIPClient{Config: config, Dialer: func(ctx context.Context, network, address string) (net.Conn, error) {
		if dialed++; dialed == 1 {
			return first(ctx, network, address)
		}
		close(opening)
		<-ctx.Done()
		return nil, ctx.Err()
	}}
	connection, err := client.Connect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, err := connection.Read(context.Background())
		done <- err
	}()
	select {
	case <-opening:
	case <-time.After(10 * time.Second):
		t.Fatal("no second connection")
	}
	if err := connection.Close(); err != nil {
		t.Fatal(err)
	}
	if err := <-done; !errors.Is(err, ErrClosed) {
		t.Fatalf("Read during Close = %v", err)
	}

	dialer, _, _ := casterAnswers(t, "")
	client.Dialer, client.Reconnect.Disabled = dialer, true
	if err := client.Run(context.Background(), func(NTRIPEvent) error { return nil }); err == nil || !strings.Contains(err.Error(), "no further connection") {
		t.Fatalf("failed second connection = %v", err)
	}
}

// TestNTRIPLoginWithoutTheSwitch pins that a stated user name or password is
// sent without HasCredentials, and that nothing is sent without a statement.
func TestNTRIPLoginWithoutTheSwitch(t *testing.T) {
	plain := NTRIPConfig{Host: "caster.example.test", Mountpoint: "MOUNT", Version: NTRIPVersionRev2}
	for name, state := range map[string]func(*NTRIPConfig){
		"both":     func(v *NTRIPConfig) { v.Username, v.Password = "user", "pass" },
		"username": func(v *NTRIPConfig) { v.Username = "user" },
		"password": func(v *NTRIPConfig) { v.Password = "pass" },
	} {
		config := plain
		state(&config)
		got := orbitalResult[[]byte](t)(NTRIPRequestBytes(config))
		config.HasCredentials = true
		if want := orbitalResult[[]byte](t)(NTRIPRequestBytes(config)); !bytes.Equal(got, want) || !bytes.Contains(got, []byte("Authorization: Basic ")) {
			t.Errorf("%s: request %q, want %q", name, got, want)
		}
	}
	if got := orbitalResult[[]byte](t)(NTRIPRequestBytes(plain)); bytes.Contains(got, []byte("Authorization")) {
		t.Errorf("a login that was not stated: %q", got)
	}
}
