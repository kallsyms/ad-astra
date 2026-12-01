package investment

import (
	_ "embed"
	"sync"
)

// An objective event binding names a factual server event, not quest display
// text. Level and equipment conditions are rechecked against persisted state.
// Delivery events require their original immutable receipt/context identity.
type QuestObjectiveEventBinding struct {
	RawKind        uint16               `json:"rawKind"`
	ObjectiveHash  uint32               `json:"objectiveHash"`
	EventKind      string               `json:"eventKind"`
	Threshold      int32                `json:"threshold,omitempty"`
	ActivityKind   string               `json:"activityKind,omitempty"`
	ActivityHash   uint32               `json:"activityHash,omitempty"`
	ItemHash       uint32               `json:"itemHash,omitempty"`
	PriorStepHash  uint32               `json:"priorStepHash,omitempty"`
	VendorIndex    int                  `json:"vendorIndex,omitempty"`
	SubclassHash   uint32               `json:"subclassHash,omitempty"`
	VendorBindings []QuestVendorBinding `json:"vendorBindings,omitempty"`
	Sources        []string             `json:"sources,omitempty"`
}

//go:embed quest_objective_events.json.gz
var questObjectiveEventsGzip []byte

var loadQuestObjectiveEventBindings = sync.OnceValue(func() []QuestObjectiveEventBinding {
	catalog := decodeEmbeddedGzipJSON[struct {
		Version  int                          `json:"version"`
		Bindings []QuestObjectiveEventBinding `json:"bindings"`
	}](questObjectiveEventsGzip)
	if catalog.Version != 1 {
		panic("unsupported quest objective event catalog")
	}
	for _, binding := range catalog.Bindings {
		definition, ok := QuestByRawKind(binding.RawKind)
		found := false
		for _, objective := range definition.Objectives {
			if objective.Hash == binding.ObjectiveHash {
				found = true
			}
		}
		if !ok || !found {
			panic("quest event binding has no owned objective definition")
		}
		validateQuestVendorBindings(binding.VendorBindings)
		switch binding.EventKind {
		case "character-level":
			if binding.Threshold < 1 || binding.Threshold > 40 {
				panic("invalid quest level condition")
			}
		case "item-equipped":
			if binding.PriorStepHash == 0 {
				panic("tutorial equipment condition has no reward claim source")
			}
		case "bounty-claimed", "vendor-visited", "activity-completed", "patrol-completed":
		default:
			panic("unknown quest objective event kind")
		}
	}
	return catalog.Bindings
})

func QuestObjectiveEventBindings() []QuestObjectiveEventBinding {
	out := append([]QuestObjectiveEventBinding(nil), loadQuestObjectiveEventBindings()...)
	out = append(out, roiCampaignEventBindings()...)
	for i := range out {
		out[i].Sources = append([]string(nil), out[i].Sources...)
		out[i].VendorBindings = cloneQuestVendorBindings(out[i].VendorBindings)
	}
	return out
}
