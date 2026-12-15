package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed exemplo/diario.csv
var diarioExemplo string

// DadosDemo devolve o resumo do diário de exemplo embutido (determinístico).
func DadosDemo() (Resumo, []ItemManutencao, Rota, []Modal) {
	lista, err := LerDiario(strings.NewReader(diarioExemplo))
	if err != nil {
		panic(err)
	}
	res := Analisar(lista)
	manut := Manutencao(res.OdometroAtual, nil)
	rota, _ := CalcularRota(24, res.ConsumoMedio, 5.99, 36, "gasolina")
	return res, manut, rota, CompararModais(rota)
}

func imprimirResumo(res Resumo) {
	fmt.Printf("Abastecimentos: %d (hodômetro atual %s km)\n", res.Abastecimentos, Num(res.OdometroAtual, 0))
	fmt.Println("Trechos tanque-a-tanque:")
	for _, t := range res.Trechos {
		fmt.Printf("  %s → %s: %s km, %s L, %s km/L, %s (%s/km)\n",
			t.DeData, t.AteData, Num(t.Km, 0), Num(t.Litros, 1), Num(t.ConsumoKmL, 2),
			Dinheiro(t.Custo), Dinheiro(t.CustoPorKm))
	}
	fmt.Printf("Total: %s km, %s L, %s\n", Num(res.KmTotal, 0), Num(res.LitrosTotal, 1), Dinheiro(res.GastoTotal))
	fmt.Printf("Consumo médio: %s km/L · custo médio: %s/km · ritmo: %s km/dia\n",
		Num(res.ConsumoMedio, 2), Dinheiro(res.CustoMedioKm), Num(res.KmPorDia, 1))
}

func comandoDemo() {
	res, manut, rota, modais := DadosDemo()
	fmt.Println("ARA 545 Mobilidade — demo determinística (diário de exemplo, offline)")
	imprimirResumo(res)
	fmt.Println("\nPróximas manutenções pelo hodômetro:")
	for _, m := range manut {
		fmt.Printf("  %-32s a cada %s km → próximo aos %s km (faltam %s km)\n",
			m.Nome, Num(m.IntervaloKm, 0), Num(m.ProximoKm, 0), Num(m.FaltamKm, 0))
	}
	fmt.Printf("\nRota de exemplo: %s km a %s km/L, gasolina a %s/L, média de %s km/h\n",
		Num(rota.DistanciaKm, 0), Num(rota.ConsumoKmL, 2), Dinheiro(rota.PrecoLitro), Num(rota.VelocidadeMedia, 0))
	fmt.Printf("  %s L, %s de combustível, %s min, %s kg de CO2 (combustão)\n",
		Num(rota.Litros, 2), Dinheiro(rota.CustoCombustivel), Num(rota.Minutos, 0), Num(rota.CO2Kg, 2))
	fmt.Println("Comparação de modais (premissas fixas de exemplo, sem dados ao vivo):")
	for _, m := range modais {
		fmt.Printf("  %-10s %s · %s min · %s kg CO2 — %s\n",
			m.Nome, Dinheiro(m.Custo), Num(m.Minutos, 0), Num(m.CO2Kg, 2), m.Nota)
	}
}
