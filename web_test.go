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
	if rec.Code != http.StatusOK {
		t.Fatalf("health: HTTP %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["status"] != "ok" || corpo["agente"] != "ara608" {
		t.Errorf("health inesperado: %v", corpo)
	}
}

func TestPaginaPrelo(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("página: HTTP %d", rec.Code)
	}
	html := rec.Body.String()
	for _, trecho := range []string{"O Prelo", "Rodar o prelo", "bancas", "/api/adaptar", "manivela"} {
		if !strings.Contains(html, trecho) {
			t.Errorf("página sem %q", trecho)
		}
	}
	if strings.Contains(html, "http://cdn") || strings.Contains(html, "https://cdn") ||
		strings.Contains(html, "fonts.googleapis") {
		t.Error("página não pode usar CDN/fonte externa")
	}
}

func TestAPIDemoEAdaptar(t *testing.T) {
	mux := novoMux()
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	var demo struct {
		Adaptacoes []Adaptacao `json:"adaptacoes"`
		Plano      Plano       `json:"plano"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &demo); err != nil {
		t.Fatal(err)
	}
	if len(demo.Adaptacoes) != 6 || !demo.Plano.Simulacao {
		t.Errorf("demo da API: %d adaptações, simulação=%v", len(demo.Adaptacoes), demo.Plano.Simulacao)
	}

	pedido := `{"conteudo":{"texto":"` + strings.Repeat("notícia boa ", 40) + `","link":"https://exemplo.com.br/n"},"canais":["x","blog"]}`
	rec = httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/adaptar", strings.NewReader(pedido))
	req.Header.Set("Content-Type", "application/json")
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("adaptar: HTTP %d — %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Adaptacoes []Adaptacao `json:"adaptacoes"`
		Problemas  []Problema  `json:"problemas"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Adaptacoes) != 2 || resp.Adaptacoes[0].Status != "thread" {
		t.Errorf("adaptar inesperado: %+v", resp.Adaptacoes)
	}
	for _, p := range resp.Adaptacoes[0].Partes {
		if runas(p) > 280 {
			t.Errorf("parte do X estourou: %d", runas(p))
		}
	}
}

func TestAPIAdaptarInvalido(t *testing.T) {
	mux := novoMux()
	for _, corpo := range []string{`{quebrado`, `{"conteudo":{"texto":"oi"},"canais":["orkut"]}`} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest("POST", "/api/adaptar", strings.NewReader(corpo))
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("corpo %q: HTTP %d, esperado 400", corpo, rec.Code)
		}
	}
}
