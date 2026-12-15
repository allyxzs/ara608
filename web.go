package main

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"time"
)

func escreverJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(paginaHTML))
	})
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, http.StatusOK, map[string]any{
			"status": "ok", "agente": "ara608", "nome": "Publicador Multicanal", "versao": versao,
		})
	})
	mux.HandleFunc("GET /api/canais", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, http.StatusOK, map[string]any{"canais": Canais()})
	})
	mux.HandleFunc("GET /api/demo", func(w http.ResponseWriter, r *http.Request) {
		c := conteudoExemplo()
		ads, _ := AdaptarTodos(c, nil)
		escreverJSON(w, http.StatusOK, map[string]any{
			"conteudo": c, "adaptacoes": ads,
			"problemas": Validar(c, agoraDemo), "plano": MontarPlano(c, ads),
		})
	})
	mux.HandleFunc("POST /api/adaptar", func(w http.ResponseWriter, r *http.Request) {
		var pedido struct {
			Conteudo Conteudo `json:"conteudo"`
			Canais   []string `json:"canais,omitempty"`
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		if err := dec.Decode(&pedido); err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]any{"erro": "JSON inválido: " + err.Error()})
			return
		}
		ads, err := AdaptarTodos(pedido.Conteudo, pedido.Canais)
		if err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]any{"erro": err.Error()})
			return
		}
		problemas := Validar(pedido.Conteudo, time.Now())
		if problemas == nil {
			problemas = []Problema{}
		}
		escreverJSON(w, http.StatusOK, map[string]any{
			"adaptacoes": ads, "problemas": problemas,
			"plano": MontarPlano(pedido.Conteudo, ads),
		})
	})
	return mux
}

func servir(porta int) error {
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	ouvinte, err := net.Listen("tcp", endereco)
	if err != nil {
		return err
	}
	fmt.Printf("ARA 608 — prelo aberto em http://%s (só local, Ctrl+C para fechar)\n", endereco)
	return http.Serve(ouvinte, novoMux())
}
