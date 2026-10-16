// Package missioninventory describes syntactic mission inputs and dependencies.
// It does not solve JavaScript predicates or prove that a native client can
// produce a declared event. Parsing uses the same Goja grammar as mission VMs.
package missioninventory

import (
	"fmt"
	"reflect"
	"slices"
	"sort"
	"strings"

	"github.com/dop251/goja/ast"
	"github.com/dop251/goja/parser"
	"github.com/dop251/goja/token"
)

type Location struct {
	Path string `json:"path"`
	Line int    `json:"line"`
}

type SourceSegment struct{ Path, Content string }

type ScriptAnalysis struct {
	Events     []EventDependency    `json:"events"`
	Functions  []FunctionDependency `json:"functions"`
	Unresolved []string             `json:"unresolved"`
}

type FunctionDependency struct {
	Name             string              `json:"name"`
	Location         Location            `json:"location"`
	Predicates       []string            `json:"predicates,omitempty"`
	Calls            []string            `json:"calls,omitempty"`
	StateWrites      []string            `json:"state_writes,omitempty"`
	Commands         []CommandDependency `json:"commands,omitempty"`
	ComputedAccesses []string            `json:"computed_accesses,omitempty"`
}

type EventDependency struct {
	Type     string `json:"type"`
	Category string `json:"category"`
	FunctionDependency
	EventFields   []string            `json:"event_fields,omitempty"`
	NameLiterals  []string            `json:"name_literals,omitempty"`
	IDLiterals    []string            `json:"id_literals,omitempty"`
	FieldLiterals map[string][]string `json:"field_literals,omitempty"`
}

type CommandDependency struct {
	Type     string   `json:"type"`
	ID       string   `json:"id"`
	Location Location `json:"location"`
	Computed bool     `json:"computed"`
}

type analysisContext struct {
	source   string
	name     string
	segments []SourceSegment
}

// Analyze indexes literal ctx.on registrations, helper function declarations,
// syntactic predicates, field accesses, calls, state writes and emit arguments.
// Names passed through arrays/helpers remain computed rather than guessed.
func Analyze(name, source string, segments []SourceSegment) (ScriptAnalysis, error) {
	program, err := parser.ParseFile(nil, name, source, 0)
	if err != nil {
		return ScriptAnalysis{}, err
	}
	ctx := analysisContext{source, name, segments}
	result := ScriptAnalysis{Events: []EventDependency{}, Functions: []FunctionDependency{},
		Unresolved: []string{"Syntactic indexing only: predicates are not evaluated, call graph dispatch/aliasing is not solved, and computed names/loops are not exhaustively expanded."}}
	walk(program, func(node ast.Node) {
		switch node := node.(type) {
		case *ast.CallExpression:
			if ctx.fragment(node.Callee) != "ctx.on" {
				return
			}
			if len(node.ArgumentList) != 2 {
				result.Unresolved = append(result.Unresolved, "Nonstandard ctx.on at "+ctx.locationString(node))
				return
			}
			literal, literalOK := node.ArgumentList[0].(*ast.StringLiteral)
			fn, fnOK := node.ArgumentList[1].(*ast.FunctionLiteral)
			if !literalOK || !fnOK {
				result.Unresolved = append(result.Unresolved, "Computed event registration at "+ctx.locationString(node))
				return
			}
			kind := literal.Value.String()
			dependency := EventDependency{Type: kind, Category: eventCategory(kind), FunctionDependency: ctx.describe("handler:"+kind, fn)}
			parameter := "event"
			if fn.ParameterList != nil && len(fn.ParameterList.List) > 0 {
				if id, ok := fn.ParameterList.List[0].Target.(*ast.Identifier); ok {
					parameter = id.Name.String()
				}
			}
			fields, literals := ctx.eventFields(fn.Body, parameter)
			dependency.EventFields, dependency.FieldLiterals = fields, literals
			dependency.NameLiterals, dependency.IDLiterals = literals["name"], literals["id"]
			result.Events = append(result.Events, dependency)
		case *ast.FunctionLiteral:
			if node.Name != nil {
				result.Functions = append(result.Functions, ctx.describe(node.Name.Name.String(), node))
			}
		case *ast.PropertyKeyed:
			if fn, ok := node.Value.(*ast.FunctionLiteral); ok {
				result.Functions = append(result.Functions, ctx.describe(ctx.fragment(node.Key), fn))
			}
		}
	})
	sort.SliceStable(result.Events, func(i, j int) bool {
		if result.Events[i].Type != result.Events[j].Type {
			return result.Events[i].Type < result.Events[j].Type
		}
		return result.Events[i].Location.Line < result.Events[j].Location.Line
	})
	sort.SliceStable(result.Functions, func(i, j int) bool {
		if result.Functions[i].Name != result.Functions[j].Name {
			return result.Functions[i].Name < result.Functions[j].Name
		}
		return result.Functions[i].Location.Line < result.Functions[j].Location.Line
	})
	return result, nil
}

func (ctx analysisContext) describe(name string, fn *ast.FunctionLiteral) FunctionDependency {
	result := FunctionDependency{Name: name, Location: ctx.location(fn)}
	walk(fn.Body, func(node ast.Node) {
		switch node := node.(type) {
		case *ast.IfStatement:
			result.Predicates = append(result.Predicates, ctx.fragment(node.Test))
		case *ast.ConditionalExpression:
			result.Predicates = append(result.Predicates, ctx.fragment(node.Test))
		case *ast.CallExpression:
			callee := ctx.fragment(node.Callee)
			result.Calls = append(result.Calls, callee)
			if callee == "ctx.emit" {
				result.Commands = append(result.Commands, ctx.command(node))
			}
		case *ast.AssignExpression:
			left := ctx.fragment(node.Left)
			if strings.HasPrefix(left, "ctx.state.") || strings.HasPrefix(left, "ctx.state[") || strings.HasPrefix(left, "state.") || strings.HasPrefix(left, "state[") {
				result.StateWrites = append(result.StateWrites, left)
			}
		case *ast.UnaryExpression:
			operand := ctx.fragment(node.Operand)
			writes := node.Operator == token.INCREMENT || node.Operator == token.DECREMENT || node.Operator == token.DELETE
			if writes && (strings.HasPrefix(operand, "ctx.state.") || strings.HasPrefix(operand, "state.")) {
				result.StateWrites = append(result.StateWrites, operand)
			}
		case *ast.BracketExpression:
			if _, ok := node.Member.(*ast.StringLiteral); !ok {
				if _, ok := node.Member.(*ast.NumberLiteral); !ok {
					result.ComputedAccesses = append(result.ComputedAccesses, ctx.fragment(node))
				}
			}
		}
	})
	result.Predicates = unique(result.Predicates)
	result.Calls = unique(result.Calls)
	result.StateWrites = unique(result.StateWrites)
	result.ComputedAccesses = unique(result.ComputedAccesses)
	return result
}

func (ctx analysisContext) command(call *ast.CallExpression) CommandDependency {
	result := CommandDependency{Location: ctx.location(call), Computed: true}
	if len(call.ArgumentList) != 2 {
		return result
	}
	if literal, ok := call.ArgumentList[0].(*ast.StringLiteral); ok {
		result.Type = literal.Value.String()
	}
	if payload, ok := call.ArgumentList[1].(*ast.ObjectLiteral); ok {
		for _, property := range payload.Value {
			if property, ok := property.(*ast.PropertyKeyed); ok && strings.Trim(ctx.fragment(property.Key), "\"'") == "id" {
				if literal, ok := property.Value.(*ast.StringLiteral); ok {
					result.ID = literal.Value.String()
				} else {
					result.ID = ctx.fragment(property.Value)
				}
			}
		}
	}
	result.Computed = result.Type == "" || result.ID == ""
	if payload, ok := call.ArgumentList[1].(*ast.ObjectLiteral); ok {
		for _, property := range payload.Value {
			if property, ok := property.(*ast.PropertyKeyed); ok && strings.Trim(ctx.fragment(property.Key), "\"'") == "id" {
				_, literal := property.Value.(*ast.StringLiteral)
				result.Computed = result.Computed || !literal
			}
		}
	}
	return result
}

func (ctx analysisContext) eventFields(root ast.Node, parameter string) ([]string, map[string][]string) {
	var fields []string
	literals := map[string][]string{}
	prefix := parameter + "."
	walk(root, func(node ast.Node) {
		if dot, ok := node.(*ast.DotExpression); ok {
			text := ctx.fragment(dot)
			if strings.HasPrefix(text, prefix) {
				fields = append(fields, strings.TrimPrefix(text, prefix))
			}
		}
		if binary, ok := node.(*ast.BinaryExpression); ok && binary.Comparison {
			// Both operand orders are retained. Operator is included in the
			// separate predicate; literals are candidates, never allowed values.
			for _, pair := range [][2]ast.Expression{{binary.Left, binary.Right}, {binary.Right, binary.Left}} {
				text := ctx.fragment(pair[0])
				if strings.HasPrefix(text, prefix) {
					if literal, ok := pair[1].(*ast.StringLiteral); ok {
						field := strings.TrimPrefix(text, prefix)
						literals[field] = append(literals[field], literal.Value.String())
					}
				}
			}
		}
	})
	for key, values := range literals {
		literals[key] = unique(values)
	}
	return unique(fields), literals
}

func (ctx analysisContext) fragment(node ast.Node) string {
	if node == nil {
		return ""
	}
	start, end := int(node.Idx0())-1, int(node.Idx1())-1
	if start < 0 || end < start || end > len(ctx.source) {
		return "<unresolved-source-span>"
	}
	return strings.Join(strings.Fields(ctx.source[start:end]), " ")
}

func (ctx analysisContext) location(node ast.Node) Location {
	offset := int(node.Idx0()) - 1
	if offset < 0 || offset > len(ctx.source) {
		return Location{ctx.name, 0}
	}
	for _, segment := range ctx.segments {
		content := strings.TrimSuffix(strings.TrimSpace(segment.Content), ";")
		start := strings.Index(ctx.source, content)
		if start >= 0 && offset >= start && offset < start+len(content) {
			leading := len(segment.Content) - len(strings.TrimLeft(segment.Content, " \t\r\n"))
			return Location{segment.Path, 1 + strings.Count(segment.Content[:leading], "\n") + strings.Count(content[:offset-start], "\n")}
		}
	}
	return Location{ctx.name, 1 + strings.Count(ctx.source[:offset], "\n")}
}
func (ctx analysisContext) locationString(node ast.Node) string {
	loc := ctx.location(node)
	return fmt.Sprintf("%s:%d", loc.Path, loc.Line)
}

func eventCategory(kind string) string {
	switch {
	case strings.Contains(kind, "interaction"), strings.Contains(kind, "pickup"), strings.Contains(kind, "carry"):
		return "interaction_or_pickup"
	case strings.Contains(kind, "actor"), strings.Contains(kind, "destroy"), strings.Contains(kind, "combat"):
		return "actor_or_combat"
	case strings.Contains(kind, "timer"), strings.Contains(kind, "deadline"), strings.Contains(kind, "countdown"), strings.Contains(kind, ".elapsed"):
		return "timer"
	case strings.Contains(kind, "wipe"), strings.Contains(kind, "checkpoint"), strings.Contains(kind, "retry"), strings.Contains(kind, "respawn"):
		return "wipe_or_checkpoint"
	case strings.Contains(kind, "ready"), strings.Contains(kind, "created"), strings.Contains(kind, "restart"), strings.Contains(kind, "retired"), strings.Contains(kind, "scene"), strings.Contains(kind, "reconnect"), strings.Contains(kind, "leave"), strings.Contains(kind, "disconnect"):
		return "lifecycle_or_admission"
	default:
		return "sensor_or_other"
	}
}
func unique(values []string) []string { sort.Strings(values); return slices.Compact(values) }

// Goja AST nodes have no visitor. Traverse exported syntax fields, avoiding
// declaration indexes that reference syntax already present in the body and
// File's parser metadata. Pointer identity prevents repeated nodes.
func walk(root ast.Node, visit func(ast.Node)) {
	seen := map[uintptr]bool{}
	var walkValue func(reflect.Value)
	walkValue = func(value reflect.Value) {
		if !value.IsValid() {
			return
		}
		if value.Kind() == reflect.Interface {
			if !value.IsNil() {
				walkValue(value.Elem())
			}
			return
		}
		if value.Kind() == reflect.Pointer {
			if value.IsNil() || seen[value.Pointer()] {
				return
			}
			seen[value.Pointer()] = true
			if value.CanInterface() {
				if node, ok := value.Interface().(ast.Node); ok {
					visit(node)
				}
			}
			walkValue(value.Elem())
			return
		}
		switch value.Kind() {
		case reflect.Struct:
			for n := 0; n < value.NumField(); n++ {
				field := value.Type().Field(n)
				if field.PkgPath != "" || field.Name == "File" || field.Name == "DeclarationList" {
					continue
				}
				walkValue(value.Field(n))
			}
		case reflect.Slice, reflect.Array:
			for n := 0; n < value.Len(); n++ {
				walkValue(value.Index(n))
			}
		}
	}
	walkValue(reflect.ValueOf(root))
}
