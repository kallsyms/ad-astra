package bap

import (
	"errors"
	"io"
	"reflect"
	"strconv"
	"testing"
)

func TestROIRaidAksisEffectProbeUsesInstalledAttachmentIdentifiers(t *testing.T) {
	type effect struct{ Identifier string }
	var source struct {
		Cannons map[string]struct{ Effects []effect }
		Charge  struct{ Effects []effect }
	}
	loadROIRaidAksisArtifact(t, "roi-raid-aksis-carry-source-v2.json.gz", &source)
	known := map[uint32]bool{}
	add := func(value string) {
		t.Helper()
		identifier, err := strconv.ParseUint(value, 16, 32)
		if err != nil || !roiRaidAksisKnownEffect(uint32(identifier)) {
			t.Fatal("installed attached effect was lost from the bounded probe", value, err)
		}
		known[uint32(identifier)] = true
	}
	for _, cannon := range source.Cannons {
		for _, effect := range cannon.Effects {
			add(effect.Identifier)
		}
	}
	for _, effect := range source.Charge.Effects {
		add(effect.Identifier)
	}
	var input struct {
		Effects struct{ Values map[string]string } `json:"effect_identifier"`
	}
	loadROIRaidAksisArtifact(t, "roi-raid-aksis-input-v3.json.gz", &input)
	add(input.Effects.Values["8179e5de"])
	if len(known) != 5 || roiRaidAksisKnownEffect(0) || roiRaidAksisKnownEffect(0x7f9ff50e) {
		t.Fatal("personal probe accepted an unknown or owner-context marker")
	}
	var contact struct {
		Charge struct {
			Contact struct{ Effects []effect } `json:"world_contact"`
		}
	}
	loadROIRaidAksisArtifact(t, "roi-raid-aksis-carry-source-v3.json.gz", &contact)
	if len(contact.Charge.Contact.Effects) != 1 {
		t.Fatal("world-charge contact source is incomplete")
	}
	for _, effect := range contact.Charge.Contact.Effects {
		identifier, err := strconv.ParseUint(effect.Identifier, 16, 32)
		if err != nil || roiRaidAksisKnownEffect(uint32(identifier)) {
			t.Fatal("contact-created entity effect was treated as personal pickup evidence", effect.Identifier, err)
		}
	}
}

func TestROIRaidAksisEffectProbeExcludesCompleteOtherRoster(t *testing.T) {
	members, sessions := roiRaidAksisEmpowermentPartyFixture(t, 6)
	host, source := members[0], sessions[0]
	state := host.game.Snapshot().State
	target := sessions[2].selectedCore.Join.Identity.CharacterKey
	probe, commands, current, err := host.prepareROIRaidAksisEffectProbe(source, target, 0x4d0ea064, state, "effect-six-players")
	if err != nil || !current || len(commands) != 0 || len(probe.Bindings) != 6 || len(probe.Filter.Predicates) != 6 {
		t.Fatal("six real source bindings did not fit a bounded personal filter", current, commands, err)
	}
	if probe.Filter.Predicates[0] != (PlayerEffectFilterPredicate{Identifier: 0x4d0ea064}) {
		t.Fatal("personal filter did not start with the actual attached-charge identifier")
	}
	for _, predicate := range probe.Filter.Predicates[1:] {
		player, ok := predicate.(PlayerSensorReferenceFilterPredicate)
		if !ok || player.Operation != ObjectFilterExclude || player.Player == probe.Bindings[2].Reference {
			t.Fatal("personal query unioned another player or excluded the intended target", predicate)
		}
	}
	if !host.publishedROIRaidAksisEffectProbe(source, probe, state) {
		t.Fatal("all current committed native source F12s did not qualify the personal query")
	}
}

func TestROIRaidAksisEffectProbeRejectsIncompleteOrChangedRoster(t *testing.T) {
	for _, name := range []string{"unknown-occupant", "dead-other", "duplicate", "seven-players", "new-occupant", "target-replaced", "new-scene", "omitted-admission"} {
		t.Run(name, func(t *testing.T) {
			size := 3
			if name == "seven-players" {
				size = 7
			}
			members, sessions := roiRaidAksisEmpowermentPartyFixture(t, size)
			host, source := members[0], sessions[0]
			state := host.game.Snapshot().State
			target := source.selectedCore.Join.Identity.CharacterKey
			switch name {
			case "unknown-occupant":
				room := host.group.rooms["primary"]
				unknown := sessions[1].selectedCore.Join
				unknown.Identity.CharacterKey++
				room.state.Slots[1] = newSelectedAccountGroup(unknown)
				source.selectedCore.Membership = room.state
			case "dead-other":
				members[1].checkpointLife.dead = true
			case "duplicate":
				source.selectedCore.Membership.Slots[1] = source.selectedCore.Membership.Slots[0]
			case "omitted-admission":
				*source.selectedCore.Membership.Counters[0] &^= 1 << 2
			}
			probe, _, current, err := host.prepareROIRaidAksisEffectProbe(source, target, 0xb2cbc023, state, "effect-negative")
			if name == "new-occupant" || name == "target-replaced" || name == "new-scene" {
				if err != nil || !current {
					t.Fatal("valid precondition rejected", current, err)
				}
				if name == "new-occupant" {
					source.selectedCore.Membership.Slots[3] = source.selectedCore.Membership.Slots[1]
					*source.selectedCore.Membership.Counters[0] |= 1 << 3
				} else if name == "target-replaced" {
					source.selectedCore.Join.CorrelationID++
					source.selectedCore.combatAdmissionIdentity = missionCombatAdmissionIdentity(source.selectedCore.Join)
				} else {
					state["sceneEpoch"] = float64(2)
				}
				if host.publishedROIRaidAksisEffectProbe(source, probe, state) {
					t.Fatal("prepared personal filter followed a new roster or replacement native life")
				}
				return
			}
			if err != nil || current {
				t.Fatal("personal query accepted incomplete or unsupported source membership", current, err)
			}
		})
	}
}

func TestROIRaidAksisEffectProbeColdWholeWriteAndFrozenRetry(t *testing.T) {
	members, sessions := roiRaidAksisEmpowermentPartyFixture(t, 3)
	host, source := members[0], sessions[0]
	for _, session := range sessions {
		delete(source.selectedCore.MissionAuthority, session.selectedCore.primaryPlayerSensorKey())
	}
	state := host.game.Snapshot().State
	probe, commands, current, err := host.prepareROIRaidAksisEffectProbe(source,
		source.selectedCore.Join.Identity.CharacterKey, 0x244e6500, state, "effect-cold-native")
	if err != nil || !current || len(commands) != 3 {
		t.Fatal("cold personal query omitted an occupied source F12", current, len(commands), err)
	}
	filter := primarySensorCommand(roiRaidAksisRegistry, "cannon_captain[0].of_cannon_arc", 33, probe.Filter)
	filter.PublicationGuard = probe.publicationGuard()
	commands = append(commands, filter)
	if err := host.projectStoryCommands(t.Context(), "effect-cold-native", commands); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("cold query bypassed its failed real native publication", err)
	}
	if host.publishedROIRaidAksisEffectProbe(source, probe, state) {
		t.Fatal("failed F12/filter plan authorized a personal observation")
	}
	source.conn.(*storyPartialWriteConn).fail = false
	if err := host.projectStoryCommands(t.Context(), "effect-cold-native", nil); err != nil {
		t.Fatal("ordinary frozen query retry failed", err)
	}
	if !host.publishedROIRaidAksisEffectProbe(source, probe, state) ||
		!reflect.DeepEqual(source.selectedCore.MissionAuthority[StorySensorKey{roiRaidAksisRegistry, 33, 163}], probe.Filter) {
		t.Fatal("whole native retry did not publish every original source F12 and filter")
	}
}
