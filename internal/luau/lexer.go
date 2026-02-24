package luau

import (
	"fmt"
	"unicode"
)

type Lexer struct {
	src []rune
	pos int
}

func NewLexer(src string) *Lexer { return &Lexer{src: []rune(src)} }

func (l *Lexer) Tokenize() ([]Token, error) {
	tokens := make([]Token, 0, len(l.src)/2)
	for {
		tok, err := l.nextToken()
		if err != nil {
			return nil, err
		}
		tokens = append(tokens, tok)
		if tok.Type == TokenEOF {
			return tokens, nil
		}
	}
}

func (l *Lexer) nextToken() (Token, error) {
	if err := l.skipTrivia(); err != nil {
		return Token{}, err
	}
	if l.pos >= len(l.src) {
		return Token{Type: TokenEOF, Pos: l.pos}, nil
	}
	start := l.pos
	ch := l.advance()

	switch ch {
	case '=':
		if l.match('=') {
			return Token{Type: TokenEqualEqual, Lexeme: "==", Pos: start}, nil
		}
		return Token{Type: TokenAssign, Lexeme: "=", Pos: start}, nil
	case '~':
		if l.match('=') {
			return Token{Type: TokenNotEqual, Lexeme: "~=", Pos: start}, nil
		}
	case '<':
		if l.match('=') {
			return Token{Type: TokenLessEqual, Lexeme: "<=", Pos: start}, nil
		}
		return Token{Type: TokenLess, Lexeme: "<", Pos: start}, nil
	case '>':
		if l.match('=') {
			return Token{Type: TokenGreaterEqual, Lexeme: ">=", Pos: start}, nil
		}
		return Token{Type: TokenGreater, Lexeme: ">", Pos: start}, nil
	case '+':
		if l.match('=') {
			return Token{Type: TokenPlusAssign, Lexeme: "+=", Pos: start}, nil
		}
		return Token{Type: TokenPlus, Lexeme: "+", Pos: start}, nil
	case '-':
		if l.match('>') {
			return Token{Type: TokenArrow, Lexeme: "->", Pos: start}, nil
		}
		if l.match('=') {
			return Token{Type: TokenMinusAssign, Lexeme: "-=", Pos: start}, nil
		}
		return Token{Type: TokenMinus, Lexeme: "-", Pos: start}, nil
	case '*':
		if l.match('=') {
			return Token{Type: TokenStarAssign, Lexeme: "*=", Pos: start}, nil
		}
		return Token{Type: TokenStar, Lexeme: "*", Pos: start}, nil
	case '/':
		if l.match('/') {
			if l.match('=') {
				return Token{Type: TokenDoubleSlashAssign, Lexeme: "//=", Pos: start}, nil
			}
			return Token{Type: TokenDoubleSlash, Lexeme: "//", Pos: start}, nil
		}
		if l.match('=') {
			return Token{Type: TokenSlashAssign, Lexeme: "/=", Pos: start}, nil
		}
		return Token{Type: TokenSlash, Lexeme: "/", Pos: start}, nil
	case '%':
		if l.match('=') {
			return Token{Type: TokenPercentAssign, Lexeme: "%=", Pos: start}, nil
		}
		return Token{Type: TokenPercent, Lexeme: "%", Pos: start}, nil
	case '^':
		if l.match('=') {
			return Token{Type: TokenCaretAssign, Lexeme: "^=", Pos: start}, nil
		}
		return Token{Type: TokenCaret, Lexeme: "^", Pos: start}, nil
	case '#':
		return Token{Type: TokenHash, Lexeme: "#", Pos: start}, nil
	case '.':
		if l.match('.') {
			if l.match('.') {
				return Token{Type: TokenDotDotDot, Lexeme: "...", Pos: start}, nil
			}
			if l.match('=') {
				return Token{Type: TokenDotDotAssign, Lexeme: "..=", Pos: start}, nil
			}
			return Token{Type: TokenDotDot, Lexeme: "..", Pos: start}, nil
		}
		return Token{Type: TokenDot, Lexeme: ".", Pos: start}, nil
	case ':':
		if l.match(':') {
			return Token{Type: TokenDoubleColon, Lexeme: "::", Pos: start}, nil
		}
		return Token{Type: TokenColon, Lexeme: ":", Pos: start}, nil
	case ',':
		return Token{Type: TokenComma, Lexeme: ",", Pos: start}, nil
	case ';':
		return Token{Type: TokenSemicolon, Lexeme: ";", Pos: start}, nil
	case '(':
		return Token{Type: TokenLParen, Lexeme: "(", Pos: start}, nil
	case ')':
		return Token{Type: TokenRParen, Lexeme: ")", Pos: start}, nil
	case '{':
		return Token{Type: TokenLBrace, Lexeme: "{", Pos: start}, nil
	case '}':
		return Token{Type: TokenRBrace, Lexeme: "}", Pos: start}, nil
	case '[':
		if l.match('[') {
			text, err := l.readLongString(start)
			if err != nil {
				return Token{}, err
			}
			return Token{Type: TokenLongString, Lexeme: text, Pos: start}, nil
		}
		return Token{Type: TokenLBracket, Lexeme: "[", Pos: start}, nil
	case ']':
		return Token{Type: TokenRBracket, Lexeme: "]", Pos: start}, nil
	case '\'', '"':
		str, err := l.readString(ch)
		if err != nil {
			return Token{}, err
		}
		return Token{Type: TokenString, Lexeme: str, Pos: start}, nil
	}

	if unicode.IsDigit(ch) {
		l.readNumber()
		return Token{Type: TokenNumber, Lexeme: string(l.src[start:l.pos]), Pos: start}, nil
	}
	if isIdentStart(ch) {
		for l.pos < len(l.src) && isIdentPart(l.src[l.pos]) {
			l.pos++
		}
		text := string(l.src[start:l.pos])
		if kw, ok := keywordTokens[text]; ok {
			return Token{Type: kw, Lexeme: text, Pos: start}, nil
		}
		return Token{Type: TokenIdent, Lexeme: text, Pos: start}, nil
	}

	return Token{}, fmt.Errorf("unexpected rune %q at %d", ch, start)
}

func (l *Lexer) skipTrivia() error {
	for l.pos < len(l.src) {
		ch := l.src[l.pos]
		if unicode.IsSpace(ch) {
			l.pos++
			continue
		}
		if ch == '-' && l.pos+1 < len(l.src) && l.src[l.pos+1] == '-' {
			l.pos += 2
			if l.pos+1 < len(l.src) && l.src[l.pos] == '[' && l.src[l.pos+1] == '[' {
				l.pos += 2
				closed := false
				for l.pos+1 < len(l.src) {
					if l.src[l.pos] == ']' && l.src[l.pos+1] == ']' {
						l.pos += 2
						closed = true
						break
					}
					l.pos++
				}
				if !closed {
					return fmt.Errorf("unterminated long comment")
				}
			} else {
				for l.pos < len(l.src) && l.src[l.pos] != '\n' {
					l.pos++
				}
			}
			continue
		}
		break
	}
	return nil
}

func (l *Lexer) readString(quote rune) (string, error) {
	start := l.pos
	for l.pos < len(l.src) {
		ch := l.advance()
		if ch == '\\' {
			if l.pos < len(l.src) {
				l.pos++
			}
			continue
		}
		if ch == quote {
			return string(l.src[start : l.pos-1]), nil
		}
	}
	return "", fmt.Errorf("unterminated string")
}

func (l *Lexer) readLongString(start int) (string, error) {
	contentStart := l.pos
	for l.pos+1 < len(l.src) {
		if l.src[l.pos] == ']' && l.src[l.pos+1] == ']' {
			text := string(l.src[contentStart:l.pos])
			l.pos += 2
			return text, nil
		}
		l.pos++
	}
	return "", fmt.Errorf("unterminated long string starting at %d", start)
}

func (l *Lexer) readNumber() {
	if l.pos < len(l.src) && (l.src[l.pos-1] == '0') && l.pos < len(l.src) && (l.src[l.pos] == 'x' || l.src[l.pos] == 'X') {
		l.pos++
		for l.pos < len(l.src) && isHexDigit(l.src[l.pos]) {
			l.pos++
		}
		return
	}
	for l.pos < len(l.src) && unicode.IsDigit(l.src[l.pos]) {
		l.pos++
	}
	if l.pos < len(l.src) && l.src[l.pos] == '.' {
		l.pos++
		for l.pos < len(l.src) && unicode.IsDigit(l.src[l.pos]) {
			l.pos++
		}
	}
	if l.pos < len(l.src) && (l.src[l.pos] == 'e' || l.src[l.pos] == 'E') {
		l.pos++
		if l.pos < len(l.src) && (l.src[l.pos] == '+' || l.src[l.pos] == '-') {
			l.pos++
		}
		for l.pos < len(l.src) && unicode.IsDigit(l.src[l.pos]) {
			l.pos++
		}
	}
}

func isIdentStart(ch rune) bool {
	return unicode.IsLetter(ch) || ch == '_'
}

func isIdentPart(ch rune) bool {
	return isIdentStart(ch) || unicode.IsDigit(ch)
}

func isHexDigit(ch rune) bool {
	return unicode.IsDigit(ch) || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')
}

func (l *Lexer) match(expected rune) bool {
	if l.pos >= len(l.src) || l.src[l.pos] != expected {
		return false
	}
	l.pos++
	return true
}

func (l *Lexer) advance() rune {
	ch := l.src[l.pos]
	l.pos++
	return ch
}
