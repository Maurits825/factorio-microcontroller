package main

import (
	"fmt"
	"strings"
)

type parser struct {
	statements []statement

	statementIndex   int
	tokenIndex       int
	currentStatement *statement
	currentToken     *token

	functions map[string]function
	variables map[string]variable
}

type variable struct {
	name  string
	vtype string
}

type function struct {
	name       string
	args       []variable
	statements []statement
}

func initParser(statements []statement) *parser {
	return &parser{
		statements:       statements,
		currentStatement: &statements[0],
		currentToken:     &statements[0].tokens[0],
		functions:        make(map[string]function),
		variables:        make(map[string]variable),
	}
}

func runParser(statements []statement) map[string]function {
	fmt.Println("Running parser")

	p := initParser(statements)

	funcs := p.parseFuncDeclarations()

	//TODO now we start parsing each statment per function
	//goal is to output a list of "parsed" statement with some info for each instuction
	p.parseFunctions(funcs)

	return funcs
}

func (p *parser) parseFuncDeclarations() map[string]function {
	for p.peek() != nil {
		switch p.currentToken.tokenType {
		case tokenFunc:
			p.handleFuncDeclaration()
		//TODO we also handle the "static" scope here?
		default:
			p.next()
		}
	}

	return p.functions
}

func (p *parser) peek() *token {
	if p.tokenIndex+1 >= len(p.currentStatement.tokens) {
		if p.statementIndex+1 >= len(p.statements) {
			return nil
		}
		return &p.statements[p.statementIndex+1].tokens[0]
	}

	return &p.currentStatement.tokens[p.tokenIndex+1]
}

func (p *parser) next() {
	if p.tokenIndex+1 >= len(p.currentStatement.tokens) {
		if p.statementIndex+1 >= len(p.statements) {
			p.currentToken = nil
			return
		}
		p.statementIndex += 1
		p.tokenIndex = 0
		p.currentStatement = &p.statements[p.statementIndex]
	} else {
		p.tokenIndex += 1
	}

	p.currentToken = &p.currentStatement.tokens[p.tokenIndex]
}

func (p *parser) formatErrorToken() string {
	lineNumber := fmt.Sprintf("Line %d: ", p.currentStatement.lineNumber)
	offset := len(lineNumber)
	tokenIndicator := strings.Repeat(" ", offset+p.currentToken.column)
	tokenIndicator += "v"
	err := fmt.Sprintf("%s\n%s%q",
		tokenIndicator,
		lineNumber,
		p.currentStatement.rawLine)
	return err
}

func (p *parser) panicToken(msg string) {
	err := fmt.Sprintf("%s\n%s", msg, p.formatErrorToken())
	panic(err)
}

func (p *parser) expect(ttype tokenType) *token { //TODO should we expect also with value?
	if p.currentToken.tokenType != ttype {
		err := fmt.Sprintf("expected %v, got %v('%v')", tokenTypeName[ttype], tokenTypeName[p.currentToken.tokenType], p.currentToken.value)
		p.panicToken(err)
	}

	t := p.currentToken
	p.next()
	return t
}

// TODO clean this function up a bit?
func (p *parser) handleFuncDeclaration() {
	p.expect(tokenFunc)
	fName := p.expect(tokenIdentifier).value

	args := []variable{}

	//todo handle ptr receiver
	p.expect(tokenParenOpen)
	for {
		if p.currentToken.tokenType == tokenParenClose {
			break
		}
		if p.currentToken.tokenType == tokenComma || p.currentToken.tokenType == tokenNewLine {
			p.next()
			continue
		}

		varName := p.expect(tokenIdentifier).value
		//TODO proper typing, just stringify now
		varType := ""
		for {
			if p.currentToken.tokenType == tokenComma || p.currentToken.tokenType == tokenParenClose {
				break
			}

			varType += p.currentToken.value
			p.next()
		}
		args = append(args, variable{name: varName, vtype: varType})
	}
	p.expect(tokenParenClose)

	//TODO handle return type

	p.expect(tokenBraceOpen)
	p.expect(tokenNewLine)
	statements := []statement{}

	//TODO check return syntax at end? missing ret, ret with no type, wrong ret type
	bracketLevel := 1
	for p.peek() != nil {
		if bracketLevel == 0 {
			break
		}

		switch p.currentToken.tokenType {
		case tokenBraceOpen:
			bracketLevel++
		case tokenBraceClose:
			bracketLevel--
		case tokenNewLine:
			statements = append(statements, *p.currentStatement) //TODO mem perf of this
		}
		p.next()
	}
	p.expect(tokenNewLine)
	p.functions[fName] = function{name: fName, args: args, statements: statements}
}

func (p *parser) parseFunctions(functions map[string]function) {
	for _, f := range functions {
		p := initParser(f.statements)

		//TODO for/if and stuff are always first token of statement -> just check that?
		//Then we just run ast?
		for p.peek() != nil {
			switch p.currentToken.tokenType {
			case tokenFor:
				p.handleForLoop()
			case tokenIf:
				//TODO
			default:
				//todo run ast?
			}
		}
	}
}

func (p *parser) handleForLoop() {

	p.expect(tokenFor)
	// loopVarName := p.expect(tokenIdentifier).value

	//TODO simple for now
	p.expect(tokenDefine)
	p.expect(tokenRange)

	//TODO can be int literal or identifier or expression...
	//we need a generic way to handle loop info
	//exp for init, cond and post
}
