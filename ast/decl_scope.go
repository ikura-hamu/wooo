package ast

type Declaration struct {
	varDecl *VarDecl
	Node
}

func (as *AstSource) Declaration(varDecl *VarDecl) *Declaration {
	return &Declaration{
		varDecl: varDecl,
		Node:    as.nodeData(),
	}
}

func (d *Declaration) VarDecl() *VarDecl {
	return d.varDecl
}

type TopLevelDecl struct {
	functionDecl *FunctionDecl
	Node
}

func (as *AstSource) TopLevelDecl(functionDecl *FunctionDecl) *TopLevelDecl {
	return &TopLevelDecl{
		functionDecl: functionDecl,
		Node:         as.nodeData(),
	}
}

func (tld *TopLevelDecl) FunctionDecl() *FunctionDecl {
	return tld.functionDecl
}
