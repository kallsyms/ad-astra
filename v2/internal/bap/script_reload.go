package bap

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"sort"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	ScriptReloadStatusReloaded  = "reloaded"
	ScriptReloadStatusUnchanged = "unchanged"
	ScriptReloadStatusFailed    = "failed"
)

// ScriptReloadReport summarizes a live mission script reload sweep across active
// mission instances in a Registry.
type ScriptReloadReport struct {
	Checked   int                          `json:"checked"`
	Reloaded  int                          `json:"reloaded"`
	Unchanged int                          `json:"unchanged"`
	Failed    int                          `json:"failed"`
	Results   []ScriptReloadInstanceResult `json:"results"`
}

// ScriptReloadInstanceResult describes the outcome of reloading a single live
// mission instance.
type ScriptReloadInstanceResult struct {
	InstanceID   string `json:"instance_id"`
	Activity     string `json:"activity"`
	Status       string `json:"status"`
	ScriptHash   string `json:"script_hash,omitempty"`
	StateVersion int    `json:"state_version,omitempty"`
	Error        string `json:"error,omitempty"`
}

// ReloadMissionScripts reloads JavaScript mission scripts for all active,
// non-retired scripted mission instances registered in r.
//
// Lock ordering follows the 4-tier hierarchy: Registry.mu (Tier 4) is released
// before reading Session.mu (Tier 3), which is released before acquiring each
// activityInstance.mu (Tier 2).
func (r *Registry) ReloadMissionScripts(ctx context.Context) (ScriptReloadReport, error) {
	report := ScriptReloadReport{
		Results: make([]ScriptReloadInstanceResult, 0),
	}
	if r == nil {
		return report, nil
	}
	if ctx == nil {
		ctx = context.Background()
	}

	r.mu.RLock()
	sessions := make([]*Session, 0, len(r.sessions))
	for _, session := range r.sessions {
		if session != nil && !session.closed.Load() {
			sessions = append(sessions, session)
		}
	}
	r.mu.RUnlock()

	seenActivities := make(map[*activityInstance]struct{}, len(sessions))
	candidates := make([]*activityInstance, 0, len(sessions))
	for _, session := range sessions {
		a := session.missionInstance()
		if a == nil || a.isRetired() {
			continue
		}
		if _, dup := seenActivities[a]; dup {
			continue
		}
		seenActivities[a] = struct{}{}
		candidates = append(candidates, a)
	}

	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].instanceID() < candidates[j].instanceID()
	})

	seenGames := make(map[*game.Instance]struct{}, len(candidates))
	for _, a := range candidates {
		if err := ctx.Err(); err != nil {
			return report, err
		}
		res, included := r.reloadActivityInstance(ctx, a, seenGames)
		if !included {
			continue
		}
		report.Checked++
		switch res.Status {
		case ScriptReloadStatusReloaded:
			report.Reloaded++
		case ScriptReloadStatusUnchanged:
			report.Unchanged++
		case ScriptReloadStatusFailed:
			report.Failed++
		}
		report.Results = append(report.Results, res)
	}
	return report, nil
}

func (r *Registry) reloadActivityInstance(
	ctx context.Context,
	a *activityInstance,
	seenGames map[*game.Instance]struct{},
) (ScriptReloadInstanceResult, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.isRetired() || a.game == nil {
		return ScriptReloadInstanceResult{}, false
	}
	if _, alreadyProcessed := seenGames[a.game]; alreadyProcessed {
		return ScriptReloadInstanceResult{}, false
	}
	seenGames[a.game] = struct{}{}

	before := a.game.Snapshot()
	instanceID := a.instanceID()
	if instanceID == "" {
		instanceID = before.ID
	}
	activity := a.kind
	if activity == "" {
		activity = before.Activity
	}

	def, ok := a.activityDefinition()
	if !ok {
		errMsg := fmt.Sprintf("unknown activity definition %q", activity)
		slog.Warn("mission script reload failed", "instance_id", instanceID, "activity", activity, "error", errMsg)
		return ScriptReloadInstanceResult{
			InstanceID:   instanceID,
			Activity:     activity,
			Status:       ScriptReloadStatusFailed,
			ScriptHash:   before.ScriptHash,
			StateVersion: before.StateVersion,
			Error:        errMsg,
		}, true
	}

	gameDef, ok := def.gameDefinition()
	if !ok {
		errMsg := fmt.Sprintf("activity %q has no game definition", activity)
		slog.Warn("mission script reload failed", "instance_id", instanceID, "activity", activity, "error", errMsg)
		return ScriptReloadInstanceResult{
			InstanceID:   instanceID,
			Activity:     activity,
			Status:       ScriptReloadStatusFailed,
			ScriptHash:   before.ScriptHash,
			StateVersion: before.StateVersion,
			Error:        errMsg,
		}, true
	}
	if gameDef.ActivityHash == 0 {
		gameDef.ActivityHash = a.selection.ActivityHash
	}
	if gameDef.ActivityHash == 0 {
		gameDef.ActivityHash = before.ActivityHash
	}

	newScriptHash := sha256HexString(gameDef.Source)
	newDefHash, defHashOK := canonicalDefinitionHash(gameDef)
	if before.ScriptHash == newScriptHash && defHashOK && before.DefinitionHash == newDefHash {
		return ScriptReloadInstanceResult{
			InstanceID:   instanceID,
			Activity:     activity,
			Status:       ScriptReloadStatusUnchanged,
			ScriptHash:   before.ScriptHash,
			StateVersion: before.StateVersion,
		}, true
	}

	if err := a.game.ReloadDefinition(ctx, gameDef); err != nil {
		slog.Warn("mission script reload failed", "instance_id", instanceID, "activity", activity, "error", err)
		return ScriptReloadInstanceResult{
			InstanceID:   instanceID,
			Activity:     activity,
			Status:       ScriptReloadStatusFailed,
			ScriptHash:   before.ScriptHash,
			StateVersion: before.StateVersion,
			Error:        err.Error(),
		}, true
	}

	after := a.game.Snapshot()
	if err := a.drain(ctx); err != nil {
		slog.Warn("mission script reload drain failed", "instance_id", instanceID, "activity", activity, "error", err)
	}
	return ScriptReloadInstanceResult{
		InstanceID:   instanceID,
		Activity:     activity,
		Status:       ScriptReloadStatusReloaded,
		ScriptHash:   after.ScriptHash,
		StateVersion: after.StateVersion,
	}, true
}

func sha256HexString(source string) string {
	sum := sha256.Sum256([]byte(source))
	return hex.EncodeToString(sum[:])
}

// canonicalDefinitionHash mirrors game.compileDefinition's DefinitionHash
// calculation so unchanged instances can skip VM compilation without bumping
// revision. If d contains duplicate capabilities, it returns ok=false so
// ReloadDefinition performs authoritative validation.
func canonicalDefinitionHash(d game.Definition) (string, bool) {
	type commandKey struct{ kind, name string }
	seen := make(map[commandKey]struct{})
	var canonical []game.CommandCapability
	for _, cap := range d.Commands {
		if len(cap.Names) == 0 {
			return "", false
		}
		for _, name := range cap.Names {
			key := commandKey{kind: cap.Type, name: name}
			if _, dup := seen[key]; dup {
				return "", false
			}
			seen[key] = struct{}{}
			canonical = append(canonical, game.CommandCapability{
				Type:      cap.Type,
				Names:     []string{name},
				MinAmount: cap.MinAmount,
				MaxAmount: cap.MaxAmount,
			})
		}
	}
	sort.Slice(canonical, func(a, b int) bool {
		if canonical[a].Type == canonical[b].Type {
			return canonical[a].Names[0] < canonical[b].Names[0]
		}
		return canonical[a].Type < canonical[b].Type
	})
	b, err := json.Marshal(struct {
		Activity     string                   `json:"activity"`
		Commands     []game.CommandCapability `json:"commands"`
		ActivityHash uint32                   `json:"activity_hash,omitempty"`
	}{d.Activity, canonical, d.ActivityHash})
	if err != nil {
		return "", false
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), true
}
