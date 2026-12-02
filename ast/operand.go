package ast

type OperandKind int

const (
	OPERAND_KIND_LITERAL OperandKind = iota + 1
	OPERAND_KIND_OPERAND_NAME
	OPERAND_KIND_EXPRESSION_WITH_PARENTHESES
)

type Operand struct {
	kind        OperandKind
	literal     *Literal
	operandName *OperandName
	expression  *Expression
	Node
}

func (as *AstSource) OperandLiteral(literal *Literal) *Operand {
	return &Operand{
		kind:    OPERAND_KIND_LITERAL,
		literal: literal,
		Node:    as.nodeData(),
	}
}

func (as *AstSource) OperandOperandName(operandName *OperandName) *Operand {
	return &Operand{
		kind:        OPERAND_KIND_OPERAND_NAME,
		operandName: operandName,
		Node:        as.nodeData(),
	}
}

func (as *AstSource) OperandExpression(expression *Expression) *Operand {
	return &Operand{
		kind:       OPERAND_KIND_EXPRESSION_WITH_PARENTHESES,
		expression: expression,
		Node:       as.nodeData(),
	}
}

func (o *Operand) Kind() OperandKind {
	return o.kind
}

func (o *Operand) Literal() (*Literal, bool) {
	if o.kind == OPERAND_KIND_LITERAL {
		return o.literal, true
	}
	return nil, false
}

func (o *Operand) OperandName() (*OperandName, bool) {
	if o.kind == OPERAND_KIND_OPERAND_NAME {
		return o.operandName, true
	}
	return nil, false
}

func (o *Operand) Expression() (*Expression, bool) {
	if o.kind == OPERAND_KIND_EXPRESSION_WITH_PARENTHESES {
		return o.expression, true
	}
	return nil, false
}

type Literal struct {
	basicLit *BasicLit
	Node
}

func (as *AstSource) Literal(basicLit *BasicLit) *Literal {
	return &Literal{
		basicLit: basicLit,
		Node:     as.nodeData(),
	}
}

func (l *Literal) BasicLit() *BasicLit {
	return l.basicLit
}

type BasicLit struct {
	intLit *IntLit
	Node
}

func (as *AstSource) BasicLit(intLit *IntLit) *BasicLit {
	return &BasicLit{
		intLit: intLit,
		Node:   as.nodeData(),
	}
}

func (b *BasicLit) IntLit() *IntLit {
	return b.intLit
}

type OperandName struct {
	operandName *Identifier
	Node
}

func (as *AstSource) OperandName(operandName *Identifier) *OperandName {
	return &OperandName{
		operandName: operandName,
		Node:        as.nodeData(),
	}
}

func (on *OperandName) OperandName() *Identifier {
	return on.operandName
}
