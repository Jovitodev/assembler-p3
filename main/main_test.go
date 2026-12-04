package main

import (
	"strings"
	"testing"

	"assembler/parser"
)

func assembleString(t *testing.T, src string) ([]string, error) {
	t.Helper()
	p, err := parser.FromReader(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	return assemble(p)
}

func check(t *testing.T, src, want string) {
	t.Helper()
	got, err := assembleString(t, src)
	if err != nil {
		t.Fatal(err)
	}
	wantLines := strings.Fields(want)
	if len(got) != len(wantLines) {
		t.Fatalf("%d linhas geradas; quer %d", len(got), len(wantLines))
	}
	for i := range got {
		if got[i] != wantLines[i] {
			t.Errorf("linha %d = %s; quer %s", i+1, got[i], wantLines[i])
		}
	}
}

func TestAdd(t *testing.T) {
	check(t, `
// Computes R0 = 2 + 3
@2
D=A
@3
D=D+A
@0
M=D
`, `
0000000000000010
1110110000010000
0000000000000011
1110000010010000
0000000000000000
1110001100001000
`)
}

func TestMaxL(t *testing.T) {
	check(t, `
// RAM[2] = max(RAM[0], RAM[1]), sem símbolos
@0
D=M
@1
D=D-M
@10
D;JGT
@1
D=M
@12
0;JMP
@0
D=M
@2
M=D
@14
0;JMP
`, `
0000000000000000
1111110000010000
0000000000000001
1111010011010000
0000000000001010
1110001100000001
0000000000000001
1111110000010000
0000000000001100
1110101010000111
0000000000000000
1111110000010000
0000000000000010
1110001100001000
0000000000001110
1110101010000111
`)
}

func TestDMSynonym(t *testing.T) {
	check(t, "DM=M-1\nMD=M-1\n", "1111110010011000 1111110010011000")
}

func TestSymbolRejectedInStage1(t *testing.T) {
	if _, err := assembleString(t, "@LOOP\n"); err == nil {
		t.Error("@LOOP deveria falhar na Etapa 1")
	}
	if _, err := assembleString(t, "@-1\n"); err == nil {
		t.Error("@-1 deveria falhar")
	}
	if _, err := assembleString(t, "D=D*A\n"); err == nil {
		t.Error("comp inválido deveria falhar")
	}
}
