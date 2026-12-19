package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

var aluOps = []string{
	"ADD", "SUB", "MUL", "DIV",
	"MOD", "INCR", "DECR",
	"ROL", "ROR",
	"AND", "OR",
}
var branchingOps = []string{
	"GRT", "LESS", "EQ",
	"CALL", "RET", "GOTO",
}

var otherOps = []string{
	"NOP", "PULSE",
}

var igpuOps = []string{
	"IGRENDER", "IGDRAWPL", "IGDRAWPF", "IGCLEAR", "IGDRAWVL",
	"IGDRAWVF", "IGDRAWHL", "IGDRAWHF", "IGDRAWRL", "IGDRAWRF",
	"IGSETFL", "IGSETFF", "IGSAVE", "IGLOAD",
}

type factState struct {
	wRegister       int
	fMemory         []int
	pc              int
	fnStack         stack[int]
	varStack        stack[int]
	varOffset       int
	outputRegisters []int
	inputValues     []int
}

type debugInfo struct {
	rawLine    string
	asmLine    string
	lineNumber int
	tokenCol   int
}

func getReverseOpcodes() map[string]string {
	opcodes := loadOpcodeTable()
	r := make(map[string]string)
	for op, bin := range opcodes {
		r[bin] = op
	}

	return r
}

func simulate(binary []string, debug *[]debugInfo) {
	opcodes := getReverseOpcodes()
	state := factState{
		fMemory: make([]int, 500),
		fnStack: stack[int]{}, varStack: stack[int]{0},
		outputRegisters: make([]int, 2), inputValues: make([]int, 2),
		pc: 1,
	}

	isDebug := debug != nil

	var prevState factState
	cycleCount := 0
	for {
		bin := binary[state.pc-1]
		literal, _ := strconv.ParseInt(bin[:24], 2, 64) // todo error
		opcode := opcodes[bin[24:]]

		if isDebug {
			prevState = state.clone()
		}

		halt := state.execute(opcode, int(literal))

		if isDebug {
			prevDebug := (*debug)[prevState.pc]
			l := strings.TrimSpace(prevDebug.rawLine)

			fmt.Printf("Cycle: %d\n", cycleCount)
			fmt.Printf("Program count: %d -> %d\n", prevState.pc-1, state.pc-1)
			col := max(prevDebug.tokenCol-2, 0)
			fmt.Printf("Line %d: %s-->%s\n", prevDebug.lineNumber, l[:col], l[col:])
			fmt.Printf("Opcode: %s %d\n", opcode, literal)
			fmt.Printf("W: %d -> %d\n", prevState.wRegister, state.wRegister)
			fmt.Printf("Output: [%d->%d, %d->%d]\n",
				prevState.outputRegisters[0], state.outputRegisters[0],
				prevState.outputRegisters[1], state.outputRegisters[1],
			)
			//TODO track scope based on fnStack --> we need fn addresses?
			//TODO track variable?

			fmt.Println("")
		}

		cycleCount++

		if halt {
			fmt.Println("Halted after cycles:", cycleCount)
			return
		}
	}
}

func (s *factState) execute(opcode string, literal int) bool {
	switch {
	case opcode == "HALT":
		if literal == 1 {
			s.pc++
			return false
		} else {
			return true
		}

	case containsAny(aluOps, opcode):
		s.aluOp(opcode, literal)
	case containsAny(branchingOps, opcode):
		s.branchingOp(opcode, literal)
	case containsAny(otherOps, opcode):
		s.pc++
	case containsAny(igpuOps, opcode):
		//todo
	case strings.Contains(opcode, "MOV") || opcode == "VAR":
		s.memOp(opcode, literal)
	case strings.Contains(opcode, "WOUT"):
		s.outputOp(opcode, literal)
	case strings.Contains(opcode, "RIN"):
		//todo
	default:
		panic("unknown opcode: " + opcode)
	}

	return false
}

func (s *factState) branchingOp(opcode string, literal int) {
	if containsAny([]string{"GRT", "LESS", "EQ"}, opcode) {
		inputA := s.wRegister
		var inputB int

		split := strings.Split(opcode, ",")
		if split[0][len(split[0])-1:] == "F" {
			inputB = s.readFMem(literal)
		} else {
			inputB = literal
		}

		skip := false
		switch {
		case strings.Contains(opcode, "GRT"):
			if !(inputA > inputB) {
				skip = true
			}
		case strings.Contains(opcode, "LESS"):
			if !(inputA < inputB) {
				skip = true
			}
		case strings.Contains(opcode, "EQ"):
			if !(inputA == inputB) {
				skip = true
			}
		default:
			panic("unknown branching op: " + opcode)
		}

		if skip {
			count, _ := strconv.Atoi(split[1])
			s.pc += count + 2
		} else {
			s.pc++
		}

	} else if opcode == "CALL" {
		s.fnStack.push(s.pc + 1)
		s.varStack.push(s.varStack.peek() + s.varOffset)
		s.pc = literal

	} else if opcode == "GOTO" {
		s.pc = literal

	} else if strings.Contains(opcode, "RET") {
		switch opcode {
		case "RETLW":
			s.wRegister = literal
		case "RETFW":
			s.wRegister = s.readFMem(literal)
		case "RET":
		default:
			panic("unknown return op: " + opcode)
		}

		s.pc = s.fnStack.pop()
		s.varStack.pop()

	} else {
		panic("unknown branching op: " + opcode)
	}
}

func (s *factState) memOp(opcode string, literal int) {
	var store string
	var address, value int

	switch opcode {
	case "VAR":
		s.varOffset = literal
		s.pc++
		return
	case "MOVLW":
		store = "W"
		address = 0
		value = literal
	case "MOVWF":
		store = "F"
		address = literal
		value = s.wRegister
	case "MOVFW":
		store = "W"
		address = literal
		value = s.readFMem(address)
	case "MOVLF":
		store = "F"
		address = s.wRegister
		value = literal
	default:
		panic("unknown mem op: " + opcode)
	}

	s.storeAtReg(store, address, value)
	s.pc++
}

func (s *factState) aluOp(opcode string, literal int) {
	store, load := getAluReg(opcode)

	inputA := s.wRegister
	inputB := s.loadFromReg(load, literal)

	var result int
	switch {
	case strings.Contains(opcode, "ADD"):
		result = inputA + inputB
	case strings.Contains(opcode, "SUB"):
		result = inputA - inputB
	case strings.Contains(opcode, "MUL"):
		result = inputA * inputB
	case strings.Contains(opcode, "DIV"):
		result = inputA / inputB
	case strings.Contains(opcode, "MOD"):
		result = inputA % inputB
	case strings.Contains(opcode, "INCR"):
		result = s.readFMem(literal) + 1
		store = "F"
	case strings.Contains(opcode, "DECR"):
		result = s.readFMem(literal) - 1
		store = "F"
	case strings.Contains(opcode, "ROL"):
		if load == "F" {
			result = inputB << 1
		} else {
			result = inputA << inputB
		}
	case strings.Contains(opcode, "ROR"):
		if load == "F" {
			result = inputB >> 1
		} else {
			result = inputA >> inputB
		}
	case strings.Contains(opcode, "AND"):
		result = inputA & inputB
	case strings.Contains(opcode, "OR"):
		result = inputA | inputB
	default:
		panic(fmt.Errorf("unknown ALU operation: %s", opcode))
	}

	s.storeAtReg(store, literal, result)
	s.pc++
}

func (s *factState) outputOp(opcode string, literal int) {
	split := strings.Split(opcode, ",")
	regIndex, _ := strconv.Atoi(split[1])
	load := split[0][len(split[0])-1:]

	switch load {
	case "L":
		s.outputRegisters[regIndex-1] = literal
	case "W":
		s.outputRegisters[regIndex-1] = s.wRegister
	default:
		s.outputRegisters[regIndex-1] = s.readFMem(literal)
	}

	s.pc++
}

func getAluReg(opcode string) (string, string) {
	var store, load string
	if strings.Contains(opcode, ",") {
		split := strings.Split(opcode, ",")
		s := len(split)
		store = split[s-1]
		load = split[s-2][len(split[s-2])-1:]
	} else {
		store = "W"
		load = "L"
	}

	return store, load
}

func (s *factState) loadFromReg(reg string, literal int) int {
	var value int

	switch reg {
	case "F", "f":
		value = s.readFMem(literal)
	case "L", "l":
		value = literal
	default:
		panic("invalid load reg: " + reg)
	}

	return value
}
func (s *factState) storeAtReg(reg string, address int, value int) int {
	switch reg {
	case "F", "f":
		s.writeFMem(address, value)
	case "W", "w":
		s.wRegister = value
	default:
		panic("invalid store reg: " + reg)
	}

	return value
}

func (s *factState) readFMem(address int) int {
	return s.fMemory[address+s.varStack.peek()]
}

func (s *factState) writeFMem(address int, value int) {
	s.fMemory[address+s.varStack.peek()] = value
}

func containsAny(substrings []string, s string) bool {
	for _, sub := range substrings {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

func (f factState) clone() factState {
	return factState{
		wRegister:       f.wRegister,
		fMemory:         slices.Clone(f.fMemory),
		pc:              f.pc,
		fnStack:         f.fnStack.clone(),
		varStack:        f.varStack.clone(),
		varOffset:       f.varOffset,
		outputRegisters: slices.Clone(f.outputRegisters),
		inputValues:     slices.Clone(f.inputValues),
	}
}
