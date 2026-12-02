package visitor

import (
	"fmt"

	"github.com/ikura-hamu/wooo/ast"
)

type PostVisit func() error

type Visitor interface {
	Visit(n ast.Node) (Visitor, PostVisit, error)
}

func Walk(v Visitor, n ast.Node) (err error) {
	if nextV, postVisit, err := v.Visit(n); err != nil {
		return fmt.Errorf("visit: %w", err)
	} else if nextV == nil {
		return nil
	} else {
		v = nextV
		if postVisit != nil {
			defer func() {
				if err == nil {
					if postErr := postVisit(); postErr != nil {
						err = postErr
					}
				}
			}()
		}
	}

	switch n := n.(type) {
	case *ast.SourceFile:
		for _, topLevelDecl := range n.TopLevelDecls() {
			if err := Walk(v, topLevelDecl); err != nil {
				return fmt.Errorf("walk topLevelDecl: %w", err)
			}
		}
	case *ast.Declaration:
		if err := Walk(v, n.VarDecl()); err != nil {
			return fmt.Errorf("walk declaration varDecl: %w", err)
		}
	case *ast.TopLevelDecl:
		err := Walk(v, n.FunctionDecl())
		if err != nil {
			return fmt.Errorf("walk functionDecl: %w", err)
		}
	case *ast.IdentifierList:
		if err := Walk(v, n.Identifier()); err != nil {
			return fmt.Errorf("walk identifierList identifier: %w", err)
		}
	case *ast.VarDecl:
		if err := Walk(v, n.VarSpec()); err != nil {
			return fmt.Errorf("walk varDecl varSpec: %w", err)
		}
	case *ast.VarSpec:
		if err := Walk(v, n.IdentifierList()); err != nil {
			return fmt.Errorf("walk varSpec identifierList: %w", err)
		}
		if err := Walk(v, n.TypeNode()); err != nil {
			return fmt.Errorf("walk varSpec typeNode: %w", err)
		}
	case *ast.FunctionDecl:
		if err := Walk(v, n.Name()); err != nil {
			return fmt.Errorf("walk functionDecl name: %w", err)
		}
		if err := Walk(v, n.Signature()); err != nil {
			return fmt.Errorf("walk functionDecl signature: %w", err)
		}
		if n.Body() != nil {
			if err := Walk(v, n.Body()); err != nil {
				return fmt.Errorf("walk functionDecl body: %w", err)
			}
		}
	case *ast.Signature:
		if err := Walk(v, n.Parameters()); err != nil {
			return fmt.Errorf("walk signature parameters: %w", err)
		}
		if n.Result() != nil {
			if err := Walk(v, n.Result()); err != nil {
				return fmt.Errorf("walk signature result: %w", err)
			}
		}
	case *ast.Parameters:
		break
	case *ast.Result:
		switch n.Kind() {
		case ast.RESULT_PARAMETERS:
			parameters, _ := n.Parameters()
			if err := Walk(v, parameters); err != nil {
				return fmt.Errorf("walk result parameters: %w", err)
			}
		case ast.RESULT_TYPE:
			break
		default:
			return fmt.Errorf("unkown walk result kind: %v", err)
		}
	case *ast.TypeNode:
		if err := Walk(v, n.TypeName()); err != nil {
			return fmt.Errorf("walk typeNode typeName: %w", err)
		}
	case *ast.TypeName:
		if err := Walk(v, n.Identifier()); err != nil {
			return fmt.Errorf("walk typeName identifier: %w", err)
		}
	case *ast.Block:
		if err := Walk(v, n.StatementList()); err != nil {
			return fmt.Errorf("walk block statementList: %w", err)
		}
	case *ast.StatementList:
		for _, statement := range n.Statements() {
			if err := Walk(v, statement); err != nil {
				return fmt.Errorf("walk statementList statement: %w", err)
			}
		}
	case *ast.Statement:
		switch n.Kind() {
		case ast.STATEMENT_DECLARATION:
			decl, _ := n.Declaration()
			if err := Walk(v, decl); err != nil {
				return fmt.Errorf("walk statement declaration: %w", err)
			}
		case ast.STATEMENT_RETURN:
			returnStatement, _ := n.ReturnStatement()
			if err := Walk(v, returnStatement); err != nil {
				return fmt.Errorf("walk statement returnStatement: %w", err)
			}
		default:
			return fmt.Errorf("unknown statement kind: %v", n.Kind())
		}
	case *ast.ReturnStatement:
		if n.Expressions() != nil {
			if err := Walk(v, n.Expressions()); err != nil {
				return fmt.Errorf("walk returnStatement expressions: %w", err)
			}
		}
	case *ast.ExpressionList:
		if err := Walk(v, n.Expression()); err != nil {
			return fmt.Errorf("walk expressionList expression: %w", err)
		}
	case *ast.Expression:
		if !n.IsBinary() {
			u, _ := n.UnaryExpr()
			if err := Walk(v, u); err != nil {
				return fmt.Errorf("walk expression unaryExpr: %w", err)
			}
		} else {
			b, _ := n.BinExpr()
			if err := Walk(v, b.Lhs()); err != nil {
				return fmt.Errorf("walk expression binExpr.lhs: %w", err)
			}
			if b.Rhs() != nil {
				if err := Walk(v, b.Rhs()); err != nil {
					return fmt.Errorf("walk expression binExpr.rhs: %w", err)
				}
			}
		}
	case *ast.UnaryExpr:
		switch n.Kind() {
		case ast.UNARY_EXPR_KIND_PRIMARY:
			p, _ := n.PrimaryExpr()
			if err := Walk(v, p); err != nil {
				return fmt.Errorf("walk unaryExpr primaryExpr: %w", err)
			}
		case ast.UNARY_EXPR_KIND_WITH_UNARY_OP:
			w, _ := n.WithUnaryOp()
			if err := Walk(v, w.UnaryExpr()); err != nil {
				return fmt.Errorf("walk unaryExpr withUnaryOp: %w", err)
			}
		default:
			return fmt.Errorf("unknown unaryExpr kind: %v", n.Kind())
		}
	case *ast.PrimaryExpr:
		if err := Walk(v, n.Operand()); err != nil {
			return fmt.Errorf("walk primaryExpr operand: %w", err)
		}
	case *ast.Operand:
		switch n.Kind() {
		case ast.OPERAND_KIND_LITERAL:
			l, _ := n.Literal()
			if err := Walk(v, l); err != nil {
				return fmt.Errorf("walk operand literal: %w", err)
			}
		case ast.OPERAND_KIND_OPERAND_NAME:
			name, _ := n.OperandName()
			if err := Walk(v, name); err != nil {
				return fmt.Errorf("walk operand operandName: %w", err)
			}
		case ast.OPERAND_KIND_EXPRESSION_WITH_PARENTHESES:
			expr, _ := n.Expression()
			if err := Walk(v, expr); err != nil {
				return fmt.Errorf("walk operand expression: %w", err)
			}
		default:
			return fmt.Errorf("unknown operand kind: %v", n.Kind())
		}
	case *ast.Literal:
		if err := Walk(v, n.BasicLit()); err != nil {
			return fmt.Errorf("walk literal basicLit: %w", err)
		}
	case *ast.BasicLit:
		if err := Walk(v, n.IntLit()); err != nil {
			return fmt.Errorf("walk basicLit intLit: %w", err)
		}
	case *ast.OperandName:
		if err := Walk(v, n.OperandName()); err != nil {
			return fmt.Errorf("walk operandName: %w", err)
		}
	case *ast.IntLit:
		return nil
	case *ast.Identifier:
		return nil
	case *ast.PackageClause:
		if err := Walk(v, n.PackageName()); err != nil {
			return fmt.Errorf("walk packageClause packageName: %w", err)
		}
	case *ast.PackageName:
		if err := Walk(v, n.Identifier()); err != nil {
			return fmt.Errorf("walk packageName identifier: %w", err)
		}
	default:
		return fmt.Errorf("walk: unexpected node type %T", n)
	}

	return nil
}
