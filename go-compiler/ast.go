package main

import (
	"fmt"
	"slices"
)

type node struct {
	operator *token
	operands []*node

	t *token

	column int //col of the char in original statement
}

// TODO move stack to somewhere else?
type stack[T any] []T

func (s *stack[T]) push(v T) {
	*s = append(*s, v)
}
func (s *stack[T]) pop() T {
	l := len(*s)
	r := (*s)[l-1]
	*s = (*s)[:l-1]
	return r
}

func (s stack[T]) peek() T {
	return s[len(s)-1]
}

func (s stack[T]) clone() stack[T] {
	return stack[T](slices.Clone(s))
}

const emptyPrecedence = "None"

var emptyToken = token{tokenType: tokenOperator, value: emptyPrecedence}

// TODO improve this?
var precedence = map[string]int{
	emptyPrecedence: 0,

	":=": 1,
	"=":  1,

	">":  2,
	"<":  2,
	"==": 2,
	">=": 2,
	"<=": 2,
	"!=": 2,

	"&&": 3,
	"||": 3,

	"+": 4,
	"-": 4,
	"*": 5,
	"/": 5,
}

func createNode(operands *stack[node], operators *stack[token], operandCount int) {
	operator := operators.pop()
	nodes := make([]*node, operandCount)
	for i := range operandCount {
		op := operands.pop()
		nodes[operandCount-i-1] = &op
	}

	n := node{operator: &operator, operands: nodes}
	operands.push(n)
}

// TODO handle unary op???
func createAst(p *parser, stopToken tokenType) node { //TODO this vs fn receiver?
	operators := stack[token]{emptyToken}
	operands := stack[node]{}
	parenLevel := 0

	col := p.currentToken.column

	for {
		switch p.currentToken.tokenType {
		case tokenIntLiteral, tokenStrLiteral:
			operands.push(node{t: p.currentToken})
		case tokenIdentifier, tokenAsm:
			if f, exists := p.functions[p.currentToken.value]; exists || p.currentToken.tokenType == tokenAsm {
				//TODO assume proper syntax
				argsCount := len(f.args)

				//TODO how to handle/mock these fn
				if p.currentToken.tokenType == tokenAsm {
					argsCount = 2
				}

				p.currentToken.tokenType = tokenIdentifierFn
				operators.push(*p.currentToken)

				p.next()
				p.expect(tokenParenOpen)
				for range argsCount - 1 {
					n := createAst(p, tokenComma)
					p.expect(tokenComma)
					operands.push(n)
				}
				n := createAst(p, tokenParenClose)
				p.expect(tokenParenClose)
				operands.push(n)

				createNode(&operands, &operators, argsCount)
				continue
			} else if _, exists := p.variables[p.currentToken.value]; exists {
				p.currentToken.tokenType = tokenIdentifierVar
				operands.push(node{t: p.currentToken})
			} else if p.peek().tokenType == tokenDefine {
				operands.push(node{t: p.currentToken})
				//TODO should ast do this? when to we resolve the type?
				p.variables[p.currentToken.value] = variable{name: p.currentToken.value, vtype: ""}
			} else {
				p.panicToken(fmt.Sprintf("undefined identifier %q", p.currentToken.value))
			}
		case tokenOperator, tokenDefine, tokenComparisonOperator, tokenLogicalOperator:
			if precedence[p.currentToken.value] > precedence[operators.peek().value] {
				operators.push(*p.currentToken)
			} else {
				for precedence[p.currentToken.value] <= precedence[operators.peek().value] {
					createNode(&operands, &operators, 2) //assume two
				}
				operators.push(*p.currentToken)
			}
		case tokenParenOpen:
			operators.push(emptyToken)
			parenLevel++
		case tokenParenClose:
			for operators.peek().value != emptyPrecedence {
				createNode(&operands, &operators, 2) //TODO unary ops?
			}
			operators.pop()
			parenLevel--
		case tokenComma:
			//TODO?
		}

		//TODO othercases to break if exp is in middle of if/for/fn args...
		if p.peek() == nil {
			break
		}

		//TODO scuffed... we check twice
		if p.currentToken.tokenType == stopToken {
			if !(stopToken == tokenParenClose && parenLevel > 0) {
				// p.next()
				// continue
				break
			}
			// break
		}
		p.next()
		//TODO stopToken might have to be a list? -> make it a fn() bool type or something
		if p.currentToken.tokenType == stopToken {
			if stopToken == tokenParenClose && parenLevel > 0 {
				continue
			}
			break
		}
	}

	for len(operators) > 0 {
		if operators.peek().value == emptyPrecedence {
			operators.pop()
			continue
		}
		createNode(&operands, &operators, 2) //TODO??? 2??
	}

	operands[0].column = col
	return operands[0]
}
