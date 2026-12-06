package testfixture

import (
	"bytes"
	"compress/gzip"
	"embed"
	"encoding/hex"
	"encoding/json"
)

//go:embed testdata/*.json.gz
var profiles embed.FS

// capturedProfile reads the original wire-derived vector independently of its
// representation in the SQL fixtures. Each call returns fresh test data.
func capturedProfile[T any](file string, intro bool) T {
	data, err := profiles.ReadFile("testdata/" + file + ".json.gz")
	if err != nil {
		panic(err)
	}
	r, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		panic(err)
	}
	defer r.Close()
	var captures map[string]T
	if err := json.NewDecoder(r).Decode(&captures); err != nil {
		panic(err)
	}
	name := "tower-solo-gold"
	if intro {
		name = "guardian-intro"
	}
	value, ok := captures[name]
	if !ok {
		panic("missing captured profile: " + name)
	}
	return value
}

func decodeHex(data string) []byte {
	value, err := hex.DecodeString(data)
	if err != nil {
		panic(err)
	}
	return value
}

func AccountHistory(intro bool) []byte {
	profile := capturedProfile[struct {
		History string `json:"history_hex"`
	}]("demo_account_history", intro)
	return decodeHex(profile.History)
}
func NativeValues(intro bool) []int32 {
	profile := capturedProfile[struct {
		Values []int32 `json:"values"`
	}]("demo_native_values", intro)
	return profile.Values
}
