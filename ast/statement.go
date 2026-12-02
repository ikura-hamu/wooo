package ast

type StatementKind int

const (
	STATEMENT_DECLARATION StatementKind = iota + 1
	STATEMENT_RETURN
)

type Statement struct {
	statementKind   StatementKind
	declaration     *Declaration
	returnStatement *ReturnStatement
	Node
}

func (as *AstSource) StatementDeclaration(declaration *Declaration) *Statement {
	return &Statement{
		statementKind: STATEMENT_DECLARATION,
		declaration:   declaration,
		Node:          as.nodeData(),
	}
}

func (as *AstSource) StatementReturn(returnStatement *ReturnStatement) *Statement {
	return &Statement{
		statementKind:   STATEMENT_RETURN,
		returnStatement: returnStatement,
		Node:            as.nodeData(),
	}
}

func (s *Statement) Kind() StatementKind {
	return s.statementKind
}

func (s *Statement) Declaration() (*Declaration, bool) {
	if s.declaration == nil {
		return nil, false
	}
	return s.declaration, true
}

func (s *Statement) ReturnStatement() (*ReturnStatement, bool) {
	if s.returnStatement == nil {
		return nil, false
	}
	return s.returnStatement, true
}
