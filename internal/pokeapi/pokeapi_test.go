package pokeapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestGetPokemonSuccess(t *testing.T) {

	client := NewClient(5*time.Second, 5*time.Minute)
	b, err := client.ListLocations(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(b.Results) != 20 {
		t.Fatalf("Expected 20 results got %d", len(b.Results))
	}
}

func TestGetPokemonNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	defer srv.Close()
	url := "/locations"
	client := NewClient(5*time.Second, 5*time.Minute)
	_, err := client.ListLocations(&url)
	if err == nil {
		t.Fatalf("expected error for missing pokemon, got nil")
	}
}
