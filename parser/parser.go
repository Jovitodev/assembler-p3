// Package parser lê um arquivo Assembly Hack (.asm), remove comentários e
// espaços, e entrega uma instrução por vez, já decomposta em seus campos.
package parser

import (
	"bufio"
	"io"
	"os"
	"strings"
)

// InstructionType identifica o tipo da instrução corrente.
type InstructionType int

const (
	AInstruction InstructionType = iota // @xxx
	CInstruction                        // dest=comp;jump
	LInstruction                        // (XXX)
)

func (t InstructionType) String() string {
	switch t {
	case AInstruction:
		return "A_INSTRUCTION"
	case CInstruction:
		return "C_INSTRUCTION"
	case LInstruction:
		return "L_INSTRUCTION"
	}
	return "UNKNOWN"
}

// Parser percorre as instruções de um programa Hack.
type Parser struct {
	lines   []string // instruções já limpas
	numbers []int    // número da linha original de cada instrução (para mensagens de erro)
	index   int
	current string
}

// New abre o arquivo .asm e prepara a leitura.
func New(filename string) (*Parser, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return FromReader(f)
}

// FromReader lê o programa de qualquer io.Reader (útil nos testes).
func FromReader(r io.Reader) (*Parser, error) {
	p := &Parser{index: -1}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	n := 0
	for sc.Scan() {
		n++
		line := sc.Text()
		if i := strings.Index(line, "//"); i >= 0 {
			line = line[:i]
		}
		line = strings.Join(strings.Fields(line), "") // remove todos os espaços e tabs
		if line != "" {
			p.lines = append(p.lines, line)
			p.numbers = append(p.numbers, n)
		}
	}
	return p, sc.Err()
}

// HasMoreInstructions indica se ainda há instruções.
func (p *Parser) HasMoreInstructions() bool {
	return p.index+1 < len(p.lines)
}

// Advance avança para a próxima instrução.
func (p *Parser) Advance() {
	p.index++
	p.current = p.lines[p.index]
}

// LineNumber devolve a linha do arquivo original da instrução corrente.
func (p *Parser) LineNumber() int {
	return p.numbers[p.index]
}

// Current devolve o texto (limpo) da instrução corrente.
func (p *Parser) Current() string {
	return p.current
}

// InstructionType devolve o tipo da instrução corrente.
func (p *Parser) InstructionType() InstructionType {
	switch {
	case strings.HasPrefix(p.current, "@"):
		return AInstruction
	case strings.HasPrefix(p.current, "("):
		return LInstruction
	default:
		return CInstruction
	}
}

// Symbol devolve xxx para @xxx ou (xxx).
func (p *Parser) Symbol() string {
	if p.InstructionType() == LInstruction {
		return strings.TrimSuffix(strings.TrimPrefix(p.current, "("), ")")
	}
	return strings.TrimPrefix(p.current, "@")
}

// Dest devolve a parte dest de uma C-instruction ("" se ausente).
func (p *Parser) Dest() string {
	if i := strings.Index(p.current, "="); i >= 0 {
		return p.current[:i]
	}
	return ""
}

// Comp devolve a parte comp de uma C-instruction.
func (p *Parser) Comp() string {
	c := p.current
	if i := strings.Index(c, "="); i >= 0 {
		c = c[i+1:]
	}
	if i := strings.Index(c, ";"); i >= 0 {
		c = c[:i]
	}
	return c
}

// Jump devolve a parte jump de uma C-instruction ("" se ausente).
func (p *Parser) Jump() string {
	if i := strings.Index(p.current, ";"); i >= 0 {
		return p.current[i+1:]
	}
	return ""
}
