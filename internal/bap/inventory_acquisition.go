package bap

import (
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

const (
	inventoryAcquisitionDiagnosticPushMode      = "inventory-acquisition-diagnostic"
	inventoryAcquisitionMeta3DiagnosticPushMode = "inventory-acquisition-meta3-diagnostic"
	inventoryAcquisitionSelectedPushMode        = "inventory-acquisition-selected-diagnostic"
	inventoryGearAcquisitionDiagnosticPushMode  = "inventory-gear-acquisition-diagnostic"

	// Captured from captures/ps3/traffic/20260616-161919 at 17:18:14.978,
	// BAP 0x7b context 755. This is the third Sterling Treasure item grant.
	inventoryAcquisitionCapturedContext  = 755
	inventoryAcquisitionCapturedSequence = 0x18b
	inventoryAcquisitionFallbackSequence = inventoryAcquisitionCapturedSequence
	inventoryAcquisitionItemKey          = 0x60000019d5b18807
	inventoryAcquisitionItemKind         = 0x954b
	inventoryAcquisitionSelectedSlot     = 59
	inventoryAcquisitionSelectedCount    = 112
	inventoryAcquisitionSelectedMeta2    = 1
	inventoryAcquisitionSelectedMeta3    = 109
	inventoryAcquisitionSelectedMeta4    = 0
	inventoryAcquisitionSelectedBodyLen  = 0x132
	inventoryAcquisitionItemBodyLen      = 0x9b

	// Captured from captures/ps3/traffic/20260616-161919 at 17:15:57.905,
	// BAP 0x7b context 733. This is a gear grant later targeted by 0x0193.
	inventoryGearAcquisitionCapturedContext  = 733
	inventoryGearAcquisitionCapturedSequence = 0x17a
	inventoryGearAcquisitionFallbackSequence = inventoryGearAcquisitionCapturedSequence
	inventoryGearAcquisitionItemKey          = 0x60000019d5aac2d8
	inventoryGearAcquisitionItemKind         = 0x8145
	inventoryGearAcquisitionSelectedSlot     = 44
	inventoryGearAcquisitionSelectedCount    = 99
	inventoryGearAcquisitionSelectedMeta2    = 1
	inventoryGearAcquisitionSelectedMeta3    = 98
	inventoryGearAcquisitionItemBodyLen      = 0x9b
	inventoryRuntimeItemKeyBit               = 0x1

	inventoryAcquisitionCapturedPayloadHex = "" +
		"00000001000000044000000007bad13f0000018b0000000002" +
		"eb4b8439200000000ef35ec800000132" +
		"1c00000384000180000003c0000037819623600000007000000dc0000000" +
		"00000000002fffec00000006000000000000000000000000000000000000" +
		"00000000000000000006552ec0000033ab63100f80000001c00000368000" +
		"000000000000000000000000000000000000000000000000000000000000" +
		"000000000000000000000000000000000000000000000000000000000000" +
		"000000000000000000000000000000000000000000000000000000000000" +
		"000000000000000000000000000000000000000000000000000000000000" +
		"000000000000000000000000000000000000000000000000000000000000" +
		"00000000000000000000038009c024c000003008d8000006da3008f80000" +
		"06ea300918000006f400000000980001ad2c000065b400000001a8c79f18" +
		"700000066000" +
		"0eb6ac3860000019d5b188070000009b" +
		"b000000cead8c403c0000000000000001e00000003000000518000caa5f8" +
		"0000000c000000060000000300117f7f7f7f7f7f7f7f7f7f7f7f7f7f7fc2" +
		"1f4040000000000040400000000000000000000000000000000000000000" +
		"0000000000000032d0a02020004000100bfffbfffbfffbfffbfffbfffbff" +
		"fbfffe000000020000000200000002000000020000000200000002000000" +
		"0200000000"

	inventoryGearAcquisitionItemBodyHex = "" +
		"b000000cead5616c40000000000000001e00000017000000058000c0a2f800" +
		"00000c0000000600000003000f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7fc01340" +
		"00808000000000000000000000000000000000000000000000000000000000" +
		"000000002bc0168000000000100bfffbfffbfffbfffbfffbfffbfffbfffe00" +
		"00000200000002000000020000000200000002000000020000000200000000"
)

type inventoryAcquisitionSelectedOptions struct {
	Meta               [3]*int32
	IncludeAcquisition bool
}

func defaultInventoryAcquisitionSelectedOptions() inventoryAcquisitionSelectedOptions {
	meta0 := int32(inventoryAcquisitionSelectedMeta2)
	meta1 := int32(inventoryAcquisitionSelectedMeta3)
	meta2 := int32(inventoryAcquisitionSelectedMeta4)
	return inventoryAcquisitionSelectedOptions{
		Meta:               [3]*int32{&meta0, &meta1, &meta2},
		IncludeAcquisition: true,
	}
}

func inventoryAcquisitionDiagnosticPushes(state *bapConnState) ([]appPush, error) {
	sequence := inventoryAcquisitionNextSequence(state)
	payload, err := inventoryAcquisitionDiagnosticPayload(sequence)
	if err != nil {
		return nil, err
	}
	return []appPush{{bapID: 0x7b, payload: payload}}, nil
}

func inventoryAcquisitionMeta3DiagnosticPushes(state *bapConnState) ([]appPush, error) {
	return inventoryAcquisitionSelectedPushes(state, defaultInventoryAcquisitionSelectedOptions())
}

func inventoryAcquisitionSelectedPushes(state *bapConnState, options inventoryAcquisitionSelectedOptions) ([]appPush, error) {
	sequence := inventoryAcquisitionNextSequence(state)
	var pushes []appPush
	if options.IncludeAcquisition {
		acquisitionPayload, err := inventoryAcquisitionDiagnosticPayload(sequence)
		if err != nil {
			return nil, err
		}
		pushes = append(pushes, appPush{bapID: 0x7b, payload: acquisitionPayload})
		sequence++
	}
	selectedPayload, err := inventoryAcquisitionSelectedDeltaPayload(sequence, options.Meta)
	if err != nil {
		return nil, err
	}
	pushes = append(pushes, appPush{bapID: 0x7b, payload: selectedPayload})
	return pushes, nil
}

func inventoryGearAcquisitionDiagnosticPushes(state *bapConnState) ([]appPush, error) {
	sequence := inventoryGearAcquisitionNextSequence(state)
	payload, err := inventoryGearAcquisitionDiagnosticPayload(sequence)
	if err != nil {
		return nil, err
	}
	return []appPush{{bapID: 0x7b, payload: payload}}, nil
}

func inventoryAcquisitionNextSequence(state *bapConnState) uint32 {
	if state != nil {
		return state.nextResourceSequence(demoVaultResourceParentType, demoVaultResourceParentKey, inventoryAcquisitionFallbackSequence)
	}
	return uint32(inventoryAcquisitionFallbackSequence)
}

func inventoryGearAcquisitionNextSequence(state *bapConnState) uint32 {
	if state != nil {
		return state.nextResourceSequence(demoVaultResourceParentType, demoVaultResourceParentKey, inventoryGearAcquisitionFallbackSequence)
	}
	return uint32(inventoryGearAcquisitionFallbackSequence)
}

func inventoryAcquisitionDiagnosticPayload(sequence uint32) ([]byte, error) {
	payload, err := hex.DecodeString(inventoryAcquisitionCapturedPayloadHex)
	if err != nil {
		return nil, fmt.Errorf("decode inventory acquisition diagnostic payload: %w", err)
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return nil, fmt.Errorf("parse inventory acquisition diagnostic payload: %w", err)
	}
	if err := validateInventoryAcquisitionDiagnosticList(list); err != nil {
		return nil, err
	}
	list.Parents[0].Sequence = sequence
	out, err := list.MarshalPayload()
	if err != nil {
		return nil, fmt.Errorf("marshal inventory acquisition diagnostic payload: %w", err)
	}
	return out, nil
}

func inventoryAcquisitionMeta3Payload(sequence uint32) ([]byte, error) {
	meta3 := int32(inventoryAcquisitionSelectedMeta4)
	return inventoryAcquisitionSelectedDeltaPayload(sequence, [3]*int32{
		int32Value(inventoryAcquisitionSelectedMeta2),
		int32Value(inventoryAcquisitionSelectedMeta3),
		&meta3,
	})
}

func inventoryGearAcquisitionDiagnosticPayload(sequence uint32) ([]byte, error) {
	selectedBody, err := inventoryGearAcquisitionSelectedBody()
	if err != nil {
		return nil, err
	}
	itemBody, err := inventoryGearAcquisitionItemBody()
	if err != nil {
		return nil, err
	}
	list := ResourceList{Parents: []ResourceParent{{
		Type:     demoVaultResourceParentType,
		Key:      demoVaultResourceParentKey,
		Sequence: sequence,
		Flags:    0,
		Children: []ResourceChild{{
			Token: demoVaultSelectedToken,
			Key:   demoVaultCapturedWeaponSelectedChildKey,
			Body:  selectedBody,
		}, {
			Token: demoVaultItemToken,
			Key:   inventoryGearAcquisitionItemKey,
			Body:  itemBody,
		}},
	}}}
	return list.MarshalPayload()
}

func inventoryGearAcquisitionSelectedBody() ([]byte, error) {
	kind := uint16(inventoryGearAcquisitionItemKind)
	key := uint64(inventoryGearAcquisitionItemKey)
	meta2 := int32(inventoryGearAcquisitionSelectedMeta2)
	meta3 := int32(inventoryGearAcquisitionSelectedMeta3)
	return selectedReferenceDeltaBody(inventoryGearAcquisitionSelectedCount, []selectedReferenceEntry{{
		Slot: inventoryGearAcquisitionSelectedSlot,
		Kind: &kind,
		Key:  &key,
		Meta: [3]*int32{&meta2, &meta3, nil},
	}})
}

func inventoryGearAcquisitionItemBody() ([]byte, error) {
	body, err := hex.DecodeString(inventoryGearAcquisitionItemBodyHex)
	if err != nil {
		return nil, fmt.Errorf("decode inventory gear acquisition item body: %w", err)
	}
	if len(body) != inventoryGearAcquisitionItemBodyLen {
		return nil, fmt.Errorf("inventory gear acquisition item body len = %#x, want %#x", len(body), inventoryGearAcquisitionItemBodyLen)
	}
	if got := readMSBUintBits(body, inventoryRuntimeItemKeyBit, 64); got != inventoryGearAcquisitionItemKey {
		return nil, fmt.Errorf("inventory gear acquisition item key = %#x, want %#x", got, uint64(inventoryGearAcquisitionItemKey))
	}
	if got := readMSBUintBits(body, demoVaultItemKindValueBit, demoVaultItemKindValueWidth); got != inventoryGearAcquisitionItemKind {
		return nil, fmt.Errorf("inventory gear acquisition item kind = %#x, want %#x", got, uint16(inventoryGearAcquisitionItemKind))
	}
	return body, nil
}

func inventoryAcquisitionSelectedDeltaPayload(sequence uint32, slot59Meta [3]*int32) ([]byte, error) {
	slot3Meta0 := int32(3)
	slot3Meta1 := int32(111)
	slot5Kind := uint16(0x9623)
	slot5Meta0 := int32(1)
	slot5Meta1 := int32(110)
	slot20Kind := uint16(0x7fff)
	slot20Meta0 := int32(0)
	slot20Meta1 := int32(0)
	slot59Kind := uint16(inventoryAcquisitionItemKind)
	slot59Key := uint64(inventoryAcquisitionItemKey)

	body, err := selectedReferenceDeltaBody(inventoryAcquisitionSelectedCount, []selectedReferenceEntry{
		{
			Slot: 3,
			Meta: [3]*int32{&slot3Meta0, &slot3Meta1, nil},
		},
		{
			Slot: 5,
			Kind: &slot5Kind,
			Meta: [3]*int32{&slot5Meta0, &slot5Meta1, nil},
		},
		{
			Slot: 20,
			Kind: &slot20Kind,
			Meta: [3]*int32{&slot20Meta0, &slot20Meta1, nil},
		},
		{
			Slot: inventoryAcquisitionSelectedSlot,
			Kind: &slot59Kind,
			Key:  &slot59Key,
			Meta: slot59Meta,
		},
	})
	if err != nil {
		return nil, err
	}
	list := ResourceList{Parents: []ResourceParent{{
		Type:     demoVaultResourceParentType,
		Key:      demoVaultResourceParentKey,
		Sequence: sequence,
		Flags:    0,
		Children: []ResourceChild{{
			Token: demoVaultSelectedToken,
			Key:   demoVaultCapturedWeaponSelectedChildKey,
			Body:  body,
		}},
	}}}
	return list.MarshalPayload()
}

func int32Value(value int32) *int32 {
	return &value
}

func parseInventoryAcquisitionSelectedMode(mode string) (inventoryAcquisitionSelectedOptions, bool, error) {
	mode = strings.TrimSpace(mode)
	if mode == inventoryAcquisitionSelectedPushMode {
		return defaultInventoryAcquisitionSelectedOptions(), true, nil
	}
	prefix := inventoryAcquisitionSelectedPushMode + "?"
	if !strings.HasPrefix(mode, prefix) {
		return inventoryAcquisitionSelectedOptions{}, false, nil
	}

	options := defaultInventoryAcquisitionSelectedOptions()
	query := strings.TrimPrefix(mode, prefix)
	if strings.TrimSpace(query) == "" {
		return options, true, nil
	}
	for _, part := range strings.Split(query, "&") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		key, value, ok := strings.Cut(part, "=")
		if !ok {
			return options, true, fmt.Errorf("inventory acquisition selected option %q must be key=value", part)
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		switch key {
		case "meta":
			meta, err := parseInventoryAcquisitionSelectedMetaOption(value)
			if err != nil {
				return options, true, err
			}
			options.Meta = meta
		case "acquisition", "include-acquisition":
			parsed, err := strconv.ParseBool(value)
			if err != nil {
				return options, true, fmt.Errorf("invalid inventory acquisition selected acquisition option %q: %w", value, err)
			}
			options.IncludeAcquisition = parsed
		default:
			return options, true, fmt.Errorf("unknown inventory acquisition selected option %q", key)
		}
	}
	return options, true, nil
}

func parseInventoryAcquisitionSelectedMetaOption(value string) ([3]*int32, error) {
	var out [3]*int32
	parts := strings.Split(value, ",")
	if len(parts) > len(out) {
		return out, fmt.Errorf("inventory acquisition selected meta has %d fields, want at most 3", len(parts))
	}
	for i, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" || part == "-" || strings.EqualFold(part, "nil") || strings.EqualFold(part, "none") {
			continue
		}
		parsed, err := strconv.ParseInt(part, 0, 32)
		if err != nil {
			return out, fmt.Errorf("invalid inventory acquisition selected meta field %d %q: %w", i, part, err)
		}
		value := int32(parsed)
		out[i] = &value
	}
	return out, nil
}

func validateInventoryAcquisitionDiagnosticList(list ResourceList) error {
	if len(list.Parents) != 1 {
		return fmt.Errorf("inventory acquisition diagnostic parent count = %d, want 1", len(list.Parents))
	}
	parent := list.Parents[0]
	if parent.Type != demoVaultResourceParentType || parent.Key != demoVaultResourceParentKey {
		return fmt.Errorf("inventory acquisition diagnostic parent = type %#x key %#x, want type %#x key %#x",
			parent.Type, parent.Key, uint32(demoVaultResourceParentType), uint64(demoVaultResourceParentKey))
	}
	if parent.Sequence != inventoryAcquisitionCapturedSequence {
		return fmt.Errorf("inventory acquisition diagnostic captured sequence = %#x, want %#x",
			parent.Sequence, uint32(inventoryAcquisitionCapturedSequence))
	}
	if len(parent.Children) != 2 {
		return fmt.Errorf("inventory acquisition diagnostic child count = %d, want 2", len(parent.Children))
	}
	selected := parent.Children[0]
	if selected.Token != demoVaultSelectedToken || selected.Key != demoVaultCapturedWeaponSelectedChildKey || len(selected.Body) != inventoryAcquisitionSelectedBodyLen {
		return fmt.Errorf("inventory acquisition diagnostic selected child = token %#x key %#x len %#x, want token %#x key %#x len %#x",
			selected.Token, selected.Key, len(selected.Body), uint32(demoVaultSelectedToken), uint64(demoVaultCapturedWeaponSelectedChildKey), inventoryAcquisitionSelectedBodyLen)
	}
	item := parent.Children[1]
	if item.Token != demoVaultItemToken || item.Key != inventoryAcquisitionItemKey || len(item.Body) != inventoryAcquisitionItemBodyLen {
		return fmt.Errorf("inventory acquisition diagnostic item child = token %#x key %#x len %#x, want token %#x key %#x len %#x",
			item.Token, item.Key, len(item.Body), uint32(demoVaultItemToken), uint64(inventoryAcquisitionItemKey), inventoryAcquisitionItemBodyLen)
	}
	return nil
}
