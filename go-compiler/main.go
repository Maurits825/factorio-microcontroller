package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	debug := runCompiler()
	runFactAsm()
	runSim(debug)
}

func runSim(debug []debugInfo) {
	filename := "fact_asm_bin_test.txt"
	data, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}

	binary := strings.Split(strings.TrimRight(string(data), "\r\n"), "\n")
	simulate(binary, &debug)
}

func runFactAsm() {
	filename := "asm_test.txt"
	file, err := os.Open(filename)
	if err != nil {
		panic(err)
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)

	f := factAsm{}
	f.assemble("fact_asm_bin_test.txt", scanner)
}

func runCompiler() []debugInfo {
	// filename := "./testrunner/testrunner.go"
	filename := "./testrunner/fib.go"
	// filename := "lexer.go"

	file, err := os.Open(filename)
	if err != nil {
		panic(err)
	}

	defer file.Close()

	reader := bufio.NewReader(file)

	statements := runLexer(reader)
	assembly := runParser(statements)

	debug := getDebugInfo(assembly)

	asmFile := "asm_test.txt"
	writeAssemblyToFile(asmFile, assembly, true)
	fmt.Println("Compiler done:", asmFile)

	return debug
}

// todo where to put
func getDebugInfo(assembly [][]assemblyLines) []debugInfo {
	debugInfos := make([]debugInfo, 0)
	for i := range assembly {
		for j := range assembly[i] {
			asm := assembly[i][j]
			for c, l := range asm.lines {
				d := debugInfo{
					rawLine:    asm.statement.rawLine,
					asmLine:    l,
					lineNumber: asm.statement.lineNumber,
					tokenCol:   asm.columns[c],
				}
				debugInfos = append(debugInfos, d)
			}
		}
	}

	return debugInfos
}

func printStatements(statements []statement) {
	for _, s := range statements {
		fmt.Printf("\nLine %d\n", s.lineNumber)
		fmt.Printf("Raw: %q\n", s.rawLine)
		fmt.Print("Tokens: ")
		printTokens(s.tokens)
	}
}

func printFunctions(functions map[string]function) {
	println("Functions:")
	for fName, f := range functions {
		fmt.Printf("%s, args: %d\n", fName, len(f.args))
	}
}
