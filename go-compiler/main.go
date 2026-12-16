package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	// runCompiler()
	runFactAsm()
}

func runFactAsm() {
	filename := "asm_test.txt"
	fmt.Println("Reading: " + filename)
	file, err := os.Open(filename)
	if err != nil {
		panic(err)
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)

	f := factAsm{}
	f.assemble("fact_asm_bin_test.txt", scanner)
}

func runCompiler() {
	// filename := "./testrunner/testrunner.go"
	filename := "./testrunner/fib.go"
	// filename := "lexer.go"

	fmt.Println("Reading: " + filename)
	file, err := os.Open(filename)
	if err != nil {
		panic(err)
	}

	defer file.Close()

	reader := bufio.NewReader(file)

	statements := runLexer(reader)
	assembly := runParser(statements)

	writeAssemblyToFile("asm_test.txt", assembly, true)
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
