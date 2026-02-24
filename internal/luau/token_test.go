package luau

import "testing"

func TestKeywordTokensIncludesCoreLuauKeywords(t *testing.T) {
	tests := map[string]TokenType{
		"and": TokenAnd, "break": TokenBreak, "do": TokenDo, "else": TokenElse,
		"elseif": TokenElseIf, "end": TokenEnd, "false": TokenFalse, "for": TokenFor,
		"function": TokenFunction, "if": TokenIf, "in": TokenIn, "local": TokenLocal,
		"nil": TokenNil, "not": TokenNot, "or": TokenOr, "repeat": TokenRepeat,
		"return": TokenReturn, "then": TokenThen, "true": TokenTrue, "until": TokenUntil,
		"while": TokenWhile, "continue": TokenContinue, "type": TokenTypeKw, "export": TokenExport,
	}
	for lexeme, want := range tests {
		got, ok := keywordTokens[lexeme]
		if !ok {
			t.Fatalf("keyword %q missing", lexeme)
		}
		if got != want {
			t.Fatalf("keyword %q: got %v, want %v", lexeme, got, want)
		}
	}
}
