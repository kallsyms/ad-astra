package bap

import (
	"context"
	"fmt"
	"time"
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
	var batch []outboundMessage
	var last uint32
	for _, row := range []struct{ parent, character, account uint32 }{
		{ResourceParentWorld, BAP7BTokenCharacterState, BAP7BTokenType0Link},
		{ResourceParentCompactActivity, BAP7BTokenCompactActivity, BAP7BTokenType2Link},
		{ResourceParentInvestment, selectedCharacterSummaryChildToken, accountSummaryChildToken},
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
				children = append(children, ResourceChild{Token: runtimeItemChildToken, Key: key})
			}
		}
		// P0/P2 field 1 and P4 field 3 are the selected-character key.
		var body []byte
		if row.parent == ResourceParentInvestment {
			var w SchemaBitWriter
			for i := range selectedSchemas[SchemaAccountInvestment].Fields {
				w.WriteBit(i == 3)
				if i == 3 {
					w.WriteUint(0, 64)
				}
			}
			body = w.Bytes()
		} else {
			body = make([]byte, 9)
			body[0] = 0x40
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
	s.mu.Lock()
	s.publicResources = nil
	s.generatedTokenCounts = make(map[uint16]int)
	s.guardianParticipationStage = 0
	s.createFlowActive, s.pendingCreateRoster = false, false
	s.createdCharacterID = ""
	s.createAckGateResourcePending, s.createAckGateSeen = false, 0
	s.ackGateResourcePending, s.ackGateResourcesSent, s.ackGateSeen = false, false, 0
	s.directorResourcePushed, s.activityPrepResourcesPushed = false, false
	s.postDirector02BEArmed, s.postDirector02BEMapResources = false, false
	s.pendingDirectorStatus20, s.pendingDirector0068 = false, false
	s.pendingDirectorStatus20Context, s.pendingDirector0068Context, s.pendingDirector0068Ordinal = 0, 0, 0
	s.mu.Unlock()
	if s.server.Registry != nil {
		s.server.Registry.noteCharacterSelected(time.Now(), s.registryAccountID())
	}
	return nil
}
