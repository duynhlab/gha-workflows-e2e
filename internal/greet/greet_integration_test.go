//go:build integration

package greet

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestServerRoundTrip runs the mux behind a real listener, so the integration
// job has something to cover and writes coverage-integration.out.
func TestServerRoundTrip(t *testing.T) {
	srv := httptest.NewServer(NewMux("it"))
	defer srv.Close()

	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL+"/hello?name=it", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), "hello, it") {
		t.Fatalf("body = %s", body)
	}
}
