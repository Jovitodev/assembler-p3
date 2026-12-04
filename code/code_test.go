package code

import "testing"

func TestDest(t *testing.T) {
	cases := map[string]string{
		"": "000", "M": "001", "D": "010", "MD": "011", "DM": "011",
		"A": "100", "AM": "101", "AD": "110", "AMD": "111", "ADM": "111",
	}
	for in, want := range cases {
		got, err := Dest(in)
		if err != nil || got != want {
			t.Errorf("Dest(%q) = %q, %v; quer %q", in, got, err, want)
		}
	}
}

func TestComp(t *testing.T) {
	cases := map[string]string{
		"0": "0101010", "1": "0111111", "-1": "0111010",
		"D": "0001100", "A": "0110000", "M": "1110000",
		"!D": "0001101", "!A": "0110001", "!M": "1110001",
		"-D": "0001111", "-A": "0110011", "-M": "1110011",
		"D+1": "0011111", "A+1": "0110111", "M+1": "1110111",
		"D-1": "0001110", "A-1": "0110010", "M-1": "1110010",
		"D+A": "0000010", "D+M": "1000010",
		"D-A": "0010011", "D-M": "1010011",
		"A-D": "0000111", "M-D": "1000111",
		"D&A": "0000000", "D&M": "1000000",
		"D|A": "0010101", "D|M": "1010101",
	}
	for in, want := range cases {
		got, err := Comp(in)
		if err != nil || got != want {
			t.Errorf("Comp(%q) = %q, %v; quer %q", in, got, err, want)
		}
	}
}

func TestJump(t *testing.T) {
	cases := map[string]string{
		"": "000", "JGT": "001", "JEQ": "010", "JGE": "011",
		"JLT": "100", "JNE": "101", "JLE": "110", "JMP": "111",
	}
	for in, want := range cases {
		got, err := Jump(in)
		if err != nil || got != want {
			t.Errorf("Jump(%q) = %q, %v; quer %q", in, got, err, want)
		}
	}
}

func TestInvalidMnemonics(t *testing.T) {
	if _, err := Comp("D*A"); err == nil {
		t.Error("Comp(D*A) deveria falhar")
	}
	if _, err := Dest("X"); err == nil {
		t.Error("Dest(X) deveria falhar")
	}
	if _, err := Jump("JXX"); err == nil {
		t.Error("Jump(JXX) deveria falhar")
	}
}

func TestCInstruction(t *testing.T) {
	// Exemplo do enunciado: MD=M+1 → 111 1110111 011 000
	got, err := CInstruction("MD", "M+1", "")
	if err != nil || got != "1111110111011000" {
		t.Errorf("MD=M+1 = %q, %v", got, err)
	}
	got, err = CInstruction("", "0", "JMP")
	if err != nil || got != "1110101010000111" {
		t.Errorf("0;JMP = %q, %v", got, err)
	}
}

func TestAInstruction(t *testing.T) {
	cases := map[int]string{
		0:     "0000000000000000",
		21:    "0000000000010101",
		16384: "0100000000000000",
		32767: "0111111111111111",
	}
	for in, want := range cases {
		got, err := AInstruction(in)
		if err != nil || got != want {
			t.Errorf("AInstruction(%d) = %q, %v; quer %q", in, got, err, want)
		}
	}
	for _, bad := range []int{-1, 32768} {
		if _, err := AInstruction(bad); err == nil {
			t.Errorf("AInstruction(%d) deveria falhar", bad)
		}
	}
}
