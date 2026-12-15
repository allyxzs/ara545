package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServidor(t *testing.T) {
	srv := httptest.NewServer(novoServidor())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("health: %v %v", resp, err)
	}
	resp.Body.Close()

	resp, err = http.Get(srv.URL + "/")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("página: %v %v", resp, err)
	}
	corpo := make([]byte, 8192)
	n, _ := resp.Body.Read(corpo)
	resp.Body.Close()
	if !strings.Contains(string(corpo[:n]), "HODÔMETRO") {
		t.Error("página sem o painel/hodômetro")
	}

	resp, err = http.Get(srv.URL + "/api/demo")
	if err != nil {
		t.Fatal(err)
	}
	var demo struct {
		Resumo struct {
			KmTotal float64 `json:"km_total"`
		} `json:"resumo"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&demo); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if demo.Resumo.KmTotal != 1990 {
		t.Errorf("demo km_total = %v", demo.Resumo.KmTotal)
	}

	resp, err = http.Post(srv.URL+"/api/rota", "application/json",
		strings.NewReader(`{"distancia_km":100,"consumo_km_l":10,"preco_litro":6,"velocidade_media_kmh":50,"combustivel":"gasolina"}`))
	if err != nil {
		t.Fatal(err)
	}
	var rota struct {
		Rota struct {
			Custo float64 `json:"custo_combustivel"`
		} `json:"rota"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rota); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if rota.Rota.Custo != 60 {
		t.Errorf("custo da rota = %v", rota.Rota.Custo)
	}

	resp, err = http.Post(srv.URL+"/api/rota", "application/json",
		strings.NewReader(`{"distancia_km":-1,"consumo_km_l":10,"preco_litro":6}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("rota inválida deveria dar 400, deu %d", resp.StatusCode)
	}
}
