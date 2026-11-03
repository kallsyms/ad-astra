// Command source-symbol-inventory inventories declarations without assigning
// gameplay meaning. Run it remotely when the workspace has little free space.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/constant"
	"go/format"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type location struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Column  int    `json:"column"`
	EndLine int    `json:"end_line"`
}

type row struct {
	ID         string   `json:"id"`
	Language   string   `json:"language"`
	Kind       string   `json:"kind"`
	Location   location `json:"location"`
	Package    string   `json:"package"`
	Owner      string   `json:"owner"`
	Name       string   `json:"name"`
	Type       string   `json:"type,omitempty"`
	Expression string   `json:"expression,omitempty"`
	Value      string   `json:"value,omitempty"`
	ValueKind  string   `json:"value_kind,omitempty"`
	Evaluation string   `json:"evaluation,omitempty"`
	Tag        string   `json:"tag,omitempty"`
	Comment    string   `json:"comment,omitempty"`
	Embedded   bool     `json:"embedded,omitempty"`
	Alias      bool     `json:"alias,omitempty"`
	Test       bool     `json:"test"`
	Status     string   `json:"status"`
}

type fileCoverage struct {
	Path       string `json:"path"`
	SHA256     string `json:"sha256"`
	Bytes      int    `json:"bytes"`
	Test       bool   `json:"test"`
	Package    string `json:"package,omitempty"`
	ParseError string `json:"parse_error,omitempty"`
	Symbols    int    `json:"symbols"`
}

type inventory struct {
	fset       *token.FileSet
	root       string
	rows       []row
	coverage   []fileCoverage
	typeErrors map[string][]string
}

func main() {
	root := flag.String("root", ".", "source root")
	filesPath := flag.String("files", "", "JSON array of repo-relative Go file paths")
	out := flag.String("output-dir", "", "new or existing output directory")
	flag.Parse()
	if *filesPath == "" || *out == "" {
		fatal(fmt.Errorf("--files and --output-dir are required"))
	}
	data, err := os.ReadFile(*filesPath)
	if err != nil {
		fatal(err)
	}
	var paths []string
	if err := json.Unmarshal(data, &paths); err != nil {
		fatal(err)
	}
	sort.Strings(paths)
	inv := inventory{fset: token.NewFileSet(), root: *root, typeErrors: map[string][]string{}}
	groups := map[string][]*ast.File{}
	for _, path := range paths {
		content, err := os.ReadFile(filepath.Join(*root, path))
		if err != nil {
			fatal(err)
		}
		hash := sha256.Sum256(content)
		coverage := fileCoverage{Path: path, SHA256: hex.EncodeToString(hash[:]), Bytes: len(content), Test: strings.HasSuffix(path, "_test.go")}
		file, err := parser.ParseFile(inv.fset, path, content, parser.ParseComments|parser.AllErrors)
		if err != nil {
			coverage.ParseError = err.Error()
		}
		if file != nil {
			coverage.Package = file.Name.Name
			// Test and production ASTs are separated so test-only symbols cannot
			// silently supply an otherwise missing production constant.
			key := filepath.Dir(path) + ":" + file.Name.Name
			if coverage.Test {
				key += ":test"
			}
			groups[key] = append(groups[key], file)
		}
		inv.coverage = append(inv.coverage, coverage)
	}
	keys := make([]string, 0, len(groups))
	for key := range groups {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		info := &types.Info{Defs: map[*ast.Ident]types.Object{}}
		conf := types.Config{Importer: importer.Default(), Error: func(err error) {
			if len(inv.typeErrors[key]) < 50 {
				inv.typeErrors[key] = append(inv.typeErrors[key], err.Error())
			}
		}}
		// Type checking is best effort. AST coverage is independent of module
		// import availability, OS build tags, or unresolved imported constants.
		_, _ = conf.Check(key, inv.fset, groups[key], info)
		for _, file := range groups[key] {
			inv.scan(file, info)
		}
	}
	sort.Slice(inv.rows, func(i, j int) bool {
		a, b := inv.rows[i], inv.rows[j]
		if a.Location.File != b.Location.File {
			return a.Location.File < b.Location.File
		}
		if a.Location.Line != b.Location.Line {
			return a.Location.Line < b.Location.Line
		}
		return a.ID < b.ID
	})
	if err := os.MkdirAll(*out, 0755); err != nil {
		fatal(err)
	}
	prod, err := os.Create(filepath.Join(*out, "go-symbols.jsonl"))
	if err != nil {
		fatal(err)
	}
	defer prod.Close()
	test, err := os.Create(filepath.Join(*out, "go-test-symbols.jsonl"))
	if err != nil {
		fatal(err)
	}
	defer test.Close()
	prodEncoder, testEncoder := json.NewEncoder(prod), json.NewEncoder(test)
	counts := map[string]int{}
	for _, r := range inv.rows {
		enc := prodEncoder
		if r.Test {
			enc = testEncoder
		}
		if err := enc.Encode(r); err != nil {
			fatal(err)
		}
		counts[r.Kind]++
		for i := range inv.coverage {
			if inv.coverage[i].Path == r.Location.File {
				inv.coverage[i].Symbols++
				break
			}
		}
	}
	writeJSON(filepath.Join(*out, "go-file-coverage.json"), inv.coverage)
	writeJSON(filepath.Join(*out, "go-typecheck-diagnostics.json"), inv.typeErrors)
	writeJSON(filepath.Join(*out, "go-summary.json"), map[string]any{"files": len(paths), "rows": len(inv.rows), "kinds": counts, "limits": []string{"Go types do not establish wire bit width or gameplay units", "Unresolved constant values are retained with expressions; typecheck diagnostics are explicit", "Every supplied Go file is parsed regardless of build tags", "Test declarations are separate; neither test nor historical passes establish current visual semantics"}})
	fmt.Printf("inventoried %d files and %d declarations\n", len(paths), len(inv.rows))
}

func (inv *inventory) scan(file *ast.File, info *types.Info) {
	var stack []ast.Node
	ast.Inspect(file, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		stack = append(stack, n)
		switch node := n.(type) {
		case *ast.TypeSpec:
			kind := "type_definition"
			if node.Assign.IsValid() {
				kind = "type_alias"
			}
			r := inv.makeRow(file, node, node.Name.Name, kind, owner(stack[:len(stack)-1], inv.fset))
			r.Type = expr(node.Type)
			r.Alias = node.Assign.IsValid()
			r.Comment = comment(node.Doc, node.Comment)
			inv.rows = append(inv.rows, r)
		case *ast.StructType:
			for index, field := range node.Fields.List {
				names := field.Names
				if len(names) == 0 {
					names = []*ast.Ident{{Name: expr(field.Type), NamePos: field.Pos()}}
				}
				for _, name := range names {
					r := inv.makeRow(file, field, name.Name, "struct_field", owner(stack[:len(stack)-1], inv.fset))
					r.Type = expr(field.Type)
					r.Embedded = len(field.Names) == 0
					r.Comment = comment(field.Doc, field.Comment)
					if field.Tag != nil {
						r.Tag = field.Tag.Value
					}
					r.ID = stableID(r, fmt.Sprint(index))
					inv.rows = append(inv.rows, r)
				}
			}
		case *ast.GenDecl:
			if node.Tok != token.CONST {
				break
			}
			var previous []ast.Expr
			var previousType ast.Expr
			for ordinal, spec := range node.Specs {
				value := spec.(*ast.ValueSpec)
				values, typ := value.Values, value.Type
				if len(values) == 0 {
					values, typ = previous, previousType
				} else {
					previous, previousType = values, typ
				}
				for i, name := range value.Names {
					r := inv.makeRow(file, name, name.Name, "constant", owner(stack[:len(stack)-1], inv.fset))
					r.Type = expr(typ)
					r.Comment = comment(value.Doc, value.Comment, node.Doc)
					if i < len(values) {
						r.Expression = expr(values[i])
					}
					r.Evaluation = "unresolved"
					if object, ok := info.Defs[name].(*types.Const); ok && object.Val().Kind() != constant.Unknown {
						r.Type = object.Type().String()
						r.Value = object.Val().ExactString()
						r.ValueKind = object.Val().Kind().String()
						r.Evaluation = "go/types"
					}
					if strings.Contains(r.Expression, "iota") {
						r.Comment = strings.TrimSpace(r.Comment + fmt.Sprintf("\niota ordinal: %d", ordinal))
					}
					inv.rows = append(inv.rows, r)
				}
			}
		}
		return true
	})
}

func (inv *inventory) makeRow(file *ast.File, n ast.Node, name, kind, owner string) row {
	start, end := inv.fset.Position(n.Pos()), inv.fset.Position(n.End())
	r := row{Language: "go", Kind: kind, Location: location{File: filepath.ToSlash(start.Filename), Line: start.Line, Column: start.Column, EndLine: end.Line}, Package: file.Name.Name, Owner: owner, Name: name, Test: strings.HasSuffix(start.Filename, "_test.go"), Status: "unreviewed"}
	r.ID = stableID(r, "")
	return r
}

func owner(stack []ast.Node, fset *token.FileSet) string {
	var parts []string
	for _, n := range stack {
		switch node := n.(type) {
		case *ast.TypeSpec:
			parts = append(parts, node.Name.Name)
		case *ast.FuncDecl:
			name := node.Name.Name
			if node.Recv != nil {
				name = expr(node.Recv.List[0].Type) + "." + name
			}
			parts = append(parts, name)
		case *ast.FuncLit:
			parts = append(parts, fmt.Sprintf("func@%d", fset.Position(node.Pos()).Line))
		case *ast.ValueSpec:
			for _, name := range node.Names {
				parts = append(parts, name.Name)
			}
		case *ast.Field:
			if len(node.Names) > 0 {
				parts = append(parts, node.Names[0].Name)
			}
		case *ast.CompositeLit:
			if node.Type != nil {
				parts = append(parts, fmt.Sprintf("literal@%d", fset.Position(node.Pos()).Line))
			}
		}
	}
	return strings.Join(parts, ".")
}

func stableID(r row, suffix string) string {
	identity := strings.Join([]string{r.Language, r.Location.File, r.Kind, r.Owner, r.Name, fmt.Sprint(r.Location.Line), fmt.Sprint(r.Location.Column), suffix}, "|")
	hash := sha256.Sum256([]byte(identity))
	return "sym_" + hex.EncodeToString(hash[:12])
}

func expr(n ast.Node) string {
	if n == nil {
		return ""
	}
	var b bytes.Buffer
	if err := format.Node(&b, token.NewFileSet(), n); err != nil {
		return "<format-error>"
	}
	return b.String()
}
func comment(groups ...*ast.CommentGroup) string {
	var out []string
	for _, g := range groups {
		if g != nil {
			out = append(out, strings.TrimSpace(g.Text()))
		}
	}
	return strings.Join(out, "\n")
}
func writeJSON(path string, value any) {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		fatal(err)
	}
	if err = os.WriteFile(path, append(data, '\n'), 0644); err != nil {
		fatal(err)
	}
}
func fatal(err error) { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
