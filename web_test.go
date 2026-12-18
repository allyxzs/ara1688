package main

import ("encoding/json"; "net/http/httptest"; "strings"; "testing")

func TestHealth(t *testing.T) {
 rec := httptest.NewRecorder()
 handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
 var d map[string]any; json.Unmarshal(rec.Body.Bytes(), &d)
 if d["ok"] != true || d["agente"] != "ara1688" || d["porta"] != float64(16880) { t.Fatalf("%v", d) }
}
func TestDemoAndCalc(t *testing.T) {
 rec := httptest.NewRecorder()
 handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
 if !strings.Contains(rec.Body.String(), "\"value\"") { t.Fatal(rec.Body.String()) }
 rec = httptest.NewRecorder()
 handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/calc", strings.NewReader(`{"x":1,"y":2,"z":3}`)))
 if rec.Code != 200 { t.Fatal(rec.Code) }
}
func TestIndex(t *testing.T) {
 rec := httptest.NewRecorder()
 handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
 if !strings.Contains(rec.Body.String(), "ARA 1688") { t.Fatal("index") }
}
