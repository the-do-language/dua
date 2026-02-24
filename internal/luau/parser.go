package luau

import (
	"fmt"
	"strconv"
)

type Parser struct {
	tokens []Token
	pos    int
}

func NewParser(tokens []Token) *Parser { return &Parser{tokens: tokens} }

func (p *Parser) Parse() ([]Stmt, error) {
	var out []Stmt
	for !p.check(TokenEOF) {
		st, err := p.statement()
		if err != nil {
			return nil, err
		}
		out = append(out, st)
		p.match(TokenSemicolon)
	}
	return out, nil
}

func (p *Parser) statement() (Stmt, error) {
	if p.match(TokenLocal) {
		name, err := p.consume(TokenIdent, "expected identifier after local")
		if err != nil {
			return nil, err
		}
		if _, err := p.consume(TokenAssign, "expected '=' in local declaration"); err != nil {
			return nil, err
		}
		e, err := p.expression()
		if err != nil {
			return nil, err
		}
		return LocalStmt{Name: name.Lexeme, Value: e}, nil
	}
	if p.match(TokenPrint) {
		if _, err := p.consume(TokenLParen, "expected '(' after print"); err != nil {
			return nil, err
		}
		e, err := p.expression()
		if err != nil {
			return nil, err
		}
		if _, err := p.consume(TokenRParen, "expected ')' after expression"); err != nil {
			return nil, err
		}
		return PrintStmt{Value: e}, nil
	}
	if p.match(TokenIf) {
		cond, err := p.expression()
		if err != nil {
			return nil, err
		}
		if _, err := p.consume(TokenThen, "expected then"); err != nil {
			return nil, err
		}
		thenBody := []Stmt{}
		for !p.check(TokenElse) && !p.check(TokenEnd) && !p.check(TokenEOF) {
			st, err := p.statement()
			if err != nil {
				return nil, err
			}
			thenBody = append(thenBody, st)
			p.match(TokenSemicolon)
		}
		elseBody := []Stmt{}
		if p.match(TokenElse) {
			for !p.check(TokenEnd) && !p.check(TokenEOF) {
				st, err := p.statement()
				if err != nil {
					return nil, err
				}
				elseBody = append(elseBody, st)
				p.match(TokenSemicolon)
			}
		}
		if _, err := p.consume(TokenEnd, "expected end"); err != nil {
			return nil, err
		}
		return IfStmt{Cond: cond, Then: thenBody, Else: elseBody}, nil
	}
	name, err := p.consume(TokenIdent, "expected statement")
	if err != nil {
		return nil, err
	}
	if _, err := p.consume(TokenAssign, "expected '=' assignment"); err != nil {
		return nil, err
	}
	e, err := p.expression()
	if err != nil {
		return nil, err
	}
	return AssignStmt{Name: name.Lexeme, Value: e}, nil
}

func (p *Parser) expression() (Expr, error) { return p.equality() }
func (p *Parser) equality() (Expr, error) {
	e, err := p.comparison()
	if err != nil {
		return nil, err
	}
	for p.match(TokenEqualEqual) {
		op := p.previous().Type
		r, err := p.comparison()
		if err != nil {
			return nil, err
		}
		e = BinaryExpr{Op: op, Left: e, Right: r}
	}
	return e, nil
}
func (p *Parser) comparison() (Expr, error) {
	e, err := p.term()
	if err != nil {
		return nil, err
	}
	for p.match(TokenGreater) || p.match(TokenLess) {
		op := p.previous().Type
		r, err := p.term()
		if err != nil {
			return nil, err
		}
		e = BinaryExpr{Op: op, Left: e, Right: r}
	}
	return e, nil
}
func (p *Parser) term() (Expr, error) {
	e, err := p.factor()
	if err != nil {
		return nil, err
	}
	for p.match(TokenPlus) || p.match(TokenMinus) {
		op := p.previous().Type
		r, err := p.factor()
		if err != nil {
			return nil, err
		}
		e = BinaryExpr{Op: op, Left: e, Right: r}
	}
	return e, nil
}
func (p *Parser) factor() (Expr, error) {
	e, err := p.primary()
	if err != nil {
		return nil, err
	}
	for p.match(TokenStar) || p.match(TokenSlash) {
		op := p.previous().Type
		r, err := p.primary()
		if err != nil {
			return nil, err
		}
		e = BinaryExpr{Op: op, Left: e, Right: r}
	}
	return e, nil
}
func (p *Parser) primary() (Expr, error) {
	if p.match(TokenNumber) {
		v, err := strconv.ParseFloat(p.previous().Lexeme, 64)
		if err != nil {
			return nil, err
		}
		return NumberExpr{Value: v}, nil
	}
	if p.match(TokenIdent) {
		return VarExpr{Name: p.previous().Lexeme}, nil
	}
	if p.match(TokenLParen) {
		e, err := p.expression()
		if err != nil {
			return nil, err
		}
		if _, err := p.consume(TokenRParen, "expected ')' "); err != nil {
			return nil, err
		}
		return e, nil
	}
	return nil, fmt.Errorf("unexpected token %v", p.peek())
}

func (p *Parser) match(types ...TokenType) bool {
	for _, t := range types {
		if p.check(t) {
			p.pos++
			return true
		}
	}
	return false
}
func (p *Parser) check(t TokenType) bool { return p.peek().Type == t }
func (p *Parser) peek() Token            { return p.tokens[p.pos] }
func (p *Parser) previous() Token        { return p.tokens[p.pos-1] }
func (p *Parser) consume(t TokenType, message string) (Token, error) {
	if p.check(t) {
		tok := p.peek()
		p.pos++
		return tok, nil
	}
	return Token{}, fmt.Errorf("%s at %d", message, p.peek().Pos)
}
