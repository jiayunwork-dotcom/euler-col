package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	mux := New()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatal()
	}
}

func TestBuck(t *testing.T) {
	mux := New()
	payload := `{"length":3000,"moment_inertia":1420000,"area":2850,"elastic_modulus":210000,"yield_strength":235,"effective_length_factor":1,"perry_imperfection":0.002}`
	req := httptest.NewRequest(http.MethodPost, "/api/buck", strings.NewReader(payload))
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("code=%d %s", rr.Code, rr.Body.String())
	}
	var out buckResponse
	if err := json.NewDecoder(rr.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if out.DesignCapacity <= 0 {
		t.Fatal(out)
	}
}

func TestCheck(t *testing.T) {
	mux := New()
	payload := `{"length":3000,"moment_inertia":1420000,"area":2850,"elastic_modulus":210000,"yield_strength":235,"effective_length_factor":1,"perry_imperfection":0.002}`
	req := httptest.NewRequest(http.MethodPost, "/api/check", strings.NewReader(payload))
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("code=%d", rr.Code)
	}
}
