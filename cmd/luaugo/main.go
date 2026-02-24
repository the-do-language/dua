package main

import (
	"fmt"
	"os"

	"dua/internal/luau"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: luaugo '<source>'")
		os.Exit(1)
	}
	lex := luau.NewLexer(os.Args[1])
	toks, err := lex.Tokenize()
	if err != nil {
		panic(err)
	}
	parser := luau.NewParser(toks)
	stmts, err := parser.Parse()
	if err != nil {
		panic(err)
	}
	chunk, err := luau.Compile(stmts)
	if err != nil {
		panic(err)
	}
	output, err := luau.Run(chunk)
	if err != nil {
		panic(err)
	}
	fmt.Print(output)
}
