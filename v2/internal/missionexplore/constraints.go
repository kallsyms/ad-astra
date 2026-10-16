package missionexplore

import (
	"github.com/kallsyms/ad-astra/v2/internal/missionconstraints"
)

// RuntimeFacts labels exact runtime observations. It never turns a delivered
// mission command into a door endpoint, allocated actor, held pickup or native
// admission receipt. Those facts must come from a separate reviewed fixture.
func RuntimeFacts(view View) missionconstraints.State {
	facts := missionconstraints.State{}
	var walk func(string, any)
	walk = func(path string, value any) {
		if object, ok := value.(map[string]any); ok {
			for key, child := range object {
				walk(path+"."+key, child)
			}
			return
		}
		facts[path] = missionconstraints.Fact{Value: value, Tier: missionconstraints.Extracted, Evidence: []string{"runtime:snapshot"}}
	}
	walk("state", view.Snapshot.State)
	for key := range view.Commands {
		facts["command.delivered-history."+key] = missionconstraints.Fact{Value: true, Tier: missionconstraints.Extracted, Evidence: []string{"runtime:command"}}
	}
	return facts
}
