package ast

type ReturnStatement struct {
	expressions *ExpressionList
	Node
}

func (as *AstSource) ReturnStatement(expressions *ExpressionList) *ReturnStatement {
	return &ReturnStatement{
		expressions: expressions,
		Node:        as.nodeData(),
	}
}

func (r *ReturnStatement) Expressions() *ExpressionList {
	return r.expressions
}
