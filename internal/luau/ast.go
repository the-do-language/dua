package luau

type Expr interface{ exprNode() }

type NumberExpr struct{ Value float64 }

func (NumberExpr) exprNode() {}

type StringExpr struct{ Value string }

func (StringExpr) exprNode() {}

type BoolExpr struct{ Value bool }

func (BoolExpr) exprNode() {}

type NilExpr struct{}

func (NilExpr) exprNode() {}

type VarExpr struct{ Name string }

func (VarExpr) exprNode() {}

type UnaryExpr struct {
	Op    TokenType
	Right Expr
}

func (UnaryExpr) exprNode() {}

type BinaryExpr struct {
	Op    TokenType
	Left  Expr
	Right Expr
}

func (BinaryExpr) exprNode() {}

type CallExpr struct {
	Callee Expr
	Args   []Expr
}

func (CallExpr) exprNode() {}

type Stmt interface{ stmtNode() }

type LocalStmt struct {
	Name  string
	Value Expr
}

func (LocalStmt) stmtNode() {}

type AssignStmt struct {
	Name  string
	Value Expr
}

func (AssignStmt) stmtNode() {}

type PrintStmt struct{ Value Expr }

func (PrintStmt) stmtNode() {}

type ExprStmt struct{ Expr Expr }

func (ExprStmt) stmtNode() {}

type ReturnStmt struct{ Value Expr }

func (ReturnStmt) stmtNode() {}

type WhileStmt struct {
	Cond Expr
	Body []Stmt
}

func (WhileStmt) stmtNode() {}

type IfStmt struct {
	Cond Expr
	Then []Stmt
	Else []Stmt
}

func (IfStmt) stmtNode() {}
