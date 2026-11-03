// mission-door-audit checks explicitly assumed doors through canonical offline
// mission inputs. It does not open a server socket or control an emulator.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/bap"
	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/missiondoors"
	"github.com/kallsyms/ad-astra/v2/internal/missionexplore"
)

type rosterEntry struct {
	ID    string `json:"id"`
	Kind  string `json:"kind"`
	Scope string `json:"scope"`
}

type policyResult struct {
	ID    string              `json:"id"`
	Scope string              `json:"scope"`
	Audit missiondoors.Result `json:"audit"`
}

type report struct {
	FormatVersion  int                       `json:"format_version"`
	Scope          string                    `json:"scope"`
	AssumptionTier string                    `json:"assumption_tier"`
	Collection     missionexplore.Collection `json:"collection"`
	Sources        []missiondoors.Source     `json:"sources"`
	Limits         missiondoors.Limits       `json:"limits"`
	Activities     []policyResult            `json:"activities"`
	Coverage       map[string]int            `json:"coverage"`
	Unresolved     []string                  `json:"unresolved"`
}

func main() {
	seedDir := flag.String("seed-dir", "", "collection directory from collect_mission_domain_seeds.py")
	root := flag.String("repo-root", ".", "repository root for source fingerprint validation")
	inventory := flag.String("inventory", "", "fresh mission-dependency-inventory JSON; its original primary roster is extended with current special stories, quest patrol and films")
	contracts := flag.String("contracts", "v2/internal/missiondoors/testdata/strike-doors.json,v2/internal/missiondoors/testdata/story-doors.json", "comma-separated reviewed source contract catalogs")
	geometry := flag.String("geometry", "", "optional comma-separated assumed closed/open partition reports")
	output := flag.String("output", "", "compact JSON report path")
	summary := flag.String("summary", "", "optional Markdown coverage table")
	seeds := flag.Int("max-seeds", 2, "canonical cold passing seeds per primary activity")
	searchStates := flag.Int("search-states", 32, "release search state bound per order candidate, 0 disables")
	searchDispatches := flag.Int("search-dispatches", 4000, "actual replay dispatch bound per order candidate")
	flag.Parse()
	if *seedDir == "" || *output == "" || *inventory == "" {
		fmt.Fprintln(os.Stderr, "-seed-dir, -inventory and -output required")
		os.Exit(2)
	}
	limits := missiondoors.Limits{Seeds: *seeds, SearchStates: *searchStates, SearchDispatches: *searchDispatches}
	var geometryPaths []string
	if *geometry != "" {
		geometryPaths = strings.Split(*geometry, ",")
	}
	if err := run(*root, *seedDir, *inventory, strings.Split(*contracts, ","), geometryPaths, *output, *summary, limits); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(root, seedDir, inventoryPath string, contractPaths, geometryPaths []string, output, summary string, limits missiondoors.Limits) error {
	collection, err := missionexplore.ReadCollection(seedDir)
	if err != nil {
		return err
	}
	if collection.ReturnCode != 0 || collection.Truncated {
		return fmt.Errorf("collection failed or truncated")
	}
	if err := missionexplore.ValidateCollectionSources(root, collection); err != nil {
		return err
	}
	paths := make([]string, len(contractPaths))
	for index, path := range contractPaths {
		paths[index] = filepath.Join(root, path)
	}
	contracts, err := missiondoors.Load(paths...)
	if err != nil {
		return err
	}
	if err := missiondoors.ValidateSources(root, contracts); err != nil {
		return err
	}
	byKind := map[string]missiondoors.Activity{}
	for _, contract := range contracts {
		byKind[contract.Kind] = contract
	}
	data, err := os.ReadFile(inputPath(root, inventoryPath))
	if err != nil {
		return err
	}
	var roster struct {
		Primary []rosterEntry `json:"primary_roster"`
	}
	if err := json.Unmarshal(data, &roster); err != nil {
		return err
	}
	if len(roster.Primary) == 0 {
		return fmt.Errorf("primary inventory has no entries")
	}
	inventory, err := bap.OfflineMissionInventory()
	if err != nil {
		return err
	}
	byID := map[string]bap.OfflineMission{}
	listedKinds := map[string]bool{}
	for _, entry := range roster.Primary {
		listedKinds[entry.Kind] = true
	}
	for _, entry := range inventory {
		byID[entry.ID] = entry
		// The historical primary_roster field describes the original 50.
		// These current registered gameplay and film scopes are part of the
		// requested audit and must not disappear behind that legacy total.
		switch entry.Scope {
		case "special_story", "quest_patrol", "cinematic", "quest_cinematic":
			if !listedKinds[entry.Kind] {
				roster.Primary = append(roster.Primary, rosterEntry{ID: entry.ID, Kind: entry.Kind, Scope: entry.Scope})
				listedKinds[entry.Kind] = true
			}
		}
	}
	result := report{FormatVersion: 1, Scope: "offline assumed-door ordering and bounded release search over actual primary mission scripts; no RPCS3 or full physical proof", AssumptionTier: missiondoors.Assumption, Collection: collection, Limits: limits, Coverage: map[string]int{}, Unresolved: []string{
		"Every primary roster activity is explicitly accounted for; gate discovery and event/geometry extraction remain partial.",
		"Reviewed command mappings track current desired state under an assumed successful endpoint. Actual publication and native motion are not executed.",
		"Source-route claims and closed/open geometry partitions must be read with their occurrence and starting-region assumptions.",
	}}
	var geometryReports []missiondoors.GeometryReport
	for _, path := range geometryPaths {
		geometry, err := missiondoors.LoadGeometry(root, path)
		if err != nil {
			return err
		}
		geometryReports = append(geometryReports, geometry)
		result.Sources = append(result.Sources, missiondoors.Source{Path: path, SHA256: geometry.SHA256, Claim: "Origin-scoped assumed closed/open walk partition; no native route proof"})
	}
	sourcePaths := append(append([]string(nil), contractPaths...), inventoryPath)
	sourcePaths = append(sourcePaths,
		"v2/cmd/mission-door-audit/main.go",
		"v2/internal/missiondoors/contracts.go",
		"v2/internal/missiondoors/tracker.go",
		"v2/internal/missiondoors/audit.go",
		"v2/internal/missiondoors/search.go",
		"v2/internal/missiondoors/geometry.go",
		"v2/internal/missionexplore/corpus.go",
	)
	for _, path := range sourcePaths {
		content, err := os.ReadFile(inputPath(root, path))
		if err != nil {
			return err
		}
		result.Sources = append(result.Sources, missiondoors.Source{Path: path, SHA256: missiondoors.Digest(content), Claim: "Exact audit contract, implementation or canonical primary roster input"})
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	seen := map[string]bool{}
	for _, entry := range roster.Primary {
		if seen[entry.Kind] {
			return fmt.Errorf("duplicate primary mission %s", entry.Kind)
		}
		seen[entry.Kind] = true
		switch entry.Scope {
		case "strike", "main_story", "main_story_tutorial", "special_story", "quest_patrol", "cinematic", "quest_cinematic":
		default:
			return fmt.Errorf("unsupported primary scope %s", entry.Scope)
		}
		policy, exists := byID[entry.ID]
		if !exists || policy.Kind != entry.Kind || policy.Scope != entry.Scope {
			return fmt.Errorf("stale inventory identity for %s; regenerate mission-dependency-inventory", entry.Kind)
		}
		contract, exists := byKind[entry.Kind]
		if !exists {
			contract = missiondoors.Activity{Kind: entry.Kind, ReviewStatus: "unresolved", Limits: []string{"No source door review row supplied"}}
		}
		audit, err := missiondoors.AuditPolicy(ctx, policy.Definition, contract, collection, limits)
		if err != nil {
			return fmt.Errorf("%s: %w", entry.Kind, err)
		}
		if audit.VerifiedBaselines == 0 && adapterOwnedFilm(policy) {
			audit.Status = "adapter-owned-film-without-domain-script-baseline"
			audit.Unresolved = append(audit.Unresolved, "City Arrival's registered canonical VM script is inert and has no command capabilities. Its cinematic retirement, completion and successor belong to the BAP City adapter and require separate adapter controls; this audit supplies no synthetic VM completion.")
			result.Coverage["adapter_owned_films_without_vm_baseline"]++
		}
		for _, geometry := range geometryReports {
			missiondoors.JoinGeometry(&audit, geometry)
		}
		result.Activities = append(result.Activities, policyResult{ID: entry.ID, Scope: entry.Scope, Audit: audit})
		result.Coverage["audited_activities"]++
		switch entry.Scope {
		case "strike":
			result.Coverage["ordinary_strikes"]++
		case "main_story", "main_story_tutorial":
			result.Coverage["main_stories"]++
		case "special_story":
			result.Coverage["special_stories"]++
		case "quest_patrol":
			result.Coverage["quest_patrols"]++
		case "cinematic", "quest_cinematic":
			result.Coverage["films"]++
		}
		if entry.Scope != "cinematic" && entry.Scope != "quest_cinematic" {
			result.Coverage["gameplay_activities"]++
		}
		result.Coverage["source_review_"+contract.ReviewStatus]++
		if audit.VerifiedBaselines > 0 {
			result.Coverage["activities_with_verified_baseline"]++
		}
		if audit.OpenChecks > 0 {
			result.Coverage["activities_with_assumed_open_checks"]++
		}
		if audit.OrderCandidates > 0 {
			result.Coverage["activities_with_order_candidates"]++
		}
		result.Coverage["verified_baselines"] += audit.VerifiedBaselines
		result.Coverage["gate_groups"] += len(audit.Gates)
		result.Coverage["open_before_event_checks"] += audit.OpenChecks
		result.Coverage["unknown_event_checks"] += audit.UnknownChecks
		result.Coverage["order_candidates"] += audit.OrderCandidates
		result.Coverage["gates_without_event_contracts"] += audit.GatesWithoutEventContracts
		result.Coverage["gates_without_exercised_checks"] += audit.GatesWithoutExercisedChecks
		for _, gate := range audit.Gates {
			if len(gate.GeometryCases) > 0 {
				result.Coverage["gates_with_geometry_partition"]++
			} else {
				result.Coverage["gates_without_geometry_partition"]++
			}
			result.Coverage["controller_keys"] += len(gate.ControllerKeys)
			result.Coverage["source_bound_event_contracts"] += gate.EventContracts
			if gate.ResetUnresolved {
				result.Coverage["gates_with_checkpoint_scope_gap"]++
			}
		}
	}
	encoded, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	if err := write(output, append(encoded, '\n')); err != nil {
		return err
	}
	if summary != "" {
		if err := write(summary, []byte(markdown(result))); err != nil {
			return err
		}
	}
	fmt.Printf("%d activities (%d gameplay, %d films), %d verified baselines, %d gate groups, %d assumed-open checks, %d order candidates, %d gates without exercised event checks\n", result.Coverage["audited_activities"], result.Coverage["gameplay_activities"], result.Coverage["films"], result.Coverage["verified_baselines"], result.Coverage["gate_groups"], result.Coverage["open_before_event_checks"], result.Coverage["order_candidates"], result.Coverage["gates_without_exercised_checks"])
	if result.Coverage["activities_with_verified_baseline"]+result.Coverage["adapter_owned_films_without_vm_baseline"] != len(roster.Primary) {
		return fmt.Errorf("some script-owned activities lack a verified original baseline; inspect report")
	}
	return nil
}

func adapterOwnedFilm(policy bap.OfflineMission) bool {
	canonical, ok := game.BuiltinDefinition("city-arrival")
	return ok && policy.Kind == "city-arrival" && policy.Scope == "cinematic" &&
		!policy.Adapter.AuthoredBindings && len(policy.Definition.Commands) == 0 &&
		policy.Definition.Activity == canonical.Activity && policy.Definition.Source == canonical.Source
}

func inputPath(root, path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(root, path)
}

func write(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func markdown(result report) string {
	var text strings.Builder
	fmt.Fprintf(&text, "# Offline assumed-door audit\n\n%d activities are counted (%d gameplay, %d films; gameplay includes %d strikes, %d main stories, %d special stories and %d quest patrol). This is a partial source contract and synthetic replay audit under an explicit progression-barrier assumption, not physical or native acceptance.\n\n", result.Coverage["audited_activities"], result.Coverage["gameplay_activities"], result.Coverage["films"], result.Coverage["ordinary_strikes"], result.Coverage["main_stories"], result.Coverage["special_stories"], result.Coverage["quest_patrols"])
	fmt.Fprintf(&text, "%d gate groups, %d controller keys, %d source-bound event contracts; %d open-before-event checks, %d order candidates, %d unknown event checks. %d gates have no exercised event check.\n\n", result.Coverage["gate_groups"], result.Coverage["controller_keys"], result.Coverage["source_bound_event_contracts"], result.Coverage["open_before_event_checks"], result.Coverage["order_candidates"], result.Coverage["unknown_event_checks"], result.Coverage["gates_without_exercised_checks"])
	fmt.Fprintf(&text, "%d rows have verified original VM baselines; %d inert film row is adapter-owned and explicitly has no VM baseline. Its actual adapter controls are separate evidence.\n\n", result.Coverage["activities_with_verified_baseline"], result.Coverage["adapter_owned_films_without_vm_baseline"])
	text.WriteString("| Activity | Scope | Review | Gates | Open checks | Candidates | Gates without event checks |\n| --- | --- | --- | ---: | ---: | ---: | ---: |\n")
	for _, entry := range result.Activities {
		audit := entry.Audit
		fmt.Fprintf(&text, "| %s | %s | %s | %d | %d | %d | %d |\n", audit.Kind, entry.Scope, audit.ReviewStatus, len(audit.Gates), audit.OpenChecks, audit.OrderCandidates, audit.GatesWithoutExercisedChecks)
	}
	return text.String()
}
