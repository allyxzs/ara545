package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func novoServidor() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML)
	})
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, http.StatusOK, map[string]any{"ok": true, "agente": "ara545", "nome": "Mobilidade"})
	})
	mux.HandleFunc("GET /api/demo", func(w http.ResponseWriter, r *http.Request) {
		res, manut, rota, modais := DadosDemo()
		escreverJSON(w, http.StatusOK, map[string]any{
			"resumo": res, "manutencao": manut, "rota": rota, "modais": modais,
		})
	})
	mux.HandleFunc("POST /api/rota", func(w http.ResponseWriter, r *http.Request) {
		var pedido struct {
			DistanciaKm     float64 `json:"distancia_km"`
			ConsumoKmL      float64 `json:"consumo_km_l"`
			PrecoLitro      float64 `json:"preco_litro"`
			VelocidadeMedia float64 `json:"velocidade_media_kmh"`
			Combustivel     string  `json:"combustivel"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&pedido); err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": "JSON inválido"})
			return
		}
		rota, err := CalcularRota(pedido.DistanciaKm, pedido.ConsumoKmL, pedido.PrecoLitro,
			pedido.VelocidadeMedia, pedido.Combustivel)
		if err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
			return
		}
		escreverJSON(w, http.StatusOK, map[string]any{"rota": rota, "modais": CompararModais(rota)})
	})
	return mux
}

func escreverJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(valor)
}

func comandoServe() error {
	endereco := "127.0.0.1:5450"
	fmt.Printf("ARA 545 Mobilidade em http://%s (só localhost, Ctrl+C para sair)\n", endereco)
	return http.ListenAndServe(endereco, novoServidor())
}
