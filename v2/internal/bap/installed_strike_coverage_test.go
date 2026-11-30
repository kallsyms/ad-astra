package bap

import (
	"encoding/json"
	"os"
	"sort"
	"strconv"
	"testing"
)

// Every installed alias has an explicit registration. Catalog presence alone
// does not authorize fallback to another activity, scenario or mission policy.
func TestInstalledStrikeRegistrationCoverageMatchesIndependentMatrix(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261008-strike-inventory/activity-matrix.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Rows []struct {
			Node       int16  `json:"node_index"`
			Hash       string `json:"activity_hash"`
			Category   string `json:"activity_type_hash"`
			Identifier string `json:"authored_identifier"`
			Name       string `json:"name"`
			Level      uint8  `json:"manifest_level"`
			Entry      string `json:"descriptor_category_hash"`
		} `json:"rows"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Rows) != 70 || len(installedStrikeActivities) != 70 {
		t.Fatal("independent matrix and installed catalog must both retain all70 entries")
	}
	parseHash := func(value string) uint32 {
		t.Helper()
		hash, err := strconv.ParseUint(value, 16, 32)
		if err != nil {
			t.Fatal(err)
		}
		return uint32(hash)
	}
	var registered []int16
	unregistered := make(map[string][]int16)
	seen := make(map[int16]bool)
	for _, row := range fixture.Rows {
		if seen[row.Node] {
			t.Fatalf("independent matrix repeats node%d", row.Node)
		}
		seen[row.Node] = true
		selection := DirectorSelection{ActivityHash: parseHash(row.Hash), ActivityType: parseHash(row.Category)}
		installed, found := installedStrikeActivities[row.Node]
		if !found || installed.Selection != selection || installed.Identifier != row.Identifier {
			t.Fatalf("node%d installed identity disagrees with independent matrix", row.Node)
		}
		definition, supported := activityDefinitions[selection]
		if !supported {
			unregistered[row.Name] = append(unregistered[row.Name], row.Node)
			continue
		}
		if definition.Adapter == nil || definition.Adapter.Definition == nil || !definition.StoryProtocol ||
			definition.Global.ActivityIndex != row.Node || definition.Global.ActivityIdentifier != row.Identifier ||
			definition.MissionLevel != row.Level || definition.EntryUnknown48 != parseHash(row.Entry) {
			t.Fatalf("registered node%d has no exact supported mission", row.Node)
		}
		registered = append(registered, row.Node)
	}
	sort.Slice(registered, func(i, j int) bool { return registered[i] < registered[j] })
	for _, nodes := range unregistered {
		sort.Slice(nodes, func(i, j int) bool { return nodes[i] < nodes[j] })
	}
	report := struct {
		Installed    int                `json:"installed"`
		Registered   []int16            `json:"registered_nodes"`
		Unregistered map[string][]int16 `json:"unregistered_by_strike"`
	}{len(fixture.Rows), registered, unregistered}
	encoded, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("registration_coverage=%s", encoded)
	if len(registered) != len(fixture.Rows) {
		t.Fatalf("registered %d of %d installed strike aliases", len(registered), len(fixture.Rows))
	}
}
