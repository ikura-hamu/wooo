package ast

type VarDecl struct {
	varSpec *VarSpec
	Node
}

func (as *AstSource) VarDecl(varSpec *VarSpec) *VarDecl {
	return &VarDecl{
		varSpec: varSpec,
		Node:    as.nodeData(),
	}
}

func (v *VarDecl) VarSpec() *VarSpec {
	return v.varSpec
}

type VarSpec struct {
	identifierList *IdentifierList
	typeNode       *TypeNode
	Node
}

func (as *AstSource) VarSpec(identifierList *IdentifierList, typeNode *TypeNode) *VarSpec {
	return &VarSpec{
		identifierList: identifierList,
		typeNode:       typeNode,
		Node:           as.nodeData(),
	}
}

func (v *VarSpec) IdentifierList() *IdentifierList {
	return v.identifierList
}

func (v *VarSpec) TypeNode() *TypeNode {
	return v.typeNode
}
