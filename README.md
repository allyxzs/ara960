<p align="center">
  <img src="assets/demo.gif" width="820" alt="Bancada de protético: a mão mecânica articulada muda de gesto (repouso, mão aberta, pinça, gancho, apontar) enquanto as barras dos canais fictícios acompanham">
</p>

<p align="center">
  <img src="assets/logo.svg" width="96" alt="Mão mecânica articulada de metal e cobre sobre o painel perfurado da bancada">
</p>

<h1 align="center">ARA 960 — Próteses Inteligentes</h1>

<p align="center"><em>A mão mecânica aprende os gestos na bancada — em simulação, com o protético por perto.</em></p>

<p align="center">
  <img src="assets/print.png" width="820" alt="Bancada de protético com a mão mecânica em pose de pinça, ferramentas penduradas e as barras dos quatro canais fictícios">
</p>

O **Próteses Inteligentes** é uma bancada de protético simulada para
entender como um membro artificial "aprenderia" com o corpo: padrões
de sinal fictícios (canais normalizados 0–1, como se viessem de
eletrodos imaginários) são **calibrados por gesto** (centróide de cada
gesto), amostras novas são **classificadas pelo centróide mais
próximo** com margem e confiança, a **matriz de confusão** mostra onde
o ajuste erra, e um **índice de conforto do encaixe** resume pressão,
temperatura, umidade, horas de uso e folga numa régua aberta. Tudo
**100% na sua máquina**, em Go só com a biblioteca padrão: sem rede,
sem nuvem, sem conta, sem telemetria.

> **⚠ Ressalva de saúde, explícita:** isto é uma **simulação rotulada
> com dados fictícios — NÃO é dispositivo médico**. Não lê sensor de
> verdade, não controla prótese real, **não diagnostica, não prescreve
> e não substitui protético, médico ou terapeuta ocupacional**. As
> faixas e penalidades são uma régua de bancada inventada para ensinar
> o conceito, não critério clínico. Para ajuste de prótese de verdade,
> procure um protético e a equipe de saúde que acompanha você — e não
> ajuste nada por conta própria a partir desta simulação.

É o agente **960** da família ARA (9xx — Inteligência & Pesquisa).

## A demonstração

`./bin/ara960 demo` calibra uma bancada fictícia fixa — 5 gestos
(repouso, pinça, gancho, apontar, mão aberta), 4 canais, 4 amostras de
calibração e 3 de teste por gesto — sempre com os mesmos valores, em
qualquer máquina ou clone. Uma amostra de "apontar" é ambígua de
propósito e cai em "pinça", para a matriz mostrar um erro de verdade:

```
ARA 960 — Próteses Inteligentes (bancada de protético)
⚠ SIMULAÇÃO rotulada com sinais fictícios — NÃO é dispositivo médico: ...

Calibração simulada: 5 gestos, 4 canais de sinal fictícios
  repouso  centroide [0.095 0.125 0.093 0.115] dispersao 0.052 vizinho apontar (separacao 0.779)
  pinca    centroide [0.815 0.745 0.283 0.225] dispersao 0.052 vizinho apontar (separacao 0.533)
  gancho   centroide [0.775 0.805 0.722 0.665] dispersao 0.052 vizinho aberta (separacao 0.578)
  apontar  centroide [0.295 0.855 0.253 0.205] dispersao 0.052 vizinho pinca (separacao 0.533)
  aberta   centroide [0.445 0.405 0.852 0.885] dispersao 0.052 vizinho gancho (separacao 0.578)

Classificação das amostras de teste: 14/15 acertos (acuracia 93.3%)
  esperado apontar  2/3 previstos map[aberta:0 apontar:2 gancho:0 pinca:1 repouso:0]
  erro: esperado apontar, previsto pinca (distancia 0.130, margem 0.283, confianca 76.1%)

Conforto do encaixe (simulado): indice 82.8/100 — aceitável (na simulação)
  pressao media 42.8 kPa, pico 82.0 kPa
  penalidade: pico de pressão 82.0 kPa acima de 70 num ponto do encaixe simulado
  ...
```

## O gráfico

`./bin/ara960 grafico assets/grafico.svg` desenha o mapa de calor dos
centróides (gesto × canal), os acertos por gesto e o manômetro de
conforto — gerado pelo próprio código, byte a byte determinístico:

<p align="center">
  <img src="assets/grafico.svg" width="820" alt="Mapa de calor dos centróides de cada gesto nos quatro canais, com acertos e barra de conforto">
</p>

## Como rodar

Requer Go 1.22+ (só biblioteca padrão, zero dependências).

```sh
./bin/ara960 demo                          # bancada fictícia da demonstração
./bin/ara960 calibrar exemplo/calibracao.json
./bin/ara960 grafico assets/grafico.svg    # mapa de calor SVG
./bin/ara960 serve                         # bancada web em 127.0.0.1:9600
./bin/ara960 --version
```

Na página web, a **mão mecânica articulada** sobre o painel perfurado
dobra os dedos conforme o gesto: clique num gesto ou arraste os
potenciômetros dos quatro canais fictícios e veja a classificação, a
matriz de confusão e o manômetro de conforto reagirem. Dá para colar
outro JSON de calibração e apertar a prensa.

### Formato de entrada

Veja `exemplo/calibracao.json`:

```json
{"gestos":[{"nome":"pinca","rotulo":"Pinça",
            "amostras_calibracao":[[0.85,0.72,0.29,0.24],[0.78,0.77,0.26,0.21]]}],
 "amostras_teste":[{"esperado":"pinca","sinal":[0.87,0.71,0.30,0.20]}],
 "encaixe":{"pressoes_kpa":[32,38,41,29,82,35],"temperatura_c":37.0,
            "umidade_pct":76,"horas_uso":11.5,"folga_mm":3.6}}
```

Sinais fictícios normalizados 0–1, 2–8 canais consistentes, pelo menos
2 gestos e 2 amostras de calibração por gesto.

### Como a bancada calcula

- **Centróide**: média das amostras de calibração de cada gesto;
  **dispersão** é a distância média das amostras ao centróide e
  **separação** é a distância ao gesto vizinho mais próximo (gestos
  perto demais confundem — a bancada avisa).
- **Classificação**: vizinho mais próximo (distância euclidiana);
  **margem** é a distância ao segundo colocado menos a do vencedor e
  **confiança** é `d2/(d1+d2)`.
- **Conforto**: 100 menos penalidades abertas — pressão média fora de
  20–45 kPa, pico acima de 70 kPa, temperatura acima de 36 °C, umidade
  acima de 70%, uso acima de 10 h e folga fora de 0,5–3,0 mm. Régua
  fictícia de ensino, não critério clínico.

## API local

Só em `127.0.0.1:9600`, sem rede externa:

| Rota | O que faz |
|---|---|
| `GET /` | bancada web (mão articulada, canais, matriz, manômetro) |
| `GET /api/health` | `{"ok":true,"agente":"ara960","porta":9600,...}` |
| `GET /api/demo` | resultado completo da bancada fictícia (JSON) |
| `POST /api/calibrar` | calibra/classifica o JSON enviado e devolve o resultado |

## Testes

```sh
make check   # go vet + testes + gráfico com diff + demo + exemplo
make assets  # regenera print.png e demo.gif a partir da demo real (PIL)
```

Os testes cobrem a demo determinística (14/15, 93,3%), centróides,
matriz de confusão, índice de conforto (82,8 na demo; 100 no ideal; 0
no péssimo), validações de entrada, gráfico determinístico e o
servidor (health/demo/POST/página).

## Privacidade

Local e privado por desenho: o servidor escuta só em `127.0.0.1`, não
há CDN, fonte externa, telemetria nem chamada de rede. Nenhum dado sai
da máquina — e os dados da demo são fictícios e fixos.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
