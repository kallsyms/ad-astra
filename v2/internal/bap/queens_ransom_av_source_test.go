package bap

import (
	"compress/gzip"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

type queensRansomAVSource struct {
	Triggers []struct {
		Key    string `json:"key"`
		Index  int    `json:"index"`
		Name   string `json:"name"`
		Config string `json:"config_tag"`
		SHA    string `json:"config_sha256"`
		Raw    string `json:"raw_definition_hex"`
	} `json:"triggers"`
	Groups []struct {
		Key     string `json:"key"`
		Name    string `json:"name"`
		Members []struct {
			Alternatives [][]string `json:"alternatives"`
		} `json:"members"`
	} `json:"groups"`
}

func TestQueensRansomAVSourceExactTriggersAndFiniteCategories(t *testing.T) {
	file, err := os.Open("testdata/queens-ransom-av-source.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	var source queensRansomAVSource
	if err := json.NewDecoder(reader).Decode(&source); err != nil {
		t.Fatal(err)
	}
	resolved, err := queensRansomSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []struct {
		id            string
		registry      uint32
		index, volume int
		config        string
	}{
		{"lower-view", queensRansomLower, 39, 43, "80fe7675"},
		{"lower-advance", queensRansomLower, 40, 45, "80fe7676"},
		{"jump-mid", queensRansomMission, 45, 75, "80fe7a11"},
		{"jump-end", queensRansomTop, 79, 176, "80fe77a9"},
		{"upper-side", queensRansomTop, 80, 177, "80fe77aa"},
		{"upper-reinforcements", queensRansomTop, 82, 92, "80fe77ac"},
	} {
		t.Run(expected.id, func(t *testing.T) {
			found, bound := false, false
			for _, row := range source.Triggers {
				if row.Key != fmt.Sprintf("%08x", expected.registry) || row.Index != expected.index {
					continue
				}
				raw, err := hex.DecodeString(row.Raw)
				if err != nil || len(raw) != 128 || len(row.SHA) != 64 || row.Config != expected.config ||
					binary.BigEndian.Uint32(raw[108:112]) != expected.registry || binary.BigEndian.Uint32(raw[112:116]) != uint32(58<<24|expected.volume) {
					t.Fatal("independent authored F29→F58 reference changed", row, err)
				}
				found = true
			}
			for _, scene := range resolved {
				for _, binding := range scene.bindings {
					if binding.ID == expected.id && binding.key == (StorySensorKey{expected.registry, 29, expected.index}) {
						bound = true
					}
				}
			}
			if !found || !bound {
				t.Fatal("source trigger missing from actual adapter", found, bound)
			}
		})
	}
	if len(source.Groups) != 44 {
		t.Fatal("incomplete own source inventory", len(source.Groups))
	}
	ai := queensRansomSourceFixture(t).AI
	for _, cohort := range queensRansomOptionalEncounters {
		for _, group := range cohort.Groups {
			t.Run(group.Name, func(t *testing.T) {
				found, route := false, false
				for _, row := range source.Groups {
					if row.Name != group.Name || row.Key != fmt.Sprintf("%08x", cohort.Registry) {
						continue
					}
					if len(row.Members) != len(group.Counts) {
						t.Fatal("finite demand merged independent categories")
					}
					for i, count := range group.Counts {
						if count != 1 || len(row.Members[i].Alternatives[0]) == 0 {
							t.Fatal("unsupported normal candidate/count", group)
						}
					}
					found = true
				}
				for _, objective := range ai {
					if objective.Key == fmt.Sprintf("%08x", cohort.Registry) {
						for _, policy := range objective.Policies.Policies {
							if policy.Row == int(group.Attachment) && policy.Selector == int(group.Selector) {
								route = true
							}
						}
					}
				}
				if !found || !route {
					t.Fatal("finite source group or typed zero-based route absent", found, route)
				}
			})
		}
	}
}
