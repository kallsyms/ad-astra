package missioninventory

import (
	"slices"
	"testing"
)

func TestAnalyzeParsesSyntaxAndRetainsComputedDependencies(t *testing.T) {
	source := `(function(ctx) {
    // ctx.on("comment-only", function(event) {});
    var text = 'ctx.on("string-only",function(e){})';
    function effect(id) { ctx.emit("encounter.activate", {id:id}); }
    ctx.on("strike.interaction", function(event) {
        if (!ctx.state.ready || event.name !== "scan" || "temple" !== event.scene) return;
        if (ctx.state.pending[event.name]) return;
        ctx.state.ready = true;
        ctx.state.count++;
        delete ctx.state.pending[event.name];
        effect("door-" + event.name);
        ctx.emit("objective.activate", {id:"next"});
    });
    ctx.on(dynamicEvent, callback);
})`
	result, err := Analyze("fixture.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Events) != 1 || result.Events[0].Type != "strike.interaction" {
		t.Fatalf("literal events: %+v", result.Events)
	}
	event := result.Events[0]
	if !slices.Equal(event.NameLiterals, []string{"scan"}) || !slices.Equal(event.FieldLiterals["scene"], []string{"temple"}) {
		t.Fatalf("candidate literals: %+v", event.FieldLiterals)
	}
	if !slices.Contains(event.EventFields, "name") || !slices.Contains(event.Calls, "effect") {
		t.Fatalf("missing field/helper dependencies: %+v", event)
	}
	if slices.Contains(event.StateWrites, "ctx.state.ready || event.name") || !slices.Contains(event.StateWrites, "ctx.state.count") || !slices.Contains(event.StateWrites, "ctx.state.pending[event.name]") {
		t.Fatalf("writes: %v", event.StateWrites)
	}
	if len(event.ComputedAccesses) != 1 || len(event.Commands) != 1 || event.Commands[0].ID != "next" || event.Commands[0].Computed {
		t.Fatalf("computed access/literal emit: %+v", event)
	}
	if len(result.Unresolved) != 2 {
		t.Fatalf("computed registration not exposed: %v", result.Unresolved)
	}
	if len(result.Functions) != 1 || result.Functions[0].Name != "effect" || !result.Functions[0].Commands[0].Computed {
		t.Fatalf("computed helper emit: %+v", result.Functions)
	}
}

func TestAnalyzeDoesNotReportLogicalUnaryReadAsWrite(t *testing.T) {
	result, err := Analyze("read.js", `(function(ctx){ctx.on("ready",function(event){if (!ctx.state.completed || typeof ctx.state.phase === "string") return;});})`, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Events[0].StateWrites) != 0 {
		t.Fatalf("read reported as write: %v", result.Events[0].StateWrites)
	}
}

func TestAnalyzeMapsEmbeddedSourceLocations(t *testing.T) {
	original := "\n(function(ctx) {\n    ctx.on(\"ready\", function(event) { if (event.name === \"door\") return; });\n});\n"
	wrapped := "var common = {};\n" + "(function(ctx) {\n" + "(function(ctx) {\n    ctx.on(\"ready\", function(event) { if (event.name === \"door\") return; });\n})" + "(ctx);\n})"
	result, err := Analyze("generated", wrapped, []SourceSegment{{Path: "scripts/fixture.js", Content: original}})
	if err != nil {
		t.Fatal(err)
	}
	if result.Events[0].Location != (Location{Path: "scripts/fixture.js", Line: 3}) {
		t.Fatalf("wrong mapped location: %+v", result.Events[0].Location)
	}
}

func TestAnalyzeRefusesInvalidJavaScript(t *testing.T) {
	if _, err := Analyze("invalid.js", `ctx.on("event",function( {`, nil); err == nil {
		t.Fatal("invalid JavaScript accepted")
	}
}
