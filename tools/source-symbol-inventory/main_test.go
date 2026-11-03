package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestInventoriesGroupedEmbeddedAnonymousAndLocalDeclarations(t *testing.T) {
	const source = `package sample
type Mode uint8
const (
	ModeNone Mode = iota
	ModeSingle
	ModeShifted = 1 << iota
)
type Other struct { Code uint32 }
type Record struct {
	X, Y int8
	Name string
	Nested struct { Enabled bool }
	*Other
}
type Alias = Record
func build() {
	const local = 17
	var rows []struct { Value int }
	_ = rows
}
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "sample/model.go", source, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Defs: make(map[*ast.Ident]types.Object)}
	config := types.Config{}
	if _, err := config.Check("sample", fset, []*ast.File{file}, info); err != nil {
		t.Fatal(err)
	}
	inv := inventory{fset: fset}
	inv.scan(file, info)
	fields := make(map[string]row)
	constants := make(map[string]string)
	ids := make(map[string]bool)
	aliases := 0
	for _, symbol := range inv.rows {
		if ids[symbol.ID] {
			t.Fatalf("duplicate ID for %s", symbol.Name)
		}
		ids[symbol.ID] = true
		switch symbol.Kind {
		case "struct_field":
			fields[symbol.Name] = symbol
		case "constant":
			constants[symbol.Name] = symbol.Value
		case "type_alias":
			aliases++
		}
	}
	for _, name := range []string{"Code", "X", "Y", "Name", "Nested", "Enabled", "*Other", "Value"} {
		if _, ok := fields[name]; !ok {
			t.Errorf("missing field %s", name)
		}
	}
	if len(fields) != 8 || aliases != 1 || !fields["*Other"].Embedded {
		t.Fatalf("unexpected field/alias coverage: fields=%d aliases=%d", len(fields), aliases)
	}
	for name, expected := range map[string]string{"ModeNone": "0", "ModeSingle": "1", "ModeShifted": "4", "local": "17"} {
		if got := constants[name]; got != expected {
			t.Errorf("%s = %q, want %q", name, got, expected)
		}
	}
}
