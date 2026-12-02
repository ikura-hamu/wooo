package ast

type IntLit struct {
	n int
	Node
}

func (as *AstSource) IntLit(n int) *IntLit {
	return &IntLit{
		n:    n,
		Node: as.nodeData(),
	}
}

func (i *IntLit) Value() int {
	return i.n
}
