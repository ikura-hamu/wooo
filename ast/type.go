package ast

type TypeNode struct {
	typeName *TypeName
	Node
}

func (as *AstSource) TypeNode(typeName *TypeName) *TypeNode {
	return &TypeNode{
		typeName: typeName,
		Node:     as.nodeData(),
	}
}

func (t *TypeNode) TypeName() *TypeName {
	return t.typeName
}

type TypeName struct {
	identifier *Identifier
	Node
}

func (as *AstSource) TypeName(identifier *Identifier) *TypeName {
	return &TypeName{
		identifier: identifier,
		Node:       as.nodeData(),
	}
}

func (t *TypeName) Identifier() *Identifier {
	return t.identifier
}
