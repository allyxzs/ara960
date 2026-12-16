package main

import (
	"fmt"
	"strings"
)

// GraficoSVG: mapa de calor dos centróides (gesto × canal) com a
// acurácia por gesto e o manômetro de conforto. Determinístico.
func GraficoSVG() string {
	r, err := Calibrar(EntradaDemo())
	if err != nil {
		panic(err)
	}
	const largura, margemEsq, topo, celula, alturaLinha = 820, 150, 96, 92, 46
	altura := topo + len(r.Centroides)*alturaLinha + 120
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", largura, altura, largura, altura)
	b.WriteString(`<rect width="100%" height="100%" fill="#2b1d12"/>` + "\n")
	fmt.Fprintf(&b, `<text x="24" y="36" font-family="Georgia,serif" font-size="21" fill="#f3e2c2">ARA 960 · Centróides da calibração simulada</text>`+"\n")
	fmt.Fprintf(&b, `<text x="24" y="58" font-family="monospace" font-size="12" fill="#cbb491">sinais fictícios 0–1 por canal · acurácia %.1f%% (%d/%d) · não é dispositivo médico</text>`+"\n",
		r.AcuraciaPct, r.Acertos, r.TotalTeste)
	for c := 0; c < r.Canais; c++ {
		x := margemEsq + c*celula
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="12" fill="#cbb491" text-anchor="middle">canal %d</text>`+"\n", x+celula/2, topo-12, c+1)
	}
	fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="12" fill="#cbb491">acertos</text>`+"\n", margemEsq+r.Canais*celula+22, topo-12)
	for i, centro := range r.Centroides {
		y := topo + i*alturaLinha
		fmt.Fprintf(&b, `<text x="24" y="%d" font-family="Georgia,serif" font-size="15" fill="#f3e2c2">%s</text>`+"\n", y+28, centro.Rotulo)
		for c, v := range centro.Centroide {
			x := margemEsq + c*celula
			// latão escuro (0) → cobre claro (1)
			vermelho := int(58 + v*190)
			verde := int(38 + v*120)
			azul := int(24 + v*40)
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" rx="5" fill="rgb(%d,%d,%d)" stroke="#17100a"/>`+"\n",
				x+2, y+2, celula-4, alturaLinha-4, vermelho, verde, azul)
			corTexto := "#f3e2c2"
			if v > 0.55 {
				corTexto = "#2b1d12"
			}
			fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="13" fill="%s" text-anchor="middle">%.2f</text>`+"\n",
				x+celula/2, y+29, corTexto, v)
		}
		linha := r.MatrizConfusao[i]
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="13" fill="#f3e2c2">%d/%d</text>`+"\n",
			margemEsq+r.Canais*celula+22, y+29, linha.Acertos, linha.Total)
	}
	// Manômetro de conforto: barra com agulha no índice.
	yBarra := topo + len(r.Centroides)*alturaLinha + 34
	fmt.Fprintf(&b, `<text x="24" y="%d" font-family="Georgia,serif" font-size="15" fill="#f3e2c2">Conforto do encaixe (simulado)</text>`+"\n", yBarra+4)
	x0, x1 := margemEsq, largura-40
	fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="18" rx="9" fill="#17100a" stroke="#8a6a3f"/>`+"\n", x0, yBarra-14, x1-x0)
	larguraCheia := int(float64(x1-x0) * r.Conforto.Indice / 100)
	fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="18" rx="9" fill="#b5762f"/>`+"\n", x0, yBarra-14, larguraCheia)
	fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="12" fill="#f3e2c2">%.1f/100 · %s</text>`+"\n",
		x0+10, yBarra, r.Conforto.Indice, r.Conforto.Faixa)
	fmt.Fprintf(&b, `<text x="24" y="%d" font-family="monospace" font-size="11" fill="#a98d63">calibração por centróides sobre dados fictícios · ajuste real é com protético e equipe de saúde</text>`+"\n", altura-16)
	b.WriteString("</svg>\n")
	return b.String()
}
