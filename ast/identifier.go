package ast

type Identifier struct {
	name string
	Node
}

func (as *AstSource) Identifier(name string) *Identifier {
	return &Identifier{
		name: name,
		Node: as.nodeData(),
	}
}

func (i *Identifier) Name() string {
	return i.name
}
