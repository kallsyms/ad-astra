package bap

import (
	"bufio"
	"context"
	"fmt"
	"log/slog"
	"os"
	"sync"
)

type guardianRow struct {
	frame   int
	context uint32
}

// Capture-backed serializers, grouped by the live cue that changes the
// objective, plus the bounded Ghost scene started by its live catwalk cue.
var guardianEffects = map[string][]guardianRow{
	"encounter-loaded":          {{732, 77}, {732, 78}, {732, 79}, {733, 80}},
	"outside":                   {{743, 86}, {743, 87}, {747, 88}, {754, 89}},
	"ready":                     {{759, 90}, {759, 91}, {759, 92}, {759, 93}, {765, 94}},
	"inside":                    {{927, 124}, {927, 125}, {927, 126}, {927, 127}, {941, 131}, {945, 132}},
	"enemy-introduction":        {{1042, 150}, {1050, 151}},
	"encounter-entered":         {{1055, 152}, {1055, 153}},
	"encounter-object-response": {{1065, 157}},
	"weapon-available":          {{1069, 158}},
	"weapon-approach":           {{1076, 159}, {1076, 160}},
	"weapon-objective":          {{1083, 161}, {1083, 162}},
	"ghost-scene-1":             {{1090, 163}},
	"ghost-scene-2":             {{1095, 165}},
	"ghost-scene-3":             {{1103, 166}},
	"ghost-activate":            {{1111, 168}, {1111, 169}},
	"ghost-response":            {{1117, 170}},
	"ghost-release":             {{1123, 171}, {1125, 172}},
	"lights-1":                  {{1133, 174}},
	"lights-2":                  {{1136, 175}},
	"lights-3":                  {{1138, 176}, {1138, 177}},
	"lights-4":                  {{1143, 178}, {1145, 179}},
	"lights-5":                  {{1147, 180}, {1147, 181}, {1147, 182}, {1149, 183}},
	"weapon-scene-1":            {{1152, 184}},
	"weapon-scene-2":            {{1157, 185}},
	"weapon-scene-3":            {{1162, 186}},
	"weapon-scene-4":            {{1167, 187}, {1167, 188}},
	"weapon-scene-5":            {{1180, 189}, {1184, 190}},
	"pickup-armed":              {{1194, 191}, {1194, 192}},
}
var guardianRows struct {
	sync.Once
	rows map[guardianRow]SelectedAccountResponse
	err  error
}

func loadGuardianRows() (map[guardianRow]SelectedAccountResponse, error) {
	guardianRows.Do(func() {
		guardianRows.rows = make(map[guardianRow]SelectedAccountResponse)
		wanted := make(map[guardianRow]bool)
		for _, list := range guardianEffects {
			for _, key := range list {
				wanted[key] = true
			}
		}
		path, err := resolveRepoRelativePath(guardianSource)
		if err != nil {
			guardianRows.err = err
			return
		}
		f, err := os.Open(path)
		if err != nil {
			guardianRows.err = err
			return
		}
		defer f.Close()
		scanner := bufio.NewScanner(f)
		scanner.Buffer(make([]byte, 4096), 4<<20)
		for scanner.Scan() {
			row, err := parseFixtureFrame(scanner.Bytes())
			if err != nil {
				guardianRows.err = err
				return
			}
			key := guardianRow{row.FrameOrder, row.Context}
			if row.ID != int(MsgSelectedAccountResp) || !wanted[key] {
				continue
			}
			response, err := ParseSelectedAccountResponse(row.Payload)
			if err != nil {
				guardianRows.err = err
				return
			}
			response.Context = row.Context
			guardianRows.rows[key] = response
		}
		if err := scanner.Err(); err != nil {
			guardianRows.err = err
			return
		}
		for key := range wanted {
			if _, ok := guardianRows.rows[key]; !ok {
				guardianRows.err = fmt.Errorf("missing guardian state row %+v", key)
				return
			}
		}
	})
	return guardianRows.rows, guardianRows.err
}

func (s *Session) sendGuardianEffect(ctx context.Context, req SelectedAccountRequest, name string) error {
	rows, err := loadGuardianRows()
	if err != nil {
		return err
	}
	s.mu.Lock()
	ready := s.restorationSent["guardian-gameplay-current"]
	sent := s.restorationSent["guardian-effect/"+name]
	s.mu.Unlock()
	if !ready || sent {
		return nil
	}
	var responses []SelectedAccountResponse
	for _, key := range guardianEffects[name] {
		r := rows[key]
		r.Body = append([]byte(nil), r.Body...)
		if key.frame >= 1208 && r.RowKind == SASensorAuthUpdate {
			r.Body, _, err = filterSensorRecords(r.Body, func(k StorySensorKey) bool {
				return k.Key != 0x4786c0e0 || (k.Variant != 12 && k.Variant != 15 && k.Variant != 17)
			})
			if err != nil {
				return fmt.Errorf("guardian effect %s: %w", name, err)
			}
		}
		r = s.rewriteSelectedAccountResponsesWithSetup([]SelectedAccountResponse{r})[0]
		r = s.rewriteSelectedAccountResponsesWithClientPeerRecord([]SelectedAccountResponse{r})[0]
		r = s.rewriteGuardianGoals([]SelectedAccountResponse{r})[0]
		s.mu.Lock()
		if r.RowKind == SASensorAuthUpdate {
			// Embedded activation frames use this same clock domain. Hardware
			// 1194 activates family29:35 at 1732 in S05 frame1733. Compressing
			// the gap to one increment per packet left it in the future (AA:
			// S05 frame1464), despite delivering the activation record.
			if len(r.Body) >= 6 && r.Body[1]&0x80 == 0 {
				captured := uint32(readMSBUintBits(r.Body, 9, 32))
				if captured > s.restorationWire().sensorSequence {
					s.restorationWire().sensorSequence = captured - 1
				}
			}
			r = s.restorationWire().sensorResponse(req.ServiceToken, r.Body)
		} else {
			r = s.restorationWire().response(req.ServiceToken, r.RowKind, r.Body)
		}
		s.mu.Unlock()
		if name == "ship-cinematic" && key.frame == 3373 {
			r.Body, err = guardianCinematicStartClock(r.Body)
			if err != nil {
				return err
			}
		}
		responses = append(responses, r)
	}
	responses, err = s.rewriteGuardianCharacter(ctx, responses)
	if err != nil {
		return err
	}
	if err := s.sendSelectedAccountResponsesAndWait(ctx, responses); err != nil {
		return err
	}
	s.mu.Lock()
	s.restorationSent["guardian-effect/"+name] = true
	s.mu.Unlock()
	slog.Info("guardian objective effect", "effect", name, "responses", len(responses))
	if name == "ship-ready" {
		return s.startGuardianShipLoad(ctx, req)
	}
	return nil
}
