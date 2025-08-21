package main

import (
	"fmt"
)

func main() {
	fmt.Println("Teeny Tiny Compiler")

	source := "+- */"
	lexer := NewLexer(source)
	token := lexer.getToken()
	for token.kind != EOF {
		fmt.Println(token.kind.String())
		token = lexer.getToken()
	}

}
