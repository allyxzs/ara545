package main

import (
	"fmt"
	"strings"
)

// GraficoSVG desenha o custo por km de cada trecho (determinístico).
func GraficoSVG(res Resumo) string {
	const largura, altura = 820, 360
	const margemE, margemB, topo = 70, 46, 54
	areaW := largura - margemE - 30
	areaH := altura - topo - margemB
	maximo := 0.0
	for _, t := range res.Trechos {
		if t.CustoPorKm > maximo {
			maximo = t.CustoPorKm
		}
	}
	if maximo == 0 {
		maximo = 1
	}
	maximo *= 1.15
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", largura, altura, largura, altura)
	b.WriteString(`<rect width="100%" height="100%" fill="#101418"/>` + "\n")
	fmt.Fprintf(&b, `<text x="%d" y="32" font-family="monospace" font-size="19" fill="#f5c542">ARA 545 · custo por km por trecho (R$/km)</text>`+"\n", margemE)
	// grade horizontal
	for i := 0; i <= 4; i++ {
		v := maximo * float64(i) / 4
		y := float64(topo+areaH) - float64(areaH)*float64(i)/4
		fmt.Fprintf(&b, `<line x1="%d" y1="%.1f" x2="%d" y2="%.1f" stroke="#2a3138"/>`+"\n", margemE, y, margemE+areaW, y)
		fmt.Fprintf(&b, `<text x="%d" y="%.1f" font-family="monospace" font-size="12" fill="#9fb0bd" text-anchor="end">%s</text>`+"\n", margemE-8, y+4, Num(v, 2))
	}
	n := len(res.Trechos)
	passo := float64(areaW) / float64(n)
	largBarra := passo * 0.55
	for i, t := range res.Trechos {
		h := float64(areaH) * t.CustoPorKm / maximo
		x := float64(margemE) + passo*float64(i) + (passo-largBarra)/2
		y := float64(topo+areaH) - h
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="4" fill="#f5c542"/>`+"\n", x, y, largBarra, h)
		fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" font-family="monospace" font-size="13" fill="#e8eef2" text-anchor="middle">%s</text>`+"\n", x+largBarra/2, y-8, Num(t.CustoPorKm, 2))
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" font-family="monospace" font-size="12" fill="#9fb0bd" text-anchor="middle">%s</text>`+"\n", x+largBarra/2, topo+areaH+22, t.AteData[5:])
	}
	// linha da média
	yMedia := float64(topo+areaH) - float64(areaH)*res.CustoMedioKm/maximo
	fmt.Fprintf(&b, `<line x1="%d" y1="%.1f" x2="%d" y2="%.1f" stroke="#e4572e" stroke-width="2" stroke-dasharray="7 5"/>`+"\n", margemE, yMedia, margemE+areaW, yMedia)
	fmt.Fprintf(&b, `<text x="%d" y="%.1f" font-family="monospace" font-size="13" fill="#e4572e" text-anchor="end">média %s/km</text>`+"\n", margemE+areaW, yMedia-8, Dinheiro(res.CustoMedioKm))
	b.WriteString("</svg>\n")
	return b.String()
}
