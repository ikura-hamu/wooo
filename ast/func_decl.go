package ast

type FunctionDecl struct {
	name      *Identifier
	signature *Signature
	body      *Block
	Node
}

func (as *AstSource) FunctionDecl(name *Identifier, signature *Signature, body *Block) *FunctionDecl {
	return &FunctionDecl{
		name:      name,
		signature: signature,
		body:      body,
		Node:      as.nodeData(),
	}
}

func (fd *FunctionDecl) Name() *Identifier {
	return fd.name
}

func (fd *FunctionDecl) Signature() *Signature {
	return fd.signature
}

func (fd *FunctionDecl) Body() *Block {
	return fd.body
}
