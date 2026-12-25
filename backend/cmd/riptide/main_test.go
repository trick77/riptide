package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/trick77/ship/kit/httpx"
	"github.com/trick77/ship/kit/logging"
	"github.com/trick77/ship/kit/waittest"

	"github.com/trick77/riptide/internal/settings"
	"github.com/trick77/riptide/internal/testdb"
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
	started := func([]net.Addr) { t.Error("started with a port taken") }
	go func() { done <- serveAll(context.Background(), started, free, taken) }()
	err = waittest.Recv(t, "serveAll stopped after a listener failed", done)
	if err == nil || !strings.Contains(err.Error(), "address already in use") {
		t.Errorf("err = %v", err)
	}
}

// A clean shutdown of the shared context stops every listener without error.
func TestServeAllStopsOnContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	a := httpx.NewServer("127.0.0.1:0", http.NotFoundHandler())
	b := httpx.NewServer("127.0.0.1:0", http.NotFoundHandler())
	up := make(chan []net.Addr, 2)
	done := make(chan error, 1)
	go func() { done <- serveAll(ctx, func(addrs []net.Addr) { up <- addrs }, a, b) }()
	select {
	case addrs := <-up:
		if len(addrs) != 2 || addrs[0] == nil || addrs[1] == nil {
			t.Errorf("addrs = %v", addrs)
		}
	case err := <-done:
		t.Fatalf("serveAll stopped before both listeners were up: %v", err)
	case <-waittest.Context(t).Done():
		t.Fatal("the listeners never came up")
	}
	cancel()
	if err := waittest.Recv(t, "serveAll stopped", done); err != nil {
		t.Errorf("err = %v", err)
	}
	if len(up) != 0 {
		t.Error("started called twice")
	}
}

// logBuffer collects log lines written from several goroutines.
type logBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *logBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

// lines are the ECS lines so far; every one names the service and version.
func (l *logBuffer) lines(t *testing.T) []map[string]any {
	t.Helper()
	l.mu.Lock()
	defer l.mu.Unlock()
	return ecsLines(t, l.b.String())
}

func ecsLines(t *testing.T, logs string) []map[string]any {
	t.Helper()
	var out []map[string]any
	for line := range strings.Lines(logs) {
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Fatalf("not JSON: %q", line)
		}
		if m["service.name"] != "riptide" || m["service.version"] == nil || m["message"] == "" {
			t.Errorf("line = %v", m)
		}
		out = append(out, m)
	}
	return out
}

// find is the lines with message msg.
func find(lines []map[string]any, msg string) []map[string]any {
	var out []map[string]any
	for _, l := range lines {
		if l["message"] == msg {
			out = append(out, l)
		}
	}
	return out
}

// testLog is the production logger on a buffer; slog's default goes back
// after the test.
func testLog(t *testing.T) (*slog.Logger, *logBuffer) {
	t.Helper()
	prev := slog.Default()
	t.Cleanup(func() { slog.SetDefault(prev) })
	logs := &logBuffer{}
	return setupLog(logs, settings.Settings{}), logs
}

func testSettings(t *testing.T) settings.Settings {
	t.Helper()
	return settings.Settings{
		DBURL: testdb.DSN(t), ConfigPath: "../../../config/riptide.json", TeamKeysPath: "../../../config/team-keys.json",
		ReloadInterval: time.Hour, ListenAddr: "127.0.0.1:0", UIAddr: "127.0.0.1:0", AnalysisLoc: time.UTC,
	}
}

// migrate, then serve until a SIGTERM: started once both ports answer,
// stopped as the last line.
func TestMigrateAndServeLogTheirLife(t *testing.T) {
	s := testSettings(t)
	log, logs := testLog(t)
	if err := migrate(s, log); err != nil {
		t.Fatal(err)
	}
	applied := find(logs.lines(t), "migration applied")
	if len(applied) == 0 || len(find(logs.lines(t), "migrations_up_to_date")) != 1 {
		t.Fatalf("lines = %v", logs.lines(t))
	}
	labels, _ := applied[0]["labels"].(map[string]any)
	if _, ok := labels["took_ms"].(float64); !ok || labels["file"] == nil {
		t.Errorf("migration applied = %v", applied[0])
	}

	done := make(chan error, 1)
	go func() { done <- serve(s, log) }()
	waittest.For(t, "serve started or gave up", func() bool {
		return len(done) > 0 || len(find(logs.lines(t), "started")) > 0
	})
	if len(done) > 0 {
		t.Fatalf("serve gave up: %v", <-done)
	}
	started, _ := find(logs.lines(t), "started")[0]["labels"].(map[string]any)
	if started["teams"] != float64(2) || started["keys"] != float64(2) || started["production_stage"] != "prod" {
		t.Errorf("started = %v", started)
	}
	// Each listener under its own name: the UI's has no probes.
	for key, want := range map[string]int{"addr": http.StatusOK, "ui_addr": http.StatusNotFound} {
		resp, err := http.Get(fmt.Sprintf("http://%v/healthz", started[key]))
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != want {
			t.Errorf("%s: /healthz = %d, want %d", key, resp.StatusCode, want)
		}
	}
	if err := syscall.Kill(os.Getpid(), syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	if err := waittest.Recv(t, "serve stopped", done); err != nil {
		t.Errorf("serve = %v", err)
	}
	ls := logs.lines(t)
	if len(find(ls, "started")) != 1 || len(find(ls, "stopped")) != 1 || ls[len(ls)-1]["message"] != "stopped" {
		t.Errorf("lines = %v", ls)
	}
}

// A SIGTERM during the model call ends the row as failed: left running, the
// page would refuse the view for half an hour.
func TestAnalyseInterruptedEndsItsRow(t *testing.T) {
	s := testSettings(t)
	log, logs := testLog(t)
	if err := migrate(s, log); err != nil {
		t.Fatal(err)
	}
	asked, over := make(chan struct{}, 1), make(chan struct{})
	model := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		asked <- struct{}{}
		<-over
	}))
	defer model.Close()
	defer close(over)
	s.AnalysisModel = "mimo-v2.6-pro"
	env := map[string]string{"LLMWIRE_LITELLM_MODELS": s.AnalysisModel, "LLMWIRE_LITELLM_BASE_URL": model.URL,
		"LLMWIRE_LITELLM_API_KEY": "test"}
	s.Lookup = func(k string) (string, bool) { v, ok := env[k]; return v, ok }
	done := make(chan error, 1)
	go func() { done <- analyse(s, log, []string{"-team", "checkout"}, io.Discard) }()
	select {
	case <-asked:
	case err := <-done:
		t.Fatalf("analyse ended before the model was asked: %v", err)
	case <-waittest.Context(t).Done():
		t.Fatal("the model was never asked")
	}
	if err := syscall.Kill(os.Getpid(), syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	if err := waittest.Recv(t, "analyse stopped", done); err == nil {
		t.Error("an interrupted run reported no error")
	}
	var status string
	if err := testdb.Pool(t, s.DBURL).QueryRow(context.Background(), `SELECT status FROM team_analyses`).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "failed" {
		t.Errorf("row = %s, want failed: %v", status, logs.lines(t))
	}
}

// A taken port ends serve with its error: neither started nor stopped.
func TestServeOnATakenPortLogsNoStart(t *testing.T) {
	s := testSettings(t)
	log, logs := testLog(t)
	if err := migrate(s, log); err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	s.UIAddr = ln.Addr().String()
	done := make(chan error, 1)
	go func() { done <- serve(s, log) }()
	if err := waittest.Recv(t, "serve gave up", done); err == nil || !strings.Contains(err.Error(), "address already in use") {
		t.Errorf("serve = %v", err)
	}
	if ls := logs.lines(t); len(find(ls, "started")) != 0 || len(find(ls, "stopped")) != 0 {
		t.Errorf("lines = %v", ls)
	}
}

// A setting that does not load is logged in the same format as every other
// line, before the settings could name a level.
func TestABadSettingIsLoggedAsECS(t *testing.T) {
	out, err := os.Create(filepath.Join(t.TempDir(), "stdout"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = out.Close() }()
	stdout, prev := os.Stdout, slog.Default()
	t.Cleanup(func() {
		os.Stdout = stdout
		slog.SetDefault(prev)
	})
	os.Stdout = out
	t.Setenv("BACKEND_CONFIG_RELOAD_SECONDS", "soon")
	err = withSettings(func(settings.Settings, *slog.Logger) error {
		t.Error("ran without settings")
		return nil
	})
	if err == nil {
		t.Fatal("a bad setting loaded")
	}
	slog.Error("startup_aborted", logging.Err(err)) // as main does
	b, readErr := os.ReadFile(out.Name())
	if readErr != nil {
		t.Fatal(readErr)
	}
	ls := ecsLines(t, string(b))
	if len(ls) != 1 || ls[0]["log.level"] != "error" || ls[0]["error.message"] != err.Error() ||
		!strings.Contains(err.Error(), "BACKEND_CONFIG_RELOAD_SECONDS") {
		t.Errorf("lines = %v", ls)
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
