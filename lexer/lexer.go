package lexer

import (
	"github.com/pixperk/cd_assgn/errors"
)

type Lexer struct {
	source  []rune
	pos     int
	line    int
	col     int
	Errors  *errors.ErrorCollector
}

func New(source string, errs *errors.ErrorCollector) *Lexer {
	return &Lexer{
		source: []rune(source),
		pos:    0,
		line:   1,
		col:    1,
		Errors: errs,
	}
}

func (l *Lexer) peek() rune {
	if l.pos >= len(l.source) {
		return 0
	}
	return l.source[l.pos]
}

func (l *Lexer) advance() rune {
	ch := l.source[l.pos]
	l.pos++
	if ch == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}
	return ch
}

func (l *Lexer) atEnd() bool {
	return l.pos >= len(l.source)
}

func (l *Lexer) skipWhitespace() {
	for !l.atEnd() {
		ch := l.peek()
		if ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n' {
			l.advance()
		} else if ch == '/' && l.pos+1 < len(l.source) && l.source[l.pos+1] == '/' {
			// comment
			for !l.atEnd() && l.peek() != '\n' {
				l.advance()
			}
		} else {
			break
		}
	}
}

func (l *Lexer) makeToken(typ TokenType, literal string, line, col int) Token {
	return Token{Type: typ, Literal: literal, Line: line, Col: col}
}

func (l *Lexer) readString() Token {
	startLine := l.line
	startCol := l.col
	l.advance() // consume opening "
	var result []rune
	for !l.atEnd() {
		ch := l.peek()
		if ch == '\n' {
			l.Errors.Add(l.line, l.col, "Lexer", "unterminated string literal")
			return l.makeToken(TOKEN_ILLEGAL, string(result), startLine, startCol)
		}
		if ch == '\\' {
			l.advance()
			if l.atEnd() {
				l.Errors.Add(l.line, l.col, "Lexer", "unterminated escape sequence")
				return l.makeToken(TOKEN_ILLEGAL, string(result), startLine, startCol)
			}
			esc := l.advance()
			switch esc {
			case 'n':
				result = append(result, '\n')
			case 't':
				result = append(result, '\t')
			case '\\':
				result = append(result, '\\')
			case '"':
				result = append(result, '"')
			default:
				result = append(result, esc)
			}
			continue
		}
		if ch == '"' {
			l.advance() // consume closing "
			return l.makeToken(TOKEN_STRING_LIT, string(result), startLine, startCol)
		}
		result = append(result, l.advance())
	}
	l.Errors.Add(startLine, startCol, "Lexer", "unterminated string literal")
	return l.makeToken(TOKEN_ILLEGAL, string(result), startLine, startCol)
}

func (l *Lexer) readNumber() Token {
	startLine := l.line
	startCol := l.col
	var digits []rune
	for !l.atEnd() && isDigit(l.peek()) {
		digits = append(digits, l.advance())
	}
	return l.makeToken(TOKEN_INT_LIT, string(digits), startLine, startCol)
}

func (l *Lexer) readIdentifier() Token {
	startLine := l.line
	startCol := l.col
	var chars []rune
	for !l.atEnd() && isAlphaNumeric(l.peek()) {
		chars = append(chars, l.advance())
	}
	literal := string(chars)
	tokType := LookupIdent(literal)
	return l.makeToken(tokType, literal, startLine, startCol)
}

func (l *Lexer) NextToken() Token {
	l.skipWhitespace()

	if l.atEnd() {
		return l.makeToken(TOKEN_EOF, "", l.line, l.col)
	}

	startLine := l.line
	startCol := l.col
	ch := l.peek()

	// String
	if ch == '"' {
		return l.readString()
	}

	// Number
	if isDigit(ch) {
		return l.readNumber()
	}

	// Identifier or keyword
	if isAlpha(ch) {
		return l.readIdentifier()
	}

	// Operators and delimiters
	l.advance()
	switch ch {
	case '+':
		return l.makeToken(TOKEN_PLUS, "+", startLine, startCol)
	case '-':
		return l.makeToken(TOKEN_MINUS, "-", startLine, startCol)
	case '*':
		return l.makeToken(TOKEN_STAR, "*", startLine, startCol)
	case '/':
		return l.makeToken(TOKEN_SLASH, "/", startLine, startCol)
	case '%':
		return l.makeToken(TOKEN_PERCENT, "%", startLine, startCol)
	case '(':
		return l.makeToken(TOKEN_LPAREN, "(", startLine, startCol)
	case ')':
		return l.makeToken(TOKEN_RPAREN, ")", startLine, startCol)
	case '[':
		return l.makeToken(TOKEN_LBRACKET, "[", startLine, startCol)
	case ']':
		return l.makeToken(TOKEN_RBRACKET, "]", startLine, startCol)
	case '{':
		return l.makeToken(TOKEN_LBRACE, "{", startLine, startCol)
	case '}':
		return l.makeToken(TOKEN_RBRACE, "}", startLine, startCol)
	case ',':
		return l.makeToken(TOKEN_COMMA, ",", startLine, startCol)
	case ':':
		return l.makeToken(TOKEN_COLON, ":", startLine, startCol)
	case ';':
		return l.makeToken(TOKEN_SEMICOLON, ";", startLine, startCol)
	case '=':
		if !l.atEnd() && l.peek() == '=' {
			l.advance()
			return l.makeToken(TOKEN_EQ, "==", startLine, startCol)
		}
		return l.makeToken(TOKEN_ASSIGN, "=", startLine, startCol)
	case '!':
		if !l.atEnd() && l.peek() == '=' {
			l.advance()
			return l.makeToken(TOKEN_NEQ, "!=", startLine, startCol)
		}
		l.Errors.Add(startLine, startCol, "Lexer", "unexpected character '!'")
		return l.makeToken(TOKEN_ILLEGAL, "!", startLine, startCol)
	case '<':
		if !l.atEnd() && l.peek() == '=' {
			l.advance()
			return l.makeToken(TOKEN_LTE, "<=", startLine, startCol)
		}
		return l.makeToken(TOKEN_LT, "<", startLine, startCol)
	case '>':
		if !l.atEnd() && l.peek() == '=' {
			l.advance()
			return l.makeToken(TOKEN_GTE, ">=", startLine, startCol)
		}
		return l.makeToken(TOKEN_GT, ">", startLine, startCol)
	default:
		l.Errors.Add(startLine, startCol, "Lexer", "unexpected character '"+string(ch)+"'")
		return l.makeToken(TOKEN_ILLEGAL, string(ch), startLine, startCol)
	}
}

func (l *Lexer) Tokenize() []Token {
	var tokens []Token
	for {
		tok := l.NextToken()
		tokens = append(tokens, tok)
		if tok.Type == TOKEN_EOF {
			break
		}
	}
	return tokens
}

func isDigit(ch rune) bool {
	return ch >= '0' && ch <= '9'
}

func isAlpha(ch rune) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '_'
}

func isAlphaNumeric(ch rune) bool {
	return isAlpha(ch) || isDigit(ch)
}
