package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["agente"] != "ara886" || corpo["porta"] != float64(8860) {
		t.Fatalf("health inesperado: %v", corpo)
	}
}

func TestDemoEPostPlot(t *testing.T) {
	mux := novoMux()
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "plot_svg") {
		t.Fatalf("demo: %d", rec.Code)
	}
	dados, _ := json.Marshal(ProjetoDemo())
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("POST", "/api/plot", strings.NewReader(string(dados))))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "cue_list") {
		t.Fatalf("POST plot: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("POST", "/api/plot", strings.NewReader(`{"palco":{"largura_m":0}}`)))
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("POST inválido deveria ser 422, veio %d", rec.Code)
	}
}

func TestPagina(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "trelica") {
		t.Fatal("página da treliça não serviu")
	}
}
