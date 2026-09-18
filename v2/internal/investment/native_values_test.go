package investment

import (
	"encoding/json"
	"testing"
)

func TestNativeValuesRequireCompleteSigned32Baseline(t *testing.T) {
	for _, profile := range []string{`{}`, `{"native_values":null}`} {
		got, err := CharacterNativeValues(profile)
		if err != nil || got != nil {
			t.Fatal("absent baseline", got, err)
		}
	}
	for _, profile := range []string{`{"native_values":[]}`, `{"native_values":[0]}`, `{"native_values":[2147483648]}`, `{"native_values":[-2147483649]}`, `{"native_values":[1.2]}`} {
		if _, err := CharacterNativeValues(profile); err == nil {
			t.Fatal("invalid baseline accepted", profile)
		}
	}
	values := make([]int32, NativeValueEntryCount)
	values[0], values[1] = -2147483648, 2147483647
	b, _ := json.Marshal(map[string]any{NativeValuesProgressionKey: values})
	got, err := CharacterNativeValues(string(b))
	if err != nil || got[0] != values[0] || got[1] != values[1] {
		t.Fatal("signed range", err)
	}
}
