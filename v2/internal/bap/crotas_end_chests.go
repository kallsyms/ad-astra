package bap

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"strconv"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The registered 8108e0da..e1 spawners place the same 808034a1 chest
// component at seven authored sites. These are object origins, not safe player
// teleport coordinates. Hall uses component8108e4a2 at its single authored site.
// See captures/ps3/analysis/20261007-encounter-workflow/raid-chests.json.
var crotasEndAbyssChestPositions = [...][3]float32{
	{35, -265.9068, -963.0039},
	{-25, -265.9068, -963.0039},
	{-85, -265.9068, -963.0039},
	{-94.14902, -275, -963.0039},
	{-115, -355.89325, -963.0039},
	{-34.124218, -390, -943.005},
	{35, -351.1847, -943.005},
}

const (
	crotasEndAbyssChestTarget uint32 = 0x8b4df551
	crotasEndHallChestTarget  uint32 = 0x8b4df550
)

func (a *activityInstance) prepareCrotasEndChests(ctx context.Context) error {
	snapshot := a.game.Snapshot()
	// The original raid rerolls at wipes; there is no supported weekly room
	// rotation in the 2015 sources. Hashing the launch and durable scene epoch
	// gives a stable choice on reconnect and a fresh decision on a new attempt.
	seed := sha256.Sum256([]byte(fmt.Sprintf("crota-abyss-chest/%s/%v", a.id, snapshot.State["sceneEpoch"])))
	candidate := binary.BigEndian.Uint32(seed[:4]) % uint32(len(crotasEndAbyssChestPositions))
	return a.game.Dispatch(ctx, game.Event{
		ID: a.crotasEndObservationID("abyss-chest-prepare"), Type: "raid.chests.prepare",
		Data: map[string]any{"epoch": snapshot.State["sceneEpoch"], "candidate": candidate},
	})
}

func crotasEndChestCommands(name string) ([]storySensorCommand, bool) {
	const prefix = "abyss-chest-"
	if !strings.HasPrefix(name, prefix) {
		return nil, false
	}
	chosen, err := strconv.Atoi(strings.TrimPrefix(name, prefix))
	if err != nil || chosen < 0 || chosen >= len(crotasEndAbyssChestPositions) {
		return nil, false
	}
	var commands []storySensorCommand
	for index := range crotasEndAbyssChestPositions {
		chest := ObjectInitialState{Enabled: index == chosen}
		door := crotasEndAbyssDevice(fmt.Sprintf("o_chest_device_controller[%d]", index))
		door.Restart = true
		if !chest.Enabled {
			door.State = ObjectInitialState{}
		}
		commands = append(commands,
			storySensorCommand{Role: 1, Registry: crotasEndAbyssRegistry, Name: fmt.Sprintf("o_chest[%d]", index), Family: 4, State: chest, Restart: true},
			door)
	}
	return commands, true
}

// The generic collectible decoder has already checked the complete typed
// report. An authored target/position identifies the used chest; neither room
// occupancy nor the Hall door's saved/open state can authorize this award.
func (s *Session) handleCrotasEndChest(ctx context.Context, a *activityInstance, report CollectibleIncident) error {
	if a.game == nil || a.sockets[0] != s || s.restorationSocket != 1 || s.closed.Load() {
		return nil
	}
	var chest string
	candidate := -1
	key := StorySensorKey{}
	switch report.Target {
	case crotasEndAbyssChestTarget:
		if report.MapBubble != 0 {
			return nil
		}
		for i, position := range crotasEndAbyssChestPositions {
			if collectiblePositionMatches(position, report.Position) {
				candidate = i
				break
			}
		}
		if candidate < 0 {
			return nil
		}
		chest, key = "abyss-chest", StorySensorKey{crotasEndAbyssRegistry, 4, 16 + candidate}
	case crotasEndHallChestTarget:
		if report.MapBubble != 4 || !collectiblePositionMatches([3]float32{-724.87665, 817.83203, -1123.916}, report.Position) {
			return nil
		}
		chest, key = "hall-chest", StorySensorKey{crotasEndHallRegistry, 4, 3}
	default:
		return nil
	}
	s.mu.Lock()
	core, wire := s.selectedCore, s.restorationWire()
	valid := core != nil && core.Role == SelectedAccountPrimaryStream && core.ClientSceneInitialized &&
		wire.current != nil && wire.current.Index == report.MapBubble*8 && wire.pendingScene == nil &&
		report.ownedBy(core.Join.Identity.CharacterKey)
	if valid {
		object, exists := core.MissionAuthority[key].(ObjectInitialState)
		valid = exists && object.Enabled
	}
	s.mu.Unlock()
	if !valid || s.server == nil || s.server.Store == nil {
		return nil
	}
	ownerAccount, ownerCharacter, ownerKnown := a.ownerIdentity()
	if !ownerKnown {
		return fmt.Errorf("raid chest owner unavailable")
	}
	character, err := s.server.Store.Character(ctx, ownerCharacter)
	if err != nil {
		return err
	}
	if character.AccountID != ownerAccount || character.RuntimeKeyHex != fmt.Sprintf("%016x", report.Actor.CharacterKey) {
		return nil
	}
	snapshot := a.game.Snapshot()
	if err := a.game.Dispatch(ctx, game.Event{
		ID: a.crotasEndObservationID(fmt.Sprintf("chest/%08x", report.Header.Serial)), Type: "raid.chest.collected",
		Data: map[string]any{"chest": chest, "candidate": candidate, "epoch": snapshot.State["sceneEpoch"]},
	}); err != nil {
		return err
	}
	return a.drain(ctx)
}
