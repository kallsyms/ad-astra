// Command mission-state-explore performs synthetic, offline-only policy replay.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/bap"
	"github.com/kallsyms/ad-astra/v2/internal/missionconstraints"
	"github.com/kallsyms/ad-astra/v2/internal/missionexplore"
)

func main() {
	seedDirectory := flag.String("seed-dir", "", "collection directory from collect_mission_domain_seeds.py")
	output := flag.String("output", "", "compact JSON result path")
	repoRoot := flag.String("repo-root", ".", "repository root for evidence fingerprint review")
	seeds := flag.Int("max-seeds", 2, "canonical cold seeds per policy")
	dispatches := flag.Int("max-dispatches", 4000, "event dispatch budget per policy")
	flag.Parse()
	if *seedDirectory == "" || *output == "" {
		fmt.Fprintln(os.Stderr, "-seed-dir and -output required")
		os.Exit(2)
	}
	if err := run(*seedDirectory, *output, *repoRoot, missionexplore.CorpusLimits{Seeds: *seeds, Dispatches: *dispatches, Reorders: 3}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(seedDirectory, output, repoRoot string, limits missionexplore.CorpusLimits) error {
	collection, err := missionexplore.ReadCollection(seedDirectory)
	if err != nil {
		return err
	}
	if collection.ReturnCode != 0 || collection.Truncated {
		return fmt.Errorf("collection failed or truncated; do not label it passing")
	}
	if err := missionexplore.ValidateCollectionSources(repoRoot, collection); err != nil {
		return err
	}
	models, err := missionconstraints.LoadCatalog()
	if err != nil {
		return err
	}
	if err = missionconstraints.ValidateSources(repoRoot, models); err != nil {
		return err
	}
	inventory, err := bap.OfflineMissionInventory()
	if err != nil {
		return err
	}
	type row struct {
		ID                string                      `json:"id"`
		Kind              string                      `json:"kind"`
		Scope             string                      `json:"scope"`
		Selections        int                         `json:"director_selections"`
		ConstraintActions int                         `json:"reviewed_constraint_actions"`
		Feasibility       string                      `json:"client_feasibility"`
		Result            missionexplore.CorpusResult `json:"exploration"`
	}
	report := struct {
		FormatVersion                 int                         `json:"format_version"`
		Scope                         string                      `json:"scope"`
		Collection                    missionexplore.Collection   `json:"collection"`
		Limits                        missionexplore.CorpusLimits `json:"limits"`
		Policies                      []row                       `json:"policies"`
		PoliciesWithSeeds             int                         `json:"policies_with_seeds"`
		PoliciesWithVerifiedBaselines int                         `json:"policies_with_verified_baselines"`
		DomainCompletions             int                         `json:"policies_with_synthetic_completion"`
		Dispatches                    int                         `json:"dispatches"`
		Failures                      int                         `json:"policies_requiring_mismatch_review"`
		DiagnosticErrorPolicies       int                         `json:"policies_with_unexpected_perturbation_errors"`
	}{FormatVersion: 1, Scope: "offline synthetic mission-domain replay and local perturbation; no RPCS3, client feasibility or exhaustive deadlock acceptance", Collection: collection, Limits: limits}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	for _, entry := range inventory {
		result, err := missionexplore.ExploreCorpus(ctx, entry.ID, entry.Definition, collection, limits)
		if err != nil {
			return fmt.Errorf("%s: %w", entry.ID, err)
		}
		constraintActions := 0
		for _, model := range models {
			if model.Activity == entry.Kind || model.Activity == entry.Definition.Activity {
				constraintActions += len(model.Actions)
			}
		}
		report.Policies = append(report.Policies, row{
			ID: entry.ID, Kind: entry.Kind, Scope: entry.Scope, Selections: len(entry.Aliases),
			ConstraintActions: constraintActions,
			Feasibility:       "unknown outside separately reviewed finite constraint cones", Result: result,
		})
		if len(result.Trials) > 0 {
			report.PoliciesWithSeeds++
		}
		if result.VerifiedBaselines > 0 {
			report.PoliciesWithVerifiedBaselines++
		}
		if result.DiagnosticErrorTrials > 0 {
			report.DiagnosticErrorPolicies++
		}
		if result.CompletionReached {
			report.DomainCompletions++
		}
		report.Dispatches += result.Dispatches
		if len(result.Failures) > 0 {
			report.Failures++
		}
	}
	encoded, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(output), 0755); err != nil {
		return err
	}
	if err = os.WriteFile(output, append(encoded, '\n'), 0644); err != nil {
		return err
	}
	fmt.Printf("%d policies, %d with verified baselines, %d baseline synthetic completions, %d dispatches, %d baseline/property mismatches, %d policies with diagnostic errors\n", len(report.Policies), report.PoliciesWithVerifiedBaselines, report.DomainCompletions, report.Dispatches, report.Failures, report.DiagnosticErrorPolicies)
	if report.Failures > 0 {
		return fmt.Errorf("mission-domain regression or fixture mismatch detected; review compact report")
	}
	return nil
}
