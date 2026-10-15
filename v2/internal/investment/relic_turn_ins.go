package investment

import "time"

// The native vendor25 event/action/sale tuples and completion flags are from
// its registered 1.24 package. The inventory counterparts, 200 Gunsmith rep,
// four-relic prerequisite and next-reset delivery are retail quest policy.
type RelicTurnInPolicy struct {
	RawKind            uint16
	Event, Sale        int
	CompletionFlag     uint16
	GunsmithReputation int32
	WaitForDailyReset  bool
}

func RelicTurnInPolicies() []RelicTurnInPolicy {
	return []RelicTurnInPolicy{
		{RawKind: 37353, Event: 16, Sale: 240, CompletionFlag: 334, GunsmithReputation: 200},
		{RawKind: 37355, Event: 1, Sale: 241, CompletionFlag: 335, GunsmithReputation: 200},
		{RawKind: 37357, Event: 2, Sale: 242, CompletionFlag: 336, GunsmithReputation: 200},
		{RawKind: 37359, Event: 3, Sale: 243, CompletionFlag: 337, GunsmithReputation: 200},
		{RawKind: 37372, Event: 4, Sale: 245, CompletionFlag: 338, WaitForDailyReset: true},
	}
}

func RelicTurnInFor(vendor, event, action, sale int) (RelicTurnInPolicy, bool) {
	if vendor != 25 || action != 0 {
		return RelicTurnInPolicy{}, false
	}
	for _, policy := range RelicTurnInPolicies() {
		if policy.Event == event && policy.Sale == sale {
			return policy, true
		}
	}
	return RelicTurnInPolicy{}, false
}

// D1 resets at09:00 UTC; this deliberately does not use D2's17:00 UTC reset.
// A hand-in at the reset itself waits until the following reset.
func NextDailyReset(at time.Time) time.Time {
	at = at.UTC()
	reset := time.Date(at.Year(), at.Month(), at.Day(), 9, 0, 0, 0, time.UTC)
	if !at.Before(reset) {
		reset = reset.AddDate(0, 0, 1)
	}
	return reset
}

// Retail guides qualify random enemy drops across these original destinations,
// including patrol/story/strikes. No strike-end reward or PvP kill is eligible.
// The source does not establish a retail drop percentage or a Major-only gate.
func DvalinDropDestination(destination string) bool {
	switch destination {
	case "cosmodrome", "moon", "venus", "mars":
		return true
	}
	return false
}
