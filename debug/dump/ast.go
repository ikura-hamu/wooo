package dump

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ikura-hamu/wooo/ast"
	"github.com/ikura-hamu/wooo/ast/visitor"
)

func Ast(ast ast.Node) { // nolint:unused
	d := &dumper{w: os.Stderr}
	err := visitor.Walk(d, ast)
	if err != nil {
		panic(err)
	}
}

type dumper struct { // nolint:unused
	w           io.Writer
	indentLevel int
}

func (d *dumper) Visit(n ast.Node) (visitor.Visitor, visitor.PostVisit, error) { // nolint:unused
	_, err := fmt.Fprintf(d.w, strings.Repeat(". ", d.indentLevel)+"%d %T: %+v\n", n.ID(), n, n)
	if err != nil {
		return nil, nil, fmt.Errorf("fprintf: %w", err)
	}
	d.indentLevel++

	return d, func() error {
		d.indentLevel--
		return nil
	}, nil
}
