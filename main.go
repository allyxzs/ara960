package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

const versao = "1.0.0"

const ajuda = `ARA 960 — Próteses Inteligentes (bancada de protético)
Membros artificiais que "aprendem" com o corpo — em simulação
rotulada: sinais fictícios, calibração por centróides, gestos,
matriz de confusão e índice de conforto do encaixe.

⚠ NÃO é dispositivo médico: não lê sensor, não controla prótese
real, não diagnostica nem prescreve. Ajuste de verdade é com
protético e equipe de saúde.

Uso:
  ./bin/ara960 demo                    bancada fictícia (5 gestos, 15 testes)
  ./bin/ara960 calibrar arquivo.json   calibra/classifica o arquivo (JSON)
  ./bin/ara960 grafico [arquivo]       mapa de calor SVG (padrão: stdout)
  ./bin/ara960 serve [--porta N]       bancada web em 127.0.0.1:9600
  ./bin/ara960 --version               versão
  ./bin/ara960 --help                  esta ajuda

Formato (veja exemplo/calibracao.json):
  {"gestos":[{"nome":"pinca","rotulo":"Pinça",
              "amostras_calibracao":[[0.82,0.74,0.28,0.22], ...]}],
   "amostras_teste":[{"esperado":"pinca","sinal":[0.85,0.71,0.30,0.20]}],
   "encaixe":{"pressoes_kpa":[32,38,41],"temperatura_c":34.8,
              "umidade_pct":58,"horas_uso":7.5,"folga_mm":1.4}}
Sinais são fictícios e normalizados 0–1 por canal.
`

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func executar(args []string) error {
	if len(args) == 0 {
		fmt.Print(ajuda)
		return nil
	}
	switch args[0] {
	case "--version", "-version", "version":
		fmt.Println("ara960", versao)
		return nil
	case "--help", "-h", "help", "ajuda":
		fmt.Print(ajuda)
		return nil
	case "demo":
		return rodarDemo()
	case "calibrar":
		if len(args) < 2 {
			return fmt.Errorf("uso: calibrar arquivo.json")
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			return err
		}
		var entrada Entrada
		if err := json.Unmarshal(dados, &entrada); err != nil {
			return fmt.Errorf("JSON inválido em %s: %w", args[1], err)
		}
		resultado, err := Calibrar(entrada)
		if err != nil {
			return err
		}
		imprimirResultado(resultado)
		return nil
	case "grafico":
		svg := GraficoSVG()
		if len(args) >= 2 {
			return os.WriteFile(args[1], []byte(svg), 0o644)
		}
		fmt.Print(svg)
		return nil
	case "serve":
		porta := portaPadrao
		for i := 1; i < len(args); i++ {
			if args[i] == "--porta" && i+1 < len(args) {
				p, err := strconv.Atoi(args[i+1])
				if err != nil {
					return fmt.Errorf("porta inválida: %s", args[i+1])
				}
				porta = p
				i++
			} else {
				return fmt.Errorf("argumento desconhecido: %s", args[i])
			}
		}
		return servir(porta)
	default:
		return fmt.Errorf("comando desconhecido: %s (tente --help)", args[0])
	}
}
