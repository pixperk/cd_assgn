package parser

import (
	"strconv"

	"github.com/pixperk/cd_assgn/errors"
	"github.com/pixperk/cd_assgn/lexer"
)

type Parser struct {
	tokens  []lexer.Token
	pos     int
	Errors  *errors.ErrorCollector
}

func New(tokens []lexer.Token, errs *errors.ErrorCollector) *Parser {
	return &Parser{
		tokens: tokens,
		pos:    0,
		Errors: errs,
	}
}

// --- Helpers ---

func (p *Parser) peek() lexer.Token {
	if p.pos >= len(p.tokens) {
		return lexer.Token{Type: lexer.TOKEN_EOF}
	}
	return p.tokens[p.pos]
}

func (p *Parser) advance() lexer.Token {
	tok := p.peek()
	if p.pos < len(p.tokens) {
		p.pos++
	}
	return tok
}

func (p *Parser) check(t lexer.TokenType) bool {
	return p.peek().Type == t
}

func (p *Parser) match(types ...lexer.TokenType) bool {
	for _, t := range types {
		if p.check(t) {
			return true
		}
	}
	return false
}

func (p *Parser) expect(t lexer.TokenType, msg string) lexer.Token {
	if p.check(t) {
		return p.advance()
	}
	tok := p.peek()
	p.Errors.Add(tok.Line, tok.Col, "Parser", msg+" (got '"+tok.Literal+"')")
	return tok
}

func (p *Parser) synchronize() {
	for !p.check(lexer.TOKEN_EOF) {
		switch p.peek().Type {
		case lexer.TOKEN_FN, lexer.TOKEN_LET, lexer.TOKEN_IF, lexer.TOKEN_WHILE,
			lexer.TOKEN_RETURN, lexer.TOKEN_PRINT, lexer.TOKEN_READ, lexer.TOKEN_RBRACE:
			return
		}
		p.advance()
	}
}

// --- Parsing ---

func (p *Parser) Parse() *Program {
	prog := &Program{}
	for !p.check(lexer.TOKEN_EOF) {
		fn := p.parseFuncDecl()
		if fn != nil {
			prog.Functions = append(prog.Functions, fn)
		}
	}
	return prog
}

func (p *Parser) parseFuncDecl() *FuncDecl {
	line := p.peek().Line
	p.expect(lexer.TOKEN_FN, "expected 'fn'")

	nameTok := p.expect(lexer.TOKEN_IDENT, "expected function name")
	p.expect(lexer.TOKEN_LPAREN, "expected '(' after function name")

	var params []*Param
	if !p.check(lexer.TOKEN_RPAREN) {
		params = p.parseParamList()
	}
	p.expect(lexer.TOKEN_RPAREN, "expected ')' after parameters")

	var retType *TypeSpec
	if p.check(lexer.TOKEN_COLON) {
		p.advance()
		retType = p.parseType()
	}

	body := p.parseBlock()

	return &FuncDecl{
		Name:       nameTok.Literal,
		Params:     params,
		ReturnType: retType,
		Body:       body,
		Line:       line,
	}
}

func (p *Parser) parseParamList() []*Param {
	var params []*Param
	params = append(params, p.parseParam())
	for p.check(lexer.TOKEN_COMMA) {
		p.advance()
		params = append(params, p.parseParam())
	}
	return params
}

func (p *Parser) parseParam() *Param {
	nameTok := p.expect(lexer.TOKEN_IDENT, "expected parameter name")
	p.expect(lexer.TOKEN_COLON, "expected ':' after parameter name")
	typ := p.parseType()
	return &Param{Name: nameTok.Literal, Type: typ, Line: nameTok.Line}
}

func (p *Parser) parseType() *TypeSpec {
	line := p.peek().Line
	p.expect(lexer.TOKEN_INT, "expected type 'int'")
	if p.check(lexer.TOKEN_LBRACKET) {
		p.advance()
		sizeTok := p.expect(lexer.TOKEN_INT_LIT, "expected array size")
		size, _ := strconv.Atoi(sizeTok.Literal)
		p.expect(lexer.TOKEN_RBRACKET, "expected ']'")
		return &TypeSpec{Base: "int", ArraySize: size, Line: line}
	}
	return &TypeSpec{Base: "int", ArraySize: 0, Line: line}
}

func (p *Parser) parseBlock() *Block {
	line := p.peek().Line
	p.expect(lexer.TOKEN_LBRACE, "expected '{'")
	var stmts []Statement
	for !p.check(lexer.TOKEN_RBRACE) && !p.check(lexer.TOKEN_EOF) {
		stmt := p.parseStatement()
		if stmt != nil {
			stmts = append(stmts, stmt)
		}
	}
	p.expect(lexer.TOKEN_RBRACE, "expected '}'")
	return &Block{Stmts: stmts, Line: line}
}

func (p *Parser) parseStatement() Statement {
	switch p.peek().Type {
	case lexer.TOKEN_LET:
		return p.parseLetStmt()
	case lexer.TOKEN_IF:
		return p.parseIfStmt()
	case lexer.TOKEN_WHILE:
		return p.parseWhileStmt()
	case lexer.TOKEN_PRINT:
		return p.parsePrintStmt()
	case lexer.TOKEN_READ:
		return p.parseReadStmt()
	case lexer.TOKEN_RETURN:
		return p.parseReturnStmt()
	case lexer.TOKEN_IDENT:
		return p.parseIdentStmt()
	default:
		tok := p.peek()
		p.Errors.Add(tok.Line, tok.Col, "Parser", "unexpected token '"+tok.Literal+"'")
		p.synchronize()
		return nil
	}
}

func (p *Parser) parseLetStmt() *LetStmt {
	line := p.peek().Line
	p.advance() // consume 'let'
	nameTok := p.expect(lexer.TOKEN_IDENT, "expected variable name after 'let'")
	p.expect(lexer.TOKEN_COLON, "expected ':' after variable name")
	typ := p.parseType()

	var value Expression
	if p.check(lexer.TOKEN_ASSIGN) {
		p.advance()
		value = p.parseExpression()
	}

	return &LetStmt{Name: nameTok.Literal, Type: typ, Value: value, Line: line}
}

func (p *Parser) parseIfStmt() *IfStmt {
	line := p.peek().Line
	p.advance() // consume 'if'
	cond := p.parseExpression()
	then := p.parseBlock()

	var elseBlock *Block
	if p.check(lexer.TOKEN_ELSE) {
		p.advance()
		elseBlock = p.parseBlock()
	}

	return &IfStmt{Condition: cond, Then: then, Else: elseBlock, Line: line}
}

func (p *Parser) parseWhileStmt() *WhileStmt {
	line := p.peek().Line
	p.advance() // consume 'while'
	cond := p.parseExpression()
	body := p.parseBlock()
	return &WhileStmt{Condition: cond, Body: body, Line: line}
}

func (p *Parser) parsePrintStmt() *PrintStmt {
	line := p.peek().Line
	p.advance() // consume 'print'
	var items []Expression
	items = append(items, p.parseOutputItem())
	for p.check(lexer.TOKEN_COMMA) {
		p.advance()
		items = append(items, p.parseOutputItem())
	}
	return &PrintStmt{Items: items, Line: line}
}

func (p *Parser) parseOutputItem() Expression {
	if p.check(lexer.TOKEN_STRING_LIT) {
		tok := p.advance()
		return &StringLit{Value: tok.Literal, Line: tok.Line}
	}
	return p.parseExpression()
}

func (p *Parser) parseReadStmt() *ReadStmt {
	line := p.peek().Line
	p.advance() // consume 'read'
	nameTok := p.expect(lexer.TOKEN_IDENT, "expected variable name after 'read'")
	return &ReadStmt{Target: nameTok.Literal, Line: line}
}

func (p *Parser) parseReturnStmt() *ReturnStmt {
	line := p.peek().Line
	p.advance() // consume 'return'

	var value Expression
	if !p.check(lexer.TOKEN_RBRACE) && !p.check(lexer.TOKEN_EOF) {
		// Check if next token could start an expression
		if p.match(lexer.TOKEN_INT_LIT, lexer.TOKEN_STRING_LIT, lexer.TOKEN_IDENT,
			lexer.TOKEN_LPAREN, lexer.TOKEN_MINUS, lexer.TOKEN_NOT, lexer.TOKEN_TRUE, lexer.TOKEN_FALSE) {
			value = p.parseExpression()
		}
	}

	return &ReturnStmt{Value: value, Line: line}
}

// parseIdentStmt handles assignment (x = ..., x[i] = ...) and expression statements (fn calls)
func (p *Parser) parseIdentStmt() Statement {
	nameTok := p.advance() // consume identifier
	line := nameTok.Line

	// Array element assignment: x[i] = expr
	if p.check(lexer.TOKEN_LBRACKET) {
		p.advance()
		index := p.parseExpression()
		p.expect(lexer.TOKEN_RBRACKET, "expected ']'")
		p.expect(lexer.TOKEN_ASSIGN, "expected '='")
		value := p.parseExpression()
		return &AssignStmt{Target: nameTok.Literal, Index: index, Value: value, Line: line}
	}

	// Simple assignment: x = expr
	if p.check(lexer.TOKEN_ASSIGN) {
		p.advance()
		value := p.parseExpression()
		return &AssignStmt{Target: nameTok.Literal, Index: nil, Value: value, Line: line}
	}

	// Function call as statement: foo(args)
	if p.check(lexer.TOKEN_LPAREN) {
		p.advance()
		var args []Expression
		if !p.check(lexer.TOKEN_RPAREN) {
			args = p.parseArgList()
		}
		p.expect(lexer.TOKEN_RPAREN, "expected ')'")
		return &ExprStmt{
			Expr: &CallExpr{Function: nameTok.Literal, Args: args, Line: line},
			Line: line,
		}
	}

	p.Errors.Add(line, nameTok.Col, "Parser", "expected assignment or function call")
	p.synchronize()
	return nil
}

// --- Expression Parsing (precedence climbing) ---

func (p *Parser) parseExpression() Expression {
	return p.parseLogicOr()
}

func (p *Parser) parseLogicOr() Expression {
	left := p.parseLogicAnd()
	for p.check(lexer.TOKEN_OR) {
		op := p.advance()
		right := p.parseLogicAnd()
		left = &BinaryExpr{Left: left, Op: op.Literal, Right: right, Line: op.Line}
	}
	return left
}

func (p *Parser) parseLogicAnd() Expression {
	left := p.parseEquality()
	for p.check(lexer.TOKEN_AND) {
		op := p.advance()
		right := p.parseEquality()
		left = &BinaryExpr{Left: left, Op: op.Literal, Right: right, Line: op.Line}
	}
	return left
}

func (p *Parser) parseEquality() Expression {
	left := p.parseComparison()
	for p.match(lexer.TOKEN_EQ, lexer.TOKEN_NEQ) {
		op := p.advance()
		right := p.parseComparison()
		left = &BinaryExpr{Left: left, Op: op.Literal, Right: right, Line: op.Line}
	}
	return left
}

func (p *Parser) parseComparison() Expression {
	left := p.parseAddition()
	for p.match(lexer.TOKEN_LT, lexer.TOKEN_GT, lexer.TOKEN_LTE, lexer.TOKEN_GTE) {
		op := p.advance()
		right := p.parseAddition()
		left = &BinaryExpr{Left: left, Op: op.Literal, Right: right, Line: op.Line}
	}
	return left
}

func (p *Parser) parseAddition() Expression {
	left := p.parseMultiplication()
	for p.match(lexer.TOKEN_PLUS, lexer.TOKEN_MINUS) {
		op := p.advance()
		right := p.parseMultiplication()
		left = &BinaryExpr{Left: left, Op: op.Literal, Right: right, Line: op.Line}
	}
	return left
}

func (p *Parser) parseMultiplication() Expression {
	left := p.parseUnary()
	for p.match(lexer.TOKEN_STAR, lexer.TOKEN_SLASH, lexer.TOKEN_PERCENT) {
		op := p.advance()
		right := p.parseUnary()
		left = &BinaryExpr{Left: left, Op: op.Literal, Right: right, Line: op.Line}
	}
	return left
}

func (p *Parser) parseUnary() Expression {
	if p.match(lexer.TOKEN_MINUS, lexer.TOKEN_NOT) {
		op := p.advance()
		operand := p.parseUnary()
		return &UnaryExpr{Op: op.Literal, Operand: operand, Line: op.Line}
	}
	return p.parsePrimary()
}

func (p *Parser) parsePrimary() Expression {
	tok := p.peek()

	switch tok.Type {
	case lexer.TOKEN_INT_LIT:
		p.advance()
		val, _ := strconv.ParseInt(tok.Literal, 10, 64)
		return &IntLit{Value: val, Line: tok.Line}

	case lexer.TOKEN_STRING_LIT:
		p.advance()
		return &StringLit{Value: tok.Literal, Line: tok.Line}

	case lexer.TOKEN_TRUE:
		p.advance()
		return &BoolLit{Value: true, Line: tok.Line}

	case lexer.TOKEN_FALSE:
		p.advance()
		return &BoolLit{Value: false, Line: tok.Line}

	case lexer.TOKEN_IDENT:
		p.advance()
		// Function call
		if p.check(lexer.TOKEN_LPAREN) {
			p.advance()
			var args []Expression
			if !p.check(lexer.TOKEN_RPAREN) {
				args = p.parseArgList()
			}
			p.expect(lexer.TOKEN_RPAREN, "expected ')'")
			return &CallExpr{Function: tok.Literal, Args: args, Line: tok.Line}
		}
		// Array index
		if p.check(lexer.TOKEN_LBRACKET) {
			p.advance()
			index := p.parseExpression()
			p.expect(lexer.TOKEN_RBRACKET, "expected ']'")
			return &IndexExpr{Array: tok.Literal, Index: index, Line: tok.Line}
		}
		return &Ident{Name: tok.Literal, Line: tok.Line}

	case lexer.TOKEN_LPAREN:
		p.advance()
		expr := p.parseExpression()
		p.expect(lexer.TOKEN_RPAREN, "expected ')'")
		return expr

	default:
		p.Errors.Add(tok.Line, tok.Col, "Parser", "expected expression, got '"+tok.Literal+"'")
		p.advance()
		return &IntLit{Value: 0, Line: tok.Line} // error recovery: return dummy
	}
}

func (p *Parser) parseArgList() []Expression {
	var args []Expression
	args = append(args, p.parseExpression())
	for p.check(lexer.TOKEN_COMMA) {
		p.advance()
		args = append(args, p.parseExpression())
	}
	return args
}
