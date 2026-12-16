package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestDemoValoresConferidos(t *testing.T) {
	d := demo()
	if d.Numero.Decimal != 42 || d.Numero.Binario != "00101010" ||
		d.Numero.BinarioAgrupado != "0010 1010" || d.Numero.Hexadecimal != "0x2A" ||
		d.Numero.Octal != "0o52" || d.Numero.BitsLigados != 3 {
		t.Fatalf("número da demo inesperado: %+v", d.Numero)
	}
	if !strings.Contains(d.Numero.Explicacao, "32 + 8 + 2 = 42") {
		t.Fatalf("explicação sem a soma dos pesos: %q", d.Numero.Explicacao)
	}
	if d.Texto.Texto != "Oi!" || d.Texto.Bytes != 3 || d.Texto.Bits != 24 ||
		d.Texto.Caracteres != 3 {
		t.Fatalf("texto da demo inesperado: %+v", d.Texto)
	}
	if d.Cor.Hex != "#7C3AED" || d.Cor.BitsPorPixel != 24 || d.Cor.BitsLigados != 15 {
		t.Fatalf("cor da demo inesperada: %+v", d.Cor)
	}
	if d.Operacoes.AND != 8 || d.Operacoes.OR != 14 || d.Operacoes.XOR != 6 ||
		d.Operacoes.NOTA != 243 || d.Operacoes.ADeslocaEsquerda != 24 ||
		d.Operacoes.ADeslocaDireita != 6 {
		t.Fatalf("operações da demo inesperadas: %+v", d.Operacoes)
	}
	if d.Imagem.TotalPixels != 4 || d.Imagem.Bytes != 12 || d.Imagem.Bits != 96 {
		t.Fatalf("imagem da demo inesperada: %+v", d.Imagem)
	}
}

func TestDemoDeterministica(t *testing.T) {
	a, _ := json.Marshal(demo())
	b, _ := json.Marshal(demo())
	if string(a) != string(b) {
		t.Fatal("demo não é determinística")
	}
}

func TestComplementoDeDois(t *testing.T) {
	// 200 em 8 bits: 1100 1000; lido com sinal, é -56.
	info, err := analisarNumero(200, 8)
	if err != nil {
		t.Fatal(err)
	}
	if info.Binario != "11001000" || info.ComplementoDeDois != -56 {
		t.Fatalf("200 em 8 bits: %+v", info)
	}
	// 42 tem o bit alto desligado: com sinal continua 42.
	info, _ = analisarNumero(42, 8)
	if info.ComplementoDeDois != 42 {
		t.Fatalf("42 com sinal deveria ser 42: %+v", info)
	}
}

func TestNumeroForaDaLarguraErro(t *testing.T) {
	if _, err := analisarNumero(256, 8); err == nil {
		t.Fatal("256 deveria estourar 8 bits")
	}
	if _, err := analisarNumero(-1, 8); err == nil {
		t.Fatal("negativo deveria dar erro")
	}
	if _, err := analisarNumero(10, 12); err == nil {
		t.Fatal("largura 12 deveria dar erro")
	}
	info, err := analisarNumero(65535, 16)
	if err != nil || info.Binario != "1111111111111111" || info.Bytes != 2 {
		t.Fatalf("65535 em 16 bits: %+v, %v", info, err)
	}
}

func TestTextoUTF8Multibyte(t *testing.T) {
	// "Olá!": O(1) l(1) á(2 bytes em UTF-8) !(1) = 5 bytes, 4 caracteres.
	info := analisarTexto("Olá!")
	if info.Caracteres != 4 || info.Bytes != 5 || info.Bits != 40 {
		t.Fatalf("Olá! inesperado: %+v", info)
	}
	acentuado := info.Runas[2]
	if acentuado.Caractere != "á" || acentuado.Codepoint != "U+00E1" ||
		len(acentuado.BytesUTF8) != 2 {
		t.Fatalf("á inesperado: %+v", acentuado)
	}
	if info.Runas[0].BytesUTF8[0].Binario != "01001111" { // 'O' = 79
		t.Fatalf("byte do O: %+v", info.Runas[0].BytesUTF8[0])
	}
}

func TestCorEPixelsErros(t *testing.T) {
	if _, err := analisarCor("#XYZ"); err == nil {
		t.Fatal("cor curta deveria dar erro")
	}
	if _, err := analisarCor("#GGGGGG"); err == nil {
		t.Fatal("cor não-hex deveria dar erro")
	}
	cor, err := analisarCor("e63946") // sem #, minúscula: aceita e normaliza
	if err != nil || cor.Hex != "#E63946" {
		t.Fatalf("cor normalizada: %+v, %v", cor, err)
	}
	if _, err := analisarPixels([][3]int{{300, 0, 0}}); err == nil {
		t.Fatal("canal 300 deveria dar erro")
	}
}

func TestAnalisarEntradaCompletaEErros(t *testing.T) {
	resultado, err := analisar([]byte(
		`{"numero":200,"bits":8,"texto":"Olá!","cor":"#E63946","a":12,"b":10,` +
			`"pixels":[[255,0,0],[0,255,0]]}`))
	if err != nil {
		t.Fatal(err)
	}
	if resultado.Numero.ComplementoDeDois != -56 || resultado.Texto.Bytes != 5 ||
		resultado.Imagem.Bytes != 6 {
		t.Fatalf("resultado inesperado: %+v", resultado)
	}
	if _, err := analisar([]byte(`{}`)); err == nil {
		t.Fatal("entrada vazia deveria dar erro")
	}
	if _, err := analisar([]byte(`não é json`)); err == nil {
		t.Fatal("JSON inválido deveria dar erro")
	}
}

func TestGraficoDeterministicoComValores(t *testing.T) {
	g := graficoSVG()
	if g != graficoSVG() {
		t.Fatal("gráfico não é determinístico")
	}
	for _, trecho := range []string{"0010 1010", "0x2A", "3 bits ligados", "#7C3AED"} {
		if !strings.Contains(g, trecho) {
			t.Fatalf("gráfico sem %q", trecho)
		}
	}
}
