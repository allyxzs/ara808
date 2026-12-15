package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func pedir(t *testing.T, metodo, rota, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	var leitor *strings.Reader
	if corpo != "" {
		leitor = strings.NewReader(corpo)
	} else {
		leitor = strings.NewReader("")
	}
	req := httptest.NewRequest(metodo, rota, leitor)
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, req)
	return rec
}

func TestServidor(t *testing.T) {
	rec := pedir(t, "GET", "/", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "NO AR") ||
		!strings.Contains(rec.Body.String(), "cartucheiras") {
		t.Errorf("página: %d", rec.Code)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Error("sem Cache-Control no-store")
	}
	rec = pedir(t, "GET", "/api/health", "")
	var saude map[string]any
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &saude) != nil || saude["status"] != "ok" {
		t.Errorf("health: %d %s", rec.Code, rec.Body)
	}
	rec = pedir(t, "GET", "/api/demo", "")
	var demo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &demo); err != nil || demo["duracao"] != "38:30" {
		t.Errorf("demo: %v %s", err, rec.Body)
	}
	rec = pedir(t, "GET", "/api/feed", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "<rss") {
		t.Errorf("feed: %d", rec.Code)
	}
	rec = pedir(t, "GET", "/api/capitulos", "")
	if !strings.Contains(rec.Body.String(), `"startTime": 810`) {
		t.Errorf("capítulos: %s", rec.Body)
	}
	rec = pedir(t, "GET", "/nada", "")
	if rec.Code != 404 {
		t.Errorf("rota desconhecida: %d", rec.Code)
	}
	rec = pedir(t, "POST", "/api/health", "")
	if rec.Code != 405 {
		t.Errorf("método errado: %d", rec.Code)
	}
}

func TestAPIPauta(t *testing.T) {
	ep := EpisodioDemo()
	dados, _ := json.Marshal(ep)
	rec := pedir(t, "POST", "/api/pauta", string(dados))
	var resp map[string]any
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &resp) != nil {
		t.Fatalf("pauta: %d %s", rec.Code, rec.Body)
	}
	if resp["duracao_total_seg"] != float64(2310) {
		t.Errorf("duração = %v", resp["duracao_total_seg"])
	}
	rec = pedir(t, "POST", "/api/pauta", "{quebrado")
	if rec.Code != 400 {
		t.Errorf("JSON quebrado: %d", rec.Code)
	}
	rec = pedir(t, "POST", "/api/pauta", `{"programa":"X","titulo":"Y","numero":1,"data":"2026-01-01","blocos":[]}`)
	if rec.Code != 400 {
		t.Errorf("pauta vazia: %d", rec.Code)
	}
	var _ = http.StatusOK
}
