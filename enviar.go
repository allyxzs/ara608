package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Enviar faz o POST real — SÓ é chamado pelo comando `enviar` com --url
// explícita do usuário. Token vai no cabeçalho e nunca aparece em saída/log
// (quem chama mostra apenas MascararSegredo). Testes usam httptest local.
func Enviar(urlDestino, token string, ad Adaptacao, cliente *http.Client) (int, error) {
	if cliente == nil {
		cliente = &http.Client{Timeout: 15 * time.Second}
	}
	corpo, err := json.Marshal(map[string]any{
		"canal": ad.Canal, "partes": ad.Partes, "link": ad.LinkFinal,
	})
	if err != nil {
		return 0, err
	}
	req, err := http.NewRequest(http.MethodPost, urlDestino, bytes.NewReader(corpo))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := cliente.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 300 {
		return resp.StatusCode, fmt.Errorf("destino respondeu HTTP %d", resp.StatusCode)
	}
	return resp.StatusCode, nil
}
