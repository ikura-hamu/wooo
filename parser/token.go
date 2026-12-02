package parser

import (
	"fmt"

	"github.com/ikura-hamu/wooo/tokenizer"
)

func (p *parser) consumeToken() *tokenizer.Token {
	token := p.currentToken()
	p.cursor++
	return token
}

func (p *parser) currentToken() *tokenizer.Token {
	return p.tokens[p.cursor]
}

func (p *parser) currentTokens(n int) []*tokenizer.Token {
	return p.tokens[p.cursor : p.cursor+n]
}

func (p *parser) isPunctuation(op string) bool {
	return p.currentToken().Kind() == tokenizer.TK_PUNCTUATION && p.currentToken().Value() == op
}

func (p *parser) isCurrentTokenKind(kind tokenizer.TokenKind) bool {
	return p.currentToken().Kind() == kind
}

func (p *parser) expectPunctuation(op string) error {
	if p.currentToken().Kind() != tokenizer.TK_PUNCTUATION || p.currentToken().Value() != op {
		return fmt.Errorf("expected %q, got %q at cursor %d", op, p.currentToken().Value(), p.cursor)
	}
	p.cursor++
	return nil
}

func (p *parser) expectCurrentToken(kind tokenizer.TokenKind) error {
	if p.currentToken().Kind() != kind {
		return fmt.Errorf("expected token of kind %v at position %d", kind, p.cursor)
	}
	p.cursor++
	return nil
}
