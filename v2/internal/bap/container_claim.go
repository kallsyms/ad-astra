package bap

import (
	"bytes"
	"fmt"
)

const ContainerClaimSterling0195 = "sterling_0x0195_claim_container"

var containerClaim0195Tail = []byte{0x96, 0x15, 0x80, 0x00, 0x00, 0x01, 0x00}

// containerClaimSterling0195Hex is a capture-derived protocol fixture. Source:
// captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl
// frame_order=85647, timestamp 17:17:38.607, server-to-client BAP 0x7b.
//
// This is the second repeated generated 0x0195 zero-key claim/container
// response immediately before the Sterling package-use 0x0192 requests. It
// updates the account container summary (0xb5df2907) and selected-character
// summary (0xeb4b8439), but does not create runtime 0x0eb6ac38 item rows.
const containerClaimSterling0195Hex = `
00000001000000044000000007bad13f000001870000000002b5df29074000000007bad13f000000
da02dfffd80000000c00000000000000000000000000000000000000000000000000000000000000
00000000000000000000000000000000000000000000000000000000000000000000000000000000
00000000000000000000000000000000000000000000000000000000000000000000000000000000
00000000000000000000000000000000000000000000000000000000000000000000000000000000
00000000000000000000000000000000000000000000000000000000000000000000000000000000
00000000000000000000000000000000000000eb4b8439200000000ef35ec8000000ff1c0000033c
0000000000000000000000000c0000001e0000019800000000000000000000000000000000000000
00000000000000000000000000000000000000000000000000000000000000000000000000000000
00000000000000000000000000000000000000000000000000000000000000000000000000000000
00000000000000000000000000000000000000000000000000000000000000000000000000000000
00000000000000000000000000000000000000000000000000000000000000000000000000000000
00000000000000038000c0204000000000000003007f8000006602600006abb00001925000000006
a31e7a21c00000150000
`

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
	payload, err := decodeEmbeddedHex(containerClaimSterling0195Hex)
	if err != nil {
		return nil, ResourceList{}, err
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return nil, ResourceList{}, err
	}
	if len(list.Parents) != 1 {
		return nil, ResourceList{}, fmt.Errorf("container claim fixture parent count = %d, want 1", len(list.Parents))
	}
	parent := &list.Parents[0]
	parentKey := uint64(defaultAccountParentKey)
	if input.ParentKeyHex != "" {
		parentKey, err = parseHexUint64(input.ParentKeyHex)
		if err != nil {
			return nil, ResourceList{}, fmt.Errorf("parent key: %w", err)
		}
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
