package main

// Núcleo do ARA 104 — Bits & Bytes.
//
// Como o computador representa as coisas, só com zeros e uns:
// números (binário, hexadecimal, octal, complemento de dois e o peso
// de cada bit), texto (UTF-8 byte a byte, com codepoints) e imagens
// (pixels RGB, 8 bits por canal). Mais as operações bitwise que
// ligam e desligam bits: AND, OR, XOR, NOT e deslocamentos.
// Tudo local e offline, só biblioteca padrão.

import (
	"encoding/json"
	"fmt"
	"math/bits"
	"strconv"
	"strings"
	"unicode/utf8"
)

const versao = "1.0.0"
const dataReferencia = "2026-12-16"

// Entrada é o JSON que o comando analisar e o POST /api/analisar aceitam.
type Entrada struct {
	Numero *int64   `json:"numero"`
	Bits   int      `json:"bits"` // largura: 8, 16, 32 ou 64 (padrão 8)
	Texto  string   `json:"texto"`
	Cor    string   `json:"cor"` // "#RRGGBB"
	A      *int64   `json:"a"`
	B      *int64   `json:"b"`
	Pixels [][3]int `json:"pixels"`
}

type BitPeso struct {
	Posicao int   `json:"posicao"`
	Peso    int64 `json:"peso"`
	Ligado  bool  `json:"ligado"`
}

type NumeroInfo struct {
	Decimal           int64     `json:"decimal"`
	Bits              int       `json:"bits"`
	Binario           string    `json:"binario"`
	BinarioAgrupado   string    `json:"binario_agrupado"`
	Hexadecimal       string    `json:"hexadecimal"`
	Octal             string    `json:"octal"`
	ComplementoDeDois int64     `json:"complemento_de_dois"`
	BitsLigados       int       `json:"bits_ligados"`
	Bytes             int       `json:"bytes"`
	Pesos             []BitPeso `json:"pesos"`
	Explicacao        string    `json:"explicacao"`
}

type ByteInfo struct {
	Byte      int    `json:"byte"`
	Binario   string `json:"binario"`
	Hex       string `json:"hex"`
	Caractere string `json:"caractere,omitempty"`
}

type RuneInfo struct {
	Caractere string     `json:"caractere"`
	Codepoint string     `json:"codepoint"`
	BytesUTF8 []ByteInfo `json:"bytes_utf8"`
}

type TextoInfo struct {
	Texto      string     `json:"texto"`
	Caracteres int        `json:"caracteres"`
	Bytes      int        `json:"bytes"`
	Bits       int        `json:"bits"`
	Runas      []RuneInfo `json:"runas"`
}

type CanalInfo struct {
	Nome    string `json:"nome"`
	Valor   int    `json:"valor"`
	Binario string `json:"binario"`
	Hex     string `json:"hex"`
}

type CorInfo struct {
	Hex          string      `json:"hex"`
	Canais       []CanalInfo `json:"canais"`
	BitsPorPixel int         `json:"bits_por_pixel"`
	BitsLigados  int         `json:"bits_ligados"`
	Binario      string      `json:"binario"`
}

type PixelInfo struct {
	RGB     [3]int `json:"rgb"`
	Hex     string `json:"hex"`
	Binario string `json:"binario"`
}

type ImagemInfo struct {
	Pixels      []PixelInfo `json:"pixels"`
	TotalPixels int         `json:"total_pixels"`
	Bytes       int         `json:"bytes"`
	Bits        int         `json:"bits"`
	Observacao  string      `json:"observacao"`
}

type OperacoesInfo struct {
	A                int64  `json:"a"`
	B                int64  `json:"b"`
	ABinario         string `json:"a_binario"`
	BBinario         string `json:"b_binario"`
	AND              int64  `json:"and"`
	OR               int64  `json:"or"`
	XOR              int64  `json:"xor"`
	NOTA             int64  `json:"not_a_8bits"`
	ADeslocaEsquerda int64  `json:"a_desloca_esquerda_1"`
	ADeslocaDireita  int64  `json:"a_desloca_direita_1"`
	Explicacao       string `json:"explicacao"`
}

type Resultado struct {
	Agente         string         `json:"agente"`
	DataReferencia string         `json:"data_referencia"`
	Numero         *NumeroInfo    `json:"numero,omitempty"`
	Texto          *TextoInfo     `json:"texto,omitempty"`
	Cor            *CorInfo       `json:"cor,omitempty"`
	Imagem         *ImagemInfo    `json:"imagem,omitempty"`
	Operacoes      *OperacoesInfo `json:"operacoes,omitempty"`
}

// binario formata valor com exatamente largura bits (sem sinal).
func binario(valor uint64, largura int) string {
	return fmt.Sprintf("%0*b", largura, valor)
}

// agrupar separa o binário em grupos de 4 (um dígito hex por grupo).
func agrupar(bin string) string {
	var grupos []string
	for len(bin) > 4 {
		grupos = append([]string{bin[len(bin)-4:]}, grupos...)
		bin = bin[:len(bin)-4]
	}
	grupos = append([]string{bin}, grupos...)
	return strings.Join(grupos, " ")
}

func analisarNumero(numero int64, largura int) (*NumeroInfo, error) {
	if largura == 0 {
		largura = 8
	}
	if largura != 8 && largura != 16 && largura != 32 && largura != 64 {
		return nil, fmt.Errorf("bits deve ser 8, 16, 32 ou 64 (veio %d)", largura)
	}
	if largura < 64 {
		limite := int64(1) << largura
		if numero < 0 || numero >= limite {
			return nil, fmt.Errorf("número %d não cabe em %d bits sem sinal (0 a %d)",
				numero, largura, limite-1)
		}
	} else if numero < 0 {
		return nil, fmt.Errorf("número %d negativo: use o complemento de dois de um valor positivo", numero)
	}
	valor := uint64(numero)
	bin := binario(valor, largura)

	// Complemento de dois: se o bit mais alto está ligado, o mesmo
	// padrão de bits lido como número com sinal é negativo.
	complemento := numero
	if largura < 64 && valor&(1<<(largura-1)) != 0 {
		complemento = numero - (int64(1) << largura)
	}

	pesos := make([]BitPeso, 0, largura)
	var parcelas []string
	for pos := largura - 1; pos >= 0; pos-- {
		ligado := valor&(1<<uint(pos)) != 0
		peso := int64(1) << uint(pos)
		if largura == 64 && pos == 63 {
			peso = 0 // 2^63 não cabe em int64; o peso é 9223372036854775808
		}
		pesos = append(pesos, BitPeso{Posicao: pos, Peso: peso, Ligado: ligado})
		if ligado {
			parcelas = append(parcelas, strconv.FormatInt(peso, 10))
		}
	}
	explicacao := "nenhum bit ligado: vale zero"
	if len(parcelas) > 0 {
		explicacao = fmt.Sprintf("%s: os bits ligados somam %s = %d",
			bin, strings.Join(parcelas, " + "), numero)
	}

	return &NumeroInfo{
		Decimal:           numero,
		Bits:              largura,
		Binario:           bin,
		BinarioAgrupado:   agrupar(bin),
		Hexadecimal:       fmt.Sprintf("0x%0*X", largura/4, valor),
		Octal:             fmt.Sprintf("0o%o", valor),
		ComplementoDeDois: complemento,
		BitsLigados:       bits.OnesCount64(valor),
		Bytes:             largura / 8,
		Pesos:             pesos,
		Explicacao:        explicacao,
	}, nil
}

func analisarTexto(texto string) *TextoInfo {
	info := &TextoInfo{
		Texto:      texto,
		Caracteres: utf8.RuneCountInString(texto),
		Bytes:      len(texto),
		Bits:       len(texto) * 8,
	}
	for _, r := range texto {
		bytesRuna := []byte(string(r))
		runa := RuneInfo{
			Caractere: string(r),
			Codepoint: fmt.Sprintf("U+%04X", r),
		}
		for _, b := range bytesRuna {
			bi := ByteInfo{
				Byte:    int(b),
				Binario: binario(uint64(b), 8),
				Hex:     fmt.Sprintf("%02X", b),
			}
			if len(bytesRuna) == 1 && b >= 32 && b < 127 {
				bi.Caractere = string(rune(b))
			}
			runa.BytesUTF8 = append(runa.BytesUTF8, bi)
		}
		info.Runas = append(info.Runas, runa)
	}
	return info
}

func analisarCor(cor string) (*CorInfo, error) {
	limpa := strings.TrimPrefix(strings.TrimSpace(cor), "#")
	if len(limpa) != 6 {
		return nil, fmt.Errorf("cor %q inválida: use #RRGGBB (ex.: #E63946)", cor)
	}
	valor, err := strconv.ParseUint(limpa, 16, 32)
	if err != nil {
		return nil, fmt.Errorf("cor %q inválida: só dígitos hexadecimais", cor)
	}
	nomes := []string{"vermelho (R)", "verde (G)", "azul (B)"}
	info := &CorInfo{
		Hex:          "#" + strings.ToUpper(limpa),
		BitsPorPixel: 24,
		Binario:      agrupar(binario(valor, 24)),
	}
	for i, nome := range nomes {
		canal := int((valor >> uint(16-8*i)) & 0xFF)
		info.Canais = append(info.Canais, CanalInfo{
			Nome:    nome,
			Valor:   canal,
			Binario: binario(uint64(canal), 8),
			Hex:     fmt.Sprintf("%02X", canal),
		})
		info.BitsLigados += bits.OnesCount64(uint64(canal))
	}
	return info, nil
}

func analisarPixels(pixels [][3]int) (*ImagemInfo, error) {
	info := &ImagemInfo{
		TotalPixels: len(pixels),
		Bytes:       len(pixels) * 3,
		Bits:        len(pixels) * 24,
		Observacao: fmt.Sprintf(
			"cada pixel guarda 3 bytes (R, G, B); %d pixels = %d bytes sem compressão",
			len(pixels), len(pixels)*3),
	}
	for i, p := range pixels {
		for _, canal := range p {
			if canal < 0 || canal > 255 {
				return nil, fmt.Errorf("pixel %d: canal %d fora de 0 a 255", i+1, canal)
			}
		}
		valor := uint64(p[0])<<16 | uint64(p[1])<<8 | uint64(p[2])
		info.Pixels = append(info.Pixels, PixelInfo{
			RGB:     p,
			Hex:     fmt.Sprintf("#%02X%02X%02X", p[0], p[1], p[2]),
			Binario: agrupar(binario(valor, 24)),
		})
	}
	return info, nil
}

func analisarOperacoes(a, b int64) (*OperacoesInfo, error) {
	if a < 0 || a > 255 || b < 0 || b > 255 {
		return nil, fmt.Errorf("operações bitwise usam valores de 0 a 255 (veio a=%d, b=%d)", a, b)
	}
	return &OperacoesInfo{
		A: a, B: b,
		ABinario:         binario(uint64(a), 8),
		BBinario:         binario(uint64(b), 8),
		AND:              a & b,
		OR:               a | b,
		XOR:              a ^ b,
		NOTA:             ^a & 0xFF,
		ADeslocaEsquerda: (a << 1) & 0xFF,
		ADeslocaDireita:  a >> 1,
		Explicacao: "AND só liga onde os dois têm 1; OR liga onde qualquer um tem 1; " +
			"XOR liga onde eles diferem; deslocar à esquerda multiplica por 2, à direita divide por 2",
	}, nil
}

// analisar é o ponto de entrada do comando principal e do POST.
func analisar(dados []byte) (*Resultado, error) {
	var entrada Entrada
	if err := json.Unmarshal(dados, &entrada); err != nil {
		return nil, fmt.Errorf("JSON inválido: %w", err)
	}
	resultado := &Resultado{Agente: "ara104", DataReferencia: dataReferencia}
	algumaCoisa := false

	if entrada.Numero != nil {
		numero, err := analisarNumero(*entrada.Numero, entrada.Bits)
		if err != nil {
			return nil, err
		}
		resultado.Numero = numero
		algumaCoisa = true
	}
	if entrada.Texto != "" {
		resultado.Texto = analisarTexto(entrada.Texto)
		algumaCoisa = true
	}
	if entrada.Cor != "" {
		cor, err := analisarCor(entrada.Cor)
		if err != nil {
			return nil, err
		}
		resultado.Cor = cor
		algumaCoisa = true
	}
	if len(entrada.Pixels) > 0 {
		imagem, err := analisarPixels(entrada.Pixels)
		if err != nil {
			return nil, err
		}
		resultado.Imagem = imagem
		algumaCoisa = true
	}
	if entrada.A != nil && entrada.B != nil {
		ops, err := analisarOperacoes(*entrada.A, *entrada.B)
		if err != nil {
			return nil, err
		}
		resultado.Operacoes = ops
		algumaCoisa = true
	}
	if !algumaCoisa {
		return nil, fmt.Errorf("nada para analisar: informe numero, texto, cor, pixels ou a/b")
	}
	return resultado, nil
}

// entradaDemo é fixa e determinística (data de referência 2026-12-16).
func entradaDemo() Entrada {
	numero, a, b := int64(42), int64(12), int64(10)
	return Entrada{
		Numero: &numero,
		Bits:   8,
		Texto:  "Oi!",
		Cor:    "#7C3AED",
		A:      &a,
		B:      &b,
		Pixels: [][3]int{{124, 58, 237}, {230, 57, 70}, {56, 189, 248}, {0, 0, 0}},
	}
}

func demo() *Resultado {
	dados, _ := json.Marshal(entradaDemo())
	resultado, err := analisar(dados)
	if err != nil {
		panic(err) // a demo é fixa e válida
	}
	return resultado
}
