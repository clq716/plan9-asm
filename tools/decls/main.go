// Command decls prints the top-level declarations of Go files as JSON.
package main

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
)

type decl struct {
	File, Kind, Text string
	Names, Uses      []string
}

func main() {
	all := []decl{}
	for _, file := range os.Args[1:] {
		src, err := os.ReadFile(file)
		if err != nil {
			panic(err)
		}
		set := token.NewFileSet()
		f, err := parser.ParseFile(set, file, src, parser.SkipObjectResolution)
		if err != nil {
			panic(err)
		}
		text := func(n ast.Node) string { return string(src[set.Position(n.Pos()).Offset:set.Position(n.End()).Offset]) }
		add := func(kind string, node, body ast.Node, names ...string) {
			d := decl{File: file, Kind: kind, Text: text(node), Names: names}
			ast.Inspect(body, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok {
					d.Uses = append(d.Uses, id.Name)
				}
				return true
			})
			all = append(all, d)
		}
		for _, x := range f.Decls {
			switch x := x.(type) {
			case *ast.FuncDecl:
				kind := "func"
				if x.Body == nil {
					kind = "asm"
				} else if x.Recv != nil {
					kind = "method"
				}
				add(kind, x, x, x.Name.Name)
			case *ast.GenDecl:
				if x.Tok == token.IMPORT {
					continue
				}
				names := []string{}
				for _, s := range x.Specs {
					switch s := s.(type) {
					case *ast.TypeSpec:
						names = append(names, s.Name.Name)
					case *ast.ValueSpec:
						for _, n := range s.Names {
							names = append(names, n.Name)
						}
					}
				}
				add(x.Tok.String(), x, x, names...)
			}
		}
	}
	json.NewEncoder(os.Stdout).Encode(all)
}
