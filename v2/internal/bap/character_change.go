package bap

import (
	"context"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

// Change-character invalidates client caches, not inventory ownership. Retail
// 20260529-001245, C01f900 context 46, clears P0/P2 selection then P4 inventory
// and selection; completion fences the last P4 resource sequence.
func (s *Session) handleChangeCharacter(ctx context.Context, plain Plaintext) error {
	req, ok := ParseChangeCharacterRequest(plain.Payload)
	if !ok || req.Tail != 0 || s.role != "main" || s.server == nil || s.server.Store == nil {
		return fmt.Errorf("invalid change-character request")
	}
	a, c, err := s.accountProjectionState(ctx)
	if err != nil || c.ID == "" {
		return fmt.Errorf("change-character requires selected character: %v", err)
	}
	s.mu.Lock()
	oldDetails := peerDetailsCharacterLifetime{character: c.ID, generation: s.resourceActivity.Generation}
	s.mu.Unlock()
	ak, err := parseHexUint64(a.ParentKeyHex)
	if err != nil {
		return err
	}
	ck, err := parseHexUint64(c.RuntimeKeyHex)
	if err != nil {
		return err
	}
	items, err := s.server.Store.ItemsForCharacter(ctx, c.ID)
	if err != nil {
		return err
	}
	build := s.server.clientBuild
	worldToken := uint32(BAP7BTokenCharacterState)
	profileToken := uint32(selectedCharacterSummaryChildToken)
	itemToken := uint32(runtimeItemChildToken)
	if build == bapwire.ClientBuildOrbis56578 {
		worldToken, profileToken, itemToken = orbisWorldCharacterChecksum, orbisProfileChecksum, orbisItemChecksum
	}
	var batch []outboundMessage
	var last uint32
	for _, row := range []struct{ parent, character, account uint32 }{
		{ResourceParentWorld, worldToken, BAP7BTokenType0Link},
		{ResourceParentCompactActivity, compactActivityChecksum(build), BAP7BTokenType2Link},
		{ResourceParentInvestment, profileToken, accountInvestmentChecksum(build)},
	} {
		children := []ResourceChild{{Token: row.character, Key: ck}}
		if row.parent == ResourceParentInvestment {
			for _, item := range items {
				if item.Container == "vault" {
					continue
				}
				key, err := parseHexUint64(item.RuntimeKeyHex)
				if err != nil {
					return err
				}
				children = append(children, ResourceChild{Token: itemToken, Key: key})
			}
		}
		// P0/P2 field 1 and P4 field 3 are the selected-character key.
		var body []byte
		if row.parent == ResourceParentInvestment {
			var w SchemaBitWriter
			for i := range accountInvestmentFieldCount(build) {
				w.WriteBit(i == 3)
				if i == 3 {
					w.WriteUint(0, 64)
				}
			}
			body = w.Bytes()
		} else {
			var deselected uint64
			body = (bapwire.AccountCharacterLinks{SelectedCharacter: &deselected}).Marshal()
		}
		children = append(children, ResourceChild{Token: row.account, Key: ak, Body: body})
		last = s.nextResourceSeqForParent(ctx, row.parent, ak, 1)
		payload, err := (ResourceList{Parents: []ResourceParent{{Type: row.parent, Key: ak, Sequence: last, Children: children}}}).MarshalPayload()
		if err != nil {
			return err
		}
		batch = append(batch, outboundMessage{frameKind: FrameKindEncrypted, msgID: MsgResourceList, context: s.nextAppSeq(ctx), payload: payload, invalidateSelectedResources: true})
	}
	batch = append(batch, outboundMessage{frameKind: FrameKindEncrypted, msgID: MsgGeneratedResponse, context: plain.Context, payload: NewGeneratedStatus(GeneratedTokenChangeCharacter, last<<4).Marshal()})
	if err := s.enqueueBatch(ctx, batch); err != nil {
		return err
	}
	s.resourcePublishMu.Lock()
	s.mu.Lock()
	s.publicResources = nil
	s.generatedTokenCounts = make(map[uint16]int)
	// Keep this lease generation until its activity finishes C0e/C1a. A new
	// selection advances it, so an old socket cannot become current again.
	s.resourceActivity = activityResourceState{
		Generation: s.resourceActivity.Generation, CharacterDeselected: true,
		Activity: bapwire.ActivitySelection{ActivityIndex: -1, Unknown02: -1},
	}
	s.createFlowActive, s.pendingCreateRoster = false, false
	s.createdCharacterID = ""
	s.ackGateResourcePending, s.ackGateResourcesSent, s.ackGateSeen = false, false, 0
	s.directorResourcePushed = false
	s.pendingDirectorStatus20, s.pendingDirector0068 = false, false
	s.pendingDirectorStatus20Context, s.pendingDirector0068Context = 0, 0
	s.mu.Unlock()
	s.resourcePublishMu.Unlock()
	s.invalidateCachedCharacter()
	if s.server.Registry != nil {
		s.server.Registry.noteCharacterSelected(time.Now(), s.registryAccountID())
	}
	s.revokeCharacterPeerDetails(ctx, oldDetails)
	return nil
}
