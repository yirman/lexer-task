grammar RustL;

// --- Go Specific Header ---
@header {
    package parser
}

// --- Parser Rules (Placeholder) ---
program : token* EOF ;

token   : KW_FN | KW_LET | KW_MUT | KW_IF | KW_ELSE | KW_WHILE | KW_RETURN
    | TYPE_I32 | TYPE_BOOL | BOOL_LIT
    | ID | INT | OP_ARROW | OP_COLON | OP_SEMI | OP_EQ
    | OP_PLUS | OP_MINUS | OP_STAR | OP_SLASH
    | OP_LBRACE | OP_RBRACE | OP_LPAREN | OP_RPAREN
    ;

// --- Lexer Rules ---

KW_FN       : 'fn';
KW_LET      : 'let';
KW_MUT      : 'mut';
KW_IF       : 'if';
KW_ELSE     : 'else';
KW_WHILE    : 'while';
KW_RETURN   : 'return';

TYPE_I32    : 'i32';
TYPE_BOOL   : 'bool';

BOOL_LIT    : 'true' | 'false';

OP_ARROW    : '->';
OP_COLON    : ':';
OP_SEMI     : ';';
OP_EQ       : '=';
OP_GT       : '>';
OP_LT       : '<';
OP_PLUS     : '+';
OP_MINUS    : '-';
OP_STAR     : '*';
OP_SLASH    : '/';
OP_LBRACE   : '{';
OP_RBRACE   : '}';
OP_LPAREN   : '(';
OP_RPAREN   : ')';
OP_COMMA    : ',';

ID          : [a-zA-Z_] [a-zA-Z0-9_]*;
INT         : [0-9]+;

COMMENT     : '//' ~[\r\n]* -> skip;
WS          : [ \t\r\n]+ -> skip;