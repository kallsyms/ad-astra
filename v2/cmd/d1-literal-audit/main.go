// Command d1-literal-audit inventories numeric Go literals for review. It does
// not guess protocol semantics or mechanically replace offsets with fake enums.
package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	root := flag.String("root", ".", "repository root")
	output := flag.String("output", "-", "CSV output, or - for stdout")
	flag.Parse()
	out := os.Stdout
	if *output != "-" {
		var err error
		out, err = os.Create(*output)
		must(err)
		defer out.Close()
	}
	w := csv.NewWriter(out)
	defer w.Flush()
	must(w.Write([]string{"file", "line", "scope", "literal", "classification"}))
	for _, dir := range []string{"cmd", "internal", "v2"} {
		err := filepath.WalkDir(filepath.Join(*root, dir), func(path string, d fs.DirEntry, err error) error {
			if os.IsNotExist(err) {
				return nil
			}
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			set := token.NewFileSet()
			f, err := parser.ParseFile(set, path, nil, parser.ParseComments)
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(*root, path)
			if err != nil {
				return err
			}
			generated := ast.IsGenerated(f) || strings.Contains(filepath.Base(path), "_generated") || strings.HasSuffix(path, "_captured.go")
			for _, decl := range f.Decls {
				scope, classification := "package data", "review"
				switch d := decl.(type) {
				case *ast.FuncDecl:
					scope = d.Name.Name
				case *ast.GenDecl:
					if d.Tok == token.CONST {
						classification = "named constant"
					}
				}
				if generated {
					classification = "generated catalog or capture fixture"
				}
				ast.Inspect(decl, func(n ast.Node) bool {
					literal, ok := n.(*ast.BasicLit)
					if !ok || (literal.Kind != token.INT && literal.Kind != token.FLOAT) {
						return true
					}
					kind := classification
					if kind == "review" && (literal.Value == "0" || literal.Value == "1") {
						kind = "zero/one: inspect context"
					}
					must(w.Write([]string{filepath.ToSlash(rel), fmt.Sprint(set.Position(literal.Pos()).Line), scope, literal.Value, kind}))
					return true
				})
			}
			return nil
		})
		must(err)
	}
	w.Flush()
	must(w.Error())
}
func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
