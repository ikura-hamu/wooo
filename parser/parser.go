package parser

import (
	"fmt"
	"strconv"

	"github.com/ikura-hamu/wooo/ast"
	"github.com/ikura-hamu/wooo/tokenizer"
)

type parser struct {
	tokens    []*tokenizer.Token
	cursor    int
	astSource *ast.AstSource
}

func Parse(tokens []*tokenizer.Token) (*ast.SourceFile, error) {
	p := &parser{
		tokens:    tokens,
		cursor:    0,
		astSource: ast.NewAstSource(),
	}
	return p.sourceFile()
}

func (p *parser) sourceFile() (*ast.SourceFile, error) {
	packageClause, err := p.packageClause()
	if err != nil {
		return nil, fmt.Errorf("packageClause: %w", err)
	}

	if err := p.expectPunctuation(";"); err != nil {
		return nil, fmt.Errorf("expect ';': %w", err)
	}

	toplevelDecls := make([]*ast.TopLevelDecl, 0)
	for p.currentToken().Kind() != tokenizer.TK_EOF {
		decl, err := p.topLevelDecl()
		if err != nil {
			return nil, fmt.Errorf("topLevelDecl: %w", err)
		}
		toplevelDecls = append(toplevelDecls, decl)

		if err := p.expectPunctuation(";"); err != nil {
			return nil, fmt.Errorf("expect ';': %w", err)
		}
	}

	return p.astSource.SourceFile(packageClause, toplevelDecls), nil
}

func (p *parser) declaration() (*ast.Declaration, error) {
	if err := p.expectCurrentToken(tokenizer.TK_VAR); err != nil {
		return nil, fmt.Errorf("expected var token: %w", err)
	}

	varDecl, err := p.varDecl()
	if err != nil {
		return nil, fmt.Errorf("varDecl: %w", err)
	}
	return p.astSource.Declaration(varDecl), nil
}

func (p *parser) topLevelDecl() (*ast.TopLevelDecl, error) {
	if p.currentToken().Kind() == tokenizer.TK_FUNC {
		funcDeclNode, err := p.functionDecl()
		if err != nil {
			return nil, fmt.Errorf("functionDecl: %w", err)
		}
		return p.astSource.TopLevelDecl(funcDeclNode), nil
	}

	return nil, fmt.Errorf("unexpected token")
}

func (p *parser) identifierList() (*ast.IdentifierList, error) {
	identifier, err := p.identifier()
	if err != nil {
		return nil, fmt.Errorf("expected identifier: %w", err)
	}

	return p.astSource.IdentifierList(identifier), nil
}

func (p *parser) varDecl() (*ast.VarDecl, error) {
	varSpec, err := p.varSpec()
	if err != nil {
		return nil, fmt.Errorf("expected var spec: %w", err)
	}
	return p.astSource.VarDecl(varSpec), nil
}

func (p *parser) varSpec() (*ast.VarSpec, error) {
	identifierList, err := p.identifierList()
	if err != nil {
		return nil, fmt.Errorf("expected identifier list: %w", err)
	}

	typeNode, err := p.typeNode()
	if err != nil {
		return nil, fmt.Errorf("expected type node: %w", err)
	}

	return p.astSource.VarSpec(identifierList, typeNode), nil
}

func (p *parser) functionDecl() (*ast.FunctionDecl, error) {
	if p.currentToken().Kind() != tokenizer.TK_FUNC {
		return nil, fmt.Errorf("expected function declaration")
	}
	p.cursor++

	name, err := p.identifier()
	if err != nil {
		return nil, fmt.Errorf("expected ident: %w", err)
	}

	signature, err := p.signature()
	if err != nil {
		return nil, fmt.Errorf("expected signature: %w", err)
	}

	if ok := p.isPunctuation("{"); !ok {
		return p.astSource.FunctionDecl(name, signature, nil), nil
	}

	block, err := p.block()
	if err != nil {
		return nil, err
	}

	return p.astSource.FunctionDecl(name, signature, block), nil
}

func (p *parser) signature() (*ast.Signature, error) {
	parameters, err := p.parameters()
	if err != nil {
		return nil, fmt.Errorf("parameters: %w", err)
	}

	var result *ast.Result
	if p.isPunctuation("(") || p.isCurrentTokenKind(tokenizer.TK_IDENT) {
		result, err = p.result()
		if err != nil {
			return nil, fmt.Errorf("result: %w", err)
		}
	}

	return p.astSource.Signature(parameters, result), nil
}

func (p *parser) parameters() (*ast.Parameters, error) {
	p.cursor += 2
	return p.astSource.Parameters(), nil
}

func (p *parser) result() (*ast.Result, error) {
	if p.isPunctuation("(") {
		parameters, err := p.parameters()
		if err != nil {
			return nil, fmt.Errorf("parameters: %w", err)
		}
		return p.astSource.ResultParameters(parameters), nil
	}

	typ, err := p.typeNode()
	if err != nil {
		return nil, fmt.Errorf("typeNode: %w", err)
	}
	return p.astSource.ResultType(typ), nil
}

func (p *parser) typeNode() (*ast.TypeNode, error) {
	typeName, err := p.typeName()
	if err != nil {
		return nil, fmt.Errorf("expected type name: %w", err)
	}
	return p.astSource.TypeNode(typeName), nil
}

func (p *parser) typeName() (*ast.TypeName, error) {
	identifier, err := p.identifier()
	if err != nil {
		return nil, fmt.Errorf("expected identifier: %w", err)
	}
	return p.astSource.TypeName(identifier), nil
}

func (p *parser) block() (*ast.Block, error) {
	if err := p.expectPunctuation("{"); err != nil {
		return nil, fmt.Errorf("expected '{': %w", err)
	}

	statementList, err := p.statementList()
	if err != nil {
		return nil, fmt.Errorf("statementList: %w", err)
	}

	if err := p.expectPunctuation("}"); err != nil {
		return nil, fmt.Errorf("expected '}': %w", err)
	}

	return p.astSource.Block(statementList), nil
}

func (p *parser) statementList() (*ast.StatementList, error) {
	statements := make([]*ast.Statement, 0)
	for !p.isPunctuation("}") {
		statement, err := p.statement()
		if err != nil {
			return nil, fmt.Errorf("statement: %w", err)
		}
		if err := p.expectPunctuation(";"); err != nil {
			return nil, fmt.Errorf("expected ';': %w", err)
		}
		statements = append(statements, statement)
	}

	return p.astSource.StatementList(statements), nil
}

func (p *parser) statement() (*ast.Statement, error) {
	if p.currentToken().Kind() == tokenizer.TK_VAR {
		declaration, err := p.declaration()
		if err != nil {
			return nil, fmt.Errorf("declaration: %w", err)
		}
		return p.astSource.StatementDeclaration(declaration), nil
	}

	if p.currentToken().Kind() == tokenizer.TK_RETURN {
		returnStatement, err := p.returnStatement()
		if err != nil {
			return nil, fmt.Errorf("returnStatement: %w", err)
		}
		return p.astSource.StatementReturn(returnStatement), nil
	}

	return nil, fmt.Errorf("unknown statement")
}

func (p *parser) returnStatement() (*ast.ReturnStatement, error) {
	if err := p.expectCurrentToken(tokenizer.TK_RETURN); err != nil {
		return nil, fmt.Errorf("`return` expected: %w", err)
	}

	if p.isPunctuation(";") {
		return p.astSource.ReturnStatement(nil), nil
	}

	expressions, err := p.expressionList()
	if err != nil {
		return nil, fmt.Errorf("expressionList: %w", err)
	}

	return p.astSource.ReturnStatement(expressions), nil
}

func (p *parser) expressionList() (*ast.ExpressionList, error) {
	exp, err := p.expression()
	if err != nil {
		return nil, fmt.Errorf("expression: %w", err)
	}
	return p.astSource.ExpressionList(exp), nil
}

func (p *parser) expression() (*ast.Expression, error) {
	lhs, err := p.unaryExpr()
	if err != nil {
		return nil, fmt.Errorf("unary expr: %w", err)
	}

	e := p.astSource.ExpressionUnary(lhs)

	for p.isBinOperator() {
		binaryOp := p.consumeToken()

		rhs, err := p.unaryExpr()
		if err != nil {
			return nil, fmt.Errorf("unary expr: %w", err)
		}

		if !e.IsBinary() {
			e = p.astSource.ExpressionBinary(
				p.astSource.ExpressionUnary(lhs),
				binaryOp,
				p.astSource.ExpressionUnary(rhs),
			)
		} else {
			newBinOpStrength := binOpStrength[binaryOp.Value()]
			eBinExpr, _ := e.BinExpr()
			eBinOpStrength := binOpStrength[eBinExpr.BinaryOp().Value()]

			if eBinOpStrength >= newBinOpStrength {
				e = p.astSource.ExpressionBinary(
					p.astSource.ExpressionBinary(eBinExpr.Lhs(), eBinExpr.BinaryOp(), eBinExpr.Rhs()),
					binaryOp,
					p.astSource.ExpressionUnary(rhs),
				)
			} else {
				e = p.astSource.ExpressionBinary(
					eBinExpr.Lhs(),
					eBinExpr.BinaryOp(),
					p.astSource.ExpressionBinary(eBinExpr.Rhs(), binaryOp, p.astSource.ExpressionUnary(rhs)),
				)
			}
		}
	}

	return e, nil
}

var binOpStrength map[string]int = map[string]int{
	"+": 4,
	"-": 4,
	"*": 5,
	"/": 5,
}

func (p *parser) isBinOperator() bool {
	if !p.isCurrentTokenKind(tokenizer.TK_OPERATOR) {
		return false
	}
	v := p.currentToken().Value()

	switch v {
	case "+", "-", "*", "/":
		return true
	default:
		return false
	}
}

func (p *parser) isUnaryOperator() bool {
	if !p.isCurrentTokenKind(tokenizer.TK_OPERATOR) {
		return false
	}
	v := p.currentToken().Value()

	switch v {
	case "+", "-":
		return true
	default:
		return false
	}
}

func (p *parser) unaryExpr() (*ast.UnaryExpr, error) {
	if p.isUnaryOperator() {
		op := p.consumeToken()
		operand, err := p.unaryExpr()
		if err != nil {
			return nil, fmt.Errorf("unary expr: %w", err)
		}

		return p.astSource.UnaryExprWithUnaryOp(
			op.Value(), operand,
		), nil
	}

	primaryExpr, err := p.primaryExpr()
	if err != nil {
		return nil, fmt.Errorf("primaryExpr: %w", err)
	}
	return p.astSource.UnaryExprPrimary(
		primaryExpr,
	), nil
}

func (p *parser) primaryExpr() (*ast.PrimaryExpr, error) {
	operand, err := p.operand()
	if err != nil {
		return nil, fmt.Errorf("operand: %w", err)
	}
	return p.astSource.PrimaryExpr(operand), nil
}

func (p *parser) operand() (*ast.Operand, error) {
	if p.currentToken().Kind() == tokenizer.TK_PUNCTUATION && p.currentToken().Value() == "(" {
		if err := p.expectPunctuation("("); err != nil {
			return nil, fmt.Errorf("expect punctuation: %w", err)
		}

		expr, err := p.expression()
		if err != nil {
			return nil, fmt.Errorf("exprettion: %w", err)
		}

		if err := p.expectPunctuation(")"); err != nil {
			return nil, fmt.Errorf("expect punctuation: %w", err)
		}

		return p.astSource.OperandExpression(expr), nil
	}

	tokens2 := p.currentTokens(2)
	if tokens2[0].Kind() != tokenizer.TK_IDENT || tokens2[1].Value() == "{" {
		// まだ composite literal には対応していないが、{ で区別できるのでする。
		literal, err := p.literal()
		if err != nil {
			return nil, fmt.Errorf("literal: %w", err)
		}
		return p.astSource.OperandLiteral(literal), nil
	}

	operandName, err := p.operandName()
	if err != nil {
		return nil, fmt.Errorf("operand name: %w", err)
	}
	return p.astSource.OperandOperandName(operandName), nil
}

func (p *parser) literal() (*ast.Literal, error) {
	bl, err := p.basicLit()
	if err != nil {
		return nil, fmt.Errorf("basicLit: %w", err)
	}
	return p.astSource.Literal(bl), nil
}

func (p *parser) basicLit() (*ast.BasicLit, error) {
	intL, err := p.intLit()
	if err != nil {
		return nil, fmt.Errorf("intLit: %w", err)
	}
	return p.astSource.BasicLit(intL), nil
}

func (p *parser) operandName() (*ast.OperandName, error) {
	identifier, err := p.identifier()
	if err != nil {
		return nil, fmt.Errorf("expected identifier: %w", err)
	}
	return p.astSource.OperandName(identifier), nil
}

func (p *parser) intLit() (*ast.IntLit, error) {
	n, err := strconv.Atoi(p.currentToken().Value())
	if err != nil {
		return nil, fmt.Errorf("parse int: %w", err)
	}
	p.cursor++
	return p.astSource.IntLit(n), nil
}

func (p *parser) identifier() (*ast.Identifier, error) {
	if ok := p.isCurrentTokenKind(tokenizer.TK_IDENT); !ok {
		return nil, fmt.Errorf("expected identifier, got %v", p.currentToken().Kind())
	}
	name := p.currentToken().Value()
	p.cursor++
	return p.astSource.Identifier(name), nil
}

func (p *parser) packageClause() (*ast.PackageClause, error) {
	if err := p.expectCurrentToken(tokenizer.TK_PACKAGE); err != nil {
		return nil, fmt.Errorf("expected \"package\": %w", err)
	}
	packageName, err := p.packageName()
	if err != nil {
		return nil, fmt.Errorf("expected package name: %w", err)
	}
	return p.astSource.PackageClause(packageName), nil
}

func (p *parser) packageName() (*ast.PackageName, error) {
	identifier, err := p.identifier()
	if err != nil {
		return nil, fmt.Errorf("expected identifier: %w", err)
	}
	return p.astSource.PackageName(identifier), nil
}
