package generator

import (
	"fmt"
	"io"
	"strings"

	"github.com/ikura-hamu/wooo/ast"
	"github.com/ikura-hamu/wooo/ast/visitor"
)

type CodegenVisitor struct {
	indentLevel int
	w           io.Writer
}

func New(w io.Writer) *CodegenVisitor {
	return &CodegenVisitor{
		w: w,
	}
}

func (v *CodegenVisitor) Visit(n ast.Node) (visitor.Visitor, visitor.PostVisit, error) {
	switch n := n.(type) {
	case *ast.SourceFile:
		v.emitf("(module\n")
		return v, func() error {
			v.emitf(")\n")
			return nil
		}, nil
	case *ast.FunctionDecl:
		v.incrementIndent()
		v.emitf("(export %q (func $%s))\n", n.Name().Name(), n.Name().Name())
		v.decrementIndent()

		v.incrementIndent()
		v.emitf("(func $%s ", n.Name().Name())
		if n.Signature().Result() != nil {
			v.emitf("(result i32)\n") // TODO 正しい型
		} else {
			fmt.Println()
		}

		return v, func() error {
			v.emitf(")\n")
			v.decrementIndent()
			return nil
		}, nil
	case *ast.VarDecl:
		v.incrementIndent()
		v.emitf("(local $%s i32)\n", n.VarSpec().IdentifierList().Identifier().Name())
		v.decrementIndent()
		return nil, nil, nil
	case *ast.Expression:
		if binExpr, ok := n.BinExpr(); ok {
			v.incrementIndent()
			if binExpr.BinaryOp().Value() == "+" {
				v.emitf("(i32.add\n")
			}
			if binExpr.BinaryOp().Value() == "-" {
				v.emitf("(i32.sub\n")
			}
			if binExpr.BinaryOp().Value() == "*" {
				v.emitf("(i32.mul\n")
			}
			if binExpr.BinaryOp().Value() == "/" {
				v.emitf("(i32.div_s\n") // TODO: unsigned に対応
			}
		}
		return v, func() error {
			if n.IsBinary() {
				v.emitf(")\n")
				v.decrementIndent()
			}
			return nil
		}, nil
	case *ast.UnaryExpr:
		if unaryWithUnaryOp, ok := n.WithUnaryOp(); ok {
			switch unaryWithUnaryOp.Operator() {
			case "+":
				v.incrementIndent()
				v.emitf("(i32.add\n")

				v.incrementIndent()
				v.emitf("(i32.const 0)\n")
				v.decrementIndent()
			case "-":
				v.incrementIndent()
				v.emitf("(i32.sub\n")

				v.incrementIndent()
				v.emitf("(i32.const 0)\n")
				v.decrementIndent()
			}

			return v, func() error {
				v.emitf(")\n")
				v.decrementIndent()
				return nil
			}, nil
		}
		return v, nil, nil
	case *ast.OperandName:
		// まだローカル変数しかないので仮実装
		v.incrementIndent()
		v.emitf("(local.get $%s)\n", n.OperandName().Name())
		v.decrementIndent()
		return nil, nil, nil
	case *ast.IntLit:
		v.incrementIndent()
		v.emitf("(i32.const %d)\n", n.Value())
		v.decrementIndent()
		return v, nil, nil
	default:
		return v, nil, nil
	}
}

func (v *CodegenVisitor) emitf(format string, args ...any) {
	fmt.Fprint(v.w, strings.Repeat("\t", v.indentLevel))
	fmt.Fprintf(v.w, format, args...)
}

func (v *CodegenVisitor) incrementIndent() {
	v.indentLevel++
}

func (v *CodegenVisitor) decrementIndent() {
	v.indentLevel--
}
