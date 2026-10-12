package bap

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Called only after the existing source, reporter, current-scene and enabled
// authority checks. A new serial is a new entry; observation or join changes
// do not make the same producer occurrence new. No allocation identity is
// inferred from the serial.
func (a *activityInstance) dispatchAuthoredStrikeTriggerOccurrence(ctx context.Context, session *Session, scene resolvedStrikeScene, binding resolvedStrikeBinding, trigger TriggerIncident, character uint64, state map[string]any) error {
	seen, err := a.legacyAuthoredStrikeTriggerSeen(ctx, session, scene, binding, trigger.Header.Serial)
	if err != nil {
		return err
	}
	if seen {
		// A prior durable event may still have pending publication to retry.
		return a.drain(ctx)
	}
	id := fmt.Sprintf("strike/trigger-report/%016x/%08x/%d/%d/%d", character,
		binding.key.Key, binding.key.Variant, binding.key.Index, trigger.Header.Serial)
	if err := a.game.Dispatch(ctx, game.Event{ID: id, Type: "strike.trigger", Data: map[string]any{
		"name": binding.ID, "serial": trigger.Header.Serial, "scene": scene.ID,
		"epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
		"registry": binding.key.Key, "family": binding.key.Variant, "index": binding.key.Index,
		"reportRole": session.restorationSocket, "character": fmt.Sprintf("%016x", character),
		"atUnixMilli": time.Now().UnixMilli(),
	}}); err != nil {
		return err
	}
	return a.drain(ctx)
}

// Older primary/default-world reports used epoch-sensitive receipt IDs. Match
// only that exact format, current scene's unique policy binding, reporter role
// and serial, within this owned instance and the loaded revision. This is a
// refusal for an already recorded occurrence; it imports no prior gameplay
// context and does not consume an unseen report rejected by admission guards.
func (a *activityInstance) legacyAuthoredStrikeTriggerSeen(ctx context.Context, session *Session, scene resolvedStrikeScene, binding resolvedStrikeBinding, serial uint32) (bool, error) {
	snapshot := a.game.Snapshot()
	for id, seen := range snapshot.Seen {
		if seen && legacyAuthoredStrikeTriggerIDMatches(id, scene.Index, binding.ID, serial, session.restorationSocket) {
			return true, nil
		}
	}
	if session.server == nil || session.server.Store == nil {
		return false, nil
	}
	if snapshot.ID != a.id || snapshot.Owner != a.owner {
		return false, fmt.Errorf("legacy trigger receipt lookup requires the owned loaded instance")
	}
	escape := strings.NewReplacer("!", "!!", "%", "!%", "_", "!_")
	pattern := fmt.Sprintf("strike/%%/%%/%%/%d/trigger/%s/%d", scene.Index, escape.Replace(binding.ID), serial)
	if session.restorationSocket == 2 {
		pattern += "/world"
	}
	rows, err := session.server.Store.DB().QueryContext(ctx,
		`SELECT event_id FROM game_event_receipts WHERE instance_id=? AND revision<=? AND event_id LIKE ? ESCAPE '!'`,
		snapshot.ID, snapshot.Revision, pattern)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return false, err
		}
		if legacyAuthoredStrikeTriggerIDMatches(id, scene.Index, binding.ID, serial, session.restorationSocket) {
			return true, nil
		}
	}
	return false, rows.Err()
}

func legacyAuthoredStrikeTriggerIDMatches(id string, sceneIndex int32, binding string, serial uint32, role int) bool {
	parts := strings.Split(id, "/")
	if role == 2 {
		if len(parts) != 9 || parts[8] != "world" {
			return false
		}
		parts = parts[:8]
	} else if role != 1 || len(parts) != 8 {
		return false
	}
	if parts[0] != "strike" || parts[4] != strconv.FormatInt(int64(sceneIndex), 10) ||
		parts[5] != "trigger" || parts[6] != binding || parts[7] != strconv.FormatUint(uint64(serial), 10) {
		return false
	}
	for _, value := range parts[1:4] {
		if _, err := strconv.ParseUint(value, 10, 64); err != nil {
			return false
		}
	}
	return true
}
