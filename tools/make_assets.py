#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (960x540) com PIL.

Cena: o preto minimalista do ARA 104 — grade sutil de pontos, pílula
vermelha com brilho, os 8 bits enormes em mono (ligados em vermelho)
e as leituras decimal/hex/caractere. No GIF, os bits do 42 acendem
um a um (32, depois 8, depois 2) e o decimal acompanha.
Dados reais da demo: 42 = 0010 1010 = 0x2A, 3 bits ligados.
"""
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(__file__), "..")
L, A = 960, 540
FUNDO = (5, 5, 6)
PONTO = (29, 29, 34)
PAINEL = (13, 13, 16)
BORDA = (35, 35, 41)
TEXTO = (245, 245, 247)
MUTED = (138, 138, 148)
APAGADO = (61, 61, 70)
VERMELHO = (230, 57, 70)


def fonte(tamanho, negrito=False, mono=False):
    if mono:
        nomes = ["DejaVuSansMono-Bold.ttf" if negrito else "DejaVuSansMono.ttf"]
    else:
        nomes = ["DejaVuSans-Bold.ttf" if negrito else "DejaVuSans.ttf"]
    for nome in nomes:
        caminho = "/usr/share/fonts/truetype/dejavu/" + nome
        if os.path.exists(caminho):
            return ImageFont.truetype(caminho, tamanho)
    return ImageFont.load_default()


def cena(valor):
    img = Image.new("RGB", (L, A), FUNDO)
    dr = ImageDraw.Draw(img, "RGBA")
    for y in range(14, A, 26):
        for x in range(14, L, 26):
            dr.ellipse([x - 1.5, y - 1.5, x + 1.5, y + 1.5], fill=PONTO)

    # pílula vermelha com brilho
    for raio, alfa in [(26, 36), (16, 52), (8, 80)]:
        dr.rounded_rectangle([34 - raio, 30 - raio // 2, 292 + raio, 70 + raio // 2],
                             20 + raio // 2, fill=VERMELHO + (alfa,))
    dr.rounded_rectangle([34, 30, 292, 70], 20, fill=VERMELHO)
    dr.ellipse([54, 45, 64, 55], fill=(255, 255, 255))
    dr.text((76, 39), "ARA 104 · BITS & BYTES", font=fonte(16, True),
            fill=(255, 255, 255))

    dr.text((34, 94), "Tudo é zero e um.", font=fonte(34, True), fill=TEXTO)
    dr.text((34, 140), "clique nos bits: decimal, hex e caractere mudam ao vivo",
            font=fonte(15), fill=MUTED)

    # painel dos 8 bits enormes em mono
    dr.rounded_rectangle([34, 178, 926, 356], 24, fill=PAINEL, outline=BORDA)
    dr.text((58, 196), "UM BYTE CLICÁVEL", font=fonte(12, True), fill=MUTED)
    x = 58
    for pos in range(7, -1, -1):
        ligado = (valor >> pos) & 1
        caixa = [x, 226, x + 96, 332]
        if ligado:
            for raio, alfa in [(14, 40), (7, 60)]:
                dr.rounded_rectangle([caixa[0] - raio, caixa[1] - raio,
                                      caixa[2] + raio, caixa[3] + raio],
                                     18 + raio, fill=VERMELHO + (alfa,))
            dr.rounded_rectangle(caixa, 18, fill=(52, 14, 20), outline=VERMELHO, width=2)
        else:
            dr.rounded_rectangle(caixa, 18, fill=(16, 16, 20), outline=BORDA)
        dr.text((x + 48, 240), str(ligado), font=fonte(58, True, mono=True),
                fill=TEXTO if ligado else APAGADO, anchor="ma")
        dr.text((x + 48, 306), f"peso {1 << pos}", font=fonte(12, mono=True),
                fill=(255, 179, 186) if ligado else MUTED, anchor="ma")
        x += 106

    # leituras
    ligados = bin(valor).count("1")
    caractere = chr(valor) if 32 <= valor < 127 else "—"
    leituras = [("DECIMAL", str(valor), VERMELHO),
                ("HEXADECIMAL", f"0x{valor:02X}", TEXTO),
                ("OCTAL", f"0o{valor:o}", TEXTO),
                ("CARACTERE", caractere, TEXTO),
                ("BITS LIGADOS", f"{ligados} / 8", TEXTO)]
    x = 34
    for rotulo, texto, cor in leituras:
        dr.rounded_rectangle([x, 376, x + 168, 458], 16, fill=(10, 10, 12),
                             outline=BORDA)
        dr.text((x + 16, 390), rotulo, font=fonte(11, True), fill=MUTED)
        dr.text((x + 16, 408), texto, font=fonte(32, True, mono=True), fill=cor)
        x += 181

    parcelas = [str(1 << pos) for pos in range(7, -1, -1) if (valor >> pos) & 1]
    explicacao = (" + ".join(parcelas) + f" = {valor}") if parcelas else "nenhum bit ligado"
    dr.text((34, 478), f"os bits ligados somam {explicacao} · texto \"Oi!\" = 3 bytes · "
                       "cor #7C3AED = 24 bits", font=fonte(14, mono=True), fill=MUTED)
    dr.text((34, 506), "127.0.0.1:1040 · nada sai da máquina",
            font=fonte(13), fill=(85, 85, 94))
    return img


def main():
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    cena(42).save(os.path.join(RAIZ, "assets", "print.png"))
    # bits do 42 acendendo um a um: 0 → 32 → 40 → 42, pausa, e um
    # clique extra no bit 1 (43) antes de voltar ao 42 da demo.
    valores = [0, 0, 32, 32, 40, 40, 42, 42, 42, 43, 43, 42, 42, 42]
    quadros = [cena(v) for v in valores]
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=260, loop=0)
    print("print.png e demo.gif gerados (960x540)")


if __name__ == "__main__":
    main()
