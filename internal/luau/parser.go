package luau

import (
	"fmt"
	"strconv"
	"strings"
)

type Parser struct {
	tokens []Token
	pos    int
}

func NewParser(tokens []Token) *Parser { return &Parser{tokens: tokens} }

func (p *Parser) Parse() ([]Stmt, error) {
	return p.blockUntil(TokenEOF)
}

func (p *Parser) blockUntil(stop ...TokenType) ([]Stmt, error) {
	var out []Stmt
	for !p.checkAny(stop...) {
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
		value := Expr(NilExpr{})
		if p.match(TokenAssign) {
			value, err = p.expression()
			if err != nil {
				return nil, err
			}
		}
		return LocalStmt{Name: name.Lexeme, Value: value}, nil
	}
	if p.match(TokenReturn) {
		if p.check(TokenSemicolon) || p.check(TokenEnd) || p.check(TokenElse) || p.check(TokenElseIf) || p.check(TokenEOF) {
			return ReturnStmt{Value: nil}, nil
		}
		e, err := p.expression()
		if err != nil {
			return nil, err
		}
		return ReturnStmt{Value: e}, nil
	}
	if p.match(TokenWhile) {
		cond, err := p.expression()
		if err != nil {
			return nil, err
		}
		if _, err := p.consume(TokenDo, "expected do"); err != nil {
			return nil, err
		}
		body, err := p.blockUntil(TokenEnd, TokenEOF)
		if err != nil {
			return nil, err
		}
		if _, err := p.consume(TokenEnd, "expected end"); err != nil {
			return nil, err
		}
		return WhileStmt{Cond: cond, Body: body}, nil
	}
	if p.match(TokenIf) {
		return p.parseIf()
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

	if p.check(TokenIdent) {
		if p.lookAhead(1).Type == TokenAssign {
			name := p.advance().Lexeme
			p.advance()
			e, err := p.expression()
			if err != nil {
				return nil, err
			}
			return AssignStmt{Name: name, Value: e}, nil
		}
		if isCompoundAssignToken(p.lookAhead(1).Type) {
			name := p.advance().Lexeme
			opToken := p.advance().Type
			rhs, err := p.expression()
			if err != nil {
				return nil, err
			}
			lhs := VarExpr{Name: name}
			op, err := compoundAssignToBinaryOp(opToken)
			if err != nil {
				return nil, err
			}
			return AssignStmt{Name: name, Value: BinaryExpr{Op: op, Left: lhs, Right: rhs}}, nil
		}
	}

	e, err := p.expression()
	if err != nil {
		return nil, err
	}
	if _, ok := e.(CallExpr); ok {
		return ExprStmt{Expr: e}, nil
	}
	return nil, fmt.Errorf("expected statement at %d", p.peek().Pos)
}

func (p *Parser) parseIf() (Stmt, error) {
	cond, err := p.expression()
	if err != nil {
		return nil, err
	}
	if _, err := p.consume(TokenThen, "expected then"); err != nil {
		return nil, err
	}
	thenBody, err := p.blockUntil(TokenElse, TokenElseIf, TokenEnd, TokenEOF)
	if err != nil {
		return nil, err
	}

	ifNode := IfStmt{Cond: cond, Then: thenBody}
	if p.match(TokenElseIf) {
		nested, err := p.parseIfTailFromElseIf()
		if err != nil {
			return nil, err
		}
		ifNode.Else = []Stmt{nested}
		return ifNode, nil
	}
	if p.match(TokenElse) {
		elseBody, err := p.blockUntil(TokenEnd, TokenEOF)
		if err != nil {
			return nil, err
		}
		ifNode.Else = elseBody
	}
	if _, err := p.consume(TokenEnd, "expected end"); err != nil {
		return nil, err
	}
	return ifNode, nil
}

func (p *Parser) parseIfTailFromElseIf() (Stmt, error) {
	cond, err := p.expression()
	if err != nil {
		return nil, err
	}
	if _, err := p.consume(TokenThen, "expected then"); err != nil {
		return nil, err
	}
	thenBody, err := p.blockUntil(TokenElse, TokenElseIf, TokenEnd, TokenEOF)
	if err != nil {
		return nil, err
	}
	ifNode := IfStmt{Cond: cond, Then: thenBody}
	if p.match(TokenElseIf) {
		nested, err := p.parseIfTailFromElseIf()
		if err != nil {
			return nil, err
		}
		ifNode.Else = []Stmt{nested}
		return ifNode, nil
	}
	if p.match(TokenElse) {
		elseBody, err := p.blockUntil(TokenEnd, TokenEOF)
		if err != nil {
			return nil, err
		}
		ifNode.Else = elseBody
	}
	if _, err := p.consume(TokenEnd, "expected end"); err != nil {
		return nil, err
	}
	return ifNode, nil
}

func (p *Parser) expression() (Expr, error) { return p.orExpr() }

func (p *Parser) orExpr() (Expr, error) {
	e, err := p.andExpr()
	if err != nil {
		return nil, err
	}
	for p.match(TokenOr) {
		r, err := p.andExpr()
		if err != nil {
			return nil, err
		}
		e = BinaryExpr{Op: TokenOr, Left: e, Right: r}
	}
	return e, nil
}

func (p *Parser) andExpr() (Expr, error) {
	e, err := p.comparison()
	if err != nil {
		return nil, err
	}
	for p.match(TokenAnd) {
		r, err := p.comparison()
		if err != nil {
			return nil, err
		}
		e = BinaryExpr{Op: TokenAnd, Left: e, Right: r}
	}
	return e, nil
}

func (p *Parser) comparison() (Expr, error) {
	e, err := p.concat()
	if err != nil {
		return nil, err
	}
	for p.match(TokenEqualEqual, TokenNotEqual, TokenGreater, TokenGreaterEqual, TokenLess, TokenLessEqual) {
		op := p.previous().Type
		r, err := p.concat()
		if err != nil {
			return nil, err
		}
		e = BinaryExpr{Op: op, Left: e, Right: r}
	}
	return e, nil
}

func (p *Parser) concat() (Expr, error) {
	left, err := p.term()
	if err != nil {
		return nil, err
	}
	if p.match(TokenDotDot) {
		right, err := p.concat()
		if err != nil {
			return nil, err
		}
		return BinaryExpr{Op: TokenDotDot, Left: left, Right: right}, nil
	}
	return left, nil
}

func (p *Parser) term() (Expr, error) {
	e, err := p.factor()
	if err != nil {
		return nil, err
	}
	for p.match(TokenPlus, TokenMinus) {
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
	e, err := p.unary()
	if err != nil {
		return nil, err
	}
	for p.match(TokenStar, TokenSlash, TokenDoubleSlash, TokenPercent) {
		op := p.previous().Type
		r, err := p.unary()
		if err != nil {
			return nil, err
		}
		e = BinaryExpr{Op: op, Left: e, Right: r}
	}
	return e, nil
}

func (p *Parser) unary() (Expr, error) {
	if p.match(TokenMinus, TokenNot, TokenHash) {
		op := p.previous().Type
		r, err := p.unary()
		if err != nil {
			return nil, err
		}
		return UnaryExpr{Op: op, Right: r}, nil
	}
	return p.power()
}

func (p *Parser) power() (Expr, error) {
	left, err := p.call()
	if err != nil {
		return nil, err
	}
	if p.match(TokenCaret) {
		right, err := p.unary()
		if err != nil {
			return nil, err
		}
		return BinaryExpr{Op: TokenCaret, Left: left, Right: right}, nil
	}
	return left, nil
}

func (p *Parser) call() (Expr, error) {
	e, err := p.primary()
	if err != nil {
		return nil, err
	}
	for p.match(TokenLParen) {
		args := []Expr{}
		if !p.check(TokenRParen) {
			for {
				arg, err := p.expression()
				if err != nil {
					return nil, err
				}
				args = append(args, arg)
				if !p.match(TokenComma) {
					break
				}
			}
		}
		if _, err := p.consume(TokenRParen, "expected ')' after call arguments"); err != nil {
			return nil, err
		}
		e = CallExpr{Callee: e, Args: args}
	}
	return e, nil
}

func (p *Parser) primary() (Expr, error) {
	if p.match(TokenNumber) {
		v, err := parseNumberLiteral(p.previous().Lexeme)
		if err != nil {
			return nil, err
		}
		return NumberExpr{Value: v}, nil
	}
	if p.match(TokenString, TokenLongString) {
		return StringExpr{Value: p.previous().Lexeme}, nil
	}
	if p.match(TokenTrue) {
		return BoolExpr{Value: true}, nil
	}
	if p.match(TokenFalse) {
		return BoolExpr{Value: false}, nil
	}
	if p.match(TokenNil) {
		return NilExpr{}, nil
	}
	if p.match(TokenIdent, TokenPrint) {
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

func parseNumberLiteral(text string) (float64, error) {
	if strings.HasPrefix(text, "0x") || strings.HasPrefix(text, "0X") {
		n, err := strconv.ParseInt(text[2:], 16, 64)
		if err != nil {
			return 0, err
		}
		return float64(n), nil
	}
	return strconv.ParseFloat(text, 64)
}

func isCompoundAssignToken(t TokenType) bool {
	switch t {
	case TokenPlusAssign, TokenMinusAssign, TokenStarAssign, TokenSlashAssign, TokenDoubleSlashAssign, TokenPercentAssign, TokenCaretAssign, TokenDotDotAssign:
		return true
	default:
		return false
	}
}

func compoundAssignToBinaryOp(t TokenType) (TokenType, error) {
	switch t {
	case TokenPlusAssign:
		return TokenPlus, nil
	case TokenMinusAssign:
		return TokenMinus, nil
	case TokenStarAssign:
		return TokenStar, nil
	case TokenSlashAssign:
		return TokenSlash, nil
	case TokenDoubleSlashAssign:
		return TokenDoubleSlash, nil
	case TokenPercentAssign:
		return TokenPercent, nil
	case TokenCaretAssign:
		return TokenCaret, nil
	case TokenDotDotAssign:
		return TokenDotDot, nil
	default:
		return TokenError, fmt.Errorf("unsupported compound assignment token %v", t)
	}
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

func (p *Parser) check(t TokenType) bool {
	if p.pos >= len(p.tokens) {
		return t == TokenEOF
	}
	return p.tokens[p.pos].Type == t
}

func (p *Parser) checkAny(types ...TokenType) bool {
	for _, t := range types {
		if p.check(t) {
			return true
		}
	}
	return false
}

func (p *Parser) peek() Token {
	if p.pos >= len(p.tokens) {
		return Token{Type: TokenEOF, Pos: p.pos}
	}
	return p.tokens[p.pos]
}

func (p *Parser) lookAhead(offset int) Token {
	idx := p.pos + offset
	if idx >= len(p.tokens) {
		return Token{Type: TokenEOF, Pos: idx}
	}
	return p.tokens[idx]
}

func (p *Parser) previous() Token { return p.tokens[p.pos-1] }

func (p *Parser) advance() Token {
	tok := p.peek()
	if p.pos < len(p.tokens) {
		p.pos++
	}
	return tok
}

func (p *Parser) consume(t TokenType, message string) (Token, error) {
	if p.check(t) {
		tok := p.peek()
		p.pos++
		return tok, nil
	}
	return Token{}, fmt.Errorf("%s at %d", message, p.peek().Pos)
}
