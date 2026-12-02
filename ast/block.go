package ast

type Block struct {
	statementList *StatementList
	Node
}

func (as *AstSource) Block(statementList *StatementList) *Block {
	return &Block{
		statementList: statementList,
		Node:          as.nodeData(),
	}
}

func (b *Block) StatementList() *StatementList {
	return b.statementList
}

type StatementList struct {
	statements []*Statement
	Node
}

func (as *AstSource) StatementList(statements []*Statement) *StatementList {
	return &StatementList{
		statements: statements,
		Node:       as.nodeData(),
	}
}

func (sl *StatementList) Statements() []*Statement {
	return sl.statements
}
