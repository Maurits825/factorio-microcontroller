package main

import (
	"bufio"
	"os"
	"strconv"
	"testing"
)

func getScanner(fileName string) *bufio.Scanner {
	file, err := os.Open(fileName)
	if err != nil {
		panic(err)
	}

	// defer file.Close()

	scanner := bufio.NewScanner(file)
	return scanner
}

func getOpcode(opcodes map[string]string, bin string) string {
	for op, b := range opcodes {
		if b == bin {
			return op
		}
	}

	return ""
}

func TestFactAsm(t *testing.T) {
	filename := "testdata/test_assembly.txt"
	bin := "testdata/test_bin.txt"
	scanner := getScanner(filename)
	opcodes := loadOpcodeTable()

	f := factAsm{}
	f.assemble(bin, scanner)

	binExpected := getScanner("testdata/test_bin_expected.txt")
	binActual := getScanner(bin)

	line := 1
	for binExpected.Scan() {
		expected := binExpected.Text()
		binActual.Scan()
		actual := binActual.Text()

		if expected != actual {
			insExpected := getOpcode(opcodes, expected[24:])
			literal, _ := strconv.ParseInt(expected[:24], 2, 64)
			t.Errorf("Line %d: expected %v (%s %d), got %v", line, expected, insExpected, literal, actual)
		}

		line++
	}
}
