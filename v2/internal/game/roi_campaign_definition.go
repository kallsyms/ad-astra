package game

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

// ROICampaignCondition names one adapter-owned witness. Names are logical
// bindings: the BAP adapter separately resolves their installed scene resources.
type ROICampaignCondition struct {
	Type string `json:"type"`
	Name string `json:"name"`
}

type ROICampaignStage struct {
	ID              string                 `json:"id"`
	Scene           string                 `json:"scene"`
	Conditions      []ROICampaignCondition `json:"conditions"`
	Cinematic       string                 `json:"cinematic,omitempty"`
	Actors          []string               `json:"actors,omitempty"`
	Carries         []string               `json:"carries,omitempty"`
	TimeLimitMillis int64                  `json:"timeLimitMillis,omitempty"`
}

//go:embed scripts/roi_campaign.js
var roiCampaignSource string

// ROICampaignDefinition retains ordered, separately earned stage witnesses.
// Scene admission, quota lifetimes, actual interactions and terminal reports
// remain the responsibility of the shared authored adapter.
func ROICampaignDefinition(kind string, stages []ROICampaignStage) Definition {
	if len(stages) == 0 {
		panic("Rise of Iron campaign requires stages")
	}
	names := make([]string, 0, len(stages))
	var cinematics []string
	seen := map[string]bool{}
	for index, stage := range stages {
		if !validName(stage.ID) || !validName(stage.Scene) || seen[stage.ID] || len(stage.Conditions) == 0 {
			panic(fmt.Sprintf("invalid Rise of Iron stage %q", stage.ID))
		}
		if stage.TimeLimitMillis < 0 || stage.TimeLimitMillis > 2147483647 ||
			stage.TimeLimitMillis > 0 && (index == 0 || stage.Cinematic != "" || stages[index-1].Scene != stage.Scene) {
			panic(fmt.Sprintf("invalid Rise of Iron timer for %q", stage.ID))
		}
		seen[stage.ID] = true
		names = append(names, stage.ID)
		if stage.Cinematic != "" {
			cinematics = append(cinematics, stage.Cinematic)
		}
	}
	policy, err := json.Marshal(struct {
		Kind   string             `json:"kind"`
		Stages []ROICampaignStage `json:"stages"`
	}{kind, stages})
	if err != nil {
		panic(err)
	}
	definition := AuthoredStrikeDefinition(Definition{
		Activity: kind,
		Source: AuthoredStrikeScript("var ROICampaignPolicy = " + string(policy) + ";\n" +
			MustLoadScript("roi_campaign.js", roiCampaignSource)),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: names},
			{Type: "encounter.activate", Names: []string{"current", "retry", "finished"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{kind}},
			{Type: "activity.results", Names: []string{kind}},
		},
	})
	if len(cinematics) > 0 {
		definition.Commands = append(definition.Commands, CommandCapability{Type: "cinematic.activate", Names: cinematics})
	}
	return definition
}
