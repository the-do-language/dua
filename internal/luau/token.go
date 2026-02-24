package luau

// TokenType represents a Luau lexical token.
type TokenType int

const (
	TokenEOF TokenType = iota
	TokenError

	// literals
	TokenIdent
	TokenNumber
	TokenString
	TokenLongString
	TokenInterpStringBegin
	TokenInterpStringText
	TokenInterpStringEnd

	// keywords
	TokenAnd
	TokenBreak
	TokenDo
	TokenElse
	TokenElseIf
	TokenEnd
	TokenFalse
	TokenFor
	TokenFunction
	TokenIf
	TokenIn
	TokenLocal
	TokenNil
	TokenNot
	TokenOr
	TokenRepeat
	TokenReturn
	TokenThen
	TokenTrue
	TokenUntil
	TokenWhile
	TokenContinue
	TokenTypeKw
	TokenExport
	TokenPrint

	// operators / punctuation
	TokenAssign       // =
	TokenEqualEqual   // ==
	TokenNotEqual     // ~=
	TokenLess         // <
	TokenLessEqual    // <=
	TokenGreater      // >
	TokenGreaterEqual // >=

	TokenPlus        // +
	TokenMinus       // -
	TokenStar        // *
	TokenSlash       // /
	TokenDoubleSlash // //
	TokenPercent     // %
	TokenCaret       // ^
	TokenHash        // #

	TokenDot       // .
	TokenDotDot    // ..
	TokenDotDotDot // ...

	TokenColon       // :
	TokenDoubleColon // ::
	TokenComma       // ,
	TokenSemicolon   // ;

	TokenLParen   // (
	TokenRParen   // )
	TokenLBrace   // {
	TokenRBrace   // }
	TokenLBracket // [
	TokenRBracket // ]

	TokenArrow // ->

	// compound assignments supported by Luau
	TokenPlusAssign
	TokenMinusAssign
	TokenStarAssign
	TokenSlashAssign
	TokenDoubleSlashAssign
	TokenPercentAssign
	TokenCaretAssign
	TokenDotDotAssign
)

var keywordTokens = map[string]TokenType{
	"and":      TokenAnd,
	"break":    TokenBreak,
	"do":       TokenDo,
	"else":     TokenElse,
	"elseif":   TokenElseIf,
	"end":      TokenEnd,
	"false":    TokenFalse,
	"for":      TokenFor,
	"function": TokenFunction,
	"if":       TokenIf,
	"in":       TokenIn,
	"local":    TokenLocal,
	"nil":      TokenNil,
	"not":      TokenNot,
	"or":       TokenOr,
	"repeat":   TokenRepeat,
	"return":   TokenReturn,
	"then":     TokenThen,
	"true":     TokenTrue,
	"until":    TokenUntil,
	"while":    TokenWhile,
	"continue": TokenContinue,
	"type":     TokenTypeKw,
	"export":   TokenExport,
	"print":    TokenPrint,
}

type Token struct {
	Type   TokenType
	Lexeme string
	Pos    int
}
