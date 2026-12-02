package ast

type SourceFile struct {
	packageClause *PackageClause
	toplevelDecls []*TopLevelDecl
	Node
}

func (s *SourceFile) PackageClause() *PackageClause {
	return s.packageClause
}

func (s *SourceFile) TopLevelDecls() []*TopLevelDecl {
	return s.toplevelDecls
}

func (as *AstSource) SourceFile(packageClause *PackageClause, toplevelDecls []*TopLevelDecl) *SourceFile {
	return &SourceFile{
		packageClause: packageClause,
		toplevelDecls: toplevelDecls,
		Node:          as.nodeData(),
	}
}
