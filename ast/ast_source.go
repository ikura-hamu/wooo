package ast

type AstSource struct {
	lastNodeID int
}

func NewAstSource() *AstSource {
	return &AstSource{lastNodeID: 0}
}

type nodeData struct {
	nodeID int
	Node
}

func (n *nodeData) ID() int {
	return n.nodeID
}

func (as *AstSource) nodeData() *nodeData {
	as.lastNodeID++
	return &nodeData{nodeID: as.lastNodeID}
}
