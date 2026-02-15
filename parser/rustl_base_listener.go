// Code generated from parser/RustL.g4 by ANTLR 4.13.2. DO NOT EDIT.

package parser // RustL
import "github.com/antlr4-go/antlr/v4"

// BaseRustLListener is a complete listener for a parse tree produced by RustLParser.
type BaseRustLListener struct{}

var _ RustLListener = &BaseRustLListener{}

// VisitTerminal is called when a terminal node is visited.
func (s *BaseRustLListener) VisitTerminal(node antlr.TerminalNode) {}

// VisitErrorNode is called when an error node is visited.
func (s *BaseRustLListener) VisitErrorNode(node antlr.ErrorNode) {}

// EnterEveryRule is called when any rule is entered.
func (s *BaseRustLListener) EnterEveryRule(ctx antlr.ParserRuleContext) {}

// ExitEveryRule is called when any rule is exited.
func (s *BaseRustLListener) ExitEveryRule(ctx antlr.ParserRuleContext) {}

// EnterProgram is called when production program is entered.
func (s *BaseRustLListener) EnterProgram(ctx *ProgramContext) {}

// ExitProgram is called when production program is exited.
func (s *BaseRustLListener) ExitProgram(ctx *ProgramContext) {}

// EnterToken is called when production token is entered.
func (s *BaseRustLListener) EnterToken(ctx *TokenContext) {}

// ExitToken is called when production token is exited.
func (s *BaseRustLListener) ExitToken(ctx *TokenContext) {}
