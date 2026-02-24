package luau

import "testing"

func TestLexerLexesValidLuauProgram(t *testing.T) {
	src := `
-- line comment
local x = 0x2A + 1.5e1
local s = "ok" .. [[ done ]]
if x >= 10 and s ~= "" then
	x += 1
	print(x)
else
	x //= 2
end
`
	lx := NewLexer(src)
	tokens, err := lx.Tokenize()
	if err != nil {
		t.Fatalf("tokenize failed: %v", err)
	}
	if len(tokens) == 0 || tokens[len(tokens)-1].Type != TokenEOF {
		t.Fatalf("expected EOF token, got %+v", tokens)
	}

	mustContain := []TokenType{
		TokenLocal, TokenIdent, TokenAssign, TokenNumber, TokenPlus,
		TokenString, TokenDotDot, TokenLongString,
		TokenIf, TokenGreaterEqual, TokenAnd, TokenNotEqual, TokenThen,
		TokenPlusAssign, TokenPrint, TokenLParen, TokenRParen,
		TokenElse, TokenDoubleSlashAssign, TokenEnd,
	}

	seen := map[TokenType]bool{}
	for _, tok := range tokens {
		seen[tok.Type] = true
	}
	for _, typ := range mustContain {
		if !seen[typ] {
			t.Fatalf("missing token type %v", typ)
		}
	}
}
