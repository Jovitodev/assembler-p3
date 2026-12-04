package parser

import (
	"strings"
	"testing"
)

func TestParserDecomposition(t *testing.T) {
	src := `// comentário de linha inteira

	@21      // comentário no fim
	M D = M + 1
(LOOP)
	D;JGT
	AMD=D-1;JMP
`
	p, err := FromReader(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}

	type want struct {
		typ                   InstructionType
		sym, dest, comp, jump string
		line                  int
	}
	wants := []want{
		{typ: AInstruction, sym: "21", line: 3},
		{typ: CInstruction, dest: "MD", comp: "M+1", line: 4},
		{typ: LInstruction, sym: "LOOP", line: 5},
		{typ: CInstruction, comp: "D", jump: "JGT", line: 6},
		{typ: CInstruction, dest: "AMD", comp: "D-1", jump: "JMP", line: 7},
	}

	for i, w := range wants {
		if !p.HasMoreInstructions() {
			t.Fatalf("faltam instruções: parou em %d", i)
		}
		p.Advance()
		if got := p.InstructionType(); got != w.typ {
			t.Errorf("#%d tipo = %v; quer %v", i, got, w.typ)
		}
		if p.LineNumber() != w.line {
			t.Errorf("#%d linha = %d; quer %d", i, p.LineNumber(), w.line)
		}
		switch w.typ {
		case AInstruction, LInstruction:
			if p.Symbol() != w.sym {
				t.Errorf("#%d symbol = %q; quer %q", i, p.Symbol(), w.sym)
			}
		case CInstruction:
			if p.Dest() != w.dest || p.Comp() != w.comp || p.Jump() != w.jump {
				t.Errorf("#%d = (%q,%q,%q); quer (%q,%q,%q)", i,
					p.Dest(), p.Comp(), p.Jump(), w.dest, w.comp, w.jump)
			}
		}
	}
	if p.HasMoreInstructions() {
		t.Error("sobraram instruções")
	}
}
