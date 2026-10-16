// mission-dependency-inventory exports registered mission inputs without running
// an emulator, opening a server socket or reading a character database.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/bap"
	"github.com/kallsyms/ad-astra/v2/internal/missionconstraints"
	"github.com/kallsyms/ad-astra/v2/internal/missioninventory"
)

type feasibilityInventory struct {
	ClosedWorld         bool     `json:"closed_world"`
	ModelIDs            []string `json:"constraint_model_ids"`
	ActionCount         int      `json:"action_count"`
	TemplateModelIDs    []string `json:"template_model_ids"`
	TemplateActionCount int      `json:"template_action_count"`
	Unresolved          []string `json:"unresolved"`
}

type inventoryEntry struct {
	Feasibility feasibilityInventory `json:"feasibility"`
	bap.OfflineMission
	Script        missioninventory.ScriptAnalysis `json:"script"`
	ScriptSources []bap.OfflineMissionSource      `json:"script_sources"`
}

type primaryRosterEntry struct {
	ID           string `json:"id"`
	Kind         string `json:"kind"`
	Scope        string `json:"scope"`
	OrdinaryNode int16  `json:"ordinary_node"`
}

type inventory struct {
	GeneratorSources    []bap.OfflineMissionSource                       `json:"generator_sources"`
	PrimaryRoster       []primaryRosterEntry                             `json:"primary_roster"`
	ConstraintCatalog   bap.OfflineMissionSource                         `json:"constraint_catalog"`
	SharedFunctions     map[string][]missioninventory.FunctionDependency `json:"shared_functions"`
	FormatVersion       int                                              `json:"format_version"`
	Evidence            map[string]string                                `json:"evidence_tiers"`
	Coverage            map[string]int                                   `json:"coverage"`
	SharedPrerequisites []string                                         `json:"shared_prerequisites"`
	OmittedDomains      []string                                         `json:"omitted_domains"`
	ExcludedActivities  []string                                         `json:"excluded_activities"`
	Missions            []inventoryEntry                                 `json:"missions"`
}

func main() {
	root := flag.String("repo-root", ".", "repository root containing current script source files")
	output := flag.String("output", "-", "output JSON path, or - for stdout")
	summary := flag.String("summary", "", "optional compact Markdown coverage table path")
	pretty := flag.Bool("pretty", false, "indent JSON for interactive inspection")
	flag.Parse()
	if err := run(*root, *output, *summary, *pretty); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(root, output, summary string, pretty bool) error {
	missions, err := bap.OfflineMissionInventory()
	if err != nil {
		return err
	}
	paths, err := filepath.Glob(filepath.Join(root, "v2/internal/game/scripts/*.js"))
	if err != nil {
		return err
	}
	if len(paths) == 0 {
		return fmt.Errorf("no script sources under %s", root)
	}
	var segments []missioninventory.SourceSegment
	for _, path := range paths {
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		segments = append(segments, missioninventory.SourceSegment{Path: filepath.ToSlash(relative), Content: string(content)})
	}
	models, err := missionconstraints.LoadCatalog()
	if err != nil {
		return err
	}
	if err := missionconstraints.ValidateSources(root, models); err != nil {
		return fmt.Errorf("constraint provenance: %w", err)
	}
	constraintPath := "v2/internal/missionconstraints/testdata/catalog.json"
	constraintBytes, err := os.ReadFile(filepath.Join(root, constraintPath))
	if err != nil {
		return err
	}
	constraintHash := sha256.Sum256(constraintBytes)
	report := inventory{FormatVersion: 1,
		ConstraintCatalog: bap.OfflineMissionSource{Path: constraintPath, SHA256: hex.EncodeToString(constraintHash[:]), Evidence: "reviewed_partial_feasibility_constraints"},
		SharedFunctions:   map[string][]missioninventory.FunctionDependency{},
		Evidence: map[string]string{
			"server_declaration":         "Actual initialized Director registry, computed mission factory, adapter binding resolver and JS AST. Declared eligibility is not native feasibility.",
			"normalized_package_catalog": "Embedded normalized scenario/controller metadata and its declared source hashes; original packages are not re-extracted or independently revalidated here.",
			"unresolved":                 "Computed predicates, source families outside normalized catalogs and native/physical feasibility require additional evidence.",
		}, Coverage: map[string]int{},
		SharedPrerequisites: []string{
			"Inputs require the selected activity/scene, authenticated owned service, settled Current/load and successfully published authority; Ready alone does not grant Started.",
			"Controller observations use current join/scene/observation epoch and authority generation; sparse, duplicate, stale and retired lifetimes are distinct.",
			"F1 consumed quota is independent of personal kill credit. F2 actor death requires the adapter's current-lifetime witness. F35 pickup requires an actual declared producer/report target.",
			"Retries/reconnects/checkpoints preserve earned policy while transient observations and controller authority require fresh admission. Publication intent is separate from whole-write success.",
			"Timer eligibility uses actual scheduler/publication state; script deadline literals alone do not prove safe native timing.",
		}, OmittedDomains: []string{
			"Unregistered installed Director nodes, unsupported difficulty/quest policies and patrol controller missions are excluded rather than promoted from package existence.",
			"Custom/legacy adapter sensor extraction is explicitly unresolved per entry; full catalog provenance and actual JS handlers are retained.",
			"Go projector helper bodies, path-sensitive interprocedural effects, computed JS aliases/loops and expression/pattern VM execution are not solved.",
			"Package dependency closure, inheritance/override completeness and unnormalized source families are not established by compact sensor catalogs.",
			"Account unlock/quest starting-state feasibility, navigation, geometry, enemy visibility/damage, client callbacks and live timing are not validated offline.",
		}, ExcludedActivities: bap.OfflineMissionExcludedActivities(), Missions: []inventoryEntry{},
	}
	generatorPaths := []string{
		"go.mod",
		"v2/cmd/mission-dependency-inventory/main.go",
		"v2/internal/bap/offline_mission_inventory.go",
		"v2/internal/bap/offline_mission_inventory_legacy.go",
		"v2/internal/missioninventory/script.go",
	}
	for _, path := range generatorPaths {
		data, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		report.GeneratorSources = append(report.GeneratorSources, bap.OfflineMissionSource{Path: path, SHA256: hex.EncodeToString(sum[:]), Evidence: "inventory_generator_source"})
	}
	kindScopes := map[string]map[string]bool{}
	for _, mission := range missions {
		analysis, err := missioninventory.Analyze("generated:"+mission.ID, mission.Definition.Source, segments)
		if err != nil {
			return fmt.Errorf("parse %s: %w", mission.ID, err)
		}
		entry := inventoryEntry{OfflineMission: mission, Script: analysis, ScriptSources: []bap.OfflineMissionSource{},
			Feasibility: feasibilityInventory{ClosedWorld: false, ModelIDs: []string{}, TemplateModelIDs: []string{}, Unresolved: []string{"Full travel, actor visibility/damage and client event producibility are not closed-world models."}}}
		for _, model := range models {
			if model.Activity == mission.Kind {
				entry.Feasibility.ModelIDs = append(entry.Feasibility.ModelIDs, model.ID)
				entry.Feasibility.ActionCount += len(model.Actions)
				entry.Feasibility.Unresolved = append(entry.Feasibility.Unresolved, model.Unresolved...)
			}
			if model.Activity == "*" {
				entry.Feasibility.TemplateModelIDs = append(entry.Feasibility.TemplateModelIDs, model.ID)
				entry.Feasibility.TemplateActionCount += len(model.Actions)
			}
		}
		if len(entry.Feasibility.ModelIDs) == 0 {
			entry.Feasibility.Unresolved = append(entry.Feasibility.Unresolved, "No reviewed mission-specific feasibility contract; common lifecycle templates are not per-mission physical evidence.")
		}
		var ownFunctions []missioninventory.FunctionDependency
		for _, function := range entry.Script.Functions {
			path := function.Location.Path
			if strings.HasSuffix(path, "/mission_common.js") || strings.HasSuffix(path, "/authored_strike.js") {
				if _, exists := report.SharedFunctions[path]; !exists {
					report.SharedFunctions[path] = []missioninventory.FunctionDependency{}
				}
				found := false
				for _, existing := range report.SharedFunctions[path] {
					found = found || existing.Name == function.Name && existing.Location.Line == function.Location.Line
				}
				if !found {
					report.SharedFunctions[path] = append(report.SharedFunctions[path], function)
				}
			} else {
				ownFunctions = append(ownFunctions, function)
			}
		}
		entry.Script.Functions = ownFunctions
		for n, source := range entry.Sources {
			data, err := os.ReadFile(filepath.Join(root, source.Path))
			if err != nil {
				return err
			}
			sum := sha256.Sum256(data)
			digest := hex.EncodeToString(sum[:])
			if source.SHA256 != "" && source.SHA256 != digest {
				return fmt.Errorf("source changed since embedding: %s", source.Path)
			}
			entry.Sources[n].SHA256 = digest
		}
		for _, code := range entry.Code {
			if strings.HasPrefix(code.Path, "<") {
				entry.Unresolved = append(entry.Unresolved, "Compiler-generated callback wrapper: "+code.Function+"; use its adapter/factory source to inspect the body.")
				continue
			}
			found := false
			for _, source := range entry.Sources {
				found = found || source.Path == code.Path
			}
			if found {
				continue
			}
			data, err := os.ReadFile(filepath.Join(root, code.Path))
			if err != nil {
				return err
			}
			sum := sha256.Sum256(data)
			entry.Sources = append(entry.Sources, bap.OfflineMissionSource{Path: code.Path, SHA256: hex.EncodeToString(sum[:]), Evidence: "server_declaration"})
		}
		for _, segment := range segments {
			content := strings.TrimSuffix(strings.TrimSpace(segment.Content), ";")
			if content != "" && strings.Contains(mission.Definition.Source, content) {
				sum := sha256.Sum256([]byte(segment.Content))
				entry.ScriptSources = append(entry.ScriptSources, bap.OfflineMissionSource{Path: segment.Path, SHA256: hex.EncodeToString(sum[:]), Evidence: "server_declaration"})
			}
		}
		report.Missions = append(report.Missions, entry)
		report.Coverage[mission.Scope+"_policies"]++
		report.Coverage[mission.Scope+"_selections"] += len(mission.Aliases)
		if kindScopes[mission.Scope] == nil {
			kindScopes[mission.Scope] = map[string]bool{}
		}
		kindScopes[mission.Scope][mission.Kind] = true
		report.Coverage["all_policies"]++
		report.Coverage["all_selections"] += len(mission.Aliases)
		if mission.BindingExtraction == "unresolved_custom_adapter" {
			report.Coverage["custom_or_legacy_binding_gaps"]++
		}
		if mission.BindingExtraction == "typed_custom_bindings_with_reviewed_subset" {
			report.Coverage["custom_binding_subsets"]++
		}
		if len(entry.Feasibility.ModelIDs) > 0 {
			report.Coverage["policies_with_partial_feasibility_contracts"]++
		}
		for _, scene := range mission.Scenes {
			report.Coverage["binding_occurrences"] += len(scene.Bindings)
		}
		report.Coverage["handler_registrations"] += len(analysis.Events)
	}
	// Ordinary baseline nodes are the reviewed roster in strike-rollout-status.md.
	// All supported difficulty/quest aliases remain in the broader inventory.
	ordinaryStrikeNodes := map[string]int16{
		"devils-lair":      299,
		"undying-mind":     303,
		"sunless-cell":     288,
		"summoning-pits":   304,
		"nexus":            306,
		"shield-brothers":  291,
		"dust-palace":      301,
		"echo-chamber":     294,
		"shadow-thief":     305,
		"winters-run":      307,
		"cerberus-vae-iii": 302,
		"will-of-crota":    300,
		"blighted-chalice": 335,
		"fallen-saber":     285,
	}
	for _, entry := range report.Missions {
		for _, alias := range entry.Aliases {
			primary := entry.Scope == "main_story" || entry.Scope == "main_story_tutorial"
			if node, known := ordinaryStrikeNodes[entry.Kind]; known && alias.Node == node {
				primary = true
			}
			if primary {
				report.PrimaryRoster = append(report.PrimaryRoster, primaryRosterEntry{entry.ID, entry.Kind, entry.Scope, alias.Node})
			}
		}
	}
	report.Coverage["primary_ordinary_missions"] = len(report.PrimaryRoster)
	for scope, kinds := range kindScopes {
		report.Coverage[scope+"_kinds"] = len(kinds)
	}
	var writer io.Writer = os.Stdout
	var file *os.File
	if output != "-" {
		file, err = os.Create(output)
		if err != nil {
			return err
		}
		defer file.Close()
		writer = file
	}
	encoder := json.NewEncoder(writer)
	encoder.SetEscapeHTML(false)
	if pretty {
		encoder.SetIndent("", "  ")
	}
	if err := encoder.Encode(report); err != nil {
		return err
	}
	if summary != "" {
		if err := writeSummary(summary, report); err != nil {
			return err
		}
	}
	return nil
}

func writeSummary(path string, report inventory) error {
	var text strings.Builder
	text.WriteString("# Offline mission input/dependency inventory\n\nGenerated by `go run ./v2/cmd/mission-dependency-inventory`. Exact registry and source digests are in `mission-inventory.json`. Counts describe declarations, not client feasibility or full package extraction.\n\n")
	fmt.Fprintf(&text, "The requested primary roster contains **%d missions**: 14 ordinary strikes, 35 campaign replays and the Guardian tutorial. The broader inventory contains **%d script/capability policies and %d exact selections**; variant and supplemental rows do not increase primary coverage. The machine-readable baseline IDs/nodes are in `primary_roster`.\n\n", report.Coverage["primary_ordinary_missions"], report.Coverage["all_policies"], report.Coverage["all_selections"])
	var scopes []string
	for key := range report.Coverage {
		if strings.HasSuffix(key, "_kinds") {
			scopes = append(scopes, strings.TrimSuffix(key, "_kinds"))
		}
	}
	sort.Strings(scopes)
	text.WriteString("| Scope | Kinds | Policies | Exact selections |\n| --- | ---: | ---: | ---: |\n")
	for _, scope := range scopes {
		fmt.Fprintf(&text, "| %s | %d | %d | %d |\n", scope, report.Coverage[scope+"_kinds"], report.Coverage[scope+"_policies"], report.Coverage[scope+"_selections"])
	}
	text.WriteString("\n| Mission/policy | Scope | Nodes | Bound input occurrences | Script handlers | Binding extraction |\n| --- | --- | --- | ---: | ---: | --- |\n")
	for _, entry := range report.Missions {
		var nodes []string
		for _, alias := range entry.Aliases {
			nodes = append(nodes, fmt.Sprint(alias.Node))
		}
		bindings := 0
		for _, scene := range entry.Scenes {
			bindings += len(scene.Bindings)
		}
		status := entry.BindingExtraction
		fmt.Fprintf(&text, "| %s | %s | %s | %d | %d | %s |\n", entry.ID, entry.Scope, strings.Join(nodes, ", "), bindings, len(entry.Script.Events), status)
	}
	text.WriteString("\nAST guards and event field literals are source references and candidate values. Helper calls, computed accesses, schedules, publication effects, source-family omissions and native feasibility remain explicit unknowns. Alias rows retain their own checkpoint/launch differences; equivalent script/capability policies do not establish equivalent gameplay.\n")
	return os.WriteFile(path, []byte(text.String()), 0644)
}
