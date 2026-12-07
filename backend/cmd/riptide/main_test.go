package main

import (
	"bytes"
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/trick77/ship/kit/httpx"
	"github.com/trick77/ship/kit/waittest"
)

type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// The probe's request may take /readyz's whole check budget, read off its
// deadline: nothing waits.
func TestHealthcheckOutlastsTheCheckBudget(t *testing.T) {
	if probeTimeout <= httpx.CheckTimeout {
		t.Fatalf("probe timeout %s does not outlast the check budget %s", probeTimeout, httpx.CheckTimeout)
	}
	var deadline time.Time
	real := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = real })
	http.DefaultTransport = roundTripper(func(r *http.Request) (*http.Response, error) {
		deadline, _ = r.Context().Deadline()
		return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody, Request: r}, nil
	})
	start := time.Now()
	var stderr bytes.Buffer
	if code := healthcheck("http://127.0.0.1/readyz", &stderr); code != 0 {
		t.Errorf("code %d, stderr %q", code, stderr.String())
	}
	// Set after start, so a slow machine only adds to it.
	if got := deadline.Sub(start); got < probeTimeout {
		t.Errorf("the request may take %s, want %s", got, probeTimeout)
	}
}

// The probe maps the answer to the exit code, the reason on stderr.
func TestHealthcheck(t *testing.T) {
	prev := probeTimeout
	t.Cleanup(func() { probeTimeout = prev })
	probeTimeout = waittest.HangGuard
	var status atomic.Int32
	status.Store(http.StatusOK)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/moved" {
			http.Redirect(w, r, "/readyz", http.StatusFound)
			return
		}
		w.WriteHeader(int(status.Load()))
	}))
	defer srv.Close()
	var stderr bytes.Buffer
	if code := healthcheck(srv.URL+"/readyz", &stderr); code != 0 || stderr.Len() != 0 {
		t.Errorf("2xx: code %d, stderr %q", code, stderr.String())
	}
	if code := healthcheck(srv.URL+"/moved", &stderr); code != 1 || !strings.Contains(stderr.String(), "302") {
		t.Errorf("redirect: code %d, stderr %q", code, stderr.String())
	}
	status.Store(http.StatusServiceUnavailable)
	stderr.Reset()
	if code := healthcheck(srv.URL+"/readyz", &stderr); code != 1 || !strings.Contains(stderr.String(), "503") {
		t.Errorf("503: code %d, stderr %q", code, stderr.String())
	}
	stderr.Reset()
	if code := healthcheck("http://127.0.0.1:1/readyz", &stderr); code != 1 || !strings.Contains(stderr.String(), "riptide: probe:") {
		t.Errorf("unreachable: code %d, stderr %q", code, stderr.String())
	}
}

// One listener failing stops the others: a UI listener that cannot bind must
// not leave the collector running alone, nor the reverse.
func TestServeAllStopsEveryServerWhenOneFails(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	free := httpx.NewServer("127.0.0.1:0", http.NotFoundHandler())
	taken := httpx.NewServer(ln.Addr().String(), http.NotFoundHandler()) // already bound: fails at once
	done := make(chan error, 1)
	go func() { done <- serveAll(context.Background(), free, taken) }()
	err = waittest.Recv(t, "serveAll stopped after a listener failed", done)
	if err == nil || !strings.Contains(err.Error(), "address already in use") {
		t.Errorf("err = %v", err)
	}
}

// A clean shutdown of the shared context stops every listener without error.
func TestServeAllStopsOnContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// net/http asks for the base context once the listener is bound.
	up := make(chan struct{}, 2)
	listening := func() *http.Server {
		srv := httpx.NewServer("127.0.0.1:0", http.NotFoundHandler())
		srv.BaseContext = func(net.Listener) context.Context {
			up <- struct{}{}
			return context.Background()
		}
		return srv
	}
	a, b := listening(), listening()
	done := make(chan error, 1)
	go func() { done <- serveAll(ctx, a, b) }()
	guard := waittest.Context(t)
	for range 2 {
		select {
		case <-up:
		case err := <-done:
			t.Fatalf("serveAll stopped before both listeners were up: %v", err)
		case <-guard.Done():
			t.Fatal("the listeners never came up")
		}
	}
	cancel()
	if err := waittest.Recv(t, "serveAll stopped", done); err != nil {
		t.Errorf("err = %v", err)
	}
}

// The self-probe always dials loopback: kit's probes 404 any other peer.
func TestProbeURL(t *testing.T) {
	for _, c := range []struct{ addr, want string }{
		{":8000", "http://127.0.0.1:8000/healthz"},
		{"0.0.0.0:8000", "http://127.0.0.1:8000/healthz"},
		{"[::]:8000", "http://127.0.0.1:8000/healthz"},
		{"10.1.2.3:8000", "http://127.0.0.1:8000/healthz"},
		{"[2001:db8::1]:9000", "http://127.0.0.1:9000/healthz"},
		{"127.0.0.1:8000", "http://127.0.0.1:8000/healthz"},
		{"[::1]:8000", "http://[::1]:8000/healthz"},
		{"localhost:8000", "http://localhost:8000/healthz"},
		{"garbage", "http://garbage:80/healthz"},
	} {
		if got := probeURL(c.addr, "/healthz"); got != c.want {
			t.Errorf("probeURL(%q) = %q, want %q", c.addr, got, c.want)
		}
	}
}
