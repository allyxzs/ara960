package main

import (
	"fmt"
	"math"
	"sort"
)

// ARA 960 — Próteses Inteligentes (bancada de protético).
//
// Ajuste SIMULADO e rotulado: padrões de sinal fictícios (canais
// normalizados 0–1, como se viessem de eletrodos imaginários),
// calibração por centróides, classificação por vizinho mais próximo
// e um índice de conforto do encaixe calculado por fórmula aberta.
//
// NÃO é dispositivo médico: não lê sensor real, não controla prótese
// de verdade, não diagnostica, não prescreve e não substitui
// protético, médico ou terapeuta ocupacional.

const avisoSaude = "⚠ SIMULAÇÃO rotulada com sinais fictícios — NÃO é dispositivo médico: " +
	"não lê sensor, não controla prótese real, não diagnostica nem prescreve. " +
	"Para ajuste de verdade, procure um protético e a equipe de saúde que acompanha você."

type GestoEntrada struct {
	Nome               string      `json:"nome"`
	Rotulo             string      `json:"rotulo"`
	AmostrasCalibracao [][]float64 `json:"amostras_calibracao"`
}

type AmostraTeste struct {
	Esperado string    `json:"esperado"`
	Sinal    []float64 `json:"sinal"`
}

type Encaixe struct {
	PressoesKPa  []float64 `json:"pressoes_kpa"`
	TemperaturaC float64   `json:"temperatura_c"`
	UmidadePct   float64   `json:"umidade_pct"`
	HorasUso     float64   `json:"horas_uso"`
	FolgaMM      float64   `json:"folga_mm"`
}

type Entrada struct {
	Gestos        []GestoEntrada `json:"gestos"`
	AmostrasTeste []AmostraTeste `json:"amostras_teste"`
	Encaixe       Encaixe        `json:"encaixe"`
}

type Centroide struct {
	Gesto     string    `json:"gesto"`
	Rotulo    string    `json:"rotulo"`
	Amostras  int       `json:"amostras_calibracao"`
	Centroide []float64 `json:"centroide"`
	Dispersao float64   `json:"dispersao_media"`
	Separacao float64   `json:"separacao_do_vizinho_mais_proximo"`
	Vizinho   string    `json:"gesto_vizinho_mais_proximo"`
}

type Classificacao struct {
	Esperado     string  `json:"esperado"`
	Previsto     string  `json:"previsto"`
	Correto      bool    `json:"correto"`
	Distancia    float64 `json:"distancia_ao_centroide"`
	Margem       float64 `json:"margem_para_o_segundo"`
	ConfiancaPct float64 `json:"confianca_pct"`
	SegundoGesto string  `json:"segundo_gesto"`
}

type LinhaMatriz struct {
	Esperado  string         `json:"esperado"`
	Previstos map[string]int `json:"previstos"`
	Total     int            `json:"total"`
	Acertos   int            `json:"acertos"`
}

type Conforto struct {
	Indice       float64  `json:"indice_0_100"`
	Faixa        string   `json:"faixa"`
	PressaoMedia float64  `json:"pressao_media_kpa"`
	PressaoPico  float64  `json:"pressao_pico_kpa"`
	Penalidades  []string `json:"penalidades"`
	Observacoes  []string `json:"observacoes"`
}

type Resultado struct {
	Simulacao      bool            `json:"simulacao"`
	Aviso          string          `json:"aviso"`
	Canais         int             `json:"canais"`
	Centroides     []Centroide     `json:"centroides"`
	Classificacoes []Classificacao `json:"classificacoes"`
	Acertos        int             `json:"acertos"`
	TotalTeste     int             `json:"total_teste"`
	AcuraciaPct    float64         `json:"acuracia_pct"`
	MatrizConfusao []LinhaMatriz   `json:"matriz_confusao"`
	Conforto       Conforto        `json:"conforto_encaixe"`
	Recomendacoes  []string        `json:"recomendacoes_simuladas"`
}

func arred(v float64) float64 { return math.Round(v*1000) / 1000 }

func distancia(a, b []float64) float64 {
	soma := 0.0
	for i := range a {
		d := a[i] - b[i]
		soma += d * d
	}
	return math.Sqrt(soma)
}

func validarSinal(s []float64, canais int, onde string) error {
	if len(s) != canais {
		return fmt.Errorf("%s: sinal com %d canais, esperado %d", onde, len(s), canais)
	}
	for i, v := range s {
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v > 1 {
			return fmt.Errorf("%s: canal %d = %v fora de 0–1 (sinal normalizado fictício)", onde, i+1, v)
		}
	}
	return nil
}

// Calibrar calcula centróides por gesto, classifica as amostras de
// teste pelo centróide mais próximo e estima o conforto do encaixe.
func Calibrar(e Entrada) (Resultado, error) {
	if len(e.Gestos) < 2 {
		return Resultado{}, fmt.Errorf("preciso de pelo menos 2 gestos para calibrar (recebi %d)", len(e.Gestos))
	}
	if len(e.AmostrasTeste) == 0 {
		return Resultado{}, fmt.Errorf("preciso de pelo menos 1 amostra de teste")
	}
	canais := 0
	nomes := map[string]bool{}
	centroides := []Centroide{}
	porNome := map[string][]float64{}
	for _, g := range e.Gestos {
		if g.Nome == "" {
			return Resultado{}, fmt.Errorf("gesto sem nome")
		}
		if nomes[g.Nome] {
			return Resultado{}, fmt.Errorf("gesto duplicado: %s", g.Nome)
		}
		nomes[g.Nome] = true
		if len(g.AmostrasCalibracao) < 2 {
			return Resultado{}, fmt.Errorf("gesto %s: preciso de pelo menos 2 amostras de calibração", g.Nome)
		}
		if canais == 0 {
			canais = len(g.AmostrasCalibracao[0])
			if canais < 2 || canais > 8 {
				return Resultado{}, fmt.Errorf("canais de sinal: %d (esperado 2–8)", canais)
			}
		}
		centro := make([]float64, canais)
		for i, s := range g.AmostrasCalibracao {
			if err := validarSinal(s, canais, fmt.Sprintf("gesto %s amostra %d", g.Nome, i+1)); err != nil {
				return Resultado{}, err
			}
			for c, v := range s {
				centro[c] += v / float64(len(g.AmostrasCalibracao))
			}
		}
		disp := 0.0
		for _, s := range g.AmostrasCalibracao {
			disp += distancia(s, centro) / float64(len(g.AmostrasCalibracao))
		}
		rotulo := g.Rotulo
		if rotulo == "" {
			rotulo = g.Nome
		}
		arredCentro := make([]float64, canais)
		for i, v := range centro {
			arredCentro[i] = arred(v)
		}
		centroides = append(centroides, Centroide{
			Gesto: g.Nome, Rotulo: rotulo, Amostras: len(g.AmostrasCalibracao),
			Centroide: arredCentro, Dispersao: arred(disp),
		})
		porNome[g.Nome] = centro
	}
	// Separação: distância ao centróide vizinho mais próximo (gestos
	// perto demais confundem a classificação — a bancada avisa).
	for i := range centroides {
		melhor := math.Inf(1)
		vizinho := ""
		for j := range centroides {
			if i == j {
				continue
			}
			d := distancia(porNome[centroides[i].Gesto], porNome[centroides[j].Gesto])
			if d < melhor {
				melhor, vizinho = d, centroides[j].Gesto
			}
		}
		centroides[i].Separacao = arred(melhor)
		centroides[i].Vizinho = vizinho
	}

	ordem := []string{}
	for _, g := range e.Gestos {
		ordem = append(ordem, g.Nome)
	}
	linhas := map[string]*LinhaMatriz{}
	for _, n := range ordem {
		linhas[n] = &LinhaMatriz{Esperado: n, Previstos: map[string]int{}}
		for _, m := range ordem {
			linhas[n].Previstos[m] = 0
		}
	}
	classificacoes := []Classificacao{}
	acertos := 0
	for i, t := range e.AmostrasTeste {
		if !nomes[t.Esperado] {
			return Resultado{}, fmt.Errorf("amostra de teste %d: gesto esperado desconhecido %q", i+1, t.Esperado)
		}
		if err := validarSinal(t.Sinal, canais, fmt.Sprintf("amostra de teste %d", i+1)); err != nil {
			return Resultado{}, err
		}
		type cand struct {
			nome string
			d    float64
		}
		cands := []cand{}
		for _, n := range ordem {
			cands = append(cands, cand{n, distancia(t.Sinal, porNome[n])})
		}
		sort.Slice(cands, func(a, b int) bool {
			if cands[a].d != cands[b].d {
				return cands[a].d < cands[b].d
			}
			return cands[a].nome < cands[b].nome
		})
		d1, d2 := cands[0].d, cands[1].d
		confianca := 100.0
		if d1+d2 > 0 {
			confianca = d2 / (d1 + d2) * 100
		}
		correto := cands[0].nome == t.Esperado
		if correto {
			acertos++
		}
		classificacoes = append(classificacoes, Classificacao{
			Esperado: t.Esperado, Previsto: cands[0].nome, Correto: correto,
			Distancia: arred(d1), Margem: arred(d2 - d1),
			ConfiancaPct: math.Round(confianca*10) / 10, SegundoGesto: cands[1].nome,
		})
		linhas[t.Esperado].Previstos[cands[0].nome]++
		linhas[t.Esperado].Total++
		if correto {
			linhas[t.Esperado].Acertos++
		}
	}
	matriz := []LinhaMatriz{}
	for _, n := range ordem {
		matriz = append(matriz, *linhas[n])
	}

	conforto, err := indiceConforto(e.Encaixe)
	if err != nil {
		return Resultado{}, err
	}
	acuracia := math.Round(float64(acertos)/float64(len(e.AmostrasTeste))*1000) / 10

	recs := []string{}
	for _, c := range centroides {
		if c.Separacao < 0.35 {
			recs = append(recs, fmt.Sprintf("gestos %s e %s estão perto demais no espaço de sinal (separação %.3f): na simulação, vale recalibrar com amostras mais distintas", c.Gesto, c.Vizinho, c.Separacao))
		}
		if c.Dispersao > 0.18 {
			recs = append(recs, fmt.Sprintf("gesto %s com dispersão alta (%.3f): na simulação, amostras de calibração mais consistentes ajudariam", c.Gesto, c.Dispersao))
		}
	}
	if acuracia < 90 {
		recs = append(recs, "acurácia da simulação abaixo de 90%: revisar a matriz de confusão e recalibrar os gestos confundidos (na bancada fictícia)")
	}
	if conforto.Indice < 85 {
		recs = append(recs, "índice de conforto simulado abaixo de 85: numa prótese de verdade, isso é conversa para o protético — não ajuste nada por conta própria a partir desta simulação")
	}
	if len(recs) == 0 {
		recs = append(recs, "na simulação, calibração e encaixe estão dentro das faixas da bancada; numa prótese real, quem confirma é o protético")
	}

	return Resultado{
		Simulacao: true, Aviso: avisoSaude, Canais: canais,
		Centroides: centroides, Classificacoes: classificacoes,
		Acertos: acertos, TotalTeste: len(e.AmostrasTeste), AcuraciaPct: acuracia,
		MatrizConfusao: matriz, Conforto: conforto, Recomendacoes: recs,
	}, nil
}

// indiceConforto: 100 menos penalidades abertas e documentadas.
// Pressão média fora de 20–45 kPa, pico acima de 70 kPa, temperatura
// acima de 36 °C, umidade acima de 70%, uso acima de 10 h e folga
// fora de 0,5–3,0 mm tiram pontos. É régua de bancada fictícia,
// não critério clínico.
func indiceConforto(enc Encaixe) (Conforto, error) {
	if len(enc.PressoesKPa) == 0 {
		return Conforto{}, fmt.Errorf("encaixe: informe ao menos 1 ponto de pressão (pressoes_kpa)")
	}
	media, pico := 0.0, 0.0
	for i, p := range enc.PressoesKPa {
		if p < 0 || p > 200 {
			return Conforto{}, fmt.Errorf("encaixe: pressão %d = %v kPa fora de 0–200", i+1, p)
		}
		media += p / float64(len(enc.PressoesKPa))
		if p > pico {
			pico = p
		}
	}
	if enc.TemperaturaC < 10 || enc.TemperaturaC > 45 {
		return Conforto{}, fmt.Errorf("encaixe: temperatura_c %v fora de 10–45", enc.TemperaturaC)
	}
	if enc.UmidadePct < 0 || enc.UmidadePct > 100 {
		return Conforto{}, fmt.Errorf("encaixe: umidade_pct %v fora de 0–100", enc.UmidadePct)
	}
	if enc.HorasUso < 0 || enc.HorasUso > 24 {
		return Conforto{}, fmt.Errorf("encaixe: horas_uso %v fora de 0–24", enc.HorasUso)
	}
	if enc.FolgaMM < 0 || enc.FolgaMM > 20 {
		return Conforto{}, fmt.Errorf("encaixe: folga_mm %v fora de 0–20", enc.FolgaMM)
	}

	indice := 100.0
	pen := []string{}
	obs := []string{}
	if media < 20 {
		indice -= (20 - media) * 0.8
		pen = append(pen, fmt.Sprintf("pressão média baixa (%.1f kPa < 20): encaixe frouxo na simulação", media))
	} else if media > 45 {
		indice -= (media - 45) * 0.8
		pen = append(pen, fmt.Sprintf("pressão média alta (%.1f kPa > 45) na simulação", media))
	} else {
		obs = append(obs, fmt.Sprintf("pressão média %.1f kPa dentro da faixa da bancada (20–45)", media))
	}
	if pico > 70 {
		indice -= (pico - 70) * 0.5
		pen = append(pen, fmt.Sprintf("pico de pressão %.1f kPa acima de 70 num ponto do encaixe simulado", pico))
	} else {
		obs = append(obs, fmt.Sprintf("pico de pressão %.1f kPa sem estourar o teto da bancada (70)", pico))
	}
	if enc.TemperaturaC > 36 {
		indice -= (enc.TemperaturaC - 36) * 4
		pen = append(pen, fmt.Sprintf("temperatura %.1f °C acima de 36 na simulação", enc.TemperaturaC))
	}
	if enc.UmidadePct > 70 {
		indice -= (enc.UmidadePct - 70) * 0.3
		pen = append(pen, fmt.Sprintf("umidade %.0f%% acima de 70%% na simulação", enc.UmidadePct))
	}
	if enc.HorasUso > 10 {
		indice -= (enc.HorasUso - 10) * 2
		pen = append(pen, fmt.Sprintf("%.1f h de uso acima das 10 h da régua fictícia", enc.HorasUso))
	}
	if enc.FolgaMM < 0.5 {
		indice -= (0.5 - enc.FolgaMM) * 12
		pen = append(pen, fmt.Sprintf("folga %.2f mm apertada demais na simulação (< 0,5)", enc.FolgaMM))
	} else if enc.FolgaMM > 3 {
		indice -= (enc.FolgaMM - 3) * 4
		pen = append(pen, fmt.Sprintf("folga %.2f mm folgada demais na simulação (> 3,0)", enc.FolgaMM))
	} else {
		obs = append(obs, fmt.Sprintf("folga %.2f mm dentro da faixa da bancada (0,5–3,0)", enc.FolgaMM))
	}
	if indice < 0 {
		indice = 0
	}
	indice = math.Round(indice*10) / 10
	faixa := "confortável (na simulação)"
	switch {
	case indice < 50:
		faixa = "desconfortável (na simulação)"
	case indice < 70:
		faixa = "atenção (na simulação)"
	case indice < 85:
		faixa = "aceitável (na simulação)"
	}
	if len(pen) == 0 {
		pen = append(pen, "nenhuma penalidade na régua da bancada")
	}
	return Conforto{
		Indice: indice, Faixa: faixa,
		PressaoMedia: math.Round(media*10) / 10, PressaoPico: pico,
		Penalidades: pen, Observacoes: obs,
	}, nil
}
