package bap

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net"
	"sort"
)

const (
	demoVaultResourceParentType = 4
	demoVaultResourceParentKey  = 0x4000000007bad13f
	demoVaultAccountToken       = 0xb5df2907
	demoVaultSelectedToken      = 0xeb4b8439
	demoVaultItemToken          = 0x0eb6ac38

	demoVaultCapturedWeaponItemKey          = 0x60000019d4579372
	demoVaultCapturedWeaponSelectedChildKey = 0x200000000ef35ec8
	demoVaultCapturedWeaponFallbackSequence = 0x26
	demoCharacterEquippedPrimaryItemKey     = 0x60000019d4484597

	demoVaultCapturedWeaponItemKindRaw  = 0x8e0e
	demoCharacterEquippedPrimaryKindRaw = 0x8e17
	demoVaultProbeWeaponItemKindRaw     = 0x8e0f
	demoVaultItemKindValueBit           = 217
	demoVaultItemKindValueWidth         = 16
	demoVaultItemReferenceKindBeforeKey = 17

	// Captured from the 20260609-154432 vault run. The weapon deposit response
	// has the moved item key bit-packed into the b5df2907 child at this offset.
	demoVaultWeaponDepositItemKeyBit = 1059
)

const (
	itemKindRewriteModeCoherent       = "coherent"
	itemKindRewriteModeRuntimeOnly    = "runtime-only"
	itemKindRewriteModeReferencesOnly = "references-only"
)

type itemKindRewriteConfig struct {
	targetKey    uint64
	sourceKind   uint16
	overrideKind uint16
	mode         string
}

type resourceParentKey struct {
	parentType uint32
	parentKey  uint64
}

// KnownDemoCharacterItemRewriteModes returns item-kind rewrite policies for
// resource-list replay experiments.
func KnownDemoCharacterItemRewriteModes() []string {
	return []string{
		itemKindRewriteModeCoherent,
		itemKindRewriteModeRuntimeOnly,
		itemKindRewriteModeReferencesOnly,
	}
}

func IsKnownDemoCharacterItemRewriteMode(mode string) bool {
	for _, known := range KnownDemoCharacterItemRewriteModes() {
		if mode == known {
			return true
		}
	}
	return false
}

func (state *bapConnState) noteResourceSequences(frame capturedBAPFrame) {
	if frame.id != 0x7b {
		return
	}
	payload, err := frame.wirePayload()
	if err != nil {
		return
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return
	}
	state.noteResourceListSequences(list)
}

func (state *bapConnState) noteResourceListSequences(list ResourceList) {
	if state == nil {
		return
	}
	if state.resourceSequences == nil {
		state.resourceSequences = make(map[resourceParentKey]uint32)
	}
	for _, parent := range list.Parents {
		key := resourceParentKey{parentType: parent.Type, parentKey: parent.Key}
		if parent.Sequence >= state.resourceSequences[key] {
			state.resourceSequences[key] = parent.Sequence
		}
	}
}

func (state *bapConnState) nextResourceSequence(parentType uint32, parentKey uint64, fallback uint32) uint32 {
	if state == nil || state.resourceSequences == nil {
		return fallback
	}
	key := resourceParentKey{parentType: parentType, parentKey: parentKey}
	if current, ok := state.resourceSequences[key]; ok {
		return current + 1
	}
	return fallback
}

func (s *Server) maybeHandleDemoVaultCapturedWeaponTransfer(conn net.Conn, remote string, state *bapConnState, clientID uint16, context uint32, payload []byte) bool {
	if !s.ReplayDemoVaultGjallarhorn || state == nil || state.activityReplay || clientID != 0x0a {
		return false
	}
	request, ok := ParseVaultTransferRequest(payload)
	if !ok {
		return false
	}
	slog.Info("bap demo vault captured weapon transfer response",
		"remote", remote,
		"context", context,
		"transfer_op", fmt.Sprintf("0x%04x", request.Operation),
		"request_item_key", fmt.Sprintf("0x%016x", request.ItemKey),
		"request_tail", hex.EncodeToString(request.Tail),
		"demo_item_key", fmt.Sprintf("0x%016x", uint64(demoVaultCapturedWeaponItemKey)),
	)
	return s.sendDemoVaultCapturedWeaponUpdate(conn, remote, state, true, context, true, "demo-vault-captured-weapon-transfer")
}

func (s *Server) maybeSendDemoVaultCapturedWeaponMarker(conn net.Conn, remote string, state *bapConnState, clientID uint16, payload []byte) bool {
	if !s.ReplayDemoVaultGjallarhorn || state == nil || !state.activityReplay || state.demoVaultItemSent {
		return false
	}
	if clientID != 0x08 || capturedSelectedAccountRequestKind(payload) != 0x12 {
		return false
	}
	state.selectedAccount12s++
	ordinal := s.ReplayDemoVaultGjallarhornIncidentOrdinal
	if ordinal <= 0 {
		ordinal = 3
	}
	if state.selectedAccount12s < ordinal {
		return false
	}
	if s.ReplayCoordinator == nil {
		slog.Warn("bap demo vault captured weapon marker has no replay coordinator", "remote", remote)
		return false
	}
	main := s.ReplayCoordinator.demoVaultMainConnection()
	if main == nil || main.server == nil || main.state == nil || main.conn == nil {
		slog.Warn("bap demo vault captured weapon marker has no main connection",
			"remote", remote,
			"incident_ordinal", state.selectedAccount12s,
		)
		return false
	}
	slog.Info("bap demo vault captured weapon marker",
		"remote", remote,
		"main_remote", main.remote,
		"incident_ordinal", state.selectedAccount12s,
		"demo_item_key", fmt.Sprintf("0x%016x", uint64(demoVaultCapturedWeaponItemKey)),
	)
	ok := main.server.sendDemoVaultCapturedWeaponUpdate(main.conn, main.remote, main.state, false, 0, false, "demo-vault-captured-weapon-marker")
	if ok {
		state.demoVaultItemSent = true
	}
	return ok
}

func (s *Server) sendDemoVaultCapturedWeaponUpdate(conn net.Conn, remote string, state *bapConnState, includeStatus bool, statusContext uint32, force bool, reason string) bool {
	if state == nil {
		return false
	}
	if !state.cryptoReady {
		slog.Warn("bap demo vault captured weapon skipped before crypto ready", "remote", remote, "send_reason", reason)
		return false
	}
	if state.demoVaultItemSent && !force {
		return true
	}
	context := state.nextPushSeq
	sequence := state.nextResourceSequence(demoVaultResourceParentType, demoVaultResourceParentKey, demoVaultCapturedWeaponFallbackSequence)
	frames := []capturedBAPFrame{demoVaultCapturedWeaponFrame(context, sequence)}
	if includeStatus {
		frames = append(frames, demoVaultCapturedWeaponStatusFrame(statusContext, sequence))
	}
	state.demoVaultItemSent = true
	slog.Info("bap demo vault captured weapon push",
		"remote", remote,
		"send_reason", reason,
		"context", context,
		"status_context", statusContext,
		"include_status", includeStatus,
		"parent_type", demoVaultResourceParentType,
		"parent_key", fmt.Sprintf("0x%016x", uint64(demoVaultResourceParentKey)),
		"parent_sequence", sequence,
		"account_token", fmt.Sprintf("0x%08x", uint32(demoVaultAccountToken)),
		"selected_token", fmt.Sprintf("0x%08x", uint32(demoVaultSelectedToken)),
		"item_key", fmt.Sprintf("0x%016x", uint64(demoVaultCapturedWeaponItemKey)),
	)
	return s.sendCaptureReplayEncryptedFrameBatch(conn, remote, state, frames, false, reason)
}

func (s *Server) rewriteDemoVaultCapturedWeaponItemKind(frame capturedBAPFrame, payload []byte) ([]byte, bool) {
	if !s.ReplayDemoVaultGjallarhorn || s.ReplayDemoVaultItemKindOverride == 0 || frame.id != 0x7b {
		return payload, false
	}
	return rewriteResourceListItemKind(payload, itemKindRewriteConfig{
		targetKey:    demoVaultCapturedWeaponItemKey,
		sourceKind:   demoVaultCapturedWeaponItemKindRaw,
		overrideKind: s.ReplayDemoVaultItemKindOverride,
		mode:         itemKindRewriteModeCoherent,
	})
}

func (s *Server) rewriteDemoCharacterItemKind(frame capturedBAPFrame, payload []byte) ([]byte, bool) {
	if s.ReplayDemoCharacterItemKindOverride == 0 || frame.id != 0x7b {
		return payload, false
	}
	mode := s.ReplayDemoCharacterItemRewriteMode
	if mode == "" {
		mode = itemKindRewriteModeCoherent
	}
	return rewriteResourceListItemKind(payload, itemKindRewriteConfig{
		targetKey:    s.ReplayDemoCharacterItemTargetKey,
		sourceKind:   s.ReplayDemoCharacterItemSourceKind,
		overrideKind: s.ReplayDemoCharacterItemKindOverride,
		mode:         mode,
	})
}

func rewriteResourceListItemKind(payload []byte, cfg itemKindRewriteConfig) ([]byte, bool) {
	if cfg.targetKey == 0 || cfg.sourceKind == 0 || cfg.overrideKind == 0 || cfg.mode == "" {
		return payload, false
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return payload, false
	}

	rewritten := false
	for parentIndex := range list.Parents {
		parent := &list.Parents[parentIndex]
		for childIndex := range parent.Children {
			child := &parent.Children[childIndex]
			if cfg.mode != itemKindRewriteModeReferencesOnly && child.Token == demoVaultItemToken && child.Key == cfg.targetKey {
				if rewriteResourceListPrimaryItemKind(child.Body, cfg.sourceKind, cfg.overrideKind) {
					rewritten = true
				}
			}
			if cfg.mode != itemKindRewriteModeRuntimeOnly && rewriteResourceListItemReferences(child.Body, cfg.targetKey, cfg.sourceKind, cfg.overrideKind) > 0 {
				rewritten = true
			}
		}
	}
	if !rewritten {
		return payload, false
	}
	out, err := list.MarshalPayload()
	if err != nil {
		return payload, false
	}
	return out, true
}

func rewriteDemoVaultCapturedWeaponPrimaryItemKind(body []byte, override uint16) bool {
	return rewriteResourceListPrimaryItemKind(body, demoVaultCapturedWeaponItemKindRaw, override)
}

func rewriteResourceListPrimaryItemKind(body []byte, source uint16, override uint16) bool {
	if len(body)*8 < demoVaultItemKindValueBit+demoVaultItemKindValueWidth {
		return false
	}
	if current := readMSBUintBits(body, demoVaultItemKindValueBit, demoVaultItemKindValueWidth); current != uint64(source) {
		return false
	}
	writeMSBUintBits(body, demoVaultItemKindValueBit, demoVaultItemKindValueWidth, uint64(override))
	return true
}

func rewriteDemoVaultCapturedWeaponItemReferences(body []byte, override uint16) int {
	return rewriteResourceListItemReferences(body, demoVaultCapturedWeaponItemKey, demoVaultCapturedWeaponItemKindRaw, override)
}

func rewriteResourceListItemReferences(body []byte, targetKey uint64, source uint16, override uint16) int {
	bitLen := len(body) * 8
	if bitLen < 64+demoVaultItemReferenceKindBeforeKey {
		return 0
	}

	rewrites := 0
	for keyBit := 0; keyBit <= bitLen-64; keyBit++ {
		if readMSBUintBits(body, keyBit, 64) != targetKey {
			continue
		}
		kindBit := keyBit - demoVaultItemReferenceKindBeforeKey
		if kindBit < 0 || kindBit+demoVaultItemKindValueWidth > bitLen {
			continue
		}
		if current := readMSBUintBits(body, kindBit, demoVaultItemKindValueWidth); current != uint64(source) {
			continue
		}
		writeMSBUintBits(body, kindBit, demoVaultItemKindValueWidth, uint64(override))
		rewrites++
	}
	return rewrites
}

func findResourceListItemReferenceBits(body []byte, targetKey uint64, source uint16) []int {
	bitLen := len(body) * 8
	if bitLen < 64+demoVaultItemReferenceKindBeforeKey {
		return nil
	}
	var bits []int
	for keyBit := 0; keyBit <= bitLen-64; keyBit++ {
		if readMSBUintBits(body, keyBit, 64) != targetKey {
			continue
		}
		kindBit := keyBit - demoVaultItemReferenceKindBeforeKey
		if kindBit < 0 || kindBit+demoVaultItemKindValueWidth > bitLen {
			continue
		}
		if readMSBUintBits(body, kindBit, demoVaultItemKindValueWidth) == uint64(source) {
			bits = append(bits, kindBit)
		}
	}
	sort.Ints(bits)
	return bits
}

func demoVaultCapturedWeaponFrame(context uint32, sequence uint32) capturedBAPFrame {
	list := ResourceList{Parents: []ResourceParent{{
		Type:     demoVaultResourceParentType,
		Key:      demoVaultResourceParentKey,
		Sequence: sequence,
		Flags:    0,
		Children: []ResourceChild{{
			Token: demoVaultAccountToken,
			Key:   demoVaultResourceParentKey,
			Body:  demoVaultCapturedWeaponAccountBody(),
		}, {
			Token: demoVaultSelectedToken,
			Key:   demoVaultCapturedWeaponSelectedChildKey,
			Body:  demoVaultCapturedWeaponSelectedBody(),
		}},
	}}}
	return capturedBAPFrame{
		direction: "server_to_client",
		frameKind: 1,
		id:        0x7b,
		context:   context,
		resource:  &list,
	}
}

func demoVaultCapturedWeaponStatusFrame(context uint32, sequence uint32) capturedBAPFrame {
	payload := make([]byte, 9)
	binary.BigEndian.PutUint16(payload[0:2], 0x00c8)
	binary.BigEndian.PutUint16(payload[2:4], GeneratedTokenVaultTransfer)
	payload[4] = 0x18
	binary.BigEndian.PutUint32(payload[5:9], sequence<<4)
	return capturedBAPFrame{
		direction: "server_to_client",
		frameKind: 1,
		id:        0x0b,
		context:   context,
		payload:   payload,
	}
}

func demoVaultCapturedWeaponItemBody() []byte {
	body, err := hex.DecodeString(
		"b000000cea2bc9b940000000000000001e00000007000000038000c707780000000c0000000600000002ffff7f7f7f7f7f7f7f7f7f7f7f7f7f7f7fc08bc040000000000000000000000000000000000000000000000000000000000000000000002000000000000000100bfffbfffbfffbfffbfffbfffbfffbfffe0000000200000002000000020000000200000002000000020000000200000000",
	)
	if err != nil {
		panic(err)
	}
	return body
}

func demoVaultCapturedWeaponAccountBody() []byte {
	body, err := hex.DecodeString(
		"038000000e80000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000006383ac0000033a8af26e580000001c00000068000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000001c002600120018003c0000006dc000000000000000000",
	)
	if err != nil {
		panic(err)
	}
	return body
}

func demoVaultCapturedWeaponSelectedBody() []byte {
	body, err := hex.DecodeString(
		"14000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000017fff80000000000000006000000030000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000001300001c0d800000968000000035144c180000",
	)
	if err != nil {
		panic(err)
	}
	return body
}

func writeMSBUint64Bits(out []byte, startBit int, value uint64) {
	writeMSBUintBits(out, startBit, 64, value)
}

func writeMSBUintBits(out []byte, startBit int, width int, value uint64) {
	for i := 0; i < width; i++ {
		bit := byte((value >> (width - 1 - i)) & 1)
		bitIndex := startBit + i
		byteIndex := bitIndex / 8
		mask := byte(1 << (7 - bitIndex%8))
		if bit == 0 {
			out[byteIndex] &^= mask
		} else {
			out[byteIndex] |= mask
		}
	}
}

func readMSBUintBits(data []byte, startBit int, width int) uint64 {
	var out uint64
	for i := 0; i < width; i++ {
		bitIndex := startBit + i
		bit := (data[bitIndex/8] >> (7 - bitIndex%8)) & 1
		out = (out << 1) | uint64(bit)
	}
	return out
}
