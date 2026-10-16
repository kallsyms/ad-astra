package bap

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

type collectibleClaim struct {
	Sensor     StorySensorKey
	Generation int32
	Target     uint32
	Position   [3]float32
}

func collectiblePositionMatches(a, b [3]float32) bool {
	var squared float64
	for i := range a {
		difference := float64(a[i]) - float64(b[i])
		squared += difference * difference
	}
	// Placement transforms and the native interaction origin can differ within
	// the object. This is an identity tolerance, not a player movement allowance.
	return squared <= 4
}

func collectibleMaterialTarget(target uint32) bool {
	switch target {
	case 0xde9cb611, 0x62258c96, 0x1e12e2e3, 0x94a0ccca:
		return true
	default:
		return false
	}
}

// Called under the launch activity mutex after the selected-account admission
// has been validated. Static chest placements and native-selected controller
// candidates are matched within the current authored scene before any award.
func (s *Session) handleCollectibleIncident(ctx context.Context, a *activityInstance, req SelectedAccountRequest) error {
	if req.Kind != SAIncident {
		return nil
	}
	incident, err := DecodeStoryIncident(req.Body)
	if err != nil || !incidentHasEvent(incident, incidentCollectibleInteraction) {
		return nil
	}
	report, err := DecodeCollectibleIncident(incident)
	if err != nil {
		return fmt.Errorf("decode collectible interaction: %w", err)
	}
	if a.isCrotasEnd() {
		return s.handleCrotasEndChest(ctx, a, report)
	}
	s.mu.Lock()
	core := s.selectedCore
	if core == nil || !report.ownedBy(core.PlayerCharacterKey) {
		s.mu.Unlock()
		return nil
	}
	reference, _ := core.sceneReference(&s.towerBubble)
	if reference == nil || reference.Index>>3 != report.MapBubble {
		s.mu.Unlock()
		return nil
	}
	index := reference.Index
	catalogName := activityDefinitions[core.Selection].WorldCatalog
	world := core.PublicWorld
	s.mu.Unlock()
	catalogs, err := collectibleCatalogs()
	if err != nil {
		return err
	}
	catalog, ok := catalogs[catalogName]
	if !ok {
		return nil
	}
	ownerAccount, ownerCharacter, ownerKnown := a.ownerIdentity()
	if !ownerKnown || s.server == nil || s.server.Store == nil {
		return fmt.Errorf("collectible award lacks owned persistence")
	}
	character, err := s.server.Store.Character(ctx, ownerCharacter)
	if err != nil {
		return err
	}
	if character.AccountID != ownerAccount || character.RuntimeKeyHex != fmt.Sprintf("%016x", report.Actor.CharacterKey) {
		return nil
	}
	award := db.ActivityAward{InstanceID: a.id, AccountID: ownerAccount, CharacterID: ownerCharacter}
	var claim *collectibleClaim
	for _, chest := range catalog.Discoveries {
		definition := catalog.Templates[chest.Template]
		if definition.TargetHash != report.Target || !collectibleInScene(chest.Scopes, index) || !collectiblePositionMatches(chest.Position, report.Position) {
			continue
		}
		rewards, err := investment.GoldChestRewards(catalogName, character.Class)
		if err != nil {
			return err
		}
		discovery := &db.DiscoveryAward{Slot: definition.HistorySlot}
		for _, placement := range catalog.Discoveries {
			discovery.Group = append(discovery.Group, catalog.Templates[placement.Template].HistorySlot)
		}
		for _, reward := range rewards {
			definition, _ := investment.APIItemByHash(reward.Hash)
			level := 0
			if definition.Equippable {
				level = character.Level
			}
			discovery.Rewards = append(discovery.Rewards, []db.StackAward{{ItemHash: reward.Hash, Quantity: reward.Quantity, PowerLevel: level}})
		}
		award.EventID, award.Discovery = fmt.Sprintf("gold-chest:%08x", report.Target), discovery
		break
	}
	if award.Discovery == nil && world != nil {
		world.mu.Lock()
		claim = world.matchCollectibleClaim(s, core, index, report, catalog)
		world.mu.Unlock()
		if claim != nil {
			material, ok := investment.WorldMaterialHash(catalogName)
			if !ok {
				return fmt.Errorf("collectible material policy unavailable")
			}
			quantity := 1
			if !collectibleMaterialTarget(report.Target) {
				// Bounded preservation policy: ordinary chests grant destination
				// materials and Glimmer; original random loot odds are unknown.
				quantity, award.Glimmer = 2, 50
			}
			award.Stacks = []db.StackAward{{ItemHash: material, Quantity: quantity}}
			award.EventID = fmt.Sprintf("collectible:%08x:%d:%d", claim.Sensor.Key, claim.Sensor.Index, claim.Generation)
		}
	}
	if award.EventID == "" {
		slog.Debug("collectible interaction outside active placement", "target", fmt.Sprintf("%08x", report.Target), "map_bubble", report.MapBubble, "position", report.Position)
		return nil
	}
	receipt, applied, err := s.server.Store.ApplyActivityAward(ctx, award)
	if err != nil {
		return err
	}
	if claim != nil {
		world.mu.Lock()
		if state := world.Collectibles[claim.Sensor]; state != nil && state.Authority.Generation == claim.Generation && !state.Claimed {
			state.Claimed = true
			state.RespawnAt = time.Now().Add(collectibleRespawnDelay)
			state.Authority.Generation++
			state.Authority.Enabled = false
		}
		world.mu.Unlock()
	}
	slog.Info("collectible award", "character_id", ownerCharacter, "event_id", award.EventID, "target", fmt.Sprintf("%08x", report.Target), "map_bubble", report.MapBubble, "position", report.Position, "applied", applied)
	main := s.associatedMain()
	if main == nil || main.missionInstance() != a {
		return fmt.Errorf("collectible investment stream unavailable")
	}
	return main.pushInventoryAndHistory(ctx, ownerCharacter, receipt.CompletedHistory)
}

// Incident serials belong to each reporting client's own producer, so a claim
// is identified by the reporting character together with its serial.
type collectibleClaimKey struct {
	Character uint64
	Serial    uint32
}

// World mutex held. A serial remains tied to its original controller generation
// for this launch; replay after a respawn cannot claim the new object.
func (world *publicWorldState) matchCollectibleClaim(s *Session, core *selectedAccountCore, index int32, report CollectibleIncident, catalog collectibleCatalog) *collectibleClaim {
	if !world.Owners[index].matches(s, core) || s.closed.Load() {
		return nil
	}
	claimKey := collectibleClaimKey{report.Header.Subject.Key, report.Header.Serial}
	if prior, ok := world.CollectibleClaims[claimKey]; ok {
		if prior.Target == report.Target && prior.Position == report.Position {
			return &prior
		}
		return nil
	}
	var match *collectibleClaim
	for key, state := range world.Collectibles {
		if !collectibleInScene(state.Definition.Scopes, index) || !state.Observed || state.Claimed || !state.Authority.Enabled || state.Authority.Generation >= math.MaxInt32-1 {
			continue
		}
		candidate := state.Definition.Candidates[state.Candidate]
		if catalog.Templates[candidate.Template].TargetHash != report.Target || !collectiblePositionMatches(candidate.Position, report.Position) {
			continue
		}
		if match != nil {
			return nil // Ambiguous authored identity cannot authorize a grant.
		}
		match = &collectibleClaim{key, state.Authority.Generation, report.Target, report.Position}
	}
	if match != nil {
		if world.CollectibleClaims == nil {
			world.CollectibleClaims = map[collectibleClaimKey]collectibleClaim{}
		}
		world.CollectibleClaims[claimKey] = *match
	}
	return match
}
