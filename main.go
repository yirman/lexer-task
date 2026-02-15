package main

import (
	"fmt"
	"os"

	"lexer-task/parser" // Imports the generated code

	"github.com/antlr4-go/antlr/v4"
)

type RustLListener struct {
	*parser.BaseRustLListener
}

func main() {
	// 1. Setup Input Stream
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <input_file>")
		return
	}
	input, _ := antlr.NewFileStream(os.Args[1])

	// 2. Initialize Lexer
	lexer := parser.NewRustLLexer(input)

	// 3. Print Tokens
	// We loop through the lexer until we hit EOF
	fmt.Println("--- Token Stream ---")
	for {
		t := lexer.NextToken()
		if t.GetTokenType() == antlr.TokenEOF {
			break
		}

		// Print the token type name and the text
		ruleName := lexer.SymbolicNames[t.GetTokenType()]
		fmt.Printf("Type: %-15s Text: %q\n", ruleName, t.GetText())
	}
}
