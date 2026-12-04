// Comando assembler: traduz um programa Assembly Hack (.asm) para código de
// máquina (.hack).
//
// Etapa 1: apenas programas sem símbolos (toda A-instruction é um número).
//
// Uso: assembler caminho/Prog.asm   (gera caminho/Prog.hack)
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"assembler/code"
	"assembler/parser"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "uso: assembler caminho/Prog.asm")
		os.Exit(2)
	}
	if err := run(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

// run monta o arquivo de entrada e grava o .hack ao lado dele.
func run(input string) error {
	if !strings.EqualFold(filepath.Ext(input), ".asm") {
		return fmt.Errorf("%s: esperado um arquivo .asm", input)
	}
	p, err := parser.New(input)
	if err != nil {
		return err
	}
	lines, err := assemble(p)
	if err != nil {
		return fmt.Errorf("%s:%w", input, err)
	}

	output := strings.TrimSuffix(input, filepath.Ext(input)) + ".hack"
	f, err := os.Create(output)
	if err != nil {
		return err
	}
	if err := write(f, lines); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// assemble traduz todas as instruções do parser, uma linha binária por instrução.
func assemble(p *parser.Parser) ([]string, error) {
	var out []string
	for p.HasMoreInstructions() {
		p.Advance()
		var (
			bin string
			err error
		)
		switch p.InstructionType() {
		case parser.AInstruction:
			bin, err = encodeA(p.Symbol())
		case parser.CInstruction:
			bin, err = code.CInstruction(p.Dest(), p.Comp(), p.Jump())
		case parser.LInstruction:
			continue // declarações de rótulo não geram código
		}
		if err != nil {
			return nil, fmt.Errorf("%d: %q: %w", p.LineNumber(), p.Current(), err)
		}
		out = append(out, bin)
	}
	return out, nil
}

// encodeA codifica @valor. Na Etapa 1 o valor precisa ser um número decimal.
func encodeA(symbol string) (string, error) {
	value, err := strconv.Atoi(symbol)
	if err != nil || strings.HasPrefix(symbol, "-") || strings.HasPrefix(symbol, "+") {
		return "", fmt.Errorf("símbolo %q não suportado (Etapa 1 aceita apenas números)", symbol)
	}
	return code.AInstruction(value)
}

func write(w io.Writer, lines []string) error {
	bw := bufio.NewWriter(w)
	for _, l := range lines {
		bw.WriteString(l)
		bw.WriteByte('\n')
	}
	return bw.Flush()
}
