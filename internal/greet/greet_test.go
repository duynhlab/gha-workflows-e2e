package greet

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGreeting(t *testing.T) {
	cases := map[string]string{"": "hello, world", "  ": "hello, world", "alice": "hello, alice"}
	for in, want := range cases {
		if got := Greeting(in); got != want {
			t.Errorf("Greeting(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestHandlers(t *testing.T) {
	mux := NewMux("test")
	for path, want := range map[string]string{
		"/healthz":        `"status":"ok"`,
		"/hello?name=bob": `"message":"hello, bob"`,
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), want) {
			t.Errorf("GET %s = %d %s, want 200 containing %s", path, rec.Code, rec.Body.String(), want)
		}
	}
}
