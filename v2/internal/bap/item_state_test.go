package bap

import (
	"bytes"
	"testing"
)

func TestRuntimeItemStateCaptureRoundTrip(t *testing.T) {
	for _, name := range []string{DefaultCharacterInventoryFixtureName, "guardian-inventory", BootstrapResourceFixtureName} {
		f, ok, err := LoadNamedResourceFixture(name)
		if err != nil || !ok {
			t.Fatal(name, err)
		}
		for _, p := range f.List.Parents {
			for _, c := range p.Children {
				if c.Token == runtimeItemChildToken {
					state, err := DecodeRuntimeItemState(c.Body)
					if err != nil {
						t.Fatal(name, err)
					}
					if !bytes.Equal(BuildRuntimeItemState(state), c.Body) {
						t.Fatal("item codec mismatch")
					}
				}
				if c.Token == selectedCharacterSummaryChildToken {
					spans, err := selectedFieldSpans(c.Body)
					if err != nil {
						t.Fatal(name, len(c.Body), err)
					}
					if len(spans) != 18 {
						t.Fatal("selected schema field count")
					}
					t.Log(name, spans)
				}
			}
		}
	}
}
