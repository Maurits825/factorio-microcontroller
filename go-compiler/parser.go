package main

import (
	"fmt"
	"os"
	"path/filepath"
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
	name            string
	args            []variable
	returnType      string
	funcDeclaration statement
	statements      []statement
}

type parsedNode struct {
	n         node
	statement *statement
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

func runParser(statements []statement) [][]assemblyLines { //TODO encase this type maybe? with other data?
	fmt.Println("Running parser")

	p := initParser(statements)

	funcs := p.parseFuncDeclarations()

	assembly := parseAndAssembleFunctions(funcs)
	return assembly
}

// TODO where to put -- move this
func writeAssemblyToFile(fileName string, assembly [][]assemblyLines, addInfo bool) {
	path := filepath.Join(fileName)
	file, _ := os.Create(path)

	defer file.Close()

	file.WriteString("CALL main\n") //TODO surely a better place, we need this right?
	file.WriteString("\n")
	for i := range assembly {
		for j := range assembly[i] {
			if addInfo {
				s := assembly[i][j].statement
				l := fmt.Sprintf("Line %d: %s", s.lineNumber, strings.TrimSpace(s.rawLine))
				file.WriteString("// --- " + l + " ---\n")
			}
			lastCol := 0
			for k := range assembly[i][j].lines {
				if addInfo {
					col := max(assembly[i][j].columns[k]-2, 0)
					if col != lastCol {
						s := assembly[i][j].statement
						l := strings.TrimSpace(s.rawLine)
						file.WriteString("\n//" + l[:col] + "-->" + l[col:] + "\n")
					}
					lastCol = col
				}
				file.WriteString(assembly[i][j].lines[k] + "\n")
			}
			if addInfo {
				file.WriteString("\n\n")
			}
		}
		file.WriteString("END\n") //TODO surely a better place, hack it in here for now
		file.WriteString("\n")
	}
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
		// strings.TrimSpace(p.currentStatement.rawLine),
		p.currentStatement.rawLine,
	)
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
	fnDecl := p.currentStatement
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
	retType := "nil"
	if p.currentToken.tokenType == tokenIdentifier {
		//TODO proper typing, just stringify now
		retType = ""
		for {
			if p.currentToken.tokenType == tokenBraceOpen {
				break
			}

			retType += p.currentToken.value
			p.next()
		}
	}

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
	p.functions[fName] = function{
		name: fName, args: args, statements: statements, returnType: retType, funcDeclaration: *fnDecl,
	}
}

func parseAndAssembleFunctions(functions map[string]function) [][]assemblyLines {
	assembly := make([][]assemblyLines, 0)
	for _, f := range functions {
		parsedNodes := createParsedNodes(f, functions)
		assemblyLines := assembleParsedNodes(parsedNodes, f)
		assembly = append(assembly, assemblyLines)
	}

	return assembly
}

func createParsedNodes(f function, fnMap map[string]function) []parsedNode {
	parsedNodes := []parsedNode{}

	//TODO make a new parser here or not?
	p := initParser(f.statements)
	p.functions = fnMap

	//TODO more things with input args?
	for i := range f.args {
		p.variables[f.args[i].name] = f.args[i]
	}

	//TODO BUG p.currentStatement is next statement, fix in appends() --> this still bugged???
	for p.peek() != nil {
		statement := p.currentStatement
		switch p.currentToken.tokenType {
		case tokenFor:
			n := p.handleForLoop()
			parsedNodes = append(parsedNodes, parsedNode{n: n, statement: statement})
		case tokenIf:
			n := node{operator: p.currentToken, operands: make([]*node, 1)}
			p.next()
			condN := createAst(p, tokenBraceOpen)
			p.expect(tokenBraceOpen)
			p.expect(tokenNewLine)
			n.operands[0] = &condN
			parsedNodes = append(parsedNodes, parsedNode{n: n, statement: statement})
		case tokenBraceClose:
			parsedNodes = append(parsedNodes, parsedNode{n: node{t: p.currentToken}, statement: statement})
			p.next()
			p.expect(tokenNewLine)
		case tokenReturn:
			n := node{operator: p.currentToken, operands: make([]*node, 1)}
			p.next()
			retN := createAst(p, tokenNewLine)
			p.expect(tokenNewLine)
			n.operands[0] = &retN
			parsedNodes = append(parsedNodes, parsedNode{n: n, statement: statement})
		default:
			n := createAst(p, tokenNewLine)
			p.expect(tokenNewLine)
			parsedNodes = append(parsedNodes, parsedNode{n: n, statement: statement})
		}
	}

	return parsedNodes
}

func (p *parser) handleForLoop() node {
	f := p.expect(tokenFor)

	//TODO should createAst eat the stopToken?
	init := createAst(p, tokenSemiColon)
	p.expect(tokenSemiColon)
	condition := createAst(p, tokenSemiColon)
	p.expect(tokenSemiColon)
	post := createAst(p, tokenBraceOpen)
	p.expect(tokenBraceOpen)

	p.expect(tokenNewLine) //TODO check if this is always the case?

	n := node{
		operator: f,
		operands: []*node{&init, &condition, &post},
	}

	return n
}
