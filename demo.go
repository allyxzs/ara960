package main

import "fmt"

// EntradaDemo: bancada fictícia fixa — 5 gestos, 4 canais de sinal
// imaginários, 4 amostras de calibração e 3 de teste por gesto
// (uma amostra de "apontar" é ambígua de propósito e cai em "pinça",
// para a matriz de confusão mostrar um erro de verdade).
func EntradaDemo() Entrada {
	prototipos := []struct {
		nome, rotulo string
		centro       []float64
	}{
		{"repouso", "Repouso", []float64{0.10, 0.12, 0.09, 0.11}},
		{"pinca", "Pinça", []float64{0.82, 0.74, 0.28, 0.22}},
		{"gancho", "Gancho", []float64{0.78, 0.80, 0.72, 0.66}},
		{"apontar", "Apontar", []float64{0.30, 0.85, 0.25, 0.20}},
		{"aberta", "Mão aberta", []float64{0.45, 0.40, 0.85, 0.88}},
	}
	desviosCal := [][]float64{
		{0.03, -0.02, 0.01, 0.02},
		{-0.04, 0.03, -0.02, -0.01},
		{0.01, 0.04, 0.03, -0.03},
		{-0.02, -0.03, -0.01, 0.04},
	}
	desviosTeste := [][]float64{
		{0.05, -0.03, 0.02, -0.02},
		{-0.05, 0.02, -0.03, 0.03},
		{0.02, 0.05, -0.04, 0.01},
	}
	aplicar := func(centro, desvio []float64) []float64 {
		s := make([]float64, len(centro))
		for i := range centro {
			v := centro[i] + desvio[i]
			if v < 0 {
				v = 0
			}
			if v > 1 {
				v = 1
			}
			s[i] = arred(v)
		}
		return s
	}
	e := Entrada{Encaixe: Encaixe{
		PressoesKPa:  []float64{32, 38, 41, 29, 82, 35},
		TemperaturaC: 37.0, UmidadePct: 76, HorasUso: 11.5, FolgaMM: 3.6,
	}}
	for _, p := range prototipos {
		g := GestoEntrada{Nome: p.nome, Rotulo: p.rotulo}
		for _, d := range desviosCal {
			g.AmostrasCalibracao = append(g.AmostrasCalibracao, aplicar(p.centro, d))
		}
		e.Gestos = append(e.Gestos, g)
		for _, d := range desviosTeste {
			e.AmostrasTeste = append(e.AmostrasTeste, AmostraTeste{Esperado: p.nome, Sinal: aplicar(p.centro, d)})
		}
	}
	// Amostra ambígua plantada: "apontar" com o canal 1 alto demais,
	// mais perto do centróide da pinça. É o erro que a matriz mostra.
	for i := range e.AmostrasTeste {
		if e.AmostrasTeste[i].Esperado == "apontar" {
			e.AmostrasTeste[i].Sinal = []float64{0.70, 0.80, 0.30, 0.24}
			break
		}
	}
	return e
}

func imprimirResultado(r Resultado) {
	fmt.Println("ARA 960 — Próteses Inteligentes (bancada de protético)")
	fmt.Println(avisoSaude)
	fmt.Println()
	fmt.Printf("Calibração simulada: %d gestos, %d canais de sinal fictícios\n", len(r.Centroides), r.Canais)
	for _, c := range r.Centroides {
		fmt.Printf("  %-8s centroide %v dispersao %.3f vizinho %s (separacao %.3f)\n",
			c.Gesto, c.Centroide, c.Dispersao, c.Vizinho, c.Separacao)
	}
	fmt.Println()
	fmt.Printf("Classificação das amostras de teste: %d/%d acertos (acuracia %.1f%%)\n",
		r.Acertos, r.TotalTeste, r.AcuraciaPct)
	for _, l := range r.MatrizConfusao {
		fmt.Printf("  esperado %-8s %d/%d previstos %v\n", l.Esperado, l.Acertos, l.Total, l.Previstos)
	}
	for _, cl := range r.Classificacoes {
		if !cl.Correto {
			fmt.Printf("  erro: esperado %s, previsto %s (distancia %.3f, margem %.3f, confianca %.1f%%)\n",
				cl.Esperado, cl.Previsto, cl.Distancia, cl.Margem, cl.ConfiancaPct)
		}
	}
	fmt.Println()
	fmt.Printf("Conforto do encaixe (simulado): indice %.1f/100 — %s\n", r.Conforto.Indice, r.Conforto.Faixa)
	fmt.Printf("  pressao media %.1f kPa, pico %.1f kPa\n", r.Conforto.PressaoMedia, r.Conforto.PressaoPico)
	for _, p := range r.Conforto.Penalidades {
		fmt.Println("  penalidade:", p)
	}
	for _, rec := range r.Recomendacoes {
		fmt.Println("  recomendacao simulada:", rec)
	}
}

func rodarDemo() error {
	r, err := Calibrar(EntradaDemo())
	if err != nil {
		return err
	}
	imprimirResultado(r)
	return nil
}
