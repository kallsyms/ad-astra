package bap

import "github.com/kallsyms/ad-astra/internal/bapwire"

type ResourceList = bapwire.ResourceList
type ResourceParent = bapwire.ResourceParent
type ResourceChild = bapwire.ResourceChild

func ParseResourceListPayload(payload []byte) (ResourceList, error) {
	return bapwire.ParseResourceListPayload(payload)
}

const (
	BAP7BTokenAccountContainer uint32 = 0xb5df2907
	BAP7BTokenSelectedActivity uint32 = 0xeb4b8439
	BAP7BTokenCompactActivity  uint32 = 0xe274e8af
	BAP7BTokenCharacterState   uint32 = 0x30d274d2
	BAP7BTokenRuntimeItem      uint32 = 0x0eb6ac38
	BAP7BTokenType0Link        uint32 = 0x1d7bb8f6
	BAP7BTokenType2Link        uint32 = 0x3e3ace74
)

// ResourceList is the structured payload for BAP id 0x7b.
//
// The child bodies are schema-directed bitstreams. Until more schemas are
// mapped, keep them as opaque row payloads but preserve their token/key
// identity in ResourceChild.

// Parent namespaces select the client resource manager; they are not row kinds.
const (
	ResourceParentWorld           uint32 = 0
	ResourceParentCompactActivity uint32 = 2
	ResourceParentRoster          uint32 = 3
	ResourceParentInvestment      uint32 = 4
)

// BuildCompactActivityState wraps an already serialized typed compact row.
func BuildCompactActivityState(characterKey uint64, body []byte) ResourceChild {
	return ResourceChild{Token: BAP7BTokenCompactActivity, Key: characterKey, Body: append([]byte(nil), body...)}
}

func BuildZeroLengthResourceUpdate(token uint32, key uint64) ResourceChild {
	return ResourceChild{Token: token, Key: key}
}
