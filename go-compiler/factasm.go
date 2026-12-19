package main

import (
	"bufio"
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const mainFnName = "__main__"

//go:embed opcodes.json
var jsonDataEmbed embed.FS

type factAsm struct {
}

type patch struct {
	index int
	label string
}

func loadOpcodeTable() map[string]string {
	opcodes, err := getJsonData[map[string]string]("opcodes.json")

	if err != nil {
		panic(err)
	}

	return opcodes
}

func getJsonData[T any](fileName string) (T, error) {
	var data T
	byteValue, err := jsonDataEmbed.ReadFile(fileName)

	if err != nil {
		return data, err
	}

	if err := json.Unmarshal(byteValue, &data); err != nil {
		return data, err
	}
	return data, err
}

func (f *factAsm) assemble(fileName string, scanner *bufio.Scanner) {
	opcodes := loadOpcodeTable()
	binary := make(map[string][]string, 0)

	fn := mainFnName
	binary[fn] = make([]string, 0)
	vars := make(map[string]map[string]int) //only map map because of main fn scope persist
	vars[mainFnName] = make(map[string]int)
	varOffset := 1

	gotoLabels := make(map[string]map[string]int)
	gotoLabels[mainFnName] = make(map[string]int)
	gotoPatch := make(map[string][]patch)
	fnPatch := make(map[string][]patch)
	fnOrder := []string{mainFnName}
	for scanner.Scan() {
		line := scanner.Text()
		if line == "\n" || line == "" || strings.HasPrefix(line, "//") {
			continue
		}

		words := strings.Split(line, " ")
		instruction := words[0]

		if instruction == "END" {
			fn = mainFnName
			continue
		}

		var operand string
		if len(words) > 1 {
			operand = words[1]
		}

		switch instruction {
		case "FN":
			fn = operand
			binary[fn] = make([]string, 0)
			gotoPatch[fn] = make([]patch, 0)
			gotoLabels[fn] = make(map[string]int)
			vars[fn] = make(map[string]int, 0)
			varOffset = 1
			fnOrder = append(fnOrder, fn)
			continue
		case "VAR":
			vars[fn][operand] = varOffset
			varOffset++
		case "LABEL":
			gotoLabels[fn][operand] = len(binary[fn])
			continue
		}

		instBin := opcodes[instruction]
		var literal string
		if operand == "" {
			literal = fmt.Sprintf("%024b", 0)
		} else if instruction == "GOTO" {
			gotoPatch[fn] = append(gotoPatch[fn], patch{index: len(binary[fn]), label: operand})
		} else if instruction == "CALL" {
			fnPatch[fn] = append(fnPatch[fn], patch{index: len(binary[fn]), label: operand})
		} else if offset, exists := vars[fn][operand]; exists {
			literal = fmt.Sprintf("%024b", offset)
		} else if l, err := strconv.Atoi(operand); err == nil {
			literal = fmt.Sprintf("%024b", l)
		} else if strings.HasPrefix(operand, "0b") {
			v, _ := strconv.ParseInt(operand[2:], 2, 64)
			literal = fmt.Sprintf("%024b", v)
		} else if strings.HasPrefix(operand, "0x") {
			v, _ := strconv.ParseInt(operand[2:], 16, 64)
			literal = fmt.Sprintf("%024b", v)
		} else {
			panic("unknown literal: " + words[1])
		}

		binLine := literal + instBin
		binary[fn] = append(binary[fn], binLine)
		// fmt.Println("Line:", line, "- Binary: ", binLine)
	}

	bin := make([]string, 0)
	fnAddress := make(map[string]int)
	fnAddress[mainFnName] = 1
	address := len(binary[mainFnName]) + 2
	for _, fn := range fnOrder {
		if fn == mainFnName {
			continue
		}
		fnAddress[fn] = address
		address += len(binary[fn])
	}

	for _, fn := range fnOrder {
		lines := binary[fn]
		for _, p := range gotoPatch[fn] {
			lines[p.index] = fmt.Sprintf("%024b", fnAddress[fn]+gotoLabels[fn][p.label]) + opcodes["GOTO"]
		}
		for _, p := range fnPatch[fn] {
			lines[p.index] = fmt.Sprintf("%024b", fnAddress[p.label]) + opcodes["CALL"]
		}
		bin = append(bin, lines...)

		if fn == mainFnName {
			bin = append(bin, fmt.Sprintf("%032b", 0))
		}
	}

	writeFactAsmBin(fileName, bin)
	fmt.Println("Assembler done:", fileName)
}

func writeFactAsmBin(fileName string, bin []string) {
	path := filepath.Join(fileName)
	file, _ := os.Create(path)
	defer file.Close()

	for _, b := range bin {
		file.WriteString(b)
		file.WriteString("\n")
	}
}
