package ast

type PrimaryExpr struct {
	operand *Operand
	Node
}

func (as *AstSource) PrimaryExpr(operand *Operand) *PrimaryExpr {
	return &PrimaryExpr{
		operand: operand,
		Node:    as.nodeData(),
	}
}

func (p *PrimaryExpr) Operand() *Operand {
	return p.operand
}
