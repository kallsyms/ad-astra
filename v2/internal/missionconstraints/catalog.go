package missionconstraints

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

//go:embed testdata/catalog.json
var catalogJSON []byte

type Catalog struct {
	FormatVersion int     `json:"format_version"`
	Models        []Model `json:"models"`
}

func LoadCatalog() ([]Model, error) {
	catalog, err := Load(catalogJSON)
	return catalog.Models, err
}

func Load(data []byte) (Catalog, error) {
	var catalog Catalog
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	decoder.UseNumber()
	if err := decoder.Decode(&catalog); err != nil {
		return catalog, err
	}
	if catalog.FormatVersion != 1 {
		return catalog, fmt.Errorf("unsupported constraint catalog version %d", catalog.FormatVersion)
	}
	seenModels, seenActions := map[string]bool{}, map[string]bool{}
	for _, model := range catalog.Models {
		if model.ID == "" || model.Activity == "" || seenModels[model.ID] {
			return catalog, fmt.Errorf("invalid or repeated constraint model %q", model.ID)
		}
		seenModels[model.ID] = true
		for _, action := range model.Actions {
			if action.ID == "" || action.Kind == "" || seenActions[action.ID] {
				return catalog, fmt.Errorf("invalid or repeated constraint action %q", action.ID)
			}
			seenActions[action.ID] = true
			for _, requirement := range action.Requires {
				if requirement.Fact == "" || requirement.Why == "" {
					return catalog, fmt.Errorf("action %s has an unnamed prerequisite", action.ID)
				}
				switch requirement.Predicate {
				case "equals", "positive", "at-least":
				case "same":
					if requirement.Other == "" {
						return catalog, fmt.Errorf("action %s has an unnamed comparison", action.ID)
					}
				default:
					return catalog, fmt.Errorf("action %s has unknown predicate %q", action.ID, requirement.Predicate)
				}
			}
			for _, evidence := range action.Evidence {
				if !validEvidence(evidence) {
					return catalog, fmt.Errorf("action %s has incomplete evidence %q", action.ID, evidence.Path)
				}
			}
		}
	}
	return catalog, nil
}

func validEvidence(evidence Evidence) bool {
	digest, err := hex.DecodeString(evidence.SHA256)
	if err != nil || len(digest) != sha256.Size || evidence.Path == "" || evidence.Claim == "" {
		return false
	}
	return evidence.Tier == Extracted || evidence.Tier == Proven || evidence.Tier == Reconstruction || evidence.Tier == Unknown
}

// ValidateSources resolves and rehashes existing compact source/capture fixtures.
// Call before treating this catalog as reviewed evidence in a CLI/report.
func ValidateSources(repoRoot string, models []Model) error {
	seen := map[string]string{}
	for _, model := range models {
		for _, action := range model.Actions {
			for _, evidence := range action.Evidence {
				if !validEvidence(evidence) {
					return fmt.Errorf("invalid evidence %q", evidence.Path)
				}
				path := filepath.Clean(evidence.Path)
				if filepath.IsAbs(path) || path == ".." || strings.HasPrefix(path, ".."+string(filepath.Separator)) {
					return fmt.Errorf("evidence path escapes repository: %q", evidence.Path)
				}
				if prior, ok := seen[path]; ok {
					if prior != evidence.SHA256 {
						return fmt.Errorf("inconsistent evidence hashes for %s", path)
					}
					continue
				}
				data, err := os.ReadFile(filepath.Join(repoRoot, path))
				if err != nil {
					return fmt.Errorf("read reviewed evidence %s: %w", path, err)
				}
				if fmt.Sprintf("%x", sha256.Sum256(data)) != evidence.SHA256 {
					return fmt.Errorf("reviewed evidence changed: %s", path)
				}
				seen[path] = evidence.SHA256
			}
		}
	}
	return nil
}

// QualifyState refuses references outside the model's reviewed evidence set.
// Only actual runtime snapshots/commands may use the two special runtime
// witnesses, and only for state./command. facts. Physical access/ACK facts must
// name reviewed external evidence. It does not invent facts from those sources.
func (m Model) QualifyState(state State) State {
	known := map[string]map[string]bool{}
	for _, action := range m.Actions {
		for _, evidence := range action.Evidence {
			if known[evidence.Path] == nil {
				known[evidence.Path] = map[string]bool{}
			}
			if qualified(evidence.Tier) {
				for _, fact := range evidence.Supports {
					known[evidence.Path][fact] = true
				}
			}
		}
	}
	result := make(State, len(state))
	for key, fact := range state {
		valid := len(fact.Evidence) > 0
		for _, reference := range fact.Evidence {
			runtimeSnapshot := reference == "runtime:snapshot" && strings.HasPrefix(key, "state.")
			runtimeCommand := reference == "runtime:command" && strings.HasPrefix(key, "command.")
			if !known[reference][key] && !runtimeSnapshot && !runtimeCommand {
				valid = false
			}
		}
		if !valid {
			fact.Tier = Unknown
		}
		result[key] = fact
	}
	return result
}
