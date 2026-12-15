package main

import (
	"math"
	"strings"
	"testing"
)

func perto(t *testing.T, nome string, obtido, esperado, tol float64) {
	t.Helper()
	if math.Abs(obtido-esperado) > tol {
		t.Errorf("%s: obtido %v, esperado %v (±%v)", nome, obtido, esperado, tol)
	}
}

func TestDemoValores(t *testing.T) {
	res, manut, rota, modais := DadosDemo()
	if res.Abastecimentos != 6 || len(res.Trechos) != 5 {
		t.Fatalf("demo: %d abastecimentos, %d trechos", res.Abastecimentos, len(res.Trechos))
	}
	perto(t, "km total", res.KmTotal, 1990, 0.001)
	perto(t, "litros", res.LitrosTotal, 168.5, 0.001)
	perto(t, "consumo médio", res.ConsumoMedio, 1990.0/168.5, 1e-9)
	perto(t, "hodômetro", res.OdometroAtual, 50190, 0.001)
	// primeiro trecho: 412 km com 34,2 L a R$ 5,99
	perto(t, "trecho1 consumo", res.Trechos[0].ConsumoKmL, 412.0/34.2, 1e-9)
	perto(t, "trecho1 custo", res.Trechos[0].Custo, 34.2*5.99, 1e-9)
	if len(manut) != len(PlanoPadrao) {
		t.Fatalf("manutenção: %d itens", len(manut))
	}
	// óleo a cada 10.000: último múltiplo 50.000 → faltam 9.810
	for _, m := range manut {
		if m.Nome == "Óleo e filtro" {
			perto(t, "óleo faltam", m.FaltamKm, 9810, 0.001)
		}
		if m.Nome == "Pneus (troca)" {
			perto(t, "pneus faltam", m.FaltamKm, 49810, 0.001)
		}
	}
	perto(t, "rota litros", rota.Litros, 24/(1990.0/168.5), 1e-9)
	perto(t, "rota minutos", rota.Minutos, 40, 1e-9)
	if len(modais) != 5 || modais[3].Custo != 0 {
		t.Errorf("modais inesperados: %+v", modais)
	}
}

func TestLerDiarioErros(t *testing.T) {
	casos := map[string]string{
		"vazio":          "",
		"cabeçalho":      "a,b,c\n1,2,3\n",
		"um só":          "data,odometro_km,litros,preco_litro,combustivel\n2026-01-01,100,10,5,gasolina\n",
		"data inválida":  "data,odometro_km,litros,preco_litro,combustivel\n01/01/2026,100,10,5,gasolina\n2026-02-01,200,10,5,gasolina\n",
		"odômetro parado": "data,odometro_km,litros,preco_litro,combustivel\n2026-01-01,100,10,5,gasolina\n2026-02-01,100,10,5,gasolina\n",
		"litros zero":    "data,odometro_km,litros,preco_litro,combustivel\n2026-01-01,100,0,5,gasolina\n2026-02-01,200,10,5,gasolina\n",
	}
	for nome, csv := range casos {
		if _, err := LerDiario(strings.NewReader(csv)); err == nil {
			t.Errorf("%s: esperava erro", nome)
		}
	}
}

func TestRotaEValidacao(t *testing.T) {
	r, err := CalcularRota(100, 10, 6, 50, "diesel")
	if err != nil {
		t.Fatal(err)
	}
	perto(t, "litros", r.Litros, 10, 1e-9)
	perto(t, "custo", r.CustoCombustivel, 60, 1e-9)
	perto(t, "co2 diesel", r.CO2Kg, 26.8, 1e-9)
	perto(t, "minutos", r.Minutos, 120, 1e-9)
	for _, args := range [][5]any{{0.0, 10.0, 6.0, 50.0, "gasolina"}, {10.0, 0.0, 6.0, 50.0, "gasolina"},
		{10.0, 10.0, -1.0, 50.0, "gasolina"}, {10.0, 10.0, 6.0, 50.0, "querosene"}} {
		if _, err := CalcularRota(args[0].(float64), args[1].(float64), args[2].(float64),
			args[3].(float64), args[4].(string)); err == nil {
			t.Errorf("esperava erro para %v", args)
		}
	}
}

func TestManutencaoVencidaEInformada(t *testing.T) {
	itens := Manutencao(50190, map[string]float64{"Óleo e filtro": 39000})
	for _, m := range itens {
		if m.Nome == "Óleo e filtro" {
			if !m.Vencido || m.ProximoKm != 49000 {
				t.Errorf("óleo deveria estar vencido aos 49000: %+v", m)
			}
		}
	}
	if itens[0].FaltamKm > itens[len(itens)-1].FaltamKm {
		t.Error("manutenção deveria vir ordenada por faltam_km")
	}
}

func TestFormatacao(t *testing.T) {
	if got := Dinheiro(1234.5); got != "R$ 1.234,50" {
		t.Errorf("Dinheiro: %s", got)
	}
	if got := Dinheiro(0.5); got != "R$ 0,50" {
		t.Errorf("Dinheiro: %s", got)
	}
	if got := Num(11.808, 2); got != "11,81" {
		t.Errorf("Num: %s", got)
	}
}

func TestGraficoDeterministico(t *testing.T) {
	res, _, _, _ := DadosDemo()
	a, b := GraficoSVG(res), GraficoSVG(res)
	if a != b || !strings.Contains(a, "<svg") || !strings.Contains(a, "média") {
		t.Error("gráfico não determinístico ou incompleto")
	}
}
