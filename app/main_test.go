package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestResolvePort(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		want string
	}{
		{name: "unset falls back to default", env: nil, want: defaultPort},
		{name: "empty falls back to default", env: map[string]string{"PORT": ""}, want: defaultPort},
		{name: "override is used", env: map[string]string{"PORT": "9090"}, want: "9090"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := resolvePort(func(key string) string { return tt.env[key] })
			if got != tt.want {
				t.Errorf("resolvePort() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestResolvePortReadsPortKey(t *testing.T) {
	var requested []string
	resolvePort(func(key string) string {
		requested = append(requested, key)
		return ""
	})

	if len(requested) != 1 || requested[0] != "PORT" {
		t.Errorf("resolvePort() looked up %v, want [PORT]", requested)
	}
}

func TestHelloHandler(t *testing.T) {
	rec := httptest.NewRecorder()
	helloHandler(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got, want := rec.Body.String(), "Hello, World!\n"; got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}

func TestHealthHandler(t *testing.T) {
	rec := httptest.NewRecorder()
	healthHandler(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got, want := rec.Body.String(), "ok\n"; got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}

func TestMuxRouting(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantBody   string
	}{
		{name: "root", method: http.MethodGet, path: "/", wantStatus: http.StatusOK, wantBody: "Hello, World!\n"},
		{name: "healthz", method: http.MethodGet, path: "/healthz", wantStatus: http.StatusOK, wantBody: "ok\n"},
		{name: "unknown path falls through to root handler", method: http.MethodGet, path: "/does-not-exist", wantStatus: http.StatusOK, wantBody: "Hello, World!\n"},
		{name: "root accepts other methods", method: http.MethodPost, path: "/", wantStatus: http.StatusOK, wantBody: "Hello, World!\n"},
		{name: "healthz accepts other methods", method: http.MethodHead, path: "/healthz", wantStatus: http.StatusOK, wantBody: "ok\n"},
	}

	mux := newMux()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, nil))

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if rec.Body.String() != tt.wantBody {
				t.Errorf("body = %q, want %q", rec.Body.String(), tt.wantBody)
			}
		})
	}
}

func TestNewServer(t *testing.T) {
	srv := newServer("9090")

	if srv.Addr != ":9090" {
		t.Errorf("Addr = %q, want %q", srv.Addr, ":9090")
	}
	if srv.Handler == nil {
		t.Fatal("Handler = nil, want mux")
	}
	if srv.ReadHeaderTimeout <= 0 || srv.ReadTimeout <= 0 || srv.WriteTimeout <= 0 || srv.IdleTimeout <= 0 {
		t.Errorf("timeouts must all be set, got read-header=%v read=%v write=%v idle=%v",
			srv.ReadHeaderTimeout, srv.ReadTimeout, srv.WriteTimeout, srv.IdleTimeout)
	}

	rec := httptest.NewRecorder()
	srv.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if got, want := rec.Body.String(), "ok\n"; got != want {
		t.Errorf("handler body = %q, want %q", got, want)
	}
}

func TestServerEndToEnd(t *testing.T) {
	srv := httptest.NewServer(newMux())
	defer srv.Close()

	for _, path := range []string{"/", "/healthz"} {
		resp, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("GET %s status = %d, want %d", path, resp.StatusCode, http.StatusOK)
		}
	}
}
