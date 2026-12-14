package main

import (
	"bufio"
	"strconv"
	"strings"
	"testing"
)

type functionMock struct {
	mock func(...int) int
}

// todo maybe move to ast
func parseNode(node node, fnMocks map[string]functionMock, varMocks map[string]int) int {
	operands := []int{}
	if node.t != nil {
		if node.t.tokenType == tokenIdentifierVar {
			if value, exists := varMocks[node.t.value]; exists {
				return value
			}
		}
		op, _ := strconv.Atoi(node.t.value)
		return op
	} else {
		for i := range node.operands {
			op := parseNode(*node.operands[i], fnMocks, varMocks)
			operands = append(operands, op)
		}
	}

	if node.operator.tokenType == tokenIdentifierFn {
		if fnMock, exists := fnMocks[node.operator.value]; exists {
			r := fnMock.mock(operands...)
			return r
		}
	}

	//todo assume two operands
	op1 := operands[0]
	op2 := operands[1]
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

func lexerString(exp string) []statement {
	reader := bufio.NewReader(strings.NewReader(exp))
	statements := runLexer(reader)
	return statements
}

func setupAst(exp string) node {
	statements := lexerString(exp)
	p := initParser(statements)

	n := createAst(p, tokenNewLine)
	return n
}

func checkExprString(t *testing.T, exp string, expected int, fnMocks map[string]functionMock, varMocks map[string]int) {
	n := setupAst(exp)
	r := parseNode(n, fnMocks, varMocks)

	if r != expected {
		t.Errorf("Expected %v, got %v %q", expected, r, exp)
	}
}

func setupFnMocks(p *parser) map[string]functionMock {
	sumValuesFnName := "sumValues"
	p.functions[sumValuesFnName] = function{
		name: sumValuesFnName,
		args: []variable{
			{"v1", "int"},
			{"v2", "int"},
			{"v3", "int"},
		}}
	multValuesFnName := "multValues"
	p.functions[multValuesFnName] = function{
		name: multValuesFnName,
		args: []variable{
			{"v1", "int"},
			{"v2", "int"},
			{"v3", "int"},
			{"v4", "int"},
		}}

	fnMocks := map[string]functionMock{
		sumValuesFnName: {
			mock: func(values ...int) int {
				sum := 0
				for i := range values {
					sum += values[i]
				}
				return sum
			},
		},
		multValuesFnName: {
			mock: func(values ...int) int {
				sum := 1
				for i := range values {
					sum *= values[i]
				}
				return sum
			},
		},
	}

	return fnMocks
}
func TestAstBasicOps(t *testing.T) {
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
		{"((1+1)*3+4-(4/2))*(2+3)*2", 80},

		{"((1+1))", 2},
		{"(((1)+((1))))", 2},
		{"(((1)))+1", 2},
	}

	for _, params := range testParams {
		checkExprString(t, params.exp, params.r, map[string]functionMock{}, map[string]int{})
	}
}
func TestAstFunc(t *testing.T) {
	testParams := []struct {
		exp string
		r   int
	}{
		{"5+sumValues(1,2,3)+4\n", 15},
		{"1+5*sumValues(1,2,3)-1\n", 30},
		{"sumValues(1,2,3)\n", 6},
		{"sumValues((1+2)*2,2,(3+2))\n", 13},
		{"sumValues(1+2,2,3)\n", 8},
		{"sumValues(1+2,2*3,8/4)\n", 11},

		{"sumValues(multValues(1,2,3,4),1,1)\n", 26},
		{"sumValues(sumValues(1,sumValues(1,1,1),1),1,sumValues(1,1,1))\n", 9},
		{"sumValues(1,2,((3+2)))\n", 8},
		{"sumValues(1,2,sumValues(1,2,3))\n", 9},
		{"sumValues(1,2,((3+multValues(1,1,1,3))))\n", 9},
	}

	for _, params := range testParams {
		statements := lexerString(params.exp)
		p := initParser(statements)
		fnMocks := setupFnMocks(p)

		n := createAst(p, tokenNewLine)
		r := parseNode(n, fnMocks, map[string]int{})

		if r != params.r {
			t.Errorf("Expected %v, got %v %q", params.r, r, params.exp)
		}
	}
}

func TestAstVar(t *testing.T) {
	testParams := []struct {
		exp string
		r   int
	}{
		{"5+i\n", 8},
		{"x\n", 4},
		{"1+i+x+2\n", 10},
		{"i*x\n", 12},
	}

	for _, params := range testParams {
		statements := lexerString(params.exp)
		p := initParser(statements)

		varMocks := map[string]int{
			"i": 3,
			"x": 4,
		}
		for name := range varMocks {
			p.variables[name] = variable{name: name, vtype: "int"}
		}

		n := createAst(p, tokenNewLine)
		r := parseNode(n, map[string]functionMock{}, varMocks)

		if r != params.r {
			t.Errorf("Expected %v, got %v %q", params.r, r, params.exp)
		}
	}
}

func TestAstVarDefine(t *testing.T) {
	testParams := []struct {
		exp string
		r   int
	}{
		{"i:=1\n", 1},
		{"i:=1+2\n", 3},
		{"i:=1+2*3\n", 7},
	}

	for _, params := range testParams {
		statements := lexerString(params.exp)
		p := initParser(statements)

		n := createAst(p, tokenNewLine)

		if n.operator.tokenType != tokenDefine {
			t.Errorf("Expected define %q", params.exp)
		}
		if n.operands[0].t.value != "i" {
			t.Errorf("Expected i %q", params.exp)
		}

		r := parseNode(*n.operands[1], map[string]functionMock{}, map[string]int{})

		if r != params.r {
			t.Errorf("Expected %v, got %v %q", params.r, r, params.exp)
		}
	}
}

//TODO test conditional?
