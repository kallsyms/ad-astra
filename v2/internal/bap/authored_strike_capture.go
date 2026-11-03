package bap

import "time"

type committedObjectSenseKey struct {
	Sensor      StorySensorKey
	Sequence    uint32
	RecordIndex int
}

// MissionAuthority includes prepared effects before their immutable write has
// succeeded. A receiver must acknowledge a published request, not that planned
// request. Stable objective writes retain the same capture authority and remain
// eligible; a pending release or replacement generation does not.
func (a *activityInstance) publishedStrikeCaptureAuthority(session *Session, core *selectedAccountCore, key StorySensorKey) missionSensorState {
	authority := core.MissionAuthority[key]
	plan, owner, role, valid := a.matchingStoryPublicationOwner(session, core)
	if !valid {
		return nil
	}
	if owner == nil {
		return authority
	}
	_, affected := owner.baseline[key]
	for _, batch := range plan.batches {
		if _, changed := batch.after[key]; batch.role == role && changed {
			affected = true
		}
	}
	if affected {
		// An introduced controller has no prior published authority.
		authority = owner.baseline[key]
	}
	for _, batch := range plan.batches {
		if batch.role != role || batch.receipt == nil || !batch.receipt.written.Load() {
			continue
		}
		if written, affected := batch.after[key]; affected {
			authority = written
		}
	}
	return authority
}

// Roles own separate authority even when their sensor keys coincide. A frozen
// plan identifies the exact stream/core/join that can have delivered a batch.
// A malformed recovery with multiple matching owners must fail closed.
func (a *activityInstance) matchingStoryPublicationOwner(session *Session, core *selectedAccountCore) (*storyDeliveryPlan, *storyDeliveryOwner, int, bool) {
	var matchedPlan *storyDeliveryPlan
	var matchedOwner *storyDeliveryOwner
	matchedRole := 0
	for _, plan := range a.storyPending {
		for role, owner := range plan.owners {
			if owner == nil || owner.target != session || owner.core != core || owner.generation != session.resourceJoinGeneration {
				continue
			}
			if matchedOwner != nil {
				return nil, nil, 0, false
			}
			matchedPlan, matchedOwner, matchedRole = plan, owner, role
		}
	}
	return matchedPlan, matchedOwner, matchedRole, true
}

func (a *activityInstance) publishedStrikeCaptureTeam(session *Session, core *selectedAccountCore) (int8, bool) {
	if core.Admission == nil {
		return 0, false
	}
	roster := &selectedAccountCore{Admission: core.Admission, Join: core.Join, MissionAuthority: map[StorySensorKey]missionSensorState{}}
	for slot := range core.Admission.PlayerSlots {
		key := StorySensorKey{core.Admission.Registry, 12, core.Admission.FirstPlayer + slot}
		roster.MissionAuthority[key] = a.publishedStrikeCaptureAuthority(session, core, key)
	}
	return authoredStrikeCaptureTeam(roster)
}

// Consume only newly admitted records from this exact packet. Keeping record
// positions preserves a nonlocal baseline followed by a terminal in one C06;
// comparing only the final retained sequence would discard that baseline.
func (core *selectedAccountCore) committedStrikeObjectSenses(update StorySenseUpdate) map[committedObjectSenseKey]time.Time {
	result := map[committedObjectSenseKey]time.Time{}
	for index, record := range update.Records {
		key := committedObjectSenseKey{record.Sensor, record.Sequence, index}
		if at, fresh := core.freshObjectSenses[key]; fresh && core.Published {
			result[key] = at
			delete(core.freshObjectSenses, key)
		}
	}
	return result
}

func authoredStrikeCaptureTeam(core *selectedAccountCore) (int8, bool) {
	if core == nil {
		return 0, false
	}
	reference, found := authoredStrikePlayerReferences(core)[core.Join.Identity.CharacterKey]
	if !found {
		return 0, false
	}
	player, found := core.MissionAuthority[StorySensorKey{reference.Registry, 12, int(reference.Index)}].(missionPlayerState)
	if !found || player.Team < 0 || player.Team >= 32 {
		return 0, false
	}
	return player.Team, true
}

func authoredStrikeCaptureData(record StorySenseRecord, authority missionSensorState, binding resolvedStrikeBinding, team int8) (map[string]any, bool) {
	demand, object := authority.(ObjectInitialState)
	observed, present := record.ObjectState()
	if !object || !present || binding.CaptureFilter == nil || team < 0 || team >= 32 {
		return nil, false
	}
	sense, argument, matched := qualifiedObjectCapture(observed, demand)
	if !matched || argument.Revision <= 0 || argument.Filter == nil || *argument.Filter != *binding.CaptureFilter {
		return nil, false
	}
	data := map[string]any{
		"revision": argument.Revision, "resetRevision": sense.ResetRevision,
		"holdReset": sense.HoldReset, "ownerResetRevision": sense.AppliedCommandRevision,
		"ownerTeam": sense.OwnerTeam, "playerTeam": team,
	}
	if sense.FractionCode != nil {
		data["fractionCode"] = *sense.FractionCode
		fraction, valid := decodeObjectCaptureFraction(*sense.FractionCode)
		if !valid {
			return nil, false
		}
		data["fractionLowerBound"] = fraction.LowerBound
	}
	return data, true
}
