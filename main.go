package main

import (
	"fmt"
	"io"
	"os"

	"github.com/ikura-hamu/wooo/ast/visitor"
	"github.com/ikura-hamu/wooo/debug/dump"
	"github.com/ikura-hamu/wooo/generator"
	"github.com/ikura-hamu/wooo/parser"
	"github.com/ikura-hamu/wooo/tokenizer"
)

func CompileBytes(w io.Writer, fileName string, data []byte, dumpAst bool) error {
	tokens, err := tokenizer.Tokenize(fileName, string(data))
	if err != nil {
		return fmt.Errorf("tokenize: %w", err)
	}

	ast, err := parser.Parse(tokens)
	if err != nil {
		return fmt.Errorf("parse: %w", err)
	}

	if dumpAst {
		dump.Ast(ast)
	}

	v := generator.New(w)
	if err := visitor.Walk(v, ast); err != nil {
		return fmt.Errorf("codegen: %w", err)
	}

	return nil
}

func main() {
	fileName := os.Args[1]
	input, err := os.ReadFile(fileName)
	if err != nil {
		panic(err)
	}

	err = CompileBytes(os.Stdout, fileName, input, true)
	if err != nil {
		panic(err)
	}
}
