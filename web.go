package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func escreverJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(v)
}

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, map[string]any{"ok": true, "agente": "ara886", "porta": porta})
	})
	mux.HandleFunc("GET /api/demo", func(w http.ResponseWriter, r *http.Request) {
		p := ProjetoDemo()
		escreverJSON(w, map[string]any{"projeto": p, "resumo": p.Resumir(), "plot_svg": p.PlotSVG(820), "cue_list": p.CueList()})
	})
	mux.HandleFunc("POST /api/plot", func(w http.ResponseWriter, r *http.Request) {
		var p Projeto
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&p); err != nil {
			http.Error(w, `{"erro":"JSON inválido"}`, http.StatusBadRequest)
			return
		}
		if err := p.Validar(); err != nil {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusUnprocessableEntity)
			json.NewEncoder(w).Encode(map[string]string{"erro": err.Error()})
			return
		}
		escreverJSON(w, map[string]any{"resumo": p.Resumir(), "plot_svg": p.PlotSVG(820), "cue_list": p.CueList()})
	})
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML)
	})
	return mux
}

func servir() error {
	fmt.Printf("ARA 886 Iluminação Cênica em http://127.0.0.1:%d (Ctrl+C para sair)\n", porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), novoMux())
}
