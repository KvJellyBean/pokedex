package pokeapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetMap(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"count": 1, "next": "next-url", "results": [{"name": "test-area"}]}`))
	}))
	defer server.Close()

	resp, err := GetMap(server.URL)
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	if resp.Count != 1 {
		t.Errorf("expected count 1, got %d", resp.Count)
	}

	if resp.Results[0].Name != "test-area" {
		t.Errorf("expected name test-area, got %s", resp.Results[0].Name)
	}
}

func TestCacheIntegration(t *testing.T) {
	hits := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.Write([]byte(`{"count": 1}`))
	}))
	defer server.Close()

	GetMap(server.URL)
	GetMap(server.URL)

	if hits != 1 {
		t.Errorf("expected 1 hit to server due to caching, but got %d", hits)
	}
}
