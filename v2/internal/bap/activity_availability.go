package bap

import (
	"cmp"
	"slices"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

// Availability is service policy, separate from a character's completion and
// checkpoint flags. The native schedule consumer 00c5ab70 reads these effective
// times from 80a5e214; Director group80a5e246 consumes the raid flags. See
// notes/crotas-end.md for the package provenance and exact rows.
type activityAvailability struct {
	Flag int16
	From time.Time
}

func activityAvailabilityFlags(now time.Time) []bapwire.RuntimeUnlockFlag {
	var flags []bapwire.RuntimeUnlockFlag
	for _, definition := range activityDefinitions {
		availability := definition.Availability
		if availability == nil {
			continue
		}
		status := int8(1)
		if !now.Before(availability.From) {
			status = 2
		}
		flags = append(flags, bapwire.RuntimeUnlockFlag{ID: availability.Flag, Status: status})
	}
	slices.SortFunc(flags, func(a, b bapwire.RuntimeUnlockFlag) int { return cmp.Compare(a.ID, b.ID) })
	return flags
}
