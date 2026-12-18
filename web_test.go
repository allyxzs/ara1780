package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["ok"] != true || body["agente"] != "ara1780" || body["porta"] != float64(17800) {
		t.Fatalf("health = %v", body)
	}
}
func TestDemoEndpoint(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"cards"`) {
		t.Fatalf("demo = %d %s", rec.Code, rec.Body.String())
	}
}
func TestAnalyzeEndpointBadInput(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/analyze", strings.NewReader(`{}`))
	novoMux().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("code = %d", rec.Code)
	}
}
func TestPaginaTrilingue(t *testing.T) {
	for _, want := range []string{`"en":`, `"pt":`, `"es":`, "localStorage", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`} {
		if !strings.Contains(paginaHTML, want) {
			t.Fatalf("page missing %s", want)
		}
	}
	// Every i18n key must appear in all three dictionaries.
	for _, key := range []string{"title", "slogan", "analyze", "load_demo", "results", "limits", "col0", "col3"} {
		if strings.Count(paginaHTML, `"`+key+`":`) < 3 {
			t.Fatalf("key %s not in 3 dictionaries", key)
		}
	}
}
func TestReadmesTrilingues(t *testing.T) {
	links := map[string][]string{
		"README.md":       {"README.pt-BR.md", "README.es.md", "assets/demo.gif"},
		"README.pt-BR.md": {"README.md", "README.es.md", "assets/demo.gif"},
		"README.es.md":    {"README.md", "README.pt-BR.md", "assets/demo.gif"},
	}
	for f, want := range links {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, link := range want {
			if !strings.Contains(string(data), link) {
				t.Fatalf("%s missing %s", f, link)
			}
		}
	}
}
func TestGraficoDeterministico(t *testing.T) {
	if GraficoSVG() != GraficoSVG() || !strings.Contains(GraficoSVG(), "<svg") {
		t.Fatal("grafico not deterministic")
	}
}
