package bap

import (
	"bytes"
	"fmt"
)

const ContainerClaimSterling0195 = "sterling_0x0195_claim_container"

var containerClaim0195Tail = []byte{0x96, 0x15, 0x80, 0x00, 0x00, 0x01, 0x00}

type ContainerClaimBundleInput struct {
	ParentKeyHex string
	Sequence     uint32
	Marker       string
}

func IsCapturedContainerClaim0195(req VaultTransferRequest) bool {
	return req.Operation == 0x9495 && req.ItemKey == 0 && bytes.Equal(req.Tail, containerClaim0195Tail)
}

func BuildContainerClaimBundle(input ContainerClaimBundleInput) ([]byte, ResourceList, error) {
	if normalizeContainerClaimMarker(input.Marker) != ContainerClaimSterling0195 {
		return nil, ResourceList{}, fmt.Errorf("unsupported container claim marker %q", input.Marker)
	}
	list := sterlingContainerClaim()
	if len(list.Parents) != 1 {
		return nil, ResourceList{}, fmt.Errorf("container claim fixture parent count = %d, want 1", len(list.Parents))
	}
	parent := &list.Parents[0]
	parentKey := uint64(defaultAccountParentKey)
	if input.ParentKeyHex != "" {
		parsed, err := parseHexUint64(input.ParentKeyHex)
		if err != nil {
			return nil, ResourceList{}, fmt.Errorf("parent key: %w", err)
		}
		parentKey = parsed
	}
	parent.Key = parentKey
	if input.Sequence != 0 {
		parent.Sequence = input.Sequence
	}
	for i := range parent.Children {
		if parent.Children[i].Key == defaultAccountParentKey {
			parent.Children[i].Key = parentKey
		}
	}
	rewritten, err := list.MarshalPayload()
	if err != nil {
		return nil, ResourceList{}, err
	}
	return rewritten, list, nil
}

func normalizeContainerClaimMarker(marker string) string {
	switch normalizeDebugMarker(marker) {
	case "", "default", "sterling", "sterling_claim", "claim", "container_claim", "0195", ContainerClaimSterling0195:
		return ContainerClaimSterling0195
	default:
		return normalizeDebugMarker(marker)
	}
}
