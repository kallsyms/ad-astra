package bap

import (
	"context"
	"fmt"
	"os"
	"sync"
)

const devilsPrivateSceneSource = "captures/ps3/analysis/20260918-devils-lair/private-scenes.jsonl"

var devilsBlastScene = sync.OnceValues(func() ([]byte, error) {
	path, err := resolveRepoRelativePath(devilsPrivateSceneSource)
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	frame, err := parseFixtureFrame(raw)
	if err != nil {
		return nil, err
	}
	if frame.ID != int(MsgSelectedAccountResp) || frame.FrameOrder != 8770 || frame.ConnIndex != 1 {
		return nil, fmt.Errorf("unexpected Devils' Lair private scene")
	}
	row, err := ParseSelectedAccountResponse(frame.Payload)
	if err != nil {
		return nil, err
	}
	if row.RowKind != SASensorAuthUpdate {
		return nil, fmt.Errorf("private scene is not sensor state")
	}
	// Keep the newly entered encounter, not recorded player progress or earlier waves.
	return devilsBlastInitial(row.Body)
})

func (s *Session) handleDevilsPrivateBubble(ctx context.Context, req SelectedAccountRequest) (bool, error) {
	if s.activity == nil || s.activity.kind != "devils-lair" || s.restorationSocket != 1 || !s.lunarTransition.crossed {
		return false, nil
	}
	selector, schema, ok := selectedAccountSchemaBody(req)
	if !ok || selector != 0 {
		return false, nil
	}
	s.mu.Lock()
	active := s.restorationSent["devils-private-bubbles"]
	if !active && req.Kind == SAClientAuthoritativeDataUpdate {
		if d, valid := parseBubbleDelta(schema); valid && d.Requested != nil && d.Requested.Index == 16 && d.Requested.Hash == 0xf70c9918 {
			active = true
			s.restorationSent["devils-private-bubbles"] = true
		}
	}
	s.mu.Unlock()
	if !active {
		return false, nil
	}
	return s.handlePrivateBubble(ctx, req, schema, func(ref bubbleReference) ([]byte, error) {
		var scene []byte
		var err error
		switch {
		case ref.Index == 16 && ref.Hash == 0xf70c9918:
			scene, err = devilsBlastScene()
		case ref.Index == 168 && ref.Hash == 0x37565730:
			scene, err = devilsSepiksScene()
		default:
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		rows := s.rewriteRestorationSharedState(s.rewriteSelectedAccountResponsesWithSetup([]SelectedAccountResponse{{Body: append([]byte(nil), scene...)}}))
		return rows[0].Body, nil
	})
}

// Local constructors and named global dependencies come from the authored
// roster. Global sequences are initialized without starting them.
func devilsSepiksScene() ([]byte, error) {
	local, err := generatedDevilsLairSepiksInitial(nil)
	if err != nil {
		return nil, err
	}
	global, err := devilsLairSepiksGlobalInitial()
	if err != nil {
		return nil, err
	}
	var w SchemaBitWriter
	w.WriteUint(0, 8)
	w.WriteBit(false)
	w.WriteUint(0, 32)
	// New scene streams must open the native manager gate (+0x614).
	// With false, 0x1df690 returns before reading any constructor record.
	w.WriteBit(true)
	seen := map[StorySensorKey]bool{}
	for _, body := range [][]byte{global, local} {
		parsed, err := parseSensorInitializationRecords(body)
		if err != nil {
			return nil, err
		}
		for _, r := range parsed.Records {
			if seen[r.Key] {
				return nil, fmt.Errorf("duplicate Sepiks constructor %+v", r.Key)
			}
			seen[r.Key] = true
			w.WriteBit(true)
			w.WriteUint(uint64(r.Key.Key), 32)
			w.WriteUint(uint64(r.Key.Variant+1), 7)
			w.WriteUint(uint64(r.Key.Index+32768), 16)
			w.WriteUint(uint64(r.Bits), 32)
			writeOpaqueBits(&w, r.Data, r.Bits)
		}
	}
	w.WriteBit(false)
	return w.Bytes(), nil
}
