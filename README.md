# ARA 104 — Bits & Bytes

![Demonstração do ARA 104](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo: um zero apagado e um um vermelho em fonte mono">

**Como o computador representa números, texto e imagens — tudo é zero e um, e aqui você clica nos bits para ver.**

O ARA 104 é um laboratório local em Go (só biblioteca padrão, nenhuma
dependência) que desmonta a representação binária das coisas: um
número vira bits com pesos, um texto vira bytes UTF-8, uma cor vira
três canais de 8 bits. Na interface web preta e minimalista, os 8 bits
de um byte são cartões enormes em fonte mono: clique para ligar e
desligar, e decimal, hexadecimal, octal e caractere ASCII mudam ao vivo.

## O que ele faz

- **Números** — binário (agrupado de 4 em 4, um dígito hex por grupo),
  hexadecimal, octal, bits ligados, peso de cada bit e a soma que
  forma o número. Larguras de 8, 16, 32 e 64 bits.
- **Complemento de dois** — o mesmo padrão de bits lido com sinal:
  `1100 1000` é 200 sem sinal e **−56** com sinal. É assim que o
  computador guarda negativos sem um "sinal de menos" separado.
- **Texto em UTF-8** — cada caractere com seu codepoint (`U+004F`) e
  os bytes que o guardam; acentos ocupam 2 bytes (`á` = `1100 0011
  1010 0001`), emojis ocupam 4.
- **Imagens em RGB** — cada pixel são 3 bytes (vermelho, verde, azul),
  24 bits; uma cor `#7C3AED` é `0111 1100 0011 1010 1110 1101`.
- **Operações bitwise** — AND, OR, XOR, NOT e deslocamentos
  (`<< 1` multiplica por 2, `>> 1` divide por 2), explicados bit a bit.
- **Interface web** preta minimalista, grade sutil de pontos, pílula
  vermelha com brilho e bits clicáveis com leitura ao vivo.

## Formato de entrada (JSON)

```json
{"numero": 200, "bits": 8, "texto": "Olá!", "cor": "#E63946",
 "a": 12, "b": 10, "pixels": [[255, 0, 0], [0, 255, 0]]}
```

Todos os campos são opcionais (informe pelo menos um). Veja
`exemplo/entrada.json`.

## Demonstração (valores conferidos)

```console
$ ./bin/ara104 demo
```

A demo embutida (data de referência 2026-12-16) desmonta o número
**42**: em binário `0010 1010`, em hexadecimal `0x2A`, em octal `0o52`,
com **3 bits ligados** — os de peso 32, 8 e 2, e 32 + 8 + 2 = 42.
O texto `"Oi!"` são 3 caracteres, 3 bytes e 24 bits (`O` = 79 =
`0100 1111`). A cor `#7C3AED` são os canais 124, 58 e 237 — 24 bits
por pixel, 15 ligados. Com a = 12 (`0000 1100`) e b = 10
(`0000 1010`): AND = **8**, OR = **14**, XOR = **6**, NOT a em 8 bits
= **243**, a << 1 = **24** e a >> 1 = **6**. E os 4 pixels de exemplo
ocupam 12 bytes sem compressão.

![Interface: byte clicável em preto e vermelho](assets/print.png)

![Gráfico da demo](assets/grafico.svg)

## Como rodar

Pré-requisito: Go 1.22+. Nenhuma dependência é baixada.

```console
$ ./bin/ara104 demo                          # demo offline em JSON
$ ./bin/ara104 analisar exemplo/entrada.json
$ ./bin/ara104 grafico assets/grafico.svg    # regenera o gráfico
$ ./bin/ara104 serve                         # http://127.0.0.1:1040
$ make check                                 # vet + testes + gráfico byte a byte
```

## API local

| Rota | O que faz |
| --- | --- |
| `GET /` | interface web (bits clicáveis) |
| `GET /api/health` | `{"ok":true,"agente":"ara104","porta":1040}` |
| `GET /api/demo` | resultado completo da demo em JSON |
| `POST /api/analisar` | corpo = JSON de entrada; devolve a análise completa |

## Testes

```console
$ go test ./... -count=1
```

São 12 testes cobrindo a demo conferida e determinística, complemento
de dois, estouro de largura, UTF-8 multibyte, erros de cor/pixel/
entrada, gráfico determinístico e o servidor (health/demo/POST/página).
Demo, testes e CI são 100% offline.

## Privacidade

Tudo roda em `127.0.0.1:1040`, só na sua máquina: sem nuvem, sem
telemetria, sem CDN, sem dependências externas.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja `LICENSE`.
