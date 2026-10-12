package bap

import (
	"context"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Private World's Grave reports the same source-qualified cb6 class on the
// primary socket. Its F35 authority has no sense state or native generation.
// Committed controller state, current admission and the selected player remain
// the proof; neither the raw actor reference nor serial is an allocation ID.
func (a *activityInstance) authoredStrikePrimaryPickupInput(ctx context.Context, primary *Session, scene resolvedStrikeScene, pickup LootPickupIncident, state map[string]any) error {
	if a.retired || a.game == nil || primary == nil || primary.closed.Load() ||
		a.sockets[0] != primary || primary.restorationSocket != 1 || primary.activity != a ||
		state["scene"] != scene.ID || scene.Index < 0 || scene.Index%8 != 0 || pickup.MapBubble != scene.Index>>3 {
		return nil
	}
	var binding resolvedStrikeBinding
	matches := 0
	for _, candidate := range scene.bindings {
		if candidate.Family == 35 && candidate.sourceRole() == 1 && candidate.ReportRole == 1 && candidate.PickupToken == pickup.Target {
			binding = candidate
			matches++
		}
	}
	if matches != 1 {
		return nil
	}
	primary.mu.Lock()
	core, wire := primary.selectedCore, primary.restorationWire()
	identified := primary.selectedCoreOwned && core != nil && core.Role == SelectedAccountPrimaryStream &&
		core.Selection == a.selection && wire.current != nil && wire.current.Index == scene.Index &&
		pickup.ownedBy(core.Join.Identity.CharacterKey)
	if identified {
		definition, found := activityDefinitions[core.Selection]
		identified = found && definition.Catalog == core.Catalog &&
			(binding.Catalog == "" || binding.Catalog == core.Catalog)
	}
	var character uint64
	trusted := false
	if identified {
		character = core.Join.Identity.CharacterKey
		player := core.Senses[core.primaryPlayerSensorKey()]
		controller, enabled := core.MissionAuthority[binding.key].(LootSensorState)
		lifetime, playing := core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState)
		trusted = state["completed"] != true && state["interrupted"] != true &&
			core.Published && core.ClientSceneInitialized && !core.PeerWithdrawn && core.Story != nil && core.Story.Started &&
			!core.MissionPublishing && core.PendingMissionSceneLoad == nil && core.Load.GoalPhase == 0 && !core.Publication.loadPending() &&
			wire.current.Ordinal >= 0 && wire.active && wire.pendingScene == nil && (!wire.handoff || wire.purgeReceived) &&
			enabled && controller.Enabled && playing && lifetime.Phase == ActivityLifetimePlaying &&
			player.Sequence > 0 && player.PlayerState != nil && player.PlayerState.Core.ContentOrdinal == scene.Index>>3 &&
			player.PlayerState.Core.Ready() && player.PlayerState.Core.Started()
	}
	primary.mu.Unlock()
	if !identified {
		return nil
	}
	// Consume rejected source occurrences under the same serial-stable identity
	// as world pickups. Reentry cannot lend a later publication to that serial.
	id := fmt.Sprintf("strike/pickup/%016x/%08x/%d/%d/%08x/%08x", character,
		binding.key.Key, binding.key.Variant, binding.key.Index, pickup.Target, pickup.Header.Serial)
	if err := a.game.Dispatch(ctx, game.Event{ID: id, Type: "strike.pickup", Data: map[string]any{
		"name": binding.ID, "trusted": trusted, "target": pickup.Target, "serial": pickup.Header.Serial,
		"mapBubble": pickup.MapBubble, "position": pickup.Position,
		"scene": scene.ID, "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
		"atUnixMilli": time.Now().UnixMilli(),
	}}); err != nil {
		return err
	}
	return a.drain(ctx)
}
