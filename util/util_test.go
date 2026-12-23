package util

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestGetPublicIPFromSourcesFallback(t *testing.T) {
	var hits int
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		http.Error(w, "fail", http.StatusBadGateway)
	}))
	defer bad.Close()

	good := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		_, _ = w.Write([]byte("203.0.113.10\n"))
	}))
	defer good.Close()

	ip, err := GetPublicIPFromSources([]string{bad.URL, good.URL}, 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if ip != "203.0.113.10" {
		t.Fatalf("got %q", ip)
	}
	if hits < 2 {
		t.Fatalf("expected fallback, hits=%d", hits)
	}
}

func TestGetPublicIPFromInvalid(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("not-an-ip"))
	}))
	defer srv.Close()

	_, err := GetPublicIPFrom(srv.URL, time.Second)
	if err == nil {
		t.Fatal("expected error for invalid IP")
	}
}
