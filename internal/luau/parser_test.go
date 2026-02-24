package luau

import "testing"

func TestParserParsesLuaControlFlowAndCalls(t *testing.T) {
	src := `
local x = 0x10
while x > 0 do
  if x % 2 == 0 then
    print(x)
  elseif x < 3 then
    print("small")
  else
    print("odd")
  end
  x -= 1
end
return x
`

	tokens, err := NewLexer(src).Tokenize()
	if err != nil {
		t.Fatalf("lex failed: %v", err)
	}
	stmts, err := NewParser(tokens).Parse()
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if len(stmts) != 3 {
		t.Fatalf("expected 3 top-level statements, got %d", len(stmts))
	}

	if _, ok := stmts[0].(LocalStmt); !ok {
		t.Fatalf("stmt[0] expected LocalStmt, got %T", stmts[0])
	}
	w, ok := stmts[1].(WhileStmt)
	if !ok {
		t.Fatalf("stmt[1] expected WhileStmt, got %T", stmts[1])
	}
	if len(w.Body) != 2 {
		t.Fatalf("while body expected 2 statements, got %d", len(w.Body))
	}
	if _, ok := w.Body[0].(IfStmt); !ok {
		t.Fatalf("while body[0] expected IfStmt, got %T", w.Body[0])
	}
	as, ok := w.Body[1].(AssignStmt)
	if !ok {
		t.Fatalf("while body[1] expected AssignStmt, got %T", w.Body[1])
	}
	if as.Name != "x" {
		t.Fatalf("expected compound assignment target x, got %q", as.Name)
	}
	if _, ok := stmts[2].(ReturnStmt); !ok {
		t.Fatalf("stmt[2] expected ReturnStmt, got %T", stmts[2])
	}
}

func TestParserExpressionPrecedence(t *testing.T) {
	src := `local y = not a and b .. c ^ d`
	tokens, err := NewLexer(src).Tokenize()
	if err != nil {
		t.Fatalf("lex failed: %v", err)
	}
	stmts, err := NewParser(tokens).Parse()
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if len(stmts) != 1 {
		t.Fatalf("expected 1 statement, got %d", len(stmts))
	}
	loc, ok := stmts[0].(LocalStmt)
	if !ok {
		t.Fatalf("expected LocalStmt, got %T", stmts[0])
	}
	root, ok := loc.Value.(BinaryExpr)
	if !ok || root.Op != TokenAnd {
		t.Fatalf("expected top-level and expression, got %#v", loc.Value)
	}
	if _, ok := root.Left.(UnaryExpr); !ok {
		t.Fatalf("expected left side unary not, got %T", root.Left)
	}
	right, ok := root.Right.(BinaryExpr)
	if !ok || right.Op != TokenDotDot {
		t.Fatalf("expected right side concat expression, got %#v", root.Right)
	}
	pow, ok := right.Right.(BinaryExpr)
	if !ok || pow.Op != TokenCaret {
		t.Fatalf("expected power expression on concat RHS, got %#v", right.Right)
	}
}
