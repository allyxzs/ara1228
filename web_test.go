package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1228"`) || !strings.Contains(rec.Body.String(), `"porta":12280`) {
		t.Fatal(rec.Body.String())
	}
}

func TestDemoAndSimulate(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if !strings.Contains(rec.Body.String(), "Torque log transcription") || !strings.Contains(rec.Body.String(), `"saved_minutes":730`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	body := `{"shift_minutes":480,"tasks":[{"name":"X","station":"Packing","trigger":"batch","manual_minutes":10,"automated_minutes":2,"runs_per_shift":20,"setup_minutes":80}]}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/simulate", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"automate_now"`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/simulate", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad json should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/simulate", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatal("GET on POST route should 405")
	}
}
