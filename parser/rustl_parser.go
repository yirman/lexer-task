// Code generated from parser/RustL.g4 by ANTLR 4.13.2. DO NOT EDIT.

package parser // RustL
import (
	"fmt"
	"strconv"
	"sync"

	"github.com/antlr4-go/antlr/v4"
)

// Suppress unused import errors
var _ = fmt.Printf
var _ = strconv.Itoa
var _ = sync.Once{}

type RustLParser struct {
	*antlr.BaseParser
}

var RustLParserStaticData struct {
	once                   sync.Once
	serializedATN          []int32
	LiteralNames           []string
	SymbolicNames          []string
	RuleNames              []string
	PredictionContextCache *antlr.PredictionContextCache
	atn                    *antlr.ATN
	decisionToDFA          []*antlr.DFA
}

func rustlParserInit() {
	staticData := &RustLParserStaticData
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
		"INT", "COMMENT", "WS", "OP_APOSTROPHE",
	}
	staticData.RuleNames = []string{
		"program", "token",
	}
	staticData.PredictionContextCache = antlr.NewPredictionContextCache()
	staticData.serializedATN = []int32{
		4, 1, 30, 15, 2, 0, 7, 0, 2, 1, 7, 1, 1, 0, 5, 0, 6, 8, 0, 10, 0, 12, 0,
		9, 9, 0, 1, 0, 1, 0, 1, 1, 1, 1, 1, 1, 0, 0, 2, 0, 2, 0, 1, 4, 0, 1, 14,
		17, 24, 26, 27, 30, 30, 13, 0, 7, 1, 0, 0, 0, 2, 12, 1, 0, 0, 0, 4, 6,
		3, 2, 1, 0, 5, 4, 1, 0, 0, 0, 6, 9, 1, 0, 0, 0, 7, 5, 1, 0, 0, 0, 7, 8,
		1, 0, 0, 0, 8, 10, 1, 0, 0, 0, 9, 7, 1, 0, 0, 0, 10, 11, 5, 0, 0, 1, 11,
		1, 1, 0, 0, 0, 12, 13, 7, 0, 0, 0, 13, 3, 1, 0, 0, 0, 1, 7,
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

// RustLParserInit initializes any static state used to implement RustLParser. By default the
// static state used to implement the parser is lazily initialized during the first call to
// NewRustLParser(). You can call this function if you wish to initialize the static state ahead
// of time.
func RustLParserInit() {
	staticData := &RustLParserStaticData
	staticData.once.Do(rustlParserInit)
}

// NewRustLParser produces a new parser instance for the optional input antlr.TokenStream.
func NewRustLParser(input antlr.TokenStream) *RustLParser {
	RustLParserInit()
	this := new(RustLParser)
	this.BaseParser = antlr.NewBaseParser(input)
	staticData := &RustLParserStaticData
	this.Interpreter = antlr.NewParserATNSimulator(this, staticData.atn, staticData.decisionToDFA, staticData.PredictionContextCache)
	this.RuleNames = staticData.RuleNames
	this.LiteralNames = staticData.LiteralNames
	this.SymbolicNames = staticData.SymbolicNames
	this.GrammarFileName = "RustL.g4"

	return this
}

// RustLParser tokens.
const (
	RustLParserEOF           = antlr.TokenEOF
	RustLParserKW_FN         = 1
	RustLParserKW_LET        = 2
	RustLParserKW_MUT        = 3
	RustLParserKW_IF         = 4
	RustLParserKW_ELSE       = 5
	RustLParserKW_WHILE      = 6
	RustLParserKW_RETURN     = 7
	RustLParserTYPE_I32      = 8
	RustLParserTYPE_BOOL     = 9
	RustLParserBOOL_LIT      = 10
	RustLParserOP_ARROW      = 11
	RustLParserOP_COLON      = 12
	RustLParserOP_SEMI       = 13
	RustLParserOP_EQ         = 14
	RustLParserOP_GT         = 15
	RustLParserOP_LT         = 16
	RustLParserOP_PLUS       = 17
	RustLParserOP_MINUS      = 18
	RustLParserOP_STAR       = 19
	RustLParserOP_SLASH      = 20
	RustLParserOP_LBRACE     = 21
	RustLParserOP_RBRACE     = 22
	RustLParserOP_LPAREN     = 23
	RustLParserOP_RPAREN     = 24
	RustLParserOP_COMMA      = 25
	RustLParserID            = 26
	RustLParserINT           = 27
	RustLParserCOMMENT       = 28
	RustLParserWS            = 29
	RustLParserOP_APOSTROPHE = 30
)

// RustLParser rules.
const (
	RustLParserRULE_program = 0
	RustLParserRULE_token   = 1
)

// IProgramContext is an interface to support dynamic dispatch.
type IProgramContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	EOF() antlr.TerminalNode
	AllToken() []ITokenContext
	Token(i int) ITokenContext

	// IsProgramContext differentiates from other interfaces.
	IsProgramContext()
}

type ProgramContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyProgramContext() *ProgramContext {
	var p = new(ProgramContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = RustLParserRULE_program
	return p
}

func InitEmptyProgramContext(p *ProgramContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = RustLParserRULE_program
}

func (*ProgramContext) IsProgramContext() {}

func NewProgramContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ProgramContext {
	var p = new(ProgramContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = RustLParserRULE_program

	return p
}

func (s *ProgramContext) GetParser() antlr.Parser { return s.parser }

func (s *ProgramContext) EOF() antlr.TerminalNode {
	return s.GetToken(RustLParserEOF, 0)
}

func (s *ProgramContext) AllToken() []ITokenContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(ITokenContext); ok {
			len++
		}
	}

	tst := make([]ITokenContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(ITokenContext); ok {
			tst[i] = t.(ITokenContext)
			i++
		}
	}

	return tst
}

func (s *ProgramContext) Token(i int) ITokenContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ITokenContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(ITokenContext)
}

func (s *ProgramContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ProgramContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *ProgramContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(RustLListener); ok {
		listenerT.EnterProgram(s)
	}
}

func (s *ProgramContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(RustLListener); ok {
		listenerT.ExitProgram(s)
	}
}

func (p *RustLParser) Program() (localctx IProgramContext) {
	localctx = NewProgramContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 0, RustLParserRULE_program)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	p.SetState(7)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	for (int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&1308524542) != 0 {
		{
			p.SetState(4)
			p.Token()
		}

		p.SetState(9)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)
	}
	{
		p.SetState(10)
		p.Match(RustLParserEOF)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// ITokenContext is an interface to support dynamic dispatch.
type ITokenContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	KW_FN() antlr.TerminalNode
	KW_LET() antlr.TerminalNode
	KW_MUT() antlr.TerminalNode
	KW_IF() antlr.TerminalNode
	KW_ELSE() antlr.TerminalNode
	KW_WHILE() antlr.TerminalNode
	KW_RETURN() antlr.TerminalNode
	TYPE_I32() antlr.TerminalNode
	TYPE_BOOL() antlr.TerminalNode
	BOOL_LIT() antlr.TerminalNode
	ID() antlr.TerminalNode
	INT() antlr.TerminalNode
	OP_ARROW() antlr.TerminalNode
	OP_COLON() antlr.TerminalNode
	OP_SEMI() antlr.TerminalNode
	OP_EQ() antlr.TerminalNode
	OP_PLUS() antlr.TerminalNode
	OP_MINUS() antlr.TerminalNode
	OP_STAR() antlr.TerminalNode
	OP_SLASH() antlr.TerminalNode
	OP_LBRACE() antlr.TerminalNode
	OP_RBRACE() antlr.TerminalNode
	OP_LPAREN() antlr.TerminalNode
	OP_RPAREN() antlr.TerminalNode
	OP_APOSTROPHE() antlr.TerminalNode

	// IsTokenContext differentiates from other interfaces.
	IsTokenContext()
}

type TokenContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyTokenContext() *TokenContext {
	var p = new(TokenContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = RustLParserRULE_token
	return p
}

func InitEmptyTokenContext(p *TokenContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = RustLParserRULE_token
}

func (*TokenContext) IsTokenContext() {}

func NewTokenContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *TokenContext {
	var p = new(TokenContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = RustLParserRULE_token

	return p
}

func (s *TokenContext) GetParser() antlr.Parser { return s.parser }

func (s *TokenContext) KW_FN() antlr.TerminalNode {
	return s.GetToken(RustLParserKW_FN, 0)
}

func (s *TokenContext) KW_LET() antlr.TerminalNode {
	return s.GetToken(RustLParserKW_LET, 0)
}

func (s *TokenContext) KW_MUT() antlr.TerminalNode {
	return s.GetToken(RustLParserKW_MUT, 0)
}

func (s *TokenContext) KW_IF() antlr.TerminalNode {
	return s.GetToken(RustLParserKW_IF, 0)
}

func (s *TokenContext) KW_ELSE() antlr.TerminalNode {
	return s.GetToken(RustLParserKW_ELSE, 0)
}

func (s *TokenContext) KW_WHILE() antlr.TerminalNode {
	return s.GetToken(RustLParserKW_WHILE, 0)
}

func (s *TokenContext) KW_RETURN() antlr.TerminalNode {
	return s.GetToken(RustLParserKW_RETURN, 0)
}

func (s *TokenContext) TYPE_I32() antlr.TerminalNode {
	return s.GetToken(RustLParserTYPE_I32, 0)
}

func (s *TokenContext) TYPE_BOOL() antlr.TerminalNode {
	return s.GetToken(RustLParserTYPE_BOOL, 0)
}

func (s *TokenContext) BOOL_LIT() antlr.TerminalNode {
	return s.GetToken(RustLParserBOOL_LIT, 0)
}

func (s *TokenContext) ID() antlr.TerminalNode {
	return s.GetToken(RustLParserID, 0)
}

func (s *TokenContext) INT() antlr.TerminalNode {
	return s.GetToken(RustLParserINT, 0)
}

func (s *TokenContext) OP_ARROW() antlr.TerminalNode {
	return s.GetToken(RustLParserOP_ARROW, 0)
}

func (s *TokenContext) OP_COLON() antlr.TerminalNode {
	return s.GetToken(RustLParserOP_COLON, 0)
}

func (s *TokenContext) OP_SEMI() antlr.TerminalNode {
	return s.GetToken(RustLParserOP_SEMI, 0)
}

func (s *TokenContext) OP_EQ() antlr.TerminalNode {
	return s.GetToken(RustLParserOP_EQ, 0)
}

func (s *TokenContext) OP_PLUS() antlr.TerminalNode {
	return s.GetToken(RustLParserOP_PLUS, 0)
}

func (s *TokenContext) OP_MINUS() antlr.TerminalNode {
	return s.GetToken(RustLParserOP_MINUS, 0)
}

func (s *TokenContext) OP_STAR() antlr.TerminalNode {
	return s.GetToken(RustLParserOP_STAR, 0)
}

func (s *TokenContext) OP_SLASH() antlr.TerminalNode {
	return s.GetToken(RustLParserOP_SLASH, 0)
}

func (s *TokenContext) OP_LBRACE() antlr.TerminalNode {
	return s.GetToken(RustLParserOP_LBRACE, 0)
}

func (s *TokenContext) OP_RBRACE() antlr.TerminalNode {
	return s.GetToken(RustLParserOP_RBRACE, 0)
}

func (s *TokenContext) OP_LPAREN() antlr.TerminalNode {
	return s.GetToken(RustLParserOP_LPAREN, 0)
}

func (s *TokenContext) OP_RPAREN() antlr.TerminalNode {
	return s.GetToken(RustLParserOP_RPAREN, 0)
}

func (s *TokenContext) OP_APOSTROPHE() antlr.TerminalNode {
	return s.GetToken(RustLParserOP_APOSTROPHE, 0)
}

func (s *TokenContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *TokenContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *TokenContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(RustLListener); ok {
		listenerT.EnterToken(s)
	}
}

func (s *TokenContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(RustLListener); ok {
		listenerT.ExitToken(s)
	}
}

func (p *RustLParser) Token() (localctx ITokenContext) {
	localctx = NewTokenContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 2, RustLParserRULE_token)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(12)
		_la = p.GetTokenStream().LA(1)

		if !((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&1308524542) != 0) {
			p.GetErrorHandler().RecoverInline(p)
		} else {
			p.GetErrorHandler().ReportMatch(p)
			p.Consume()
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}
