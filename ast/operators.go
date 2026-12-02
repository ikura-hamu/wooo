package ast

import "github.com/ikura-hamu/wooo/tokenizer"

type Expression struct {
	isBinary  bool
	unaryExpr *UnaryExpr
	binExpr   *BinExpr
	Node
}

func (as *AstSource) ExpressionUnary(unaryExpr *UnaryExpr) *Expression {
	return &Expression{
		isBinary:  false,
		unaryExpr: unaryExpr,
		Node:      as.nodeData(),
	}
}

func (as *AstSource) ExpressionBinary(lhs *Expression, binaryOp *tokenizer.Token, rhs *Expression) *Expression {
	return &Expression{
		isBinary: true,
		binExpr:  &BinExpr{lhs: lhs, binaryOp: binaryOp, rhs: rhs},
		Node:     as.nodeData(),
	}
}

func (e *Expression) IsBinary() bool {
	return e.isBinary
}

func (e *Expression) UnaryExpr() (*UnaryExpr, bool) {
	if !e.isBinary {
		return e.unaryExpr, true
	}
	return nil, false
}

func (e *Expression) BinExpr() (*BinExpr, bool) {
	if e.isBinary {
		return e.binExpr, true
	}
	return nil, false
}

type BinExpr struct {
	lhs      *Expression
	binaryOp *tokenizer.Token
	rhs      *Expression
}

func (b *BinExpr) Lhs() *Expression {
	return b.lhs
}

func (b *BinExpr) BinaryOp() *tokenizer.Token {
	return b.binaryOp
}

func (b *BinExpr) Rhs() *Expression {
	return b.rhs
}

type UnaryExprKind int

const (
	UNARY_EXPR_KIND_PRIMARY UnaryExprKind = iota
	UNARY_EXPR_KIND_WITH_UNARY_OP
)

type UnaryExpr struct {
	kind        UnaryExprKind
	primaryExpr *PrimaryExpr
	withUnaryOp *UnaryExprWithUnaryOp
	Node
}

func (as *AstSource) UnaryExprPrimary(primaryExpr *PrimaryExpr) *UnaryExpr {
	return &UnaryExpr{
		kind:        UNARY_EXPR_KIND_PRIMARY,
		primaryExpr: primaryExpr,
		Node:        as.nodeData(),
	}
}

func (as *AstSource) UnaryExprWithUnaryOp(operator string, unaryExpr *UnaryExpr) *UnaryExpr {
	return &UnaryExpr{
		kind: UNARY_EXPR_KIND_WITH_UNARY_OP,
		withUnaryOp: &UnaryExprWithUnaryOp{
			operator:  operator,
			unaryExpr: unaryExpr,
		},
		Node: as.nodeData(),
	}
}

func (u *UnaryExpr) Kind() UnaryExprKind {
	return u.kind
}

func (u *UnaryExpr) PrimaryExpr() (*PrimaryExpr, bool) {
	if u.kind == UNARY_EXPR_KIND_PRIMARY {
		return u.primaryExpr, true
	}
	return nil, false
}

func (u *UnaryExpr) WithUnaryOp() (*UnaryExprWithUnaryOp, bool) {
	if u.kind == UNARY_EXPR_KIND_WITH_UNARY_OP {
		return u.withUnaryOp, true
	}
	return nil, false
}

type UnaryExprWithUnaryOp struct {
	operator  string
	unaryExpr *UnaryExpr
}

func (u *UnaryExprWithUnaryOp) Operator() string {
	return u.operator
}

func (u *UnaryExprWithUnaryOp) UnaryExpr() *UnaryExpr {
	return u.unaryExpr
}
