package missiondoors

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type GeometryEvent struct {
	ID                 string   `json:"id"`
	ContractEventID    string   `json:"contract_event_id,omitempty"`
	ScenarioScope      string   `json:"scenario_scope,omitempty"`
	ScenarioAssumption string   `json:"scenario_assumption,omitempty"`
	OriginID           string   `json:"origin_id"`
	TargetID           string   `json:"target_id"`
	SourceKeys         []string `json:"source_keys"`
	Status             string   `json:"geometry_status"`
	RequiresOpen       *bool    `json:"requires_open"`
	NativeRequiresOpen *bool    `json:"native_requires_open"`
	OutsideCropUnknown bool     `json:"outside_crop_route_unknown"`
	Unknowns           []string `json:"unknowns"`
}

type GeometryGate struct {
	ID             string          `json:"id"`
	ControllerKeys []string        `json:"controller_keys"`
	Events         []GeometryEvent `json:"event_contracts"`
	Geometry       *Geometry       `json:"geometry,omitempty"`
	ModelSource    Source          `json:"model_source"`
	ReleaseSources []Source        `json:"release_sources"`
}

type GeometryReport struct {
	Version      int               `json:"version"`
	Activity     string            `json:"activity"`
	Tier         string            `json:"tier"`
	InputSources map[string]Source `json:"input_sources"`
	Gates        []GeometryGate    `json:"gates"`
	Path         string            `json:"path"`
	SHA256       string            `json:"sha256"`
}

func LoadGeometry(root, path string) (GeometryReport, error) {
	var report GeometryReport
	data, err := os.ReadFile(filepath.Join(root, path))
	if err != nil {
		return report, err
	}
	if err := json.Unmarshal(data, &report); err != nil {
		return report, err
	}
	if report.Version != 1 || report.Activity == "" || report.Tier != Assumption {
		return report, fmt.Errorf("%s: unsupported geometry report identity or evidence tier", path)
	}
	if len(report.InputSources) == 0 {
		return report, fmt.Errorf("%s: geometry report lacks input fingerprints", path)
	}
	var sources []Source
	for _, source := range report.InputSources {
		sources = append(sources, source)
	}
	for _, gate := range report.Gates {
		if gate.ModelSource.Path == "" || len(gate.ReleaseSources) == 0 {
			return report, fmt.Errorf("%s: gate %s lacks model/release source receipts", path, gate.ID)
		}
		sources = append(sources, gate.ModelSource)
		sources = append(sources, gate.ReleaseSources...)
	}
	if err := ValidateSources(root, []Activity{{Kind: report.Activity, Sources: sources}}); err != nil {
		return report, err
	}
	report.Path, report.SHA256 = path, Digest(data)
	return report, nil
}

// JoinGeometry attaches every directional case. It deliberately does not turn
// one south-origin requirement into a universal prerequisite for a north-origin
// event, or replace an unresolved campaign ingress with a nearby chosen anchor.
func JoinGeometry(result *Result, report GeometryReport) {
	if result.Kind != report.Activity {
		return
	}
	for gateIndex := range result.Gates {
		gate := &result.Gates[gateIndex]
		for _, geometry := range report.Gates {
			if geometry.ID != gate.ID || !overlaps(geometry.ControllerKeys, gate.ControllerKeys) {
				continue
			}
			gate.GeometryStatus = "closed-open-partition-available;direction-and-origin-scoped"
			gate.GeometryCases = geometry.Events
			for trialIndex := range result.Trials {
				for checkIndex := range result.Trials[trialIndex].Checks {
					check := &result.Trials[trialIndex].Checks[checkIndex]
					if check.GateID != gate.ID {
						continue
					}
					for _, event := range geometry.Events {
						if event.ContractEventID == check.EventRule || overlaps(event.SourceKeys, check.SourceKeys) {
							check.GeometryCases = append(check.GeometryCases, event)
						}
					}
					if len(check.GeometryCases) > 0 {
						check.GeometryStatus = "closed-open-partition-available;read-each-origin-case"
					}
				}
			}
		}
	}
}

func overlaps(left, right []string) bool {
	for _, value := range left {
		if contains(right, value) {
			return true
		}
	}
	return false
}

func partitionSupports(report GeometryReport, kind string, gate Gate, rule EventRule) bool {
	if report.Activity != kind || rule.ScenarioScope == "" || gate.Geometry == nil {
		return false
	}
	for _, candidate := range report.Gates {
		if candidate.ID != gate.ID || !overlaps(candidate.ControllerKeys, gate.ControllerKeys) || candidate.Geometry == nil || *candidate.Geometry != *gate.Geometry {
			continue
		}
		for _, event := range candidate.Events {
			if event.ContractEventID != rule.ID || event.ScenarioScope != rule.ScenarioScope || event.RequiresOpen == nil || !*event.RequiresOpen {
				continue
			}
			allSources := true
			for _, key := range rule.SourceKeys {
				allSources = allSources && contains(event.SourceKeys, key)
			}
			if allSources {
				return true
			}
		}
	}
	return false
}
