// Code generated from parser/RustL.g4 by ANTLR 4.13.2. DO NOT EDIT.

package parser

import (
	"fmt"
	"sync"
	"unicode"

	"github.com/antlr4-go/antlr/v4"
)

// Suppress unused import error
var _ = fmt.Printf
var _ = sync.Once{}
var _ = unicode.IsLetter

type RustLLexer struct {
	*antlr.BaseLexer
	channelNames []string
	modeNames    []string
	// TODO: EOF string
}

var RustLLexerLexerStaticData struct {
	once                   sync.Once
	serializedATN          []int32
	ChannelNames           []string
	ModeNames              []string
	LiteralNames           []string
	SymbolicNames          []string
	RuleNames              []string
	PredictionContextCache *antlr.PredictionContextCache
	atn                    *antlr.ATN
	decisionToDFA          []*antlr.DFA
}

func rustllexerLexerInit() {
	staticData := &RustLLexerLexerStaticData
	staticData.ChannelNames = []string{
		"DEFAULT_TOKEN_CHANNEL", "HIDDEN",
	}
	staticData.ModeNames = []string{
		"DEFAULT_MODE",
	}
	staticData.LiteralNames = []string{
		"", "'fn'", "'let'", "'mut'", "'if'", "'else'", "'while'", "'return'",
		"'i32'", "'bool'", "", "'->'", "':'", "';'", "'='", "'>'", "'<'", "'+'",
		"'-'", "'*'", "'/'", "'{'", "'}'", "'('", "')'", "','",
	}
	staticData.SymbolicNames = []string{
		"", "KW_FN", "KW_LET", "KW_MUT", "KW_IF", "KW_ELSE", "KW_WHILE", "KW_RETURN",
		"TYPE_I32", "TYPE_BOOL", "BOOL_LIT", "OP_ARROW", "OP_COLON", "OP_SEMI",
		"OP_EQ", "OP_GT", "OP_LT", "OP_PLUS", "OP_MINUS", "OP_STAR", "OP_SLASH",
		"OP_LBRACE", "OP_RBRACE", "OP_LPAREN", "OP_RPAREN", "OP_COMMA", "ID",
		"INT", "COMMENT", "WS",
	}
	staticData.RuleNames = []string{
		"KW_FN", "KW_LET", "KW_MUT", "KW_IF", "KW_ELSE", "KW_WHILE", "KW_RETURN",
		"TYPE_I32", "TYPE_BOOL", "BOOL_LIT", "OP_ARROW", "OP_COLON", "OP_SEMI",
		"OP_EQ", "OP_GT", "OP_LT", "OP_PLUS", "OP_MINUS", "OP_STAR", "OP_SLASH",
		"OP_LBRACE", "OP_RBRACE", "OP_LPAREN", "OP_RPAREN", "OP_COMMA", "ID",
		"INT", "COMMENT", "WS",
	}
	staticData.PredictionContextCache = antlr.NewPredictionContextCache()
	staticData.serializedATN = []int32{
		4, 0, 29, 172, 6, -1, 2, 0, 7, 0, 2, 1, 7, 1, 2, 2, 7, 2, 2, 3, 7, 3, 2,
		4, 7, 4, 2, 5, 7, 5, 2, 6, 7, 6, 2, 7, 7, 7, 2, 8, 7, 8, 2, 9, 7, 9, 2,
		10, 7, 10, 2, 11, 7, 11, 2, 12, 7, 12, 2, 13, 7, 13, 2, 14, 7, 14, 2, 15,
		7, 15, 2, 16, 7, 16, 2, 17, 7, 17, 2, 18, 7, 18, 2, 19, 7, 19, 2, 20, 7,
		20, 2, 21, 7, 21, 2, 22, 7, 22, 2, 23, 7, 23, 2, 24, 7, 24, 2, 25, 7, 25,
		2, 26, 7, 26, 2, 27, 7, 27, 2, 28, 7, 28, 1, 0, 1, 0, 1, 0, 1, 1, 1, 1,
		1, 1, 1, 1, 1, 2, 1, 2, 1, 2, 1, 2, 1, 3, 1, 3, 1, 3, 1, 4, 1, 4, 1, 4,
		1, 4, 1, 4, 1, 5, 1, 5, 1, 5, 1, 5, 1, 5, 1, 5, 1, 6, 1, 6, 1, 6, 1, 6,
		1, 6, 1, 6, 1, 6, 1, 7, 1, 7, 1, 7, 1, 7, 1, 8, 1, 8, 1, 8, 1, 8, 1, 8,
		1, 9, 1, 9, 1, 9, 1, 9, 1, 9, 1, 9, 1, 9, 1, 9, 1, 9, 3, 9, 110, 8, 9,
		1, 10, 1, 10, 1, 10, 1, 11, 1, 11, 1, 12, 1, 12, 1, 13, 1, 13, 1, 14, 1,
		14, 1, 15, 1, 15, 1, 16, 1, 16, 1, 17, 1, 17, 1, 18, 1, 18, 1, 19, 1, 19,
		1, 20, 1, 20, 1, 21, 1, 21, 1, 22, 1, 22, 1, 23, 1, 23, 1, 24, 1, 24, 1,
		25, 1, 25, 5, 25, 145, 8, 25, 10, 25, 12, 25, 148, 9, 25, 1, 26, 4, 26,
		151, 8, 26, 11, 26, 12, 26, 152, 1, 27, 1, 27, 1, 27, 1, 27, 5, 27, 159,
		8, 27, 10, 27, 12, 27, 162, 9, 27, 1, 27, 1, 27, 1, 28, 4, 28, 167, 8,
		28, 11, 28, 12, 28, 168, 1, 28, 1, 28, 0, 0, 29, 1, 1, 3, 2, 5, 3, 7, 4,
		9, 5, 11, 6, 13, 7, 15, 8, 17, 9, 19, 10, 21, 11, 23, 12, 25, 13, 27, 14,
		29, 15, 31, 16, 33, 17, 35, 18, 37, 19, 39, 20, 41, 21, 43, 22, 45, 23,
		47, 24, 49, 25, 51, 26, 53, 27, 55, 28, 57, 29, 1, 0, 5, 3, 0, 65, 90,
		95, 95, 97, 122, 4, 0, 48, 57, 65, 90, 95, 95, 97, 122, 1, 0, 48, 57, 2,
		0, 10, 10, 13, 13, 3, 0, 9, 10, 13, 13, 32, 32, 176, 0, 1, 1, 0, 0, 0,
		0, 3, 1, 0, 0, 0, 0, 5, 1, 0, 0, 0, 0, 7, 1, 0, 0, 0, 0, 9, 1, 0, 0, 0,
		0, 11, 1, 0, 0, 0, 0, 13, 1, 0, 0, 0, 0, 15, 1, 0, 0, 0, 0, 17, 1, 0, 0,
		0, 0, 19, 1, 0, 0, 0, 0, 21, 1, 0, 0, 0, 0, 23, 1, 0, 0, 0, 0, 25, 1, 0,
		0, 0, 0, 27, 1, 0, 0, 0, 0, 29, 1, 0, 0, 0, 0, 31, 1, 0, 0, 0, 0, 33, 1,
		0, 0, 0, 0, 35, 1, 0, 0, 0, 0, 37, 1, 0, 0, 0, 0, 39, 1, 0, 0, 0, 0, 41,
		1, 0, 0, 0, 0, 43, 1, 0, 0, 0, 0, 45, 1, 0, 0, 0, 0, 47, 1, 0, 0, 0, 0,
		49, 1, 0, 0, 0, 0, 51, 1, 0, 0, 0, 0, 53, 1, 0, 0, 0, 0, 55, 1, 0, 0, 0,
		0, 57, 1, 0, 0, 0, 1, 59, 1, 0, 0, 0, 3, 62, 1, 0, 0, 0, 5, 66, 1, 0, 0,
		0, 7, 70, 1, 0, 0, 0, 9, 73, 1, 0, 0, 0, 11, 78, 1, 0, 0, 0, 13, 84, 1,
		0, 0, 0, 15, 91, 1, 0, 0, 0, 17, 95, 1, 0, 0, 0, 19, 109, 1, 0, 0, 0, 21,
		111, 1, 0, 0, 0, 23, 114, 1, 0, 0, 0, 25, 116, 1, 0, 0, 0, 27, 118, 1,
		0, 0, 0, 29, 120, 1, 0, 0, 0, 31, 122, 1, 0, 0, 0, 33, 124, 1, 0, 0, 0,
		35, 126, 1, 0, 0, 0, 37, 128, 1, 0, 0, 0, 39, 130, 1, 0, 0, 0, 41, 132,
		1, 0, 0, 0, 43, 134, 1, 0, 0, 0, 45, 136, 1, 0, 0, 0, 47, 138, 1, 0, 0,
		0, 49, 140, 1, 0, 0, 0, 51, 142, 1, 0, 0, 0, 53, 150, 1, 0, 0, 0, 55, 154,
		1, 0, 0, 0, 57, 166, 1, 0, 0, 0, 59, 60, 5, 102, 0, 0, 60, 61, 5, 110,
		0, 0, 61, 2, 1, 0, 0, 0, 62, 63, 5, 108, 0, 0, 63, 64, 5, 101, 0, 0, 64,
		65, 5, 116, 0, 0, 65, 4, 1, 0, 0, 0, 66, 67, 5, 109, 0, 0, 67, 68, 5, 117,
		0, 0, 68, 69, 5, 116, 0, 0, 69, 6, 1, 0, 0, 0, 70, 71, 5, 105, 0, 0, 71,
		72, 5, 102, 0, 0, 72, 8, 1, 0, 0, 0, 73, 74, 5, 101, 0, 0, 74, 75, 5, 108,
		0, 0, 75, 76, 5, 115, 0, 0, 76, 77, 5, 101, 0, 0, 77, 10, 1, 0, 0, 0, 78,
		79, 5, 119, 0, 0, 79, 80, 5, 104, 0, 0, 80, 81, 5, 105, 0, 0, 81, 82, 5,
		108, 0, 0, 82, 83, 5, 101, 0, 0, 83, 12, 1, 0, 0, 0, 84, 85, 5, 114, 0,
		0, 85, 86, 5, 101, 0, 0, 86, 87, 5, 116, 0, 0, 87, 88, 5, 117, 0, 0, 88,
		89, 5, 114, 0, 0, 89, 90, 5, 110, 0, 0, 90, 14, 1, 0, 0, 0, 91, 92, 5,
		105, 0, 0, 92, 93, 5, 51, 0, 0, 93, 94, 5, 50, 0, 0, 94, 16, 1, 0, 0, 0,
		95, 96, 5, 98, 0, 0, 96, 97, 5, 111, 0, 0, 97, 98, 5, 111, 0, 0, 98, 99,
		5, 108, 0, 0, 99, 18, 1, 0, 0, 0, 100, 101, 5, 116, 0, 0, 101, 102, 5,
		114, 0, 0, 102, 103, 5, 117, 0, 0, 103, 110, 5, 101, 0, 0, 104, 105, 5,
		102, 0, 0, 105, 106, 5, 97, 0, 0, 106, 107, 5, 108, 0, 0, 107, 108, 5,
		115, 0, 0, 108, 110, 5, 101, 0, 0, 109, 100, 1, 0, 0, 0, 109, 104, 1, 0,
		0, 0, 110, 20, 1, 0, 0, 0, 111, 112, 5, 45, 0, 0, 112, 113, 5, 62, 0, 0,
		113, 22, 1, 0, 0, 0, 114, 115, 5, 58, 0, 0, 115, 24, 1, 0, 0, 0, 116, 117,
		5, 59, 0, 0, 117, 26, 1, 0, 0, 0, 118, 119, 5, 61, 0, 0, 119, 28, 1, 0,
		0, 0, 120, 121, 5, 62, 0, 0, 121, 30, 1, 0, 0, 0, 122, 123, 5, 60, 0, 0,
		123, 32, 1, 0, 0, 0, 124, 125, 5, 43, 0, 0, 125, 34, 1, 0, 0, 0, 126, 127,
		5, 45, 0, 0, 127, 36, 1, 0, 0, 0, 128, 129, 5, 42, 0, 0, 129, 38, 1, 0,
		0, 0, 130, 131, 5, 47, 0, 0, 131, 40, 1, 0, 0, 0, 132, 133, 5, 123, 0,
		0, 133, 42, 1, 0, 0, 0, 134, 135, 5, 125, 0, 0, 135, 44, 1, 0, 0, 0, 136,
		137, 5, 40, 0, 0, 137, 46, 1, 0, 0, 0, 138, 139, 5, 41, 0, 0, 139, 48,
		1, 0, 0, 0, 140, 141, 5, 44, 0, 0, 141, 50, 1, 0, 0, 0, 142, 146, 7, 0,
		0, 0, 143, 145, 7, 1, 0, 0, 144, 143, 1, 0, 0, 0, 145, 148, 1, 0, 0, 0,
		146, 144, 1, 0, 0, 0, 146, 147, 1, 0, 0, 0, 147, 52, 1, 0, 0, 0, 148, 146,
		1, 0, 0, 0, 149, 151, 7, 2, 0, 0, 150, 149, 1, 0, 0, 0, 151, 152, 1, 0,
		0, 0, 152, 150, 1, 0, 0, 0, 152, 153, 1, 0, 0, 0, 153, 54, 1, 0, 0, 0,
		154, 155, 5, 47, 0, 0, 155, 156, 5, 47, 0, 0, 156, 160, 1, 0, 0, 0, 157,
		159, 8, 3, 0, 0, 158, 157, 1, 0, 0, 0, 159, 162, 1, 0, 0, 0, 160, 158,
		1, 0, 0, 0, 160, 161, 1, 0, 0, 0, 161, 163, 1, 0, 0, 0, 162, 160, 1, 0,
		0, 0, 163, 164, 6, 27, 0, 0, 164, 56, 1, 0, 0, 0, 165, 167, 7, 4, 0, 0,
		166, 165, 1, 0, 0, 0, 167, 168, 1, 0, 0, 0, 168, 166, 1, 0, 0, 0, 168,
		169, 1, 0, 0, 0, 169, 170, 1, 0, 0, 0, 170, 171, 6, 28, 0, 0, 171, 58,
		1, 0, 0, 0, 6, 0, 109, 146, 152, 160, 168, 1, 6, 0, 0,
	}
	deserializer := antlr.NewATNDeserializer(nil)
	staticData.atn = deserializer.Deserialize(staticData.serializedATN)
	atn := staticData.atn
	staticData.decisionToDFA = make([]*antlr.DFA, len(atn.DecisionToState))
	decisionToDFA := staticData.decisionToDFA
	for index, state := range atn.DecisionToState {
		decisionToDFA[index] = antlr.NewDFA(state, index)
	}
}

// RustLLexerInit initializes any static state used to implement RustLLexer. By default the
// static state used to implement the lexer is lazily initialized during the first call to
// NewRustLLexer(). You can call this function if you wish to initialize the static state ahead
// of time.
func RustLLexerInit() {
	staticData := &RustLLexerLexerStaticData
	staticData.once.Do(rustllexerLexerInit)
}

// NewRustLLexer produces a new lexer instance for the optional input antlr.CharStream.
func NewRustLLexer(input antlr.CharStream) *RustLLexer {
	RustLLexerInit()
	l := new(RustLLexer)
	l.BaseLexer = antlr.NewBaseLexer(input)
	staticData := &RustLLexerLexerStaticData
	l.Interpreter = antlr.NewLexerATNSimulator(l, staticData.atn, staticData.decisionToDFA, staticData.PredictionContextCache)
	l.channelNames = staticData.ChannelNames
	l.modeNames = staticData.ModeNames
	l.RuleNames = staticData.RuleNames
	l.LiteralNames = staticData.LiteralNames
	l.SymbolicNames = staticData.SymbolicNames
	l.GrammarFileName = "RustL.g4"
	// TODO: l.EOF = antlr.TokenEOF

	return l
}

// RustLLexer tokens.
const (
	RustLLexerKW_FN     = 1
	RustLLexerKW_LET    = 2
	RustLLexerKW_MUT    = 3
	RustLLexerKW_IF     = 4
	RustLLexerKW_ELSE   = 5
	RustLLexerKW_WHILE  = 6
	RustLLexerKW_RETURN = 7
	RustLLexerTYPE_I32  = 8
	RustLLexerTYPE_BOOL = 9
	RustLLexerBOOL_LIT  = 10
	RustLLexerOP_ARROW  = 11
	RustLLexerOP_COLON  = 12
	RustLLexerOP_SEMI   = 13
	RustLLexerOP_EQ     = 14
	RustLLexerOP_GT     = 15
	RustLLexerOP_LT     = 16
	RustLLexerOP_PLUS   = 17
	RustLLexerOP_MINUS  = 18
	RustLLexerOP_STAR   = 19
	RustLLexerOP_SLASH  = 20
	RustLLexerOP_LBRACE = 21
	RustLLexerOP_RBRACE = 22
	RustLLexerOP_LPAREN = 23
	RustLLexerOP_RPAREN = 24
	RustLLexerOP_COMMA  = 25
	RustLLexerID        = 26
	RustLLexerINT       = 27
	RustLLexerCOMMENT   = 28
	RustLLexerWS        = 29
)
