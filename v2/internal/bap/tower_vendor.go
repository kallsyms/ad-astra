package bap

import (
	"fmt"
	"strings"
)

const TowerVendorXanderQuestAccept972C = "xander_0x0388_accept_972c"

const (
	xanderQuestAcceptSourceKey  = 0x60000019d5b18973
	xanderQuestAcceptSourceKind = 0x972c
)

type XanderQuestAcceptInput struct {
	ParentKeyHex  string
	Sequence      uint32
	RuntimeKeyHex string
	RawBAPKind    uint16
	Marker        string
}

func BuildXanderPreSelectorState(serviceToken [8]byte, context uint32) (SelectedAccountResponse, error) {
	body, err := xanderPreSelectorBody()
	if err != nil {
		return SelectedAccountResponse{}, err
	}
	resp := NewSelectedAccountResponse(serviceToken, SASensorAuthUpdate, body)
	if context == 0 {
		context = 222
	}
	resp.Context = context
	return resp, nil
}

func BuildXanderOfferMaterializer(serviceToken [8]byte, context uint32) (SelectedAccountResponse, error) {
	body, err := xanderMembershipBody()
	if err != nil {
		return SelectedAccountResponse{}, err
	}
	resp := NewSelectedAccountResponse(serviceToken, SAReplicateMembership, body)
	if context == 0 {
		context = 223
	}
	resp.Context = context
	return resp, nil
}

func BuildXanderQuestAcceptBundle(input XanderQuestAcceptInput) ([]byte, ResourceList, error) {
	if normalizeXanderQuestAcceptMarker(input.Marker) != TowerVendorXanderQuestAccept972C {
		return nil, ResourceList{}, fmt.Errorf("unsupported Xander quest accept marker %q", input.Marker)
	}
	list := xanderQuestAcceptance()
	if len(list.Parents) != 1 {
		return nil, ResourceList{}, fmt.Errorf("xander quest accept fixture parent count = %d, want 1", len(list.Parents))
	}
	parent := &list.Parents[0]
	if strings.TrimSpace(input.ParentKeyHex) != "" {
		parentKey, err := parseHexUint64(input.ParentKeyHex)
		if err != nil {
			return nil, ResourceList{}, fmt.Errorf("parent key: %w", err)
		}
		parent.Key = parentKey
	}
	if input.Sequence != 0 {
		parent.Sequence = input.Sequence
	}
	runtimeKey := uint64(xanderQuestAcceptSourceKey)
	if strings.TrimSpace(input.RuntimeKeyHex) != "" {
		parsed, err := parseHexUint64(input.RuntimeKeyHex)
		if err != nil {
			return nil, ResourceList{}, fmt.Errorf("runtime key: %w", err)
		}
		runtimeKey = parsed
	}
	rawKind := input.RawBAPKind
	if rawKind == 0 {
		rawKind = xanderQuestAcceptSourceKind
	}
	for i := range parent.Children {
		child := &parent.Children[i]
		if child.Key == xanderQuestAcceptSourceKey {
			child.Key = runtimeKey
		}
		switch child.Token {
		case runtimeItemChildToken:
			rewriteRuntimeItemRow(child.Body, runtimeKey, rawKind)
		default:
			rewriteResourceListItemReferenceKeyAndKind(
				child.Body,
				xanderQuestAcceptSourceKey,
				runtimeKey,
				xanderQuestAcceptSourceKind,
				rawKind,
			)
		}
	}
	rewritten, err := list.MarshalPayload()
	if err != nil {
		return nil, ResourceList{}, err
	}
	return rewritten, list, nil
}

func normalizeXanderQuestAcceptMarker(marker string) string {
	switch normalizeDebugMarker(marker) {
	case "", "default", "xander", "xander_quest", "xander_accept", "972c", TowerVendorXanderQuestAccept972C:
		return TowerVendorXanderQuestAccept972C
	default:
		return normalizeDebugMarker(marker)
	}
}
