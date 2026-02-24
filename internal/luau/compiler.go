package luau

import "fmt"

type Compiler struct {
	chunk    Chunk
	regCount int
	locals   map[string]int
}

func Compile(stmts []Stmt) (Chunk, error) {
	c := &Compiler{locals: map[string]int{}}
	for _, st := range stmts {
		if err := c.compileStmt(st); err != nil {
			return Chunk{}, err
		}
	}
	c.emit(Instr{Op: OpReturn})
	c.peepholeOptimize()
	return c.chunk, nil
}

func (c *Compiler) allocReg() int { r := c.regCount; c.regCount++; return r }
func (c *Compiler) emit(i Instr) int {
	c.chunk.Code = append(c.chunk.Code, i)
	return len(c.chunk.Code) - 1
}

func (c *Compiler) compileStmt(st Stmt) error {
	switch s := st.(type) {
	case LocalStmt:
		r, err := c.compileExpr(s.Value)
		if err != nil {
			return err
		}
		c.locals[s.Name] = r
	case AssignStmt:
		r, err := c.compileExpr(s.Value)
		if err != nil {
			return err
		}
		dst, ok := c.locals[s.Name]
		if !ok {
			return fmt.Errorf("assignment to undefined local '%s'", s.Name)
		}
		c.emit(Instr{Op: OpMove, A: dst, B: r})
	case PrintStmt:
		r, err := c.compileExpr(s.Value)
		if err != nil {
			return err
		}
		c.emit(Instr{Op: OpPrint, A: r})
	case IfStmt:
		cr, err := c.compileExpr(s.Cond)
		if err != nil {
			return err
		}
		jfalse := c.emit(Instr{Op: OpJumpIfFalse, A: cr, B: -1})
		for _, ts := range s.Then {
			if err := c.compileStmt(ts); err != nil {
				return err
			}
		}
		jend := c.emit(Instr{Op: OpJump, A: -1})
		c.chunk.Code[jfalse].B = len(c.chunk.Code)
		for _, es := range s.Else {
			if err := c.compileStmt(es); err != nil {
				return err
			}
		}
		c.chunk.Code[jend].A = len(c.chunk.Code)
	default:
		return fmt.Errorf("unsupported stmt %T", st)
	}
	return nil
}

func (c *Compiler) compileExpr(expr Expr) (int, error) {
	if v, ok := foldConst(expr); ok {
		r := c.allocReg()
		k := c.chunk.addConstant(v)
		c.emit(Instr{Op: OpLoadK, A: r, B: k})
		return r, nil
	}
	switch e := expr.(type) {
	case NumberExpr:
		r := c.allocReg()
		k := c.chunk.addConstant(e.Value)
		c.emit(Instr{Op: OpLoadK, A: r, B: k})
		return r, nil
	case VarExpr:
		r, ok := c.locals[e.Name]
		if !ok {
			return 0, fmt.Errorf("undefined local '%s'", e.Name)
		}
		return r, nil
	case BinaryExpr:
		l, err := c.compileExpr(e.Left)
		if err != nil {
			return 0, err
		}
		r, err := c.compileExpr(e.Right)
		if err != nil {
			return 0, err
		}
		d := c.allocReg()
		op := OpAdd
		switch e.Op {
		case TokenPlus:
			op = OpAdd
		case TokenMinus:
			op = OpSub
		case TokenStar:
			op = OpMul
		case TokenSlash:
			op = OpDiv
		case TokenGreater:
			op = OpGT
		case TokenLess:
			op = OpLT
		case TokenEqualEqual:
			op = OpEQ
		}
		c.emit(Instr{Op: op, A: d, B: l, C: r})
		return d, nil
	default:
		return 0, fmt.Errorf("unsupported expr %T", expr)
	}
}

func foldConst(e Expr) (float64, bool) {
	switch n := e.(type) {
	case NumberExpr:
		return n.Value, true
	case BinaryExpr:
		l, okL := foldConst(n.Left)
		r, okR := foldConst(n.Right)
		if !okL || !okR {
			return 0, false
		}
		switch n.Op {
		case TokenPlus:
			return l + r, true
		case TokenMinus:
			return l - r, true
		case TokenStar:
			return l * r, true
		case TokenSlash:
			if r == 0 {
				return 0, false
			}
			return l / r, true
		}
	}
	return 0, false
}

func (c *Compiler) peepholeOptimize() {
	optimized := c.chunk.Code[:0]
	for _, ins := range c.chunk.Code {
		if ins.Op == OpMove && ins.A == ins.B {
			continue
		}
		optimized = append(optimized, ins)
	}
	c.chunk.Code = optimized
}
