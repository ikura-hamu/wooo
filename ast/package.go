package ast

type PackageClause struct {
	packageName *PackageName
	Node
}

func (as *AstSource) PackageClause(packageName *PackageName) *PackageClause {
	return &PackageClause{
		packageName: packageName,
		Node:        as.nodeData(),
	}
}

func (p *PackageClause) PackageName() *PackageName {
	return p.packageName
}

type PackageName struct {
	identifier *Identifier
	Node
}

func (as *AstSource) PackageName(identifier *Identifier) *PackageName {
	return &PackageName{
		identifier: identifier,
		Node:       as.nodeData(),
	}
}

func (p *PackageName) Identifier() *Identifier {
	return p.identifier
}
