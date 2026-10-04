package bap

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

func (s *Session) guardianIntro(ctx context.Context) bool {
	// An admitted intro stream must finish its cinematic/results handshake
	// even after durable completion stops future logins auto-launching it.
	if s.role == "activity" {
		s.mu.Lock()
		core := s.selectedCore
		s.mu.Unlock()
		if core != nil {
			return core.Guardian != nil
		}
		if a := s.missionInstance(); a != nil && a.kind == "guardian-intro" {
			return true
		}
	}
	if s.server == nil || s.server.Store == nil {
		return false
	}
	_, c, err := s.accountProjectionState(ctx)
	return err == nil && characterProgressionMap(ctx, s.server.Store, c.ID)["guardian_intro"] == true
}

func (s *Session) handleGuardianGenerated(ctx context.Context, token uint16, responseContext uint32) (bool, error) {
	if !s.guardianIntro(ctx) {
		return false, nil
	}
	switch token {
	case GeneratedTokenSummary:
		return true, s.sendGeneratedCompletion(ctx, token, responseContext)
	case GeneratedTokenSelectCharacter:
		// The common selection handler already published investment state.
		// Guardian additionally needs the current world character baseline.
		if err := s.sendOwnedWorldCharacter(ctx); err != nil {
			return true, err
		}
	case 0x0069, 0x0068:
		if err := s.sendResourceClock(ctx); err != nil {
			return true, err
		}
	default:
		return false, nil
	}
	return true, s.sendGeneratedCompletion(ctx, token, responseContext)
}

func (s *Session) handleGuardianIncident(ctx context.Context, req SelectedAccountRequest, schema []byte) error {
	x, err := DecodeStoryIncident(schema)
	if err != nil {
		return nil
	}
	characterKey, sensor, err := DecodeSensorIncident2665(x)
	if err != nil {
		return nil
	}
	slog.Info("guardian sensor incident", "sensor", sensor, "character", fmt.Sprintf("%016x", characterKey))
	liveKey, err := s.guardianCharacterKey(ctx)
	if err != nil {
		return err
	}
	if characterKey != liveKey {
		return nil
	}
	effects := map[StorySensorKey]string{
		{0xecf574b5, 29, 31}: "encounter-loaded",
		{0x992bb471, 29, 42}: "outside", {0x992bb471, 29, 30}: "inside",
		{0xfc0e45a3, 29, 105}: "enemy-introduction", {0xfc0e45a3, 29, 122}: "encounter-entered",
		{0xfc0e45a3, 29, 121}: "weapon-available",
		{0x992bb471, 29, 37}:  "weapon-approach",
		{0x992bb471, 29, 34}:  "weapon-objective",
	}
	if effect, ok := guardianCombatEffects[sensor]; ok {
		return s.sendGuardianEffect(ctx, req, effect)
	}
	if effect, ok := effects[sensor]; ok {
		if err := s.sendGuardianEffect(ctx, req, effect); err != nil {
			return err
		}
		if effect == "weapon-objective" {
			s.mu.Lock()
			if s.restorationSent["guardian-effect/weapon-objective"] && s.guardianSceneStarted.IsZero() {
				s.guardianSceneStarted = time.Now()
			}
			s.mu.Unlock()
		}
		return nil
	}
	if sensor != (StorySensorKey{Key: 0x992bb471, Variant: 29, Index: 35}) {
		return nil
	}
	s.mu.Lock()
	ready := s.restorationSent["guardian-effect/weapon-available"] && s.restorationSent["guardian-effect/pickup-armed"]
	sent := s.restorationSent["guardian-weapon-granted"]
	s.mu.Unlock()
	if !ready || sent {
		return nil
	}
	account, character, err := s.accountProjectionState(ctx)
	if err != nil {
		return err
	}
	if fmt.Sprintf("%016x", characterKey) != character.RuntimeKeyHex {
		return nil
	}
	keyHash := sha256.Sum256([]byte("guardian-first-weapon/" + account.ID + "/" + character.ID))
	key := fmt.Sprintf("%016x", binary.BigEndian.Uint64(keyHash[:8])&0x0fffffffffffffff|0x6000000000000000)
	// Upgrade a previous local demo grant without duplicating its item.
	if old, e := s.server.Store.ItemByRuntimeKey(ctx, "60000019d4579372"); e == nil && old.CharacterID == character.ID && old.OwnerAccountID == account.ID {
		key = old.RuntimeKeyHex
	}
	meta0 := 1
	granted, err := s.server.Store.GrantMissionWeaponOnce(ctx, db.GrantItemInput{
		OwnerAccountID: account.ID, CharacterID: character.ID, RuntimeKeyHex: key,
		PublicHash: 0x1cba8a98, RawBAPKind: 0x8e0e, Name: "KHVOSTOV 7G-02", Bucket: "primary", PowerLevel: 5, StackCount: 1,
		SelectedRef: &db.SelectedItemReferenceInput{Slot: 93, Meta0: &meta0, Source: "guardian-intro/first-weapon"},
	})
	if err != nil {
		return err
	}
	// Investment lives on the main connection even though the cue arrived from
	// the activity. Publish grant, selected-item reference, and equip in order.
	for _, main := range s.server.Registry.sessionsForRole("main") {
		if main.registryAccountID() != s.registryAccountID() || main.closed.Load() {
			continue
		}
		_, selected, e := main.accountProjectionState(ctx)
		if e != nil {
			slog.Warn("guardian inventory recipient unavailable", "session_id", main.id, "err", e)
			continue
		}
		if selected.ID != character.ID {
			continue
		}
		data, _ := json.Marshal(map[string]string{"character_id": character.ID})
		if err := main.pushAPIInventory(ctx, DebugEvent{Type: "api_inventory_sync", Payload: data}); err != nil {
			slog.Warn("guardian inventory delivery failed", "session_id", main.id, "err", err)
		}
	}
	s.mu.Lock()
	s.restorationSent["guardian-weapon-granted"] = true
	s.mu.Unlock()
	slog.Info("guardian first weapon granted", "character", character.ID, "new_item", granted)
	return s.sendGuardianEffect(ctx, req, "weapon-acquired")
}

func (s *Session) handleGuardianSelectedAccount(ctx context.Context, plain Plaintext, req SelectedAccountRequest, ordinal int) error {
	if req.Kind == SAJoinRequest {
		if _, err := s.handleSelectedAccountCore(ctx, req); err != nil {
			return err
		}
		s.mu.Lock()
		primary := s.selectedCore != nil && s.selectedCore.Guardian != nil
		s.mu.Unlock()
		if !primary {
			return nil
		}
		if err := s.attachGeneratedMission("guardian-intro"); err != nil {
			return err
		}
		return s.guardianActivityInput(ctx, req)
	}
	unlock, err := s.lockDestinationAdmission(req)
	if err != nil {
		return err
	}
	admitted := s.selectedCore != nil && s.selectedCore.Guardian != nil
	unlock()
	if !admitted {
		return fmt.Errorf("guardian request before admission")
	}
	if req.Kind == 0x20 || req.Kind == 0x19 || req.Kind == 0x1a {
		if handled, err := s.handlePrivateBubble(ctx, req, req.Body, func(bubbleReference) ([]byte, error) { return nil, nil }); handled || err != nil {
			return err
		}
	}
	if req.Kind != SAIncident {
		if _, err := s.handleSelectedAccountCore(ctx, req); err != nil {
			return err
		}
	}
	if err := s.guardianActivityInput(ctx, req); err != nil {
		return err
	}
	if handled, err := s.guardianGeneratedInput(ctx, req); handled || err != nil {
		return err
	}
	if handled, err := s.handleGuardianFinalLoad(ctx, req, req.Body); handled || err != nil {
		return err
	}
	if err := s.advanceGuardianScene(ctx, req, time.Now()); err != nil {
		return err
	}
	if req.Kind == SAKind06 {
		if err := s.guardianDropshipInput(ctx, req); err != nil {
			return err
		}
		if err := s.guardianSensedTrafficStatus(ctx, req, time.Now()); err != nil {
			return err
		}
		if guardianGhostStateAcknowledged(req.Body) {
			s.mu.Lock()
			ready := s.restorationSent["guardian-effect/ghost-response"]
			s.mu.Unlock()
			if ready {
				if err := s.sendGuardianEffect(ctx, req, "ghost-release"); err != nil {
					return err
				}
				s.mu.Lock()
				if s.guardianLightsStarted.IsZero() {
					s.guardianLightsStarted = time.Now()
				}
				s.mu.Unlock()
			}
		}
		if _, ok := decodeGuardianObjectReport(req.Body); ok {
			s.mu.Lock()
			ready := s.restorationSent["guardian-wall-current"] && s.restorationSent["guardian-effect/encounter-entered"]
			s.mu.Unlock()
			if ready {
				return s.sendGuardianEffect(ctx, req, "encounter-object-response")
			}
		}
	}
	if req.Kind == SAIncident {
		return s.handleGuardianIncident(ctx, req, req.Body)
	}
	return nil
}

func guardianAuthorityPrefix(schema []byte) (bubbleDelta, bool) {
	d, ok := decodeWorldAuthority(schema)
	if !ok {
		return bubbleDelta{}, false
	}
	out := bubbleDelta{Flags: d.Flags, OtherFlags: d.OtherFlags, State: d.State}
	if d.Current != nil {
		v := d.Current.bubbleReference
		out.Current = &v
	}
	if d.Requested != nil {
		v := d.Requested.bubbleReference
		out.Requested = &v
	}
	return out, true
}
