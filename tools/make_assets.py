#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) a partir da saída
REAL de `./bin/ara960 demo` — centróides, acurácia e índice de
conforto parseados na hora. Cena: bancada de protético com painel
perfurado, ferramentas e mão mecânica articulada mudando de gesto."""
import math
import re
import subprocess
import sys
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parent.parent
L, A = 820, 460
FD = "/usr/share/fonts/truetype/dejavu/"


def fonte(nome, tam):
    return ImageFont.truetype(FD + nome, tam)


SERIF_B = lambda t: fonte("DejaVuSerif-Bold.ttf", t)  # noqa: E731
SERIF_I = lambda t: fonte("DejaVuSerif.ttf", t)  # noqa: E731
MONO = lambda t: fonte("DejaVuSansMono.ttf", t)  # noqa: E731

FUNDO = (43, 29, 18)
CREME = (243, 226, 194)
LATÃO = (181, 118, 47)
COBRE = (209, 138, 69)
METAL = (183, 189, 196)
METAL_ESC = (60, 64, 70)
MADEIRA = (122, 82, 40)

# Ângulos [base, meio, ponta] por dedo (índice..mínimo) + polegar,
# os mesmos da página web.
POSES = {
    "repouso": ([[6, 10, 8], [6, 10, 8], [8, 12, 8], [10, 14, 10]], [18, 10]),
    "aberta": ([[-9, 0, 0], [-3, 0, 0], [4, 0, 0], [11, 2, 0]], [-30, 4]),
    "pinca": ([[38, 52, 30], [52, 68, 44], [58, 74, 48], [62, 78, 50]], [-38, 34]),
    "gancho": ([[58, 72, 46], [58, 74, 46], [60, 76, 48], [62, 78, 50]], [24, 18]),
    "apontar": ([[0, 2, 0], [62, 80, 52], [66, 84, 54], [70, 86, 56]], [30, 26]),
}
ROTULOS = {"repouso": "Repouso", "aberta": "Mão aberta", "pinca": "Pinça",
           "gancho": "Gancho", "apontar": "Apontar"}


def ler_demo():
    saida = subprocess.run([str(RAIZ / "bin" / "ara960"), "demo"],
                           capture_output=True, text=True, check=True, cwd=RAIZ).stdout
    centroides = {}
    for m in re.finditer(r"^\s+(\w+)\s+centroide \[([\d. ]+)\]", saida, re.M):
        centroides[m.group(1)] = [float(v) for v in m.group(2).split()]
    acuracia = re.search(r"acertos \(acuracia ([\d.]+)%\)", saida).group(1)
    acertos = re.search(r"teste: (\d+)/(\d+) acertos", saida)
    indice = re.search(r"indice ([\d.]+)/100", saida).group(1)
    if len(centroides) != 5:
        sys.exit(f"demo inesperada: {len(centroides)} centróides parseados")
    return centroides, acuracia, f"{acertos.group(1)}/{acertos.group(2)}", indice


def interpolar(p1, p2, k):
    dedos = [[a + (b - a) * k for a, b in zip(d1, d2)]
             for d1, d2 in zip(p1[0], p2[0])]
    polegar = [a + (b - a) * k for a, b in zip(p1[1], p2[1])]
    return dedos, polegar


def desenhar_dedo(d, base, angulos, comprimentos, larguras, giro=0):
    x, y = base
    acumulado = giro
    for ang, comp, larg in zip(angulos, comprimentos, larguras):
        acumulado += ang
        rad = math.radians(-90 + acumulado)
        nx, ny = x + comp * math.cos(rad), y + comp * math.sin(rad)
        cor = COBRE if larg == larguras[1] else METAL
        d.line([(x, y), (nx, ny)], fill=cor, width=int(larg))
        d.ellipse([x - larg / 2, y - larg / 2, x + larg / 2, y + larg / 2], fill=cor)
        d.ellipse([x - 4, y - 4, x + 4, y + 4], fill=METAL_ESC)
        x, y = nx, ny
    d.ellipse([x - 7, y - 7, x + 7, y + 7], fill=METAL)


def cena(centroides, acuracia, placar, indice, gesto="pinca", pose=None, sinal=None):
    img = Image.new("RGB", (L, A), FUNDO)
    d = ImageDraw.Draw(img, "RGBA")
    # painel perfurado
    for x in range(26, L - 10, 26):
        for y in range(24, A - 64, 26):
            d.ellipse([x - 2, y - 2, x + 2, y + 2], fill=(23, 14, 6))
    d.rectangle([8, 8, L - 8, A - 8], outline=LATÃO, width=3)
    d.text((32, 22), "ARA 960 · Bancada de Protético", font=SERIF_B(25), fill=CREME)
    d.text((32, 56), "Próteses Inteligentes — calibração simulada, sinais fictícios",
           font=SERIF_I(14), fill=(216, 189, 143))
    # ferramentas penduradas à direita
    d.line([(700, 96), (736, 140)], fill=LATÃO, width=7)          # chave
    d.ellipse([728, 84, 756, 112], outline=LATÃO, width=6)
    d.line([(640, 92), (640, 150)], fill=LATÃO, width=7)          # chave de fenda
    d.rectangle([630, 78, 650, 96], fill=COBRE)
    d.line([(768, 96), (752, 146)], fill=LATÃO, width=6)          # alicate
    d.line([(784, 96), (776, 146)], fill=LATÃO, width=6)
    d.ellipse([758, 140, 786, 158], outline=COBRE, width=5)
    # mão mecânica articulada
    dedos, polegar = pose if pose else POSES[gesto]
    bases = [(150, 268), (196, 262), (242, 262), (284, 270)]
    for i, base in enumerate(bases):
        encurta = 0.82 if i == 3 else 1.0
        desenhar_dedo(d, base, dedos[i],
                      [62 * encurta, 50 * encurta, 38 * encurta], [26, 22, 18])
    desenhar_dedo(d, (128, 330), polegar, [56, 44], [26, 21], giro=-38)
    d.rounded_rectangle([118, 258, 312, 376], 30, fill=(174, 180, 186),
                        outline=METAL_ESC, width=4)
    d.rounded_rectangle([142, 282, 288, 352], 14, outline=(91, 96, 102), width=3)
    d.ellipse([192, 298, 238, 344], fill=COBRE, outline=(94, 58, 23), width=4)
    d.ellipse([207, 313, 223, 329], fill=METAL_ESC)
    for px, py in [(136, 276), (294, 276), (136, 358), (294, 358)]:
        d.ellipse([px - 5, py - 5, px + 5, py + 5], fill=METAL_ESC)
    d.polygon([(150, 376), (282, 376), (296, 424), (136, 424)],
              fill=LATÃO, outline=(94, 58, 23), width=3)
    # etiqueta do gesto
    d.rounded_rectangle([118, 108, 312, 142], 8, fill=(23, 14, 6), outline=LATÃO, width=2)
    d.text((215, 125), ROTULOS[gesto].upper(), font=SERIF_B(17), fill=CREME, anchor="mm")
    # barras dos canais fictícios (centróide do gesto)
    valores = sinal if sinal is not None else centroides[gesto]
    d.text((380, 176), "canais fictícios do centróide", font=MONO(13), fill=(216, 189, 143))
    for c, v in enumerate(valores):
        y = 206 + c * 40
        d.text((380, y + 4), f"canal {c + 1}", font=MONO(13), fill=CREME)
        d.rounded_rectangle([462, y, 742, y + 20], 9, fill=(23, 14, 6), outline=(107, 68, 35), width=2)
        d.rounded_rectangle([462, y, 462 + max(18, 280 * v), y + 20], 9, fill=COBRE)
        d.text((754, y + 4), f"{v:.2f}", font=MONO(13), fill=CREME)
    # tampo de madeira
    d.rectangle([8, A - 42, L - 8, A - 8], fill=MADEIRA)
    for x in range(8, L - 8, 118):
        d.line([(x, A - 42), (x, A - 8)], fill=(90, 60, 28), width=4)
    d.text((32, A - 34),
           f"acurácia {acuracia}% ({placar}) · conforto simulado {indice}/100 · não é dispositivo médico",
           font=MONO(14), fill=(255, 243, 223))
    return img


def main():
    centroides, acuracia, placar, indice = ler_demo()
    cena(centroides, acuracia, placar, indice, "pinca").save(RAIZ / "assets" / "print.png")
    sequencia = ["repouso", "aberta", "pinca", "gancho", "apontar", "repouso"]
    quadros = []
    for i in range(len(sequencia) - 1):
        de, para = sequencia[i], sequencia[i + 1]
        for passo in range(4):
            k = passo / 4
            suave = k * k * (3 - 2 * k)
            pose = interpolar(POSES[de], POSES[para], suave)
            sinal = [a + (b - a) * suave
                     for a, b in zip(centroides[de], centroides[para])]
            quadros.append(cena(centroides, acuracia, placar, indice,
                                para if k > 0.5 else de, pose, sinal))
    quadros[0].save(RAIZ / "assets" / "demo.gif", save_all=True,
                    append_images=quadros[1:], duration=280, loop=0)
    print(f"assets gerados: print.png e demo.gif ({len(quadros)} quadros)")


if __name__ == "__main__":
    main()
