package bap

import (
	"context"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const SchemaAccountPreferences uint32 = 0x80801716

// C02bd is exactly the client-writable schema at account root.5, not an
// unrestricted account update. Retail July 30 frame 2466 is 8718 bits plus
// two zero padding bits after the two-byte token. Sparse updates merge by
// presence; they cannot erase unrelated preferences.
func mergePreferences(previous, update []byte, handle uint32) ([]byte, error) {
	old, err := schemaFieldSpans(previous, handle)
	if err != nil {
		return nil, err
	}
	next, err := schemaFieldSpans(update, handle)
	if err != nil {
		return nil, err
	}
	if len(old) != len(next) {
		return nil, fmt.Errorf("preferences shape changed")
	}
	var w SchemaBitWriter
	for i, span := range next {
		f := selectedSchemas[handle].Fields[i%len(selectedSchemas[handle].Fields)]
		if f.Counted {
			return nil, fmt.Errorf("counted preferences unsupported")
		}
		switch {
		case !span.Present:
			copySchemaBits(&w, previous, old[i].Start, old[i].End)
		case f.Nested != 0 && old[i].Present:
			extract := func(data []byte, s selectedFieldSpan) []byte {
				var v SchemaBitWriter
				start := s.Start
				if f.Presence {
					start++
				}
				copySchemaBits(&v, data, start, s.End)
				return v.Bytes()
			}
			merged, err := mergePreferences(extract(previous, old[i]), extract(update, span), f.Nested)
			if err != nil {
				return nil, err
			}
			fields, err := schemaFieldSpans(merged, f.Nested)
			if err != nil {
				return nil, err
			}
			if f.Presence {
				w.WriteBit(true)
			}
			copySchemaBits(&w, merged, 0, fields[len(fields)-1].End)
		default:
			copySchemaBits(&w, update, span.Start, span.End)
		}
	}
	return w.Bytes(), nil
}

func accountPreferencesDelta(settings []byte) ([]byte, error) {
	var w SchemaBitWriter
	for field := range selectedSchemas[SchemaAccountInvestment].Fields {
		present := field == 5 && len(settings) > 0
		w.WriteBit(present)
		if present {
			spans, err := schemaFieldSpans(settings, SchemaAccountPreferences)
			if err != nil {
				return nil, err
			}
			copySchemaBits(&w, settings, 0, spans[len(spans)-1].End)
		}
	}
	return w.Bytes(), nil
}

// Called under s.mu after outbound resource projection. Track only character
// rows; inventory items and other players' public pages need no settings deltas.
func (s *Session) observeCharacterResourcesLocked(parent ResourceParent) {
	var token uint32
	switch parent.Type {
	case ResourceParentWorld:
		token = BAP7BTokenCharacterState
	case ResourceParentInvestment:
		token = selectedCharacterSummaryChildToken
	default:
		return
	}
	if s.characterResourceKeys == nil {
		s.characterResourceKeys = make(map[publicResourceKey]map[uint64]bool)
	}
	key := publicResourceKey{parent.Type, parent.Key}
	if parent.Flags&1 != 0 || s.characterResourceKeys[key] == nil {
		s.characterResourceKeys[key] = make(map[uint64]bool)
	}
	for _, child := range parent.Children {
		if child.Token != token {
			continue
		}
		if len(child.Body) == 0 {
			delete(s.characterResourceKeys[key], child.Key)
		} else {
			s.characterResourceKeys[key][child.Key] = true
		}
	}
}

func (s *Session) hasCharacterResource(parent uint32, account, character uint64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.characterResourceKeys[publicResourceKey{parent, account}][character]
}

func (s *Session) handleSettingsWrite(ctx context.Context, plain Plaintext) error {
	if s.role != "main" || s.server == nil || s.server.Store == nil || len(plain.Payload) < 3 || len(plain.Payload) > 1092 {
		return fmt.Errorf("invalid settings write")
	}
	update := plain.Payload[2:]
	if _, err := schemaFieldSpans(update, SchemaAccountPreferences); err != nil {
		return fmt.Errorf("settings schema: %w", err)
	}
	account, _, err := s.accountProjectionState(ctx)
	if err != nil {
		return err
	}
	store, err := s.server.Store.WithAccount(ctx, account.ID)
	if err != nil {
		return err
	}
	helmetMode, err := settingsHelmetMode(update)
	if err != nil {
		return err
	}
	settings, err := store.UpdateAccountPreferences(ctx, func(previous []byte) ([]byte, error) {
		if len(previous) == 0 {
			previous = []byte{0}
		}
		return mergePreferences(previous, update, SchemaAccountPreferences)
	}, helmetMode...)
	if err != nil {
		return err
	}
	body, err := accountPreferencesDelta(settings)
	if err != nil {
		return err
	}
	key, err := parseHexUint64(account.ParentKeyHex)
	if err != nil {
		return err
	}
	children := []ResourceChild{{Token: accountSummaryChildToken, Key: key, Body: body}}
	var messages []outboundMessage
	if len(helmetMode) > 0 {
		_, c, err := s.accountProjectionState(ctx)
		if err != nil {
			return err
		}
		appearance, err := db.CharacterAppearance(c.AppearanceJSON)
		if err != nil {
			return err
		}
		if appearance != nil {
			ck, err := parseHexUint64(c.RuntimeKeyHex)
			if err != nil {
				return err
			}
			appearanceBody := func(fields int) []byte {
				var w SchemaBitWriter
				w.WriteBit(false)
				w.WriteBit(false)
				w.WriteBit(true)
				copySchemaBits(&w, appearance, 0, db.CharacterAppearanceBits)
				for i := 3; i < fields; i++ {
					w.WriteBit(false)
				}
				return w.Bytes()
			}
			// First-login settings arrive before character selection. Persist
			// helmet mode, but only patch rows already installed on this stream:
			// a sparse appearance cannot initialize a keyed character record.
			if s.hasCharacterResource(ResourceParentInvestment, key, ck) {
				children = append(children, ResourceChild{Token: selectedCharacterSummaryChildToken, Key: ck, Body: appearanceBody(18)})
			}
			if s.hasCharacterResource(ResourceParentWorld, key, ck) {
				world, err := (ResourceList{Parents: []ResourceParent{{Type: ResourceParentWorld, Key: key, Sequence: s.nextResourceSeqForParent(ctx, ResourceParentWorld, key, 1), Children: []ResourceChild{{Token: BAP7BTokenCharacterState, Key: ck, Body: appearanceBody(5)}}}}}).MarshalPayload()
				if err != nil {
					return err
				}
				messages = append(messages, outboundEncryptedMessage(MsgResourceList, s.nextAppSeq(ctx), world))
			}
		}
	}
	seq := s.nextResourceSeqForParent(ctx, ResourceParentInvestment, key, 1)
	payload, err := (ResourceList{Parents: []ResourceParent{{Type: ResourceParentInvestment, Key: key, Sequence: seq, Children: children}}}).MarshalPayload()
	if err != nil {
		return err
	}
	messages = append(messages, outboundEncryptedMessage(MsgResourceList, s.nextAppSeq(ctx), payload), outboundEncryptedMessage(MsgGeneratedResponse, plain.Context, NewGeneratedStatus(GeneratedTokenSettingsWrite, seq<<4).Marshal()))
	return s.enqueueBatch(ctx, messages)
}

// settings.1.1.8 is independently located by the May 29 helmet-toggle deltas:
// account 05403000000000 (always) versus 05402800000000 (hide in social).
func settingsHelmetMode(body []byte) ([]uint8, error) {
	r := newBubbleReader(body)
	handle := SchemaAccountPreferences
	for depth, index := range []int{1, 1, 8} {
		spans, err := scanSelectedSchema(r, handle, -1, 0)
		if err != nil {
			return nil, err
		}
		span := spans[index]
		if !span.Present {
			return nil, nil
		}
		f := selectedSchemas[handle].Fields[index]
		r.Position = span.Start
		if f.Presence {
			r.Position++
		}
		if depth == 2 {
			mode := uint8(r.u(f.Width))
			if mode != investment.HelmetHideInSocial && mode != investment.HelmetAlwaysOn {
				return nil, fmt.Errorf("unsupported helmet mode %d", mode)
			}
			return []uint8{mode}, r.err
		}
		handle = f.Nested
	}
	return nil, nil
}
