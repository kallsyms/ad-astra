package bap

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// Explicit local-file diagnostics, disabled by default. The activity event lock
// is held. Probes contain only framed sensor records, never membership/ownership.
func (s *Session) applyTowerProbe(ctx context.Context, a *towerInstance) error {
	path := s.server.TowerSensorProbeFile
	if path == "" {
		return nil
	}
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if len(raw) > 256<<10 {
		return fmt.Errorf("tower sensor probe too large")
	}
	var p struct {
		ID   string `json:"id"`
		Slot int    `json:"slot"`
		Body string `json:"body_hex"`
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		return err
	}
	if p.ID == "" || p.Slot < -1 || p.Slot >= 20 {
		return fmt.Errorf("invalid Tower sensor probe target")
	}
	if a.lastProbe == p.ID {
		return nil
	}
	body, err := hex.DecodeString(p.Body)
	if err != nil {
		return err
	}
	if _, n, err := filterSensorRecords(body, func(StorySensorKey) bool { return true }); err != nil || n == 0 {
		return fmt.Errorf("invalid Tower probe sensor frame: %v", err)
	}
	a.mu.Lock()
	var targets []*Session
	for target, slot := range a.streams {
		if p.Slot < 0 || slot == p.Slot {
			targets = append(targets, target)
		}
	}
	a.mu.Unlock()
	if len(targets) == 0 {
		return nil
	}
	a.lastProbe = p.ID
	for _, target := range targets {
		target.mu.Lock()
		row := target.towerBubble.sensorResponse(target.serviceToken, body)
		target.mu.Unlock()
		if err := target.sendSelectedAccountResponsesAndWait(ctx, []SelectedAccountResponse{row}); err != nil {
			return err
		}
	}
	result, _ := json.Marshal(map[string]any{"id": p.ID, "targets": len(targets), "at": time.Now().UTC()})
	return os.WriteFile(path+".result", result, 0600)
}
