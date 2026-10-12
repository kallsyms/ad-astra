package bap

import (
	"context"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The loot controller belongs to the primary service, while this report is
// observed on its authenticated current world socket. F35 has no sense state
// or native generation. Unknown0C remains unknown. The current committed
// enabled authority and playing lifetime are admission facts, not invented
// allocation fields in the report.
func (a *activityInstance) authoredStrikeWorldPickupInput(ctx context.Context, world *Session, scene resolvedStrikeScene, pickup LootPickupIncident, state map[string]any) error {
	if a.retired || world == nil || a.game == nil || a.sockets[1] != world || world.restorationSocket != 2 ||
		world.activity != a || state["scene"] != scene.ID || pickup.MapBubble != scene.Index>>3 ||
		scene.Index < 0 || scene.Index%8 != 0 {
		return nil
	}
	var binding resolvedStrikeBinding
	matches := 0
	for _, candidate := range scene.bindings {
		if candidate.Family == 35 && candidate.sourceRole() == 1 && candidate.ReportRole == 2 && candidate.PickupToken == pickup.Target {
			binding = candidate
			matches++
		}
	}
	primary := a.sockets[0]
	if matches != 1 || primary == nil || primary == world || primary.activity != a ||
		primary.closed.Load() || world.closed.Load() {
		return nil
	}
	world.mu.Lock()
	wc, ww := world.selectedCore, world.restorationWire()
	identified := world.selectedCoreOwned && wc != nil && wc.Role == SelectedAccountCurrentWorldStream &&
		ww.current != nil && ww.current.Index == scene.Index && pickup.ownedBy(wc.Join.Identity.CharacterKey)
	var selection DirectorSelection
	var catalog string
	var account, character uint64
	ready := false
	if identified {
		selection, catalog = wc.Selection, wc.Catalog
		account, character = wc.Join.Identity.AccountKey, wc.Join.Identity.CharacterKey
		ready = wc.Published && wc.ClientSceneInitialized && !wc.PeerWithdrawn && !wc.MissionPublishing &&
			wc.PendingMissionSceneLoad == nil && wc.Load.GoalPhase == 0 && !wc.Publication.loadPending() &&
			ww.active && ww.current.Ordinal >= 0 && ww.pendingScene == nil && (!ww.handoff || ww.purgeReceived)
	}
	world.mu.Unlock()
	if !identified {
		return nil
	}
	primary.mu.Lock()
	core, wire := primary.selectedCore, primary.restorationWire()
	identified = primary.selectedCoreOwned && core != nil && core.Role == SelectedAccountPrimaryStream &&
		core.Selection == selection && core.Join.Identity.AccountKey == account && core.Join.Identity.CharacterKey == character &&
		wire.current != nil && wire.current.Index == scene.Index
	if identified {
		definition, found := activityDefinitions[core.Selection]
		identified = found && definition.Catalog == core.Catalog && definition.WorldCatalog != "" && definition.WorldCatalog == catalog &&
			(binding.Catalog == "" || binding.Catalog == core.Catalog)
	}
	trusted := false
	if identified {
		player := core.Senses[core.primaryPlayerSensorKey()]
		controller, enabled := core.MissionAuthority[binding.key].(LootSensorState)
		lifetime, playing := core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState)
		trusted = ready && state["completed"] != true && state["interrupted"] != true &&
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
	// A source-qualified occurrence that lacked publication/readiness is retained
	// as rejected. Its serial identity survives observation restart and reentry,
	// preventing a duplicate from borrowing a later allocation. An unseen delayed
	// unique report in an otherwise identical allocation is indistinguishable;
	// neither the raw actor reference nor Unknown0C is assigned an epoch meaning.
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
