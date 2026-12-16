package main

// Gráfico SVG determinístico gerado pelo próprio agente (demo):
// preto minimalista, grade de pontos, pílula vermelha com brilho e
// os pesos dos 8 bits do número 42 — ligados em vermelho.

import (
	"fmt"
	"strings"
)

func graficoSVG() string {
	d := demo()
	numero := d.Numero

	var pontos strings.Builder
	for y := 24; y < 430; y += 28 {
		for x := 24; x < 740; x += 28 {
			fmt.Fprintf(&pontos,
				"<circle cx=\"%d\" cy=\"%d\" r=\"1.6\" fill=\"#26262b\"/>\n", x, y)
		}
	}

	// Barras dos pesos: altura proporcional ao peso (escala log-ish via
	// posição, para o 128 não esmagar o 1): altura = 26 + posição*20.
	var barras strings.Builder
	x := 70
	for _, bit := range numero.Pesos {
		altura := 26 + bit.Posicao*20
		cor := "#2a2a30"
		textoCor := "#6b6b76"
		if bit.Ligado {
			cor = "#e63946"
			textoCor = "#ffffff"
		}
		fmt.Fprintf(&barras,
			"<rect x=\"%d\" y=\"%d\" width=\"56\" height=\"%d\" rx=\"10\" fill=\"%s\"/>\n"+
				"<text x=\"%d\" y=\"%d\" font-size=\"20\" font-weight=\"bold\" fill=\"%s\" "+
				"text-anchor=\"middle\">%d</text>\n"+
				"<text x=\"%d\" y=\"392\" font-size=\"13\" fill=\"#8a8a94\" "+
				"text-anchor=\"middle\">%d</text>\n",
			x, 368-altura, altura, cor,
			x+28, 356-altura, textoCor, boolParaInt(bit.Ligado),
			x+28, bit.Peso)
		x += 76
	}

	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="740" height="430" viewBox="0 0 740 430" font-family="ui-monospace, Menlo, Consolas, monospace">
<rect width="740" height="430" rx="24" fill="#050506"/>
%s<rect x="36" y="34" width="196" height="34" rx="17" fill="#e63946"/>
<text x="134" y="57" font-size="15" font-weight="bold" fill="#ffffff" text-anchor="middle">ARA 104 · BITS</text>
<text x="36" y="118" font-size="54" font-weight="bold" fill="#ffffff">%s</text>
<text x="36" y="148" font-size="16" fill="#8a8a94">demo local: %d em decimal = %s = %s · %d bits ligados de 8</text>
%s<text x="36" y="416" font-size="13" fill="#55555e">cada barra é um bit e seu peso · texto "Oi!" = 3 bytes · cor %s = 24 bits · 127.0.0.1:1040</text>
</svg>
`, pontos.String(), numero.BinarioAgrupado, numero.Decimal, numero.Hexadecimal,
		numero.Octal, numero.BitsLigados, barras.String(), d.Cor.Hex)
}

func boolParaInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
