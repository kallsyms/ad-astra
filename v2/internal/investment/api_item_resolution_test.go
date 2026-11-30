package investment

import "testing"

func TestAPIItemResolutionPrefersStoredPublicIdentity(t *testing.T) {
	var first, second APIItemDefinition
	for _, d := range loadAPIItems().byHash {
		if d.RawKind == 0 {
			continue
		}
		if first.Hash == 0 {
			first = d
		} else if d.Hash != first.Hash {
			second = d
			break
		}
	}
	if second.Hash == 0 {
		t.Fatal("need independent item definitions")
	}
	hash, definition, ok := ResolveAPIItem(first.Hash, second.RawKind)
	if !ok || hash != first.Hash || definition.Hash != first.Hash {
		t.Fatal("raw kind replaced stored identity")
	}
	fallback, known := APIItemByRawKind(second.RawKind)
	hash, definition, ok = ResolveAPIItem(0, second.RawKind)
	if !known || !ok || hash != fallback.Hash || definition.Hash != fallback.Hash {
		t.Fatal("missing identity did not resolve from raw kind")
	}
	unknown := uint32(0xffffffff)
	if _, exists := APIItemByHash(unknown); exists {
		t.Fatal("test requires unknown hash")
	}
	hash, _, ok = ResolveAPIItem(unknown, second.RawKind)
	if ok || hash != unknown {
		t.Fatal("unknown stored identity silently changed")
	}
}
