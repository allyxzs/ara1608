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
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"ara1608"`) { t.Fatalf("health %d %s", rec.Code, rec.Body) }
}
func TestDemoAndPost(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 { t.Fatalf("demo %d", rec.Code) }
	rec = httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/calculate", strings.NewReader(`{"voltage_v":12,"r1_ohm":100,"r2_ohm":220,"r3_ohm":470}`))
	handler().ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "parallel_req_ohm") { t.Fatalf("post %d %s", rec.Code, rec.Body) }
}
func TestIndexTrilingual(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "I18N") { t.Fatalf("index %d", rec.Code) }
}
