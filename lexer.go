package main

import (
	"fmt"
	"log"
	"unicode"
)

type Lexer struct {
	source      string
	currentChar byte
	currentPos  int
}

func (t *Token) checkIfKeyboard(tokenText string) (TokenKind, bool) {
	if kind, ok := keywords[tokenText]; ok {
		if kind >= 100 && kind < 200 {
			return kind, true
		}
	}
	return 0, false
}

func NewLexer(source string) *Lexer {
	lexer := Lexer{
		source:      source,
		currentChar: 0,
		currentPos:  -1,
	}
	lexer.nextChar()
	return &lexer
}

func (l *Lexer) nextChar() {
	l.currentPos++
	if l.currentPos >= len(l.source) {
		l.currentChar = 0
	} else {
		l.currentChar = l.source[l.currentPos]
	}
}

func (l *Lexer) peek() byte {
	if l.currentPos+1 >= len(l.source) {
		return 0
	}
	return l.source[l.currentPos+1]
}

func (l *Lexer) abort(message string) {
	log.Fatalf("Lexing error.: %v", message)
}

func (l *Lexer) skipWhitespace() {
	for l.currentChar != 0 && (l.currentChar == ' ' || l.currentChar == '\t' || l.currentChar == '\n') {
		l.nextChar()
	}
}

func (l *Lexer) skipComment() {
	if l.currentChar == '#' {
		for l.currentChar != 0 {
			l.nextChar()
		}
	}
}

func (l *Lexer) getToken() Token {
	l.skipWhitespace()
	l.skipComment()

	var token Token
	_ = token
	if l.currentChar == '+' {
		token = Token{string(l.currentChar), PLUS}
	} else if l.currentChar == '-' {
		token = Token{string(l.currentChar), MINUS}
	} else if l.currentChar == '*' {
		token = Token{string(l.currentChar), ASTERISK}
	} else if l.currentChar == '/' {
		token = Token{string(l.currentChar), SLASH}
	} else if l.currentChar == '=' {
		if l.peek() == '=' {
			token = Token{string(l.currentChar), EQEQ}
		} else {
			token = Token{string(l.currentChar), EQ}
		}
	} else if l.currentChar == '>' {
		if l.peek() == '=' {
			token = Token{string(l.currentChar), GTEQ}
		} else {
			token = Token{string(l.currentChar), GT}
		}
	} else if l.currentChar == '<' {
		if l.peek() == '=' {
			token = Token{string(l.currentChar), LTEQ}
		} else {
			token = Token{string(l.currentChar), LT}
		}
	} else if l.currentChar == '!' {
		if l.peek() == '=' {
			token = Token{string(l.currentChar), NOTEQ}
		} else {
			l.abort(fmt.Sprintf("Expected !=, got ! %v", l.peek()))
		}
	} else if l.currentChar == '"' {
		l.nextChar()
		startPos := l.currentPos
		for l.currentChar != '"' {
			if l.currentChar == '\r' || l.currentChar == '\n' || l.currentChar == '\t' || l.currentChar == '\\' || l.currentChar == '%' {
				l.abort("Illegal character in string.")
			}
			l.nextChar()
		}
		tokText := l.source[startPos:l.currentPos]
		token = Token{tokText, STRING}
	} else if unicode.IsDigit(rune(l.currentChar)) {
		startPos := l.currentPos

		for unicode.IsDigit(rune(l.peek())) {
			l.nextChar()
		}

		if l.peek() == '.' {
			l.nextChar()
			if !unicode.IsDigit(rune(l.peek())) {
				l.abort("Illegal character in number.")
			}
			for unicode.IsDigit(rune(l.peek())) {
				l.nextChar()
			}
		}

		tokText := l.source[startPos : l.currentPos+1]
		token = Token{tokText, NUMBER}
	} else if unicode.IsLetter(rune(l.currentChar)) {
		startPos := l.currentPos
		for unicode.IsLetter(rune(l.peek())) || unicode.IsDigit(rune(l.peek())) {
			l.nextChar()
		}

		tokText := l.source[startPos : l.currentPos+1]
		if keyword, ok := token.checkIfKeyboard(tokText); ok {
			token = Token{tokText, keyword}
		} else {
			token = Token{tokText, IDENT}
		}
	} else if l.currentChar == '\n' {
		token = Token{string(l.currentChar), NEWLINE}
	} else if l.currentChar == 0 {
		token = Token{"", EOF}
	} else {
		l.abort(fmt.Sprintf("Unknow token: %v", l.currentChar))
	}

	l.nextChar()
	return token
}
