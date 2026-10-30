package main

type node struct {
	operator *token
	operands []*node

	t *token
}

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

const emptyPrecedence = "None"

var emptyToken = token{tokenType: tokenOperator, value: emptyPrecedence}

var precedence = map[string]int{
	emptyPrecedence: 0,
	"+":             1,
	"-":             1,
	"*":             2,
	"/":             2,
}

// TODO review this...
func createNode(operands *stack[node], operators *stack[token]) {
	op := operators.pop()
	op2 := operands.pop()
	node := node{operator: &op, operands: []*node{&op2}}
	if op.tokenType == tokenOperator {
		op1 := operands.pop()
		node.operands = append(node.operands, &op1)
	}

	operands.push(node)
}

// TODO handle unary op???
func createAst(p *parser) node { //TODO this vs fn receiver?
	operators := stack[token]{emptyToken}
	operands := stack[node]{}

	for {
		switch p.currentToken.tokenType {
		case tokenIntLiteral:
			operands.push(node{t: p.currentToken})
		case tokenOperator:
			if precedence[p.currentToken.value] > precedence[operators.peek().value] {
				operators.push(*p.currentToken)
			} else {
				for precedence[p.currentToken.value] <= precedence[operators.peek().value] {
					createNode(&operands, &operators)
				}
				operators.push(*p.currentToken)
			}
		case tokenParenOpen:
			operators.push(emptyToken)
		case tokenParenClose:
			for operators.peek().value != emptyPrecedence {
				createNode(&operands, &operators)
			}
			operators.pop()
		}

		//TODO othercases to break if exp is in middle of if/for/fn args...
		if p.peek() == nil {
			break
		}
		p.next()
	}

	for len(operators) > 0 {
		if operators.peek().value == emptyPrecedence {
			operators.pop()
			continue
		}
		createNode(&operands, &operators)
	}

	return operands[0]
}
