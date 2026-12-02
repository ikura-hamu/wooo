package ast

type IdentifierList struct {
	identifier *Identifier
	Node
}

func (as *AstSource) IdentifierList(identifier *Identifier) *IdentifierList {
	return &IdentifierList{
		identifier: identifier,
		Node:       as.nodeData(),
	}
}

func (il *IdentifierList) Identifier() *Identifier {
	return il.identifier
}

type ExpressionList struct {
	expression *Expression
	Node
}

func (as *AstSource) ExpressionList(expression *Expression) *ExpressionList {
	return &ExpressionList{
		expression: expression,
		Node:       as.nodeData(),
	}
}

func (el *ExpressionList) Expression() *Expression {
	return el.expression
}
