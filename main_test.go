// vim: ts=2 sts=2 sw=2 et

package main

import (
	"fmt"
	"gofind/internal/fetcher"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetch(t *testing.T) {
	// Start a local HTTP server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprintln(w, `<html><head><title>Test Page</title></head><body><a href="/link1">Link 1</a></body></html>`)
	}))
	defer server.Close()

	data, err := fetcher.Fetch(server.URL)
	if err != nil {
		t.Fatalf("Fetch failed: %v", err)
	}

	if data.Title != "Test Page" {
		t.Errorf("expected title 'Test Page', got %q", data.Title)
	}

	if len(data.Links) != 1 || data.Links[0] != "/link1" {
		t.Errorf("expected 1 link '/link1', got %v", data.Links)
	}
}
