package lexer

import "fmt"

type TokenType int

const (
	// Literals
	TOKEN_INT_LIT TokenType = iota
	TOKEN_STRING_LIT
	TOKEN_IDENT

	// Keywords
	TOKEN_LET
	TOKEN_IF
	TOKEN_ELSE
	TOKEN_WHILE
	TOKEN_FN
	TOKEN_RETURN
	TOKEN_PRINT
	TOKEN_READ
	TOKEN_INT
	TOKEN_AND
	TOKEN_OR
	TOKEN_NOT
	TOKEN_TRUE
	TOKEN_FALSE

	// Operators
	TOKEN_PLUS
	TOKEN_MINUS
	TOKEN_STAR
	TOKEN_SLASH
	TOKEN_PERCENT
	TOKEN_ASSIGN
	TOKEN_EQ
	TOKEN_NEQ
	TOKEN_LT
	TOKEN_GT
	TOKEN_LTE
	TOKEN_GTE

	// Delimiters
	TOKEN_LPAREN
	TOKEN_RPAREN
	TOKEN_LBRACKET
	TOKEN_RBRACKET
	TOKEN_LBRACE
	TOKEN_RBRACE
	TOKEN_COMMA
	TOKEN_COLON
	TOKEN_SEMICOLON

	// Special
	TOKEN_EOF
	TOKEN_ILLEGAL
)

var tokenNames = map[TokenType]string{
	TOKEN_INT_LIT:    "INT_LIT",
	TOKEN_STRING_LIT: "STRING_LIT",
	TOKEN_IDENT:      "IDENT",
	TOKEN_LET:        "LET",
	TOKEN_IF:         "IF",
	TOKEN_ELSE:       "ELSE",
	TOKEN_WHILE:      "WHILE",
	TOKEN_FN:         "FN",
	TOKEN_RETURN:     "RETURN",
	TOKEN_PRINT:      "PRINT",
	TOKEN_READ:       "READ",
	TOKEN_INT:        "INT",
	TOKEN_AND:        "AND",
	TOKEN_OR:         "OR",
	TOKEN_NOT:        "NOT",
	TOKEN_TRUE:       "TRUE",
	TOKEN_FALSE:      "FALSE",
	TOKEN_PLUS:       "PLUS",
	TOKEN_MINUS:      "MINUS",
	TOKEN_STAR:       "STAR",
	TOKEN_SLASH:      "SLASH",
	TOKEN_PERCENT:    "PERCENT",
	TOKEN_ASSIGN:     "ASSIGN",
	TOKEN_EQ:         "EQ",
	TOKEN_NEQ:        "NEQ",
	TOKEN_LT:         "LT",
	TOKEN_GT:         "GT",
	TOKEN_LTE:        "LTE",
	TOKEN_GTE:        "GTE",
	TOKEN_LPAREN:     "LPAREN",
	TOKEN_RPAREN:     "RPAREN",
	TOKEN_LBRACKET:   "LBRACKET",
	TOKEN_RBRACKET:   "RBRACKET",
	TOKEN_LBRACE:     "LBRACE",
	TOKEN_RBRACE:     "RBRACE",
	TOKEN_COMMA:      "COMMA",
	TOKEN_COLON:      "COLON",
	TOKEN_SEMICOLON:  "SEMICOLON",
	TOKEN_EOF:        "EOF",
	TOKEN_ILLEGAL:    "ILLEGAL",
}

var keywords = map[string]TokenType{
	"let":    TOKEN_LET,
	"if":     TOKEN_IF,
	"else":   TOKEN_ELSE,
	"while":  TOKEN_WHILE,
	"fn":     TOKEN_FN,
	"return": TOKEN_RETURN,
	"print":  TOKEN_PRINT,
	"read":   TOKEN_READ,
	"int":    TOKEN_INT,
	"and":    TOKEN_AND,
	"or":     TOKEN_OR,
	"not":    TOKEN_NOT,
	"true":   TOKEN_TRUE,
	"false":  TOKEN_FALSE,
}

func LookupIdent(ident string) TokenType {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return TOKEN_IDENT
}

type Token struct {
	Type    TokenType
	Literal string
	Line    int
	Col     int
}

func (t Token) String() string {
	name := tokenNames[t.Type]
	if name == "" {
		name = "UNKNOWN"
	}
	return fmt.Sprintf("%-12s %-20q  (line %d, col %d)", name, t.Literal, t.Line, t.Col)
}
