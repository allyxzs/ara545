// ARA 545 Mobilidade — agente de domínio local e privado (só stdlib Go).
package main

import (
	"fmt"
	"os"
	"strconv"
)

const versao = "1.0.0"

const ajuda = `ARA 545 Mobilidade — carro, transporte e rotas, 100% local

Uso:
  ara545 demo                          demo determinística com o diário de exemplo
  ara545 analisar <diario.csv>         consumo, custo/km e manutenção do seu diário
  ara545 rota <km> <km/L> <R$/L> [km/h] [combustível]
                                       custo, tempo, CO2 e comparação de modais
  ara545 manutencao <hodômetro-km>     próximas manutenções pelo hodômetro
  ara545 grafico [arquivo.svg]         gráfico SVG do custo por km (exemplo)
  ara545 serve                         painel web em http://127.0.0.1:5450
  ara545 --version | --help

Sem GPS, sem trânsito ao vivo, sem nuvem: só as suas contas, na sua máquina.`

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func executar(args []string) error {
	if len(args) == 0 {
		fmt.Println(ajuda)
		return nil
	}
	switch args[0] {
	case "--version", "-v", "version":
		fmt.Println("ara545", versao)
	case "--help", "-h", "help":
		fmt.Println(ajuda)
	case "demo":
		comandoDemo()
	case "serve":
		return comandoServe()
	case "grafico":
		res, _, _, _ := DadosDemo()
		svg := GraficoSVG(res)
		if len(args) > 1 {
			return os.WriteFile(args[1], []byte(svg), 0o644)
		}
		fmt.Print(svg)
	case "analisar":
		if len(args) < 2 {
			return fmt.Errorf("uso: ara545 analisar <diario.csv>")
		}
		f, err := os.Open(args[1])
		if err != nil {
			return err
		}
		defer f.Close()
		lista, err := LerDiario(f)
		if err != nil {
			return err
		}
		res := Analisar(lista)
		imprimirResumo(res)
		fmt.Println("\nPróximas manutenções:")
		for _, m := range Manutencao(res.OdometroAtual, nil) {
			fmt.Printf("  %-32s próximo aos %s km (faltam %s km)\n",
				m.Nome, Num(m.ProximoKm, 0), Num(m.FaltamKm, 0))
		}
	case "rota":
		if len(args) < 4 {
			return fmt.Errorf("uso: ara545 rota <km> <km/L> <R$/L> [km/h] [combustível]")
		}
		nums := make([]float64, 3)
		for i := 0; i < 3; i++ {
			v, err := strconv.ParseFloat(args[1+i], 64)
			if err != nil {
				return fmt.Errorf("número inválido: %q", args[1+i])
			}
			nums[i] = v
		}
		velocidade, combustivel := 40.0, "gasolina"
		if len(args) > 4 {
			v, err := strconv.ParseFloat(args[4], 64)
			if err != nil {
				return fmt.Errorf("velocidade inválida: %q", args[4])
			}
			velocidade = v
		}
		if len(args) > 5 {
			combustivel = args[5]
		}
		rota, err := CalcularRota(nums[0], nums[1], nums[2], velocidade, combustivel)
		if err != nil {
			return err
		}
		fmt.Printf("%s km a %s km/L (%s a %s/L, média %s km/h): %s L, %s, %s min, %s kg CO2\n",
			Num(rota.DistanciaKm, 1), Num(rota.ConsumoKmL, 2), rota.Combustivel,
			Dinheiro(rota.PrecoLitro), Num(rota.VelocidadeMedia, 0), Num(rota.Litros, 2),
			Dinheiro(rota.CustoCombustivel), Num(rota.Minutos, 0), Num(rota.CO2Kg, 2))
		for _, m := range CompararModais(rota) {
			fmt.Printf("  %-10s %s · %s min · %s kg CO2 — %s\n",
				m.Nome, Dinheiro(m.Custo), Num(m.Minutos, 0), Num(m.CO2Kg, 2), m.Nota)
		}
	case "manutencao":
		if len(args) < 2 {
			return fmt.Errorf("uso: ara545 manutencao <hodômetro-km>")
		}
		odo, err := strconv.ParseFloat(args[1], 64)
		if err != nil || odo < 0 {
			return fmt.Errorf("hodômetro inválido: %q", args[1])
		}
		fmt.Printf("Manutenções a partir de %s km (intervalos usuais de manual):\n", Num(odo, 0))
		for _, m := range Manutencao(odo, nil) {
			fmt.Printf("  %-32s a cada %s km → próximo aos %s km (faltam %s km)\n",
				m.Nome, Num(m.IntervaloKm, 0), Num(m.ProximoKm, 0), Num(m.FaltamKm, 0))
		}
	default:
		return fmt.Errorf("comando desconhecido %q (veja --help)", args[0])
	}
	return nil
}
