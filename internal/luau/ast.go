package luau

type Expr interface{ exprNode() }

type NumberExpr struct{ Value float64 }

func (NumberExpr) exprNode() {}

type VarExpr struct{ Name string }

func (VarExpr) exprNode() {}

type BinaryExpr struct {
	Op    TokenType
	Left  Expr
	Right Expr
}

func (BinaryExpr) exprNode() {}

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

type IfStmt struct {
	Cond Expr
	Then []Stmt
	Else []Stmt
}

func (IfStmt) stmtNode() {}
