package main

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"unicode"
)

func (c *Calculator) Eval(expr string) (float64, error) {
	tokens, err := tokenize(expr)
	if err != nil {
		return 0, err
	}
	if len(tokens) == 0 {
		return 0, errors.New("empty expression")
	}

	p := &parser{tokens: tokens}
	result, err := p.parseExpr()
	if err != nil {
		return 0, err
	}
	if p.pos != len(p.tokens) {
		return 0, errors.New("unexpected token after expression")
	}

	// 中间步骤不走 Add/Mul，避免把子运算写进历史。
	c.history = append(c.history, fmt.Sprintf("Eval[%s] = %v", expr, result))
	return result, nil
}

type tokenKind int

const (
	tokNumber tokenKind = iota
	tokPlus
	tokMinus
	tokStar
	tokSlash
	tokPercent
	tokCaret
	tokLParen
	tokRParen
)

type token struct {
	kind tokenKind
	num  float64
}

func tokenize(expr string) ([]token, error) {
	var tokens []token
	i := 0
	for i < len(expr) {
		ch := rune(expr[i])
		switch {
		case unicode.IsSpace(ch):
			i++
		case ch == '+':
			tokens = append(tokens, token{kind: tokPlus})
			i++
		case ch == '-':
			tokens = append(tokens, token{kind: tokMinus})
			i++
		case ch == '*':
			tokens = append(tokens, token{kind: tokStar})
			i++
		case ch == '/':
			tokens = append(tokens, token{kind: tokSlash})
			i++
		case ch == '%':
			tokens = append(tokens, token{kind: tokPercent})
			i++
		case ch == '^':
			tokens = append(tokens, token{kind: tokCaret})
			i++
		case ch == '(':
			tokens = append(tokens, token{kind: tokLParen})
			i++
		case ch == ')':
			tokens = append(tokens, token{kind: tokRParen})
			i++
		case unicode.IsDigit(ch) || ch == '.':
			start := i
			sawDigit := false
			sawDot := false
			for i < len(expr) {
				c := rune(expr[i])
				if c == '.' {
					if sawDot {
						return nil, errors.New("invalid number")
					}
					sawDot = true
					i++
					continue
				}
				if !unicode.IsDigit(c) {
					break
				}
				sawDigit = true
				i++
			}
			if !sawDigit {
				return nil, errors.New("invalid number")
			}
			n, err := strconv.ParseFloat(expr[start:i], 64)
			if err != nil {
				return nil, errors.New("invalid number")
			}
			tokens = append(tokens, token{kind: tokNumber, num: n})
		default:
			return nil, fmt.Errorf("unexpected character %q", ch)
		}
	}
	return tokens, nil
}

type parser struct {
	tokens []token
	pos    int
}

func (p *parser) peek() (token, bool) {
	if p.pos >= len(p.tokens) {
		return token{}, false
	}
	return p.tokens[p.pos], true
}

func (p *parser) next() (token, bool) {
	tok, ok := p.peek()
	if ok {
		p.pos++
	}
	return tok, ok
}

// expr = term (('+' | '-') term)*
func (p *parser) parseExpr() (float64, error) {
	left, err := p.parseTerm()
	if err != nil {
		return 0, err
	}
	for {
		tok, ok := p.peek()
		if !ok || (tok.kind != tokPlus && tok.kind != tokMinus) {
			return left, nil
		}
		p.next()
		right, err := p.parseTerm()
		if err != nil {
			return 0, err
		}
		if tok.kind == tokPlus {
			left += right
		} else {
			left -= right
		}
	}
}

// term = unary (('*' | '/' | '%') unary)*
func (p *parser) parseTerm() (float64, error) {
	left, err := p.parseUnary()
	if err != nil {
		return 0, err
	}
	for {
		tok, ok := p.peek()
		if !ok || (tok.kind != tokStar && tok.kind != tokSlash && tok.kind != tokPercent) {
			return left, nil
		}
		p.next()
		right, err := p.parseUnary()
		if err != nil {
			return 0, err
		}
		switch tok.kind {
		case tokStar:
			left *= right
		case tokSlash:
			if right == 0 {
				return 0, errors.New("division by zero")
			}
			left /= right
		case tokPercent:
			if right == 0 {
				return 0, errors.New("modulo by zero")
			}
			left = math.Mod(left, right)
		}
	}
}

func (p *parser) parseUnary() (float64, error) {
	tok, ok := p.peek()
	if ok && (tok.kind == tokPlus || tok.kind == tokMinus) {
		p.next()
		// 一元正负号低于乘方，所以 -2^2 = -(2^2)。
		val, err := p.parseUnary()
		if err != nil {
			return 0, err
		}
		if tok.kind == tokMinus {
			return -val, nil
		}
		return val, nil
	}
	return p.parsePower()
}

// power = primary ('^' unary)?  右结合，所以 2^3^2 = 2^(3^2)。
func (p *parser) parsePower() (float64, error) {
	left, err := p.parsePrimary()
	if err != nil {
		return 0, err
	}
	tok, ok := p.peek()
	if !ok || tok.kind != tokCaret {
		return left, nil
	}
	p.next()
	right, err := p.parseUnary()
	if err != nil {
		return 0, err
	}
	return evalPow(left, right)
}

func (p *parser) parsePrimary() (float64, error) {
	tok, ok := p.next()
	if !ok {
		return 0, errors.New("unexpected end of expression")
	}
	switch tok.kind {
	case tokNumber:
		return tok.num, nil
	case tokLParen:
		// 括号内是完整表达式，先算完再交给外层。
		val, err := p.parseExpr()
		if err != nil {
			return 0, err
		}
		closeTok, ok := p.next()
		if !ok || closeTok.kind != tokRParen {
			return 0, errors.New("missing closing parenthesis")
		}
		return val, nil
	default:
		return 0, errors.New("expected number or '('")
	}
}

func evalPow(base, exp float64) (float64, error) {
	if exp < 0 || exp != math.Trunc(exp) {
		return 0, errors.New("exponent must be a non-negative integer")
	}
	result := 1.0
	for i := 0; i < int(exp); i++ {
		result *= base
	}
	return result, nil
}
