package main

import (
	"math"
	"strings"
	"testing"
)

func TestDemoDeterministica(t *testing.T) {
	r1, err := Calibrar(EntradaDemo())
	if err != nil {
		t.Fatal(err)
	}
	r2, err := Calibrar(EntradaDemo())
	if err != nil {
		t.Fatal(err)
	}
	if r1.Acertos != r2.Acertos || r1.AcuraciaPct != r2.AcuraciaPct || r1.Conforto.Indice != r2.Conforto.Indice {
		t.Fatalf("demo não determinística: %+v vs %+v", r1.AcuraciaPct, r2.AcuraciaPct)
	}
	if len(r1.Centroides) != 5 || r1.Canais != 4 || r1.TotalTeste != 15 {
		t.Fatalf("demo inesperada: %d gestos, %d canais, %d testes", len(r1.Centroides), r1.Canais, r1.TotalTeste)
	}
	// 14/15: a amostra ambígua de "apontar" cai em "pinça" de propósito.
	if r1.Acertos != 14 || math.Abs(r1.AcuraciaPct-93.3) > 0.01 {
		t.Fatalf("acertos %d acurácia %.1f, esperado 14 e 93.3", r1.Acertos, r1.AcuraciaPct)
	}
	if !r1.Simulacao || !strings.Contains(r1.Aviso, "NÃO é dispositivo médico") {
		t.Fatalf("aviso de saúde ausente: %q", r1.Aviso)
	}
}

func TestCentroideEMatriz(t *testing.T) {
	r, err := Calibrar(EntradaDemo())
	if err != nil {
		t.Fatal(err)
	}
	// Centróide do repouso perto do protótipo (0.10, 0.12, 0.09, 0.11).
	rep := r.Centroides[0]
	if rep.Gesto != "repouso" {
		t.Fatalf("primeiro gesto %s", rep.Gesto)
	}
	esperado := []float64{0.10, 0.12, 0.09, 0.11}
	for i, v := range esperado {
		if math.Abs(rep.Centroide[i]-v) > 0.02 {
			t.Fatalf("centróide repouso canal %d = %.3f, esperado ~%.2f", i+1, rep.Centroide[i], v)
		}
	}
	for _, linha := range r.MatrizConfusao {
		if linha.Esperado == "apontar" {
			if linha.Previstos["pinca"] != 1 || linha.Acertos != 2 || linha.Total != 3 {
				t.Fatalf("matriz apontar: %+v", linha)
			}
		}
	}
	erros := 0
	for _, c := range r.Classificacoes {
		if !c.Correto {
			erros++
			if c.Esperado != "apontar" || c.Previsto != "pinca" {
				t.Fatalf("erro inesperado: %+v", c)
			}
			if c.ConfiancaPct <= 50 || c.Margem < 0 {
				t.Fatalf("confiança/margem estranhas: %+v", c)
			}
		}
	}
	if erros != 1 {
		t.Fatalf("erros %d, esperado 1", erros)
	}
}

func TestConfortoDemo(t *testing.T) {
	r, err := Calibrar(EntradaDemo())
	if err != nil {
		t.Fatal(err)
	}
	// 100 − 6 (pico 82) − 4 (37 °C) − 1,8 (umidade 76) − 3 (11,5 h) − 2,4 (folga 3,6) = 82,8
	if math.Abs(r.Conforto.Indice-82.8) > 0.01 {
		t.Fatalf("índice %.1f, esperado 82.8 (penalidades %v)", r.Conforto.Indice, r.Conforto.Penalidades)
	}
	if r.Conforto.PressaoPico != 82 || len(r.Conforto.Penalidades) != 5 {
		t.Fatalf("conforto inesperado: %+v", r.Conforto)
	}
	if !strings.Contains(r.Conforto.Faixa, "simulação") {
		t.Fatalf("faixa sem rótulo de simulação: %q", r.Conforto.Faixa)
	}
}

func TestConfortoIdealEPessimo(t *testing.T) {
	ideal, err := indiceConforto(Encaixe{PressoesKPa: []float64{30, 35}, TemperaturaC: 34, UmidadePct: 50, HorasUso: 6, FolgaMM: 1.5})
	if err != nil {
		t.Fatal(err)
	}
	if ideal.Indice != 100 {
		t.Fatalf("ideal %.1f", ideal.Indice)
	}
	pessimo, err := indiceConforto(Encaixe{PressoesKPa: []float64{120, 130}, TemperaturaC: 42, UmidadePct: 100, HorasUso: 24, FolgaMM: 12})
	if err != nil {
		t.Fatal(err)
	}
	if pessimo.Indice != 0 {
		t.Fatalf("péssimo deveria zerar, veio %.1f", pessimo.Indice)
	}
}

func TestValidacoes(t *testing.T) {
	base := EntradaDemo()
	casos := []struct {
		nome  string
		mutar func(*Entrada)
	}{
		{"um gesto só", func(e *Entrada) { e.Gestos = e.Gestos[:1] }},
		{"gesto duplicado", func(e *Entrada) { e.Gestos[1].Nome = e.Gestos[0].Nome }},
		{"pouca calibração", func(e *Entrada) { e.Gestos[0].AmostrasCalibracao = e.Gestos[0].AmostrasCalibracao[:1] }},
		{"sinal fora de 0-1", func(e *Entrada) { e.Gestos[0].AmostrasCalibracao[0][0] = 1.4 }},
		{"canais inconsistentes", func(e *Entrada) { e.AmostrasTeste[0].Sinal = []float64{0.1, 0.2} }},
		{"esperado desconhecido", func(e *Entrada) { e.AmostrasTeste[0].Esperado = "ok" }},
		{"sem teste", func(e *Entrada) { e.AmostrasTeste = nil }},
		{"sem pressão", func(e *Entrada) { e.Encaixe.PressoesKPa = nil }},
		{"umidade absurda", func(e *Entrada) { e.Encaixe.UmidadePct = 140 }},
	}
	for _, c := range casos {
		e := EntradaDemo()
		_ = base
		c.mutar(&e)
		if _, err := Calibrar(e); err == nil {
			t.Errorf("%s: esperado erro", c.nome)
		}
	}
}

func TestGraficoDeterministico(t *testing.T) {
	a, b := GraficoSVG(), GraficoSVG()
	if a != b {
		t.Fatal("grafico não determinístico")
	}
	for _, trecho := range []string{"ARA 960", "Pinça", "93.3%", "não é dispositivo médico", "82.8/100"} {
		if !strings.Contains(a, trecho) {
			t.Errorf("grafico sem %q", trecho)
		}
	}
}
