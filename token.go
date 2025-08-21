package main

import "fmt"

type Token struct {
	text string
	kind TokenKind
}

type TokenKind int

const (
	EOF     TokenKind = -1
	NEWLINE TokenKind = 0
	NUMBER  TokenKind = 1
	IDENT   TokenKind = 2
	STRING  TokenKind = 3

	// Keywords
	LABEL    TokenKind = 101
	GOTO     TokenKind = 102
	PRINT    TokenKind = 103
	INPUT    TokenKind = 104
	LET      TokenKind = 105
	IF       TokenKind = 106
	THEN     TokenKind = 107
	ENDIF    TokenKind = 108
	WHILE    TokenKind = 109
	REPEAT   TokenKind = 110
	ENDWHILE TokenKind = 111

	// Operators
	EQ       TokenKind = 201
	PLUS     TokenKind = 202
	MINUS    TokenKind = 203
	ASTERISK TokenKind = 204
	SLASH    TokenKind = 205
	EQEQ     TokenKind = 206
	NOTEQ    TokenKind = 207
	LT       TokenKind = 208
	LTEQ     TokenKind = 209
	GT       TokenKind = 210
	GTEQ     TokenKind = 211
)

// tabela auxiliar: string → TokenType
var keywords = map[string]TokenKind{
	"LABEL":    LABEL,
	"GOTO":     GOTO,
	"PRINT":    PRINT,
	"INPUT":    INPUT,
	"LET":      LET,
	"IF":       IF,
	"THEN":     THEN,
	"ENDIF":    ENDIF,
	"WHILE":    WHILE,
	"REPEAT":   REPEAT,
	"ENDWHILE": ENDWHILE,
}

// Implementação do método String() para TokenKind
func (t TokenKind) String() string {
	switch t {
	case EOF:
		return "EOF"
	case NEWLINE:
		return "NEWLINE"
	case NUMBER:
		return "NUMBER"
	case IDENT:
		return "IDENT"
	case STRING:
		return "STRING"
	case LABEL:
		return "LABEL"
	case GOTO:
		return "GOTO"
	case PRINT:
		return "PRINT"
	case INPUT:
		return "INPUT"
	case LET:
		return "LET"
	case IF:
		return "IF"
	case THEN:
		return "THEN"
	case ENDIF:
		return "ENDIF"
	case WHILE:
		return "WHILE"
	case REPEAT:
		return "REPEAT"
	case ENDWHILE:
		return "ENDWHILE"
	case EQ:
		return "EQ"
	case PLUS:
		return "PLUS"
	case MINUS:
		return "MINUS"
	case ASTERISK:
		return "ASTERISK"
	case SLASH:
		return "SLASH"
	case EQEQ:
		return "EQEQ"
	case NOTEQ:
		return "NOTEQ"
	case LT:
		return "LT"
	case LTEQ:
		return "LTEQ"
	case GT:
		return "GT"
	case GTEQ:
		return "GTEQ"
	default:
		return fmt.Sprintf("TokenKind(%d)", int(t))
	}
}
