package bap

import "github.com/kallsyms/ad-astra/internal/bapwire"

type ResourceList = bapwire.ResourceList
type ResourceParent = bapwire.ResourceParent
type ResourceChild = bapwire.ResourceChild

func ParseResourceListPayload(payload []byte) (ResourceList, error) {
	return bapwire.ParseResourceListPayload(payload)
}

func resourceListPayload(list ResourceList) []byte {
	payload, err := list.MarshalPayload()
	if err != nil {
		panic(err)
	}
	return payload
}
