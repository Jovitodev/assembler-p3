# Assembler — Montador Hack

Montador que traduz programas em **Assembly Hack** (`.asm`) para **código de máquina** (`.hack`), executável no CPU Emulator do Nand2Tetris.

> **Status:** Etapa 1 concluída (programas sem símbolos). Etapa 2 (símbolos) em desenvolvimento.

## 👥 Integrantes

| Nome completo | Matrícula |
| --- | --- |
| Daniel Nunes Duarte | 20250013550 |
| João Victor Oliveira | 20260001375 |

## 🛠️ Linguagem

- **Go 1.22+** (testado com Go 1.27.3)
- Sem dependências externas: apenas a biblioteca padrão.
- Por que Go: compila para um único executável, tem `map` nativo (ideal para as tabelas `comp`/`dest`/`jump`) e testes unitários embutidos (`go test`).

## 📁 Estrutura

```
assembler/
├── go.mod
├── parser/          # lê o .asm, remove comentários/espaços, decompõe cada instrução
│   ├── parser.go
│   └── parser_test.go
├── code/            # tabelas dest/comp/jump e codificação de instruções A e C
│   ├── code.go
│   └── code_test.go
├── main/            # programa principal: liga Parser + Code e grava o .hack
│   ├── main.go
│   └── main_test.go
└── symbol_table/    # (Etapa 2)
```

Fluxo de dados: `arquivo.asm → Parser (instrução por instrução) → Code (bits) → arquivo.hack`.

## ▶️ Build e execução

```bash
# compilar (gera ./assembler, ou assembler.exe no Windows)
go build -o assembler ./main

# montar um programa (gera caminho/Prog.hack ao lado do .asm)
./assembler caminho/Prog.asm
```

Também é possível rodar sem compilar:

```bash
go run ./main caminho/Prog.asm
```

## 🧪 Testes

```bash
go test ./...
```

Os testes unitários cobrem:

- `code`: todas as entradas das tabelas `dest`, `comp` e `jump` (incluindo os sinônimos `DM` e `ADM`), A-instructions nos limites 0 e 32767 e mnemônicos inválidos;
- `parser`: remoção de comentários (linha inteira e fim de linha), linhas em branco, espaços dentro da instrução e decomposição em `dest`/`comp`/`jump`;
- `main`: montagem completa de `Add` e `MaxL` comparada com o `.hack` esperado, e rejeição de símbolos na Etapa 1.

### Validação com os programas do Project 06

```bash
./assembler projects/06/add/Add.asm
./assembler projects/06/max/MaxL.asm
./assembler projects/06/rect/RectL.asm
./assembler projects/06/pong/PongL.asm

diff projects/06/max/MaxL.hack MaxL_referencia.hack   # nenhuma saída = idênticos
```

### Resultados — Etapa 1

| Programa | Resultado | Observação |
| --- | --- | --- |
| `add/Add.asm` | _preencher_ | `RAM[0] = 5` no CPU Emulator |
| `max/MaxL.asm` | _preencher_ | maior valor em `RAM[2]` |
| `rect/RectL.asm` | _preencher_ | retângulo na tela com `RAM[0] = 16` |
| `pong/PongL.asm` | _preencher_ | jogo roda no CPU Emulator |

## ⚠️ Erros

O montador para com uma mensagem indicando arquivo, linha e instrução quando encontra:

- mnemônico inválido em `dest`, `comp` ou `jump`;
- valor de A-instruction fora de 0..32767;
- símbolo em A-instruction (ainda não suportado na Etapa 1).

## 🎥 Vídeo de Apresentação

_link do vídeo_
