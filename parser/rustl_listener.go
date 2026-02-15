// Code generated from parser/RustL.g4 by ANTLR 4.13.2. DO NOT EDIT.

package parser // RustL
import "github.com/antlr4-go/antlr/v4"

// RustLListener is a complete listener for a parse tree produced by RustLParser.
type RustLListener interface {
	antlr.ParseTreeListener

	// EnterProgram is called when entering the program production.
	EnterProgram(c *ProgramContext)

	// EnterToken is called when entering the token production.
	EnterToken(c *TokenContext)

	// ExitProgram is called when exiting the program production.
	ExitProgram(c *ProgramContext)

	// ExitToken is called when exiting the token production.
	ExitToken(c *TokenContext)
}
