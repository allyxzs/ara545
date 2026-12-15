// ARA 545 Mobilidade — núcleo local: diário de abastecimentos, custo por km,
// manutenção por hodômetro e comparação de modais. Só stdlib, sem rede.
package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Abastecimento é uma linha do diário (tanque cheio a tanque cheio).
type Abastecimento struct {
	Data       string  `json:"data"`
	OdometroKm float64 `json:"odometro_km"`
	Litros     float64 `json:"litros"`
	PrecoLitro float64 `json:"preco_litro"`
	Combustivel string `json:"combustivel"`
}

// Trecho é o intervalo entre dois abastecimentos consecutivos.
type Trecho struct {
	DeData     string  `json:"de_data"`
	AteData    string  `json:"ate_data"`
	Km         float64 `json:"km"`
	Litros     float64 `json:"litros"`
	ConsumoKmL float64 `json:"consumo_km_l"`
	Custo      float64 `json:"custo"`
	CustoPorKm float64 `json:"custo_por_km"`
}

// Resumo agrega o diário inteiro.
type Resumo struct {
	Abastecimentos int      `json:"abastecimentos"`
	KmTotal        float64  `json:"km_total"`
	LitrosTotal    float64  `json:"litros_total"`
	GastoTotal     float64  `json:"gasto_total"`
	ConsumoMedio   float64  `json:"consumo_medio_km_l"`
	CustoMedioKm   float64  `json:"custo_medio_por_km"`
	KmPorDia       float64  `json:"km_por_dia"`
	OdometroAtual  float64  `json:"odometro_atual_km"`
	Trechos        []Trecho `json:"trechos"`
}

// LerDiario lê CSV com cabeçalho data,odometro_km,litros,preco_litro,combustivel.
// Linhas iniciadas por # e linhas vazias são ignoradas.
func LerDiario(r io.Reader) ([]Abastecimento, error) {
	bruto, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	var linhas []string
	for _, l := range strings.Split(string(bruto), "\n") {
		t := strings.TrimSpace(l)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		linhas = append(linhas, l)
	}
	if len(linhas) == 0 {
		return nil, fmt.Errorf("diário vazio")
	}
	leitor := csv.NewReader(strings.NewReader(strings.Join(linhas, "\n")))
	leitor.TrimLeadingSpace = true
	registros, err := leitor.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("CSV inválido: %w", err)
	}
	cab := registros[0]
	esperado := []string{"data", "odometro_km", "litros", "preco_litro", "combustivel"}
	if len(cab) != len(esperado) {
		return nil, fmt.Errorf("cabeçalho esperado: %s", strings.Join(esperado, ","))
	}
	for i, nome := range esperado {
		if strings.TrimSpace(strings.ToLower(cab[i])) != nome {
			return nil, fmt.Errorf("coluna %d: esperado %q, veio %q", i+1, nome, cab[i])
		}
	}
	var lista []Abastecimento
	for n, reg := range registros[1:] {
		if len(reg) != 5 {
			return nil, fmt.Errorf("linha %d: esperadas 5 colunas", n+2)
		}
		if _, err := time.Parse("2006-01-02", strings.TrimSpace(reg[0])); err != nil {
			return nil, fmt.Errorf("linha %d: data inválida %q (use AAAA-MM-DD)", n+2, reg[0])
		}
		num := func(s string) (float64, error) {
			return strconv.ParseFloat(strings.Replace(strings.TrimSpace(s), ",", ".", 1), 64)
		}
		odo, e1 := num(reg[1])
		lit, e2 := num(reg[2])
		pre, e3 := num(reg[3])
		if e1 != nil || e2 != nil || e3 != nil {
			return nil, fmt.Errorf("linha %d: número inválido", n+2)
		}
		if odo < 0 || lit <= 0 || pre < 0 {
			return nil, fmt.Errorf("linha %d: odômetro/litros/preço fora do intervalo válido", n+2)
		}
		lista = append(lista, Abastecimento{
			Data: strings.TrimSpace(reg[0]), OdometroKm: odo, Litros: lit,
			PrecoLitro: pre, Combustivel: strings.TrimSpace(reg[4]),
		})
	}
	if len(lista) < 2 {
		return nil, fmt.Errorf("são necessários ao menos 2 abastecimentos para medir consumo")
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].OdometroKm < lista[j].OdometroKm })
	for i := 1; i < len(lista); i++ {
		if lista[i].OdometroKm <= lista[i-1].OdometroKm {
			return nil, fmt.Errorf("odômetro não cresce entre %s e %s", lista[i-1].Data, lista[i].Data)
		}
	}
	return lista, nil
}

// Analisar calcula trechos tanque-a-tanque: os litros do abastecimento i
// repõem o que foi gasto no trecho anterior.
func Analisar(lista []Abastecimento) Resumo {
	res := Resumo{Abastecimentos: len(lista), OdometroAtual: lista[len(lista)-1].OdometroKm}
	for i := 1; i < len(lista); i++ {
		km := lista[i].OdometroKm - lista[i-1].OdometroKm
		lit := lista[i].Litros
		custo := lit * lista[i].PrecoLitro
		res.Trechos = append(res.Trechos, Trecho{
			DeData: lista[i-1].Data, AteData: lista[i].Data, Km: km, Litros: lit,
			ConsumoKmL: km / lit, Custo: custo, CustoPorKm: custo / km,
		})
		res.KmTotal += km
		res.LitrosTotal += lit
		res.GastoTotal += custo
	}
	if res.LitrosTotal > 0 {
		res.ConsumoMedio = res.KmTotal / res.LitrosTotal
	}
	if res.KmTotal > 0 {
		res.CustoMedioKm = res.GastoTotal / res.KmTotal
	}
	inicio, _ := time.Parse("2006-01-02", lista[0].Data)
	fim, _ := time.Parse("2006-01-02", lista[len(lista)-1].Data)
	if dias := fim.Sub(inicio).Hours() / 24; dias > 0 {
		res.KmPorDia = res.KmTotal / dias
	}
	return res
}

// ItemManutencao é um serviço periódico por quilometragem.
type ItemManutencao struct {
	Nome        string  `json:"nome"`
	IntervaloKm float64 `json:"intervalo_km"`
	UltimoKm    float64 `json:"ultimo_km"`
	ProximoKm   float64 `json:"proximo_km"`
	FaltamKm    float64 `json:"faltam_km"`
	Vencido     bool    `json:"vencido"`
}

// PlanoPadrao: intervalos usuais de manual (editáveis no código/exemplo).
var PlanoPadrao = []struct {
	Nome string
	Km   float64
}{
	{"Óleo e filtro", 10000},
	{"Rodízio de pneus", 10000},
	{"Filtro de ar", 20000},
	{"Pastilhas de freio (inspeção)", 20000},
	{"Velas de ignição", 40000},
	{"Correia dentada", 60000},
	{"Pneus (troca)", 50000},
}

// Manutencao projeta o próximo serviço assumindo o último feito no múltiplo
// anterior do intervalo (ou no km informado via ultimos, por nome).
func Manutencao(odometro float64, ultimos map[string]float64) []ItemManutencao {
	var itens []ItemManutencao
	for _, p := range PlanoPadrao {
		ultimo, ok := ultimos[p.Nome]
		if !ok {
			ultimo = math.Floor(odometro/p.Km) * p.Km
		}
		proximo := ultimo + p.Km
		itens = append(itens, ItemManutencao{
			Nome: p.Nome, IntervaloKm: p.Km, UltimoKm: ultimo,
			ProximoKm: proximo, FaltamKm: proximo - odometro,
			Vencido: proximo <= odometro,
		})
	}
	sort.Slice(itens, func(i, j int) bool { return itens[i].FaltamKm < itens[j].FaltamKm })
	return itens
}

// Rota estima custo e tempo de um trajeto de carro.
type Rota struct {
	DistanciaKm    float64 `json:"distancia_km"`
	ConsumoKmL     float64 `json:"consumo_km_l"`
	PrecoLitro     float64 `json:"preco_litro"`
	Litros         float64 `json:"litros"`
	CustoCombustivel float64 `json:"custo_combustivel"`
	CustoPorKm     float64 `json:"custo_por_km"`
	VelocidadeMedia float64 `json:"velocidade_media_kmh"`
	Minutos        float64 `json:"minutos"`
	CO2Kg          float64 `json:"co2_kg"`
	Combustivel    string  `json:"combustivel"`
}

// FatoresCO2KgPorLitro: emissão de combustão por litro (valores de referência
// públicos, ex. IPCC): gasolina 2,31 kg/L; etanol 1,51 kg/L (sem contar o
// ciclo da planta); diesel 2,68 kg/L.
var FatoresCO2KgPorLitro = map[string]float64{
	"gasolina": 2.31, "etanol": 1.51, "diesel": 2.68,
}

func CalcularRota(distanciaKm, consumoKmL, precoLitro, velocidadeMedia float64, combustivel string) (Rota, error) {
	if distanciaKm <= 0 || consumoKmL <= 0 || precoLitro < 0 {
		return Rota{}, fmt.Errorf("distância e consumo devem ser positivos; preço não pode ser negativo")
	}
	if velocidadeMedia <= 0 {
		velocidadeMedia = 40
	}
	comb := strings.ToLower(strings.TrimSpace(combustivel))
	if comb == "" {
		comb = "gasolina"
	}
	fator, ok := FatoresCO2KgPorLitro[comb]
	if !ok {
		return Rota{}, fmt.Errorf("combustível desconhecido %q (gasolina, etanol ou diesel)", combustivel)
	}
	litros := distanciaKm / consumoKmL
	custo := litros * precoLitro
	return Rota{
		DistanciaKm: distanciaKm, ConsumoKmL: consumoKmL, PrecoLitro: precoLitro,
		Litros: litros, CustoCombustivel: custo, CustoPorKm: custo / distanciaKm,
		VelocidadeMedia: velocidadeMedia, Minutos: distanciaKm / velocidadeMedia * 60,
		CO2Kg: litros * fator, Combustivel: comb,
	}, nil
}

// Modal é uma alternativa de transporte para o mesmo trajeto.
type Modal struct {
	Nome    string  `json:"nome"`
	Custo   float64 `json:"custo"`
	Minutos float64 `json:"minutos"`
	CO2Kg   float64 `json:"co2_kg"`
	Nota    string  `json:"nota"`
}

// CompararModais usa premissas explícitas e editáveis (sem dados ao vivo):
// ônibus R$ 5,00 fixos a 22 km/h; metrô R$ 5,20 a 32 km/h; bicicleta grátis a
// 15 km/h; a pé grátis a 5 km/h. CO2 por passageiro-km: ônibus 0,041 kg,
// metrô 0,035 kg (ordens de grandeza de referência).
func CompararModais(rota Rota) []Modal {
	d := rota.DistanciaKm
	return []Modal{
		{"Carro", rota.CustoCombustivel, rota.Minutos, rota.CO2Kg, "só combustível, sem estacionamento/desgaste"},
		{"Ônibus", 5.00, d / 22 * 60, d * 0.041, "tarifa fixa de exemplo, 22 km/h médios"},
		{"Metrô", 5.20, d / 32 * 60, d * 0.035, "tarifa fixa de exemplo, 32 km/h médios"},
		{"Bicicleta", 0, d / 15 * 60, 0, "15 km/h médios, sem custo direto"},
		{"A pé", 0, d / 5 * 60, 0, "5 km/h médios"},
	}
}

// Dinheiro formata em pt-BR: R$ 1.234,56
func Dinheiro(v float64) string {
	sinal := ""
	if v < 0 {
		sinal, v = "-", -v
	}
	inteiro := int64(math.Floor(v))
	cent := int64(math.Round((v - float64(inteiro)) * 100))
	if cent == 100 {
		inteiro, cent = inteiro+1, 0
	}
	digitos := strconv.FormatInt(inteiro, 10)
	var partes []string
	for len(digitos) > 3 {
		partes = append([]string{digitos[len(digitos)-3:]}, partes...)
		digitos = digitos[:len(digitos)-3]
	}
	partes = append([]string{digitos}, partes...)
	return fmt.Sprintf("%sR$ %s,%02d", sinal, strings.Join(partes, "."), cent)
}

// Num formata com vírgula decimal e casas fixas.
func Num(v float64, casas int) string {
	return strings.Replace(strconv.FormatFloat(v, 'f', casas, 64), ".", ",", 1)
}
