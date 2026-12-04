// Package code traduz os mnemônicos de uma instrução Hack para bits.
// São funções puras de tabela.
package code

import "fmt"

var destTable = map[string]string{
	"":    "000",
	"M":   "001",
	"D":   "010",
	"MD":  "011",
	"DM":  "011", // sinônimo aceito pela especificação (usado em Rect.asm e Pong.asm)
	"A":   "100",
	"AM":  "101",
	"MA":  "101",
	"AD":  "110",
	"DA":  "110",
	"AMD": "111",
	"ADM": "111", // sinônimo aceito pela especificação
	"MAD": "111",
	"MDA": "111",
	"DAM": "111",
	"DMA": "111",
}

var compTable = map[string]string{
	// a = 0
	"0":   "0101010",
	"1":   "0111111",
	"-1":  "0111010",
	"D":   "0001100",
	"A":   "0110000",
	"!D":  "0001101",
	"!A":  "0110001",
	"-D":  "0001111",
	"-A":  "0110011",
	"D+1": "0011111",
	"A+1": "0110111",
	"D-1": "0001110",
	"A-1": "0110010",
	"D+A": "0000010",
	"D-A": "0010011",
	"A-D": "0000111",
	"D&A": "0000000",
	"D|A": "0010101",
	// a = 1
	"M":   "1110000",
	"!M":  "1110001",
	"-M":  "1110011",
	"M+1": "1110111",
	"M-1": "1110010",
	"D+M": "1000010",
	"D-M": "1010011",
	"M-D": "1000111",
	"D&M": "1000000",
	"D|M": "1010101",
}

var jumpTable = map[string]string{
	"":    "000",
	"JGT": "001",
	"JEQ": "010",
	"JGE": "011",
	"JLT": "100",
	"JNE": "101",
	"JLE": "110",
	"JMP": "111",
}

// Dest devolve os 3 bits do campo dest.
func Dest(mnemonic string) (string, error) {
	return lookup(destTable, "dest", mnemonic)
}

// Comp devolve os 7 bits (a + cccccc) do campo comp.
func Comp(mnemonic string) (string, error) {
	return lookup(compTable, "comp", mnemonic)
}

// Jump devolve os 3 bits do campo jump.
func Jump(mnemonic string) (string, error) {
	return lookup(jumpTable, "jump", mnemonic)
}

// AInstruction codifica @valor como '0' + 15 bits. O valor deve estar em 0..32767.
func AInstruction(value int) (string, error) {
	if value < 0 || value > 32767 {
		return "", fmt.Errorf("valor %d fora do intervalo 0..32767", value)
	}
	return fmt.Sprintf("0%015b", value), nil
}

// CInstruction codifica dest=comp;jump como 111 + a cccccc + ddd + jjj.
func CInstruction(dest, comp, jump string) (string, error) {
	c, err := Comp(comp)
	if err != nil {
		return "", err
	}
	d, err := Dest(dest)
	if err != nil {
		return "", err
	}
	j, err := Jump(jump)
	if err != nil {
		return "", err
	}
	return "111" + c + d + j, nil
}

func lookup(table map[string]string, field, mnemonic string) (string, error) {
	bits, ok := table[mnemonic]
	if !ok {
		return "", fmt.Errorf("%s inválido: %q", field, mnemonic)
	}
	return bits, nil
}
