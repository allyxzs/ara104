package main

// ARA 104 — Bits & Bytes (CLI + servidor local 127.0.0.1:1040).
// Como o computador representa números, texto e imagens.

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

const ajuda = `ARA 104 Bits & Bytes — como o computador representa números, texto e imagens.

Uso: ara104 <comando> [opções]

Comandos:
  demo                          demonstração offline (valores fixos, JSON)
  analisar ARQUIVO.json         analisa número/texto/cor/pixels de um JSON local
  grafico [ARQUIVO]             gera assets/grafico.svg (ou o caminho dado)
  serve [--porta N]             interface web em 127.0.0.1:1040
  --version / --help

Exemplo de entrada:
  {"numero":42,"bits":8,"texto":"Oi!","cor":"#7C3AED","a":12,"b":10,
   "pixels":[[124,58,237],[230,57,70]]}

Tudo roda local e offline: nenhuma rede externa, nenhuma dependência.
`

func imprimirJSON(valor any) error {
	dados, err := json.MarshalIndent(valor, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(dados))
	return nil
}

func executar(args []string) error {
	comando := "--help"
	if len(args) > 0 {
		comando = args[0]
	}
	resto := []string{}
	if len(args) > 1 {
		resto = args[1:]
	}

	switch comando {
	case "--help", "-h", "help":
		fmt.Print(ajuda)
		return nil
	case "--version", "version":
		fmt.Println("ara104 " + versao)
		return nil
	case "demo":
		return imprimirJSON(demo())
	case "analisar":
		if len(resto) == 0 {
			return fmt.Errorf("informe o arquivo .json de entrada")
		}
		dados, err := os.ReadFile(resto[0])
		if err != nil {
			return fmt.Errorf("não li %s: %w", resto[0], err)
		}
		resultado, err := analisar(dados)
		if err != nil {
			return err
		}
		return imprimirJSON(resultado)
	case "grafico":
		destino := "assets/grafico.svg"
		if len(resto) > 0 {
			destino = resto[0]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			return err
		}
		fmt.Println("gráfico em " + destino)
		return nil
	case "serve":
		porta := 1040
		for i := 0; i+1 < len(resto); i++ {
			if resto[i] == "--porta" {
				if n, err := strconv.Atoi(resto[i+1]); err == nil {
					porta = n
				}
			}
		}
		return servir(porta)
	default:
		return fmt.Errorf("comando desconhecido: %s\n\n%s", comando, ajuda)
	}
}

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}
