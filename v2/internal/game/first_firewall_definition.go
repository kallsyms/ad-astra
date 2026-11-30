package game

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
)

//go:embed scripts/first_firewall.js
var firstFirewallSource string

var firstFirewallWaveSuffixes = [][]string{
	{"a0", "a1", "a2", "a3", "a4", "a5", "a6", "a7", "a8"},
	{"b0", "b1", "b2", "b3", "b4", "b5", "b6", "b7"},
	{"c0", "c1", "c2", "c3", "c4", "c10", "c11", "c12", "c13", "c14"},
	{"d0", "d1", "d2", "d3", "d4", "d5", "d6", "d7"},
}

var firstFirewallTakenSuffixes = [][]string{
	{"a1", "a4", "a5", "a6", "a8"},
	{"b1", "b4", "b5"},
	{"c1", "c2", "c3", "c10", "c11", "c12"},
	{"d1", "d3", "d5"},
}

func FirstFirewallTakenKnightNames() []string {
	var names []string
	for _, wave := range firstFirewallTakenSuffixes {
		for _, suffix := range wave {
			names = append(names, "sq_minions_"+suffix)
		}
	}
	return names
}

type FirstFirewallActorCohort struct {
	ID     string   `json:"id"`
	Actors []string `json:"actors"`
}

// Every wave contains two independently proven finite groups because its Hive
// and Taken actors repeat their respective wire identities. A group terminal
// never assigns an indistinguishable kill report to a particular actor.
func FirstFirewallWaveCohorts() [][]FirstFirewallActorCohort {
	taken := FirstFirewallTakenKnightNames()
	waves := FirstFirewallWaveNames()
	cohorts := make([][]FirstFirewallActorCohort, len(waves))
	for index, wave := range waves {
		cohorts[index] = []FirstFirewallActorCohort{
			{ID: fmt.Sprintf("wave-%d-hive", index)},
			{ID: fmt.Sprintf("wave-%d-taken", index)},
		}
		for _, name := range wave {
			kind := 0
			if slices.Contains(taken, name) {
				kind = 1
			}
			cohorts[index][kind].Actors = append(cohorts[index][kind].Actors, name)
		}
	}
	return cohorts
}

// FirstFirewallWaveNames supplies the same installed squad identities to the
// phase policy and wire projection. Placement order encodes the four puzzles.
func FirstFirewallWaveNames() [][]string {
	waves := make([][]string, len(firstFirewallWaveSuffixes))
	for index, suffixes := range firstFirewallWaveSuffixes {
		waves[index] = slices.Clone(suffixes)
		for member := range waves[index] {
			waves[index][member] = "sq_minions_" + waves[index][member]
		}
	}
	return waves
}

// FirstFirewallDefinition follows the installed four Knight formations and
// the retail approach -> survive -> Kandorak sequence. The transceiver award
// belongs to the character's investment transaction, not the encounter script.
func FirstFirewallDefinition() Definition {
	waves, err := json.Marshal(FirstFirewallWaveNames())
	if err != nil {
		panic(err)
	}
	cohorts, err := json.Marshal(FirstFirewallWaveCohorts())
	if err != nil {
		panic(err)
	}
	return AuthoredStrikeDefinition(Definition{
		Activity: "first-firewall", Source: AuthoredStrikeScript("var FirstFirewallWaves = " + string(waves) + ";\nvar FirstFirewallCohorts = " + string(cohorts) + ";\n" + MustLoadScript("first_firewall.js", firstFirewallSource)),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"approach", "console", "defend"}},
			{Type: "encounter.activate", Names: []string{"current", "finished", "music/rasputin", "music/stop", "presentation/lights-restored", "presentation/outro"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"first-firewall"}},
			{Type: "activity.results", Names: []string{"first-firewall"}},
		},
	})
}
