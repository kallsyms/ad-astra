package game

import _ "embed"

//go:embed scripts/queens_ransom.js
var queensRansomSource string

// QueensRansomDefinition reconstructs the tower encounters and nonlethal
// capture. Source registrations are independent of the selected finite policy.
func QueensRansomDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "queens-ransom", Source: AuthoredStrikeScript(queensRansomSource),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"lower", "clear", "lift", "ascend", "chasm", "boss", "capture"}},
			{Type: "encounter.activate", Names: []string{"approach", "lower-clear", "lift", "ascend", "chasm", "upper-clear", "boss-approach", "servitors", "skolas", "capture"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"queens-ransom"}},
			{Type: "strike.quest.credit", Names: []string{"queens-ransom.complete"}},
			{Type: "activity.results", Names: []string{"queens-ransom"}},
		},
	})
}
