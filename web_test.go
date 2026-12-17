package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1280"`) ||
		!strings.Contains(rec.Body.String(), `"porta":12800`) || !strings.Contains(rec.Body.String(), `"ok":true`) {
		t.Fatalf("health %d %s", rec.Code, rec.Body.String())
	}
}

func TestDemoEndpoint(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	var s Summary
	if err := json.Unmarshal(rec.Body.Bytes(), &s); err != nil || s.Count != 6 || s.ActionsOverdue != 2 {
		t.Fatalf("demo %v %+v", err, s)
	}
}

func TestPlanEndpoint(t *testing.T) {
	body := `{"reference_date":"2026-12-17","meetings":[{"title":"Sync","start":"2026-12-14T09:00","duration_min":30,"participants":["Ana","Bruno"],"hourly_cost":60,"agenda":[{"topic":"Goals","minutes":20}],"decisions":[],"actions":[]}]}`
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/plan", strings.NewReader(body)))
	var s Summary
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &s) != nil || s.EstimatedCost != 60 {
		t.Fatalf("plan %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/plan", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET plan should be 405, got %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/plan", strings.NewReader("{bad")))
	if rec.Code != 400 {
		t.Fatalf("bad JSON should be 400, got %d", rec.Code)
	}
}

func i18nKeys(t *testing.T, lang string) map[string]bool {
	t.Helper()
	re := regexp.MustCompile(`(?s)\n` + lang + `:\{(.*?)\}(?:,|\};)`)
	m := re.FindStringSubmatch(pageHTML)
	if m == nil {
		t.Fatalf("dictionary %s not found", lang)
	}
	keys := map[string]bool{}
	for _, km := range regexp.MustCompile(`(?:^|[,{])([a-z_]+):"`).FindAllStringSubmatch(m[1], -1) {
		keys[km[1]] = true
	}
	return keys
}

func TestTrilingualPage(t *testing.T) {
	for _, want := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		"localStorage", "ara1280-lang", "Meeting Manager", "Gestor de Reuniões", "Gestor de Reuniones"} {
		if !strings.Contains(pageHTML, want) {
			t.Fatalf("page missing %q", want)
		}
	}
	en, pt, es := i18nKeys(t, "en"), i18nKeys(t, "pt"), i18nKeys(t, "es")
	if len(en) < 25 {
		t.Fatalf("too few i18n keys: %d", len(en))
	}
	for k := range en {
		if !pt[k] || !es[k] {
			t.Fatalf("key %q missing in pt/es", k)
		}
	}
	if len(pt) != len(en) || len(es) != len(en) {
		t.Fatalf("key counts en=%d pt=%d es=%d", len(en), len(pt), len(es))
	}
}

func TestTrilingualReadmes(t *testing.T) {
	files := map[string][]string{
		"README.md":       {"README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/print.png", "assets/grafico.svg", "Meeting Manager"},
		"README.pt-BR.md": {"README.md", "README.es.md", "assets/demo.gif", "Gestor de Reuniões"},
		"README.es.md":    {"README.md", "README.pt-BR.md", "assets/demo.gif", "Gestor de Reuniones"},
	}
	for name, wants := range files {
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		for _, w := range wants {
			if !strings.Contains(string(raw), w) {
				t.Fatalf("%s missing %q", name, w)
			}
		}
	}
}
