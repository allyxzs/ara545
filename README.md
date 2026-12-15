# ARA 545 · Mobilidade

![Demo do painel](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo do ARA 545">

**Seu carro, seu transporte e suas rotas — as contas na sua máquina, sem GPS e sem nuvem.**

Agente de domínio local e privado da família ARA: diário de abastecimentos com consumo real tanque-a-tanque, manutenção projetada pelo hodômetro, custo de rota e comparação honesta de modais. Nada de trânsito ao vivo, mapa ou integração externa: só os seus números, calculados com a biblioteca padrão do Go.

![Print do painel](assets/print.png)

## O que faz

- **Diário de abastecimentos (CSV)** — consumo km/L de cada trecho tanque-a-tanque, custo por km, gasto total e ritmo em km/dia.
- **Manutenção pelo hodômetro** — óleo, rodízio, filtros, freios, velas, correia e pneus com intervalos usuais de manual, ordenados pelo que vence primeiro.
- **Rota** — litros, custo de combustível, tempo pela velocidade média e CO₂ de combustão (gasolina 2,31 kg/L, etanol 1,51 kg/L, diesel 2,68 kg/L).
- **Comparação de modais** — carro × ônibus × metrô × bicicleta × a pé com premissas fixas e explícitas (tarifas de exemplo de R$ 5,00/R$ 5,20, velocidades médias documentadas). Confira os valores da sua cidade: são exemplos editáveis no código, não dados ao vivo.
- **Painel web** — velocímetro com ponteiro, hodômetro de dígitos e luzes de manutenção, com controles que recalculam pela API local.

## Exemplo real (demo determinística)

Com o diário de [`exemplo/diario.csv`](exemplo/diario.csv) (6 abastecimentos, 2026-09-05 a 2026-12-12):

```text
Total: 1990 km, 168,5 L, R$ 995,96
Consumo médio: 11,81 km/L · custo médio: R$ 0,50/km · ritmo: 20,3 km/dia
Rota de 24 km a 11,81 km/L, gasolina a R$ 5,99/L, média de 36 km/h:
  2,03 L, R$ 12,17 de combustível, 40 min, 4,69 kg de CO2 (combustão)
  Ônibus R$ 5,00 · 65 min · 0,98 kg CO2 — tarifa fixa de exemplo
Óleo e filtro: próximo aos 60000 km (faltam 9810 km)
```

![Custo por km por trecho](assets/grafico.svg)

O gráfico acima é gerado pelo próprio agente (`./bin/ara545 grafico`), byte a byte determinístico.

## Como rodar

Requer Go 1.22+. Sem dependências externas.

```sh
./bin/ara545 demo                                   # demo offline com o exemplo
./bin/ara545 analisar exemplo/diario.csv            # seu diário (edite o CSV)
./bin/ara545 rota 24 11.81 5.99 36 gasolina         # km, km/L, R$/L, km/h, combustível
./bin/ara545 manutencao 50190                       # próximas manutenções
./bin/ara545 grafico assets/grafico.svg             # regenera o gráfico
./bin/ara545 serve                                  # painel em http://127.0.0.1:5450
```

Formato do diário (tanque cheio a tanque cheio):

```csv
data,odometro_km,litros,preco_litro,combustivel
2026-09-05,48200,38.5,5.89,gasolina
2026-09-26,48612,34.2,5.99,gasolina
```

## Interface web e API

`serve` sobe só em `127.0.0.1:5450` (localhost):

- `GET /` — painel do carro (velocímetro, hodômetro, luzes, controles de rota)
- `GET /api/health` — `{"ok":true,"agente":"ara545",...}`
- `GET /api/demo` — resumo, manutenção, rota e modais do exemplo em JSON
- `POST /api/rota` — `{"distancia_km":24,"consumo_km_l":11.81,"preco_litro":5.99,"velocidade_media_kmh":36,"combustivel":"gasolina"}`

## Testes

```sh
make test    # go vet + go test (núcleo, CSV, rota, manutenção, servidor)
make check   # testes + gráfico byte a byte + demo
```

## Privacidade e limites

100% local: nenhum dado sai da máquina, sem contas, sem telemetria, sem rede externa. Os intervalos de manutenção são os usuais de manual — vale o manual do seu carro. Custo de rota conta só combustível (sem estacionamento, desgaste ou seguro), e as tarifas de ônibus/metrô são premissas de exemplo.

## Licença

MIT — veja [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
