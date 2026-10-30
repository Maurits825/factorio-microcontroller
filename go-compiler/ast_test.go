package main

import (
	"bufio"
	"strconv"
	"strings"
	"testing"
)

// todo maybe move to ast
func parseNode(node node) int {
	operands := []int{}
	if node.t != nil {
		op, _ := strconv.Atoi(node.t.value)
		return op
	} else {
		for i := range node.operands {
			op := parseNode(*node.operands[i])
			operands = append(operands, op)
		}
	}

	//todo assume two operands
	op1 := operands[1]
	op2 := operands[0]
	switch node.operator.value {
	case "+":
		return op1 + op2
	case "-":
		return op1 - op2
	case "*":
		return op1 * op2
	case "/":
		return op1 / op2
	}

	return 0
}

func checkExprString(t *testing.T, exp string, expected int) {
	reader := bufio.NewReader(strings.NewReader(exp))
	statements := runLexer(reader)
	p := initParser(statements)

	n := createAst(p)

	r := parseNode(n)

	if r != expected {
		t.Errorf("FAIL: expected %v, got %v %q", expected, r, exp)
	}
}

func TestAst(t *testing.T) {
	testParams := []struct {
		exp string
		r   int
	}{
		{"5+6", 11},
		{"33+11", 44},
		{"1+2+3", 6},
		{"3*4", 12},
		{"2*3*4", 24},
		{"10-3", 7},
		{"15-4-3", 8},
		{"16/2", 8},
		{"18/3/3", 2},
		{"3+4*2", 11},
		{"3+4/2", 5},
		{"3+4*2+3*2", 17},
		{"(3+4)*(2+3)*2", 70},
		{"((1+1)*3+4-(4/2))*(2+3)*2", 80},
	}

	for _, params := range testParams {
		checkExprString(t, params.exp, params.r)
	}
}
