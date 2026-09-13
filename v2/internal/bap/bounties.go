package bap

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"github.com/kallsyms/d1-server/v2/internal/db"
)

// Bounty rows have no gear plugs. Reusing the inventory's first armor row
// would carry unrelated talent references into the bounty.
// This neutral 80801732 row matches July 30 frame 11323 byte-for-byte.
func buildBountyRuntimeRow(key uint64, kind uint16) ([]byte, bool) {
	selector := uint64(0)
	switch kind {
	case 0x96fe:
		selector = 388
	case 0x96f3:
		selector = 377
	default:
		return nil, false
	}
	var w SchemaBitWriter
	optional := func(v uint64, n int) { w.WriteBit(true); w.WriteUint(v, n) }
	optional(key, 64)
	w.WriteBit(true)
	w.WriteUint(0, 64)
	w.WriteUint(1, 2)
	w.WriteBit(true)
	optional(0x80000000, 32)
	optional(0x80000000, 32)
	optional(0x8000, 16)
	optional(uint64(kind), 16)
	w.WriteBit(true)
	w.WriteBit(true)
	for i := 0; i < 3; i++ {
		optional(0x80000000, 32)
	}
	optional(0x7fff, 16)
	w.WriteBit(true)
	for i := 0; i < 5; i++ {
		w.WriteUint(0x7f7f7f, 24)
	}
	optional(0x7fff, 16)
	w.WriteBit(true)
	for i := 0; i < 36; i++ {
		w.WriteUint(0, 8)
	}
	w.WriteBit(true)
	for i := 0; i < 8; i++ {
		w.WriteUint(0, 8)
	}
	optional(0, 8)
	w.WriteBit(true)
	w.WriteUint(0x8000+selector, 16)
	for i := 1; i < 8; i++ {
		w.WriteUint(0x7fff, 16)
	}
	w.WriteBit(true)
	for i := 0; i < 8; i++ {
		w.WriteUint(0x80000000, 32)
	}
	return w.Bytes(), true
}

func (s *Session) handleRewardPackageUse(ctx context.Context, plain Plaintext) error {
	r, ok := ParseUseRewardPackageRequest(plain.Payload)
	if !ok {
		return fmt.Errorf("malformed reward-package request")
	}
	// Preserve only the exact historical stack-package probe. Arbitrary
	// nonzero item keys must never fall through to the Chroma grant.
	sterling, _ := hex.DecodeString("019200000000000000004af14000000080")
	if bytes.Equal(plain.Payload, sterling) {
		return s.sendItemReceivedForGeneratedPackageUse(ctx, plain)
	}
	if s.role != "main" || s.server == nil || s.server.Store == nil || !r.HasKey || r.PackageKey == 0 || r.Count != 1 {
		return s.sendBountyStatus(ctx, plain.Context, 1)
	}
	cid, err := s.selectedCharacterID(ctx)
	if err != nil {
		return err
	}
	a, _, err := s.server.Store.SelectedAccount(ctx)
	if err != nil {
		return err
	}
	claim, applied, err := s.server.Store.ClaimBounty(ctx, a.ID, cid, fmt.Sprintf("%016x", r.PackageKey), r.RawKind)
	if err != nil {
		slog.Info("bounty claim rejected", "key", fmt.Sprintf("%016x", r.PackageKey), "reason", err)
		return s.sendBountyStatus(ctx, plain.Context, 1)
	}
	slog.Info("bounty redeemed", "receipt", claim, "applied", applied)
	progress, err := s.server.Store.ListRewardProgressions(ctx, cid)
	if err != nil {
		return err
	}
	// A minimal selected delta triggers the authoritative projection, including
	// cleared slots, history, and current reward balances on retry. A repeated
	// deletion of an already absent row is not a valid client update.
	list := ResourceList{Parents: []ResourceParent{{Type: 4, Key: defaultAccountParentKey, Sequence: s.nextResourceSeq(ctx), Children: []ResourceChild{{Token: selectedCharacterSummaryChildToken, Key: selectedCharacterResourceKey, Body: buildBountyProgressionDelta(progress, nil)}}}}}
	body, err := list.MarshalPayload()
	if err != nil {
		return err
	}
	body, err = ProjectPersistedQuestProgress(ctx, s.server.Store, cid, body)
	if err != nil {
		return err
	}
	award := outboundEncryptedMessage(MsgResourceList, s.nextAppSeq(ctx), body)
	if applied {
		award.bountyClaimKey = r.PackageKey
	}
	return s.enqueueBatch(ctx, []outboundMessage{award, outboundEncryptedMessage(MsgGeneratedResponse, plain.Context, NewGeneratedStatus(GeneratedTokenUseRewardPackage, 0).Marshal())})
}
func (s *Session) sendBountyStatus(ctx context.Context, contextID uint32, status uint32) error {
	return s.enqueue(ctx, outboundEncryptedMessage(MsgGeneratedResponse, contextID, NewGeneratedStatus(GeneratedTokenUseRewardPackage, status).Marshal()))
}

// 80801714.root.8: seven-bit length followed by 127 sparse 8080176b
// progression entries. root.11: 2048 optional two-bit history states.
func buildBountyProgressionDelta(progress []db.RewardProgression, claims []db.BountyClaim) []byte {
	bySlot := map[int][3]int32{}
	for _, p := range progress {
		bySlot[p.Slot] = p.Values
	}
	history := map[int]bool{}
	for _, c := range claims {
		history[c.Definition.HistoryIndex] = true
	}
	var w SchemaBitWriter
	for field := 0; field < 18; field++ {
		switch {
		case field == 8 && len(bySlot) > 0:
			w.WriteBit(true)
			w.WriteUint(uint64(progress[0].EntryCount), 7)
			for slot := 0; slot < 127; slot++ {
				v, ok := bySlot[slot]
				for _, x := range v {
					w.WriteBit(ok)
					if ok {
						w.WriteUint(uint64(uint32(x)+0x80000000), 32)
					}
				}
				w.WriteBit(false)
			}
		case field == 11 && len(history) > 0:
			w.WriteBit(true)
			for slot := 0; slot < 2048; slot++ {
				w.WriteBit(history[slot])
				if history[slot] {
					w.WriteUint(3, 2)
				}
			}
		default:
			w.WriteBit(false)
		}
	}
	return w.Bytes()
}

func projectBountyRedemptions(ctx context.Context, store *db.Store, cid string, payload []byte) ([]byte, error) {
	claims, err := store.ListBountyClaims(ctx, cid)
	if err != nil {
		return nil, err
	}
	progress, err := store.ListRewardProgressions(ctx, cid)
	if err != nil {
		return nil, err
	}
	if len(claims) == 0 && len(progress) == 0 {
		return payload, nil
	}
	refs, err := store.ListSelectedItemReferences(ctx, cid)
	if err != nil {
		return nil, err
	}
	occupied := map[int]bool{}
	for _, r := range refs {
		occupied[r.Slot] = true
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return nil, err
	}
	for pi := range list.Parents {
		p := &list.Parents[pi]
		if p.Type != 4 || p.Key != defaultAccountParentKey {
			continue
		}
		summary := false
		progressionUpdate := false
		for _, ch := range p.Children {
			summary = summary || ch.Token == selectedCharacterSummaryChildToken
			if ch.Token == selectedCharacterSummaryChildToken && selectedProgressionPresent(ch.Body) {
				progressionUpdate = true
			}
		}
		for _, claim := range claims {
			key, e := parseHexUint64(claim.RuntimeKeyHex)
			if e != nil {
				return nil, e
			}
			// Suppress stale creations on login; deleting an unknown runtime row
			// is not valid initialization. Suppress captured tombstones too.
			// The validated live claim adds its tombstone after projection.
			kept := p.Children[:0]
			for _, ch := range p.Children {
				if ch.Token == runtimeItemChildToken && ch.Key == key {
					continue
				}
				kept = append(kept, ch)
			}
			p.Children = kept
			if summary && !occupied[claim.Slot] {
				kind, key, zero := uint16(0x7fff), uint64(0), int32(0)
				body, e := BuildSelectedReferenceEntriesBody([]SelectedReferenceEntry{{Slot: claim.Slot, Kind: &kind, Key: &key, Meta: [3]*int32{&zero, &zero, nil}}})
				if e != nil {
					return nil, e
				}
				p.Children = appendUniqueSelected(p.Children, body)
			}
		}
		if progressionUpdate {
			p.Children = appendUniqueSelected(p.Children, buildBountyProgressionDelta(progress, claims))
		}
	}
	return list.MarshalPayload()
}

// Recognize the native sparse progression forms: fields 0..2 absent,
// optional selected references (field 3) and 808019ff (field 4), then
// optional activity status (field 6), fields 5/7 absent and field 8 present.
// Preserve the native initialization order: do not introduce field 8 during
// the earlier inventory snapshot, which only installs item membership.
func selectedProgressionPresent(body []byte) bool {
	r := newBubbleReader(body)
	for i := 0; i < 3; i++ {
		if r.bit() {
			return false
		}
	}
	if r.bit() {
		if r.bit() {
			r.u(32)
		}
		if r.bit() {
			for i := 0; i < 320; i++ {
				for _, width := range []int{16, 64, 32, 32, 32} {
					if r.bit() {
						r.u(width)
					}
				}
			}
		}
	}
	// 808019ff: two optional i16s, then 16 sparse 80801a02 entries.
	if r.bit() {
		for i := 0; i < 2; i++ {
			if r.bit() {
				r.u(16)
			}
		}
		if r.bit() {
			for i := 0; i < 16; i++ {
				for _, width := range []int{16, 32, 4, 2} {
					if r.bit() {
						r.u(width)
					}
				}
			}
		}
	}
	if r.bit() { // root.5 is not decoded here.
		return false
	}
	if r.bit() { // root.6: 808017b9 activity status, including its final bool.
		for _, width := range []int{16, 16, 32, 32, 64, 1} {
			r.u(width)
		}
	}
	if r.bit() { // root.7 is not decoded here.
		return false
	}
	present := r.bit()
	return r.err == nil && present
}
func appendUniqueSelected(children []ResourceChild, body []byte) []ResourceChild {
	kept := children[:0]
	for _, ch := range children {
		if ch.Token == selectedCharacterSummaryChildToken && ch.Key == selectedCharacterResourceKey && bytes.Equal(ch.Body, body) {
			continue
		}
		kept = append(kept, ch)
	}
	return append(kept, ResourceChild{Token: selectedCharacterSummaryChildToken, Key: selectedCharacterResourceKey, Body: body})
}

// Capture-supported solo Patrol adapter, not a general combat decoder.
// The client world authority reports a kill once with the 606/1484/1893
// family. Damage/medal companion incidents are not additional kills.
func classifyPatrolBountyIncident(in StoryIncident) (string, string) {
	has := func(want uint16) bool {
		for _, v := range in.Events {
			if v == want {
				return true
			}
		}
		return false
	}
	if len(in.Arguments) != 0 || len(in.Payload) < 176 || len(in.Payload) > 220 || len(in.Payload)%4 != 0 || readMSBUintBits(in.Payload, 32, 3) != 2 || !has(606) {
		return "", ""
	}
	event := ""
	if has(1484) && has(1893) && has(3044) && !has(1662) {
		event = "kill"
	} else if has(1662) && has(2184) && !has(1893) {
		event = "death"
	}
	if event == "" {
		return "", ""
	}
	// Four-byte report serial is stable across retransmitted incident bodies.
	// Its session scope is the admitted launch, shared across bubble sockets.
	return event, hex.EncodeToString(in.Payload[:4])
}
func (s *Session) handlePatrolBountyIncident(ctx context.Context, a *activityInstance, req SelectedAccountRequest) error {
	if req.Kind != SAIncident || s.restorationSocket < 2 {
		return nil
	}
	in, err := DecodeStoryIncident(req.Marshal()[21:])
	if err != nil {
		return nil
	}
	event, serial := classifyPatrolBountyIncident(in)
	if event == "" {
		return nil
	}
	parts := strings.SplitN(a.owner, "/", 2)
	if len(parts) != 2 {
		return fmt.Errorf("invalid activity owner")
	}
	character, err := s.server.Store.Character(ctx, parts[1])
	if err != nil {
		return err
	}
	// The reporting character key is present at bit 35 in all 348 kill and
	// four death reports in the reference. Do not credit another character.
	reportKey := fmt.Sprintf("%016x", readMSBUintBits(in.Payload, 35, 64))
	if character.AccountID != parts[0] || reportKey != character.RuntimeKeyHex {
		return nil
	}
	states, err := s.server.Store.ListQuestProgress(ctx, parts[1])
	if err != nil {
		return err
	}
	for _, state := range states {
		if state.Definition.RawKind != 0x96fe || state.ObjectivesComplete {
			continue
		}
		mode, value := "increment", int32(1)
		if event == "death" {
			mode, value = "set", 0
		}
		p, applied, e := s.server.Store.ApplyQuestProgress(ctx, db.QuestProgressMutation{CharacterID: parts[1], RuntimeKeyHex: state.RuntimeKeyHex, EventID: "patrol:" + a.id + ":" + event + ":" + serial, Mode: mode, Objectives: []db.QuestObjectiveChange{{Hash: 1730759188, Value: value}}})
		if e != nil {
			return e
		}
		slog.Info("bounty combat incident", "event", event, "serial", serial, "applied", applied, "progress", p.Values[0])
		// Even a duplicate can retry a previously failed delivery.
		data, _ := json.Marshal(map[string]string{"character_id": parts[1]})
		for _, main := range s.server.Registry.sessionsForRole("main") {
			if e = main.pushPersistedQuestProgress(ctx, data); e != nil {
				return e
			}
		}
	}
	return nil
}

// Only the authoritative claim path sets outboundMessage.bountyClaimKey.
// Capture rows, including old deletions, are filtered before this operation.
func appendBountyClaimTombstone(payload []byte, key uint64) ([]byte, error) {
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return nil, err
	}
	for i := range list.Parents {
		p := &list.Parents[i]
		if p.Type == 4 && p.Key == defaultAccountParentKey {
			p.Children = append([]ResourceChild{{Token: runtimeItemChildToken, Key: key}}, p.Children...)
			return list.MarshalPayload()
		}
	}
	return nil, fmt.Errorf("bounty claim missing account parent")
}
