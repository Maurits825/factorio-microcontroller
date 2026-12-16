package main

import (
	"fmt"
	"strconv"
	"strings"
)

type assemblyLines struct {
	lines     []string
	columns   []int
	statement *statement
}

type assembler struct {
	assemblyLines     []assemblyLines
	assemblyLineIndex int
	varOffset         int
	ifLabelId         int
	scope             stack[tokenType]
	ifLabels          stack[string]

	currentCol int
}

func assembleParsedNodes(parsedNodes []parsedNode, f function) []assemblyLines {
	asm := assembler{assemblyLines: make([]assemblyLines, len(parsedNodes)+1)}

	asm.assemblyLines[0] = assemblyLines{lines: make([]string, 0), statement: &f.funcDeclaration, columns: make([]int, 0)}
	asm.addAssemblyLine("FN " + f.name)
	if len(f.args) != 0 {
		for _, args := range f.args {
			//TODO better way to handle this, maybe have a func to always do offset++
			asm.addAssemblyLine("VAR " + args.name)
			asm.varOffset++
		}
	}
	asm.assemblyLineIndex++

	for _, parsedNode := range parsedNodes {
		asm.currentCol = parsedNode.n.column
		asm.assemblyLines[asm.assemblyLineIndex] = assemblyLines{lines: make([]string, 0), statement: parsedNode.statement, columns: make([]int, 0)}

		n := &parsedNode.n

		if n.t != nil && n.t.tokenType == tokenBraceClose {
			switch asm.scope.pop() {
			case tokenIf:
				asm.addAssemblyLine("LABEL " + asm.ifLabels.pop())
			}

			asm.assemblyLineIndex++
			continue
		}

		switch parsedNode.n.operator.tokenType {
		case tokenDefine:
			asm.varOffset++
			asm.addAssemblyLine("VAR " + n.operands[0].t.value)
			varName := asm.resolveNode(n.operands[1])
			if varName != "W" {
				asm.addAssemblyLine("MOVFW " + varName)
			}
			asm.addAssemblyLine("MOVWF " + n.operands[0].t.value)
		case tokenIdentifierFn:
			//todo
			if parsedNode.n.operator.value == "asm" {
				asm.addAssemblyLine(n.operands[0].t.value + " " + n.operands[1].t.value)
			} else {
				//If we are here, this is just a func call so no ret values right? -> top node op is fn call
				//TODO we still write the asm though to get ret value, delete those lines?
				asm.resolveNode(n)
			}
		case tokenIf:
			//TODO becasue of "W" this can mess up, remove putting stuff in W for now? later optimization maybe
			//just that every a:= 1 will have an extra var
			//or we check here if its W, then create a var
			left := asm.resolveNode(n.operands[0].operands[0])
			if left == "W" {
				varName := "TEMP_VAR_" + strconv.Itoa(asm.varOffset+1)
				asm.addAssemblyLine("VAR " + varName)
				asm.addAssemblyLine("MOVWF " + varName)
				asm.varOffset++

				left = varName
			}

			right := asm.resolveNode(n.operands[0].operands[1])
			if right != "W" {
				asm.addAssemblyLine("MOVFW " + right)
			}

			//now we have left in left and right in W
			switch n.operands[0].operator.value {
			case "<=": //left<W
				asm.addAssemblyLine("LESSWF,0 " + left)
			}
			label := "IF_END_" + strconv.Itoa(asm.ifLabelId)
			asm.ifLabelId++
			asm.addAssemblyLine("GOTO " + label)
			asm.scope.push(tokenIf)
			asm.ifLabels.push(label)
		case tokenFor:
			//todo
		case tokenReturn:
			if len(n.operands) == 0 {
				asm.addAssemblyLine("RET")
			} else {
				varName := asm.resolveNode(n.operands[0])
				if varName == "W" {
					varName = "TEMP_VAR_" + strconv.Itoa(asm.varOffset+1)
					asm.addAssemblyLine("VAR " + varName)
					asm.addAssemblyLine("MOVWF " + varName)
					asm.varOffset++
				}
				asm.addAssemblyLine("RETFW " + varName)
			}
		}

		asm.assemblyLineIndex++
	}

	//asm.printAssemblyInfo()
	return asm.assemblyLines
}

func (asm *assembler) resolveNode(n *node) string {
	opVar := make([]string, len(n.operands))
	opType := make([]string, len(n.operands))
	for i, operand := range n.operands {
		if operand.t == nil {
			opVar[i] = asm.resolveNode(operand)
			opType[i] = "F"
		} else {
			opVar[i] = operand.t.value
			switch operand.t.tokenType {
			case tokenIdentifierVar:
				opType[i] = "F"
			case tokenIntLiteral:
				opType[i] = "L"
			default:
				panic("unexpected token type, not VAR/LITERAL") //TODO
			}
		}
	}

	if n.operands != nil {
		asm.currentCol = n.operands[0].column
	}
	if n.operator != nil {
		asm.currentCol = n.operator.column
	}

	//special case like "a := 3" or "if n <= 1" (node has just a token), we just store in W
	if n.operator == nil {
		switch n.t.tokenType {
		case tokenIdentifierVar:
			asm.addAssemblyLine("MOVFW " + n.t.value)
		case tokenIntLiteral:
			asm.addAssemblyLine("MOVLW " + n.t.value)
		}
		return "W"
	}

	switch n.operator.tokenType {
	case tokenOperator:
		switch n.operator.value {
		case "+":
			asm.addAssemblyLine("MOV" + opType[0] + "W " + opVar[0])
			asm.addAssemblyLine("ADDW" + opType[1] + ",w " + opVar[1])
		case "-":
			asm.addAssemblyLine("MOV" + opType[0] + "W " + opVar[0])
			asm.addAssemblyLine("SUBW" + opType[1] + ",w " + opVar[1])
		}
		varName := "TEMP_VAR_" + strconv.Itoa(asm.varOffset+1)
		asm.addAssemblyLine("VAR " + varName)
		asm.addAssemblyLine("MOVWF " + varName)
		asm.varOffset++
		return varName

	case tokenIdentifierFn:
		for i := range opVar {
			asm.addAssemblyLine("MOV" + opType[i] + "W " + opVar[i])
			asm.addAssemblyLine("MOVWF " + strconv.Itoa(asm.varOffset+1))
		}

		asm.addAssemblyLine("CALL " + n.operator.value)
		varName := "TEMP_VAR_" + strconv.Itoa(asm.varOffset+1)
		asm.addAssemblyLine("VAR " + varName)
		asm.addAssemblyLine("MOVWF " + varName)
		asm.varOffset++
		return varName
	}

	panic("TODO we shouldnt be here???")
}

func (asm *assembler) addAssemblyLine(l string) {
	asm.assemblyLines[asm.assemblyLineIndex].lines = append(asm.assemblyLines[asm.assemblyLineIndex].lines, l)
	asm.assemblyLines[asm.assemblyLineIndex].columns = append(asm.assemblyLines[asm.assemblyLineIndex].columns, asm.currentCol)
}

func (asm *assembler) printAssemblyInfo() {
	for _, asmLines := range asm.assemblyLines {
		fmt.Printf("Line %d: %s\n", asmLines.statement.lineNumber, strings.TrimSpace(asmLines.statement.rawLine))
		fmt.Printf("  Assembly:\n")

		for _, assembly := range asmLines.lines {
			fmt.Printf("    %s\n", assembly)
		}

		fmt.Println("")
	}
}
