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
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("health status %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["agente"] != "ara104" || corpo["porta"] != float64(1040) {
		t.Fatalf("health inesperado: %v", corpo)
	}
}

func TestDemoAPI(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/demo", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("demo status %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"binario":"00101010"`) {
		t.Fatalf("demo sem o binário do 42: %s", rec.Body.String())
	}
}

func TestAnalisarAPI(t *testing.T) {
	rec := httptest.NewRecorder()
	pedido := httptest.NewRequest(http.MethodPost, "/api/analisar",
		strings.NewReader(`{"numero":200,"bits":8,"texto":"Oi!"}`))
	novoMux().ServeHTTP(rec, pedido)
	if rec.Code != http.StatusOK {
		t.Fatalf("analisar status %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"complemento_de_dois":-56`) {
		t.Fatalf("analisar sem complemento de dois: %s", rec.Body.String())
	}

	rec = httptest.NewRecorder()
	pedido = httptest.NewRequest(http.MethodPost, "/api/analisar",
		strings.NewReader(`{"numero":999,"bits":8}`))
	novoMux().ServeHTTP(rec, pedido)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("analisar inválido deveria ser 400, veio %d", rec.Code)
	}
}

func TestPaginaInicial(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("página status %d", rec.Code)
	}
	corpo := rec.Body.String()
	for _, trecho := range []string{"Bits &amp; Bytes", "id=\"bits\"", "desenharBits"} {
		if !strings.Contains(corpo, trecho) {
			t.Fatalf("página sem %q", trecho)
		}
	}
	if strings.Contains(corpo, "http://") || strings.Contains(corpo, "https://cdn") {
		t.Fatal("página referencia recurso externo")
	}
}
