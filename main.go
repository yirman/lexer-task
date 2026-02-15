package main

import (
	"fmt"
	"os"

	"lexer-task/parser" // Importa el paquete generado por ANTLR para RustL

	"github.com/antlr4-go/antlr/v4"
)

type RustLListener struct {
	*parser.BaseRustLListener
}

func main() {
	// 1. Configura el archivo de entrada a analizar. Se espera que el archivo se pase como argumento al ejecutar el programa.
	if len(os.Args) < 2 {
		fmt.Println("Uso: go run main.go <archivo_entrada>")
		return
	}
	input, _ := antlr.NewFileStream(os.Args[1])

	// 2. Inicializa el Lexer
	lexer := parser.NewRustLLexer(input)

	// 3. Imprime los Tokens
	// Recorremos el lexer hasta llegar al EOF
	fmt.Println("--- Flujo de Tokens ---")
	for {
		t := lexer.NextToken()
		if t.GetTokenType() == antlr.TokenEOF {
			break
		}

		// Imprime el nombre del tipo de token y el texto
		ruleName := lexer.SymbolicNames[t.GetTokenType()]
		fmt.Printf("Tipo: %-15s Texto: %q\n", ruleName, t.GetText())
	}
}
