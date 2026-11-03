package bapwire

import (
	"bytes"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"testing"
)

// These literal records were independently checked against the pristine native
// 808018dc/8080188a descriptors, including exact bit limits and truncation.
//
//go:embed testdata/resource-details-native.json
var resourceDetailsNativeFixtures []byte

func TestResourceDetailsNativeFixtures(t *testing.T) {
	var document struct {
		Fixtures []struct {
			Name         string   `json:"name"`
			Schema       string   `json:"schema"`
			Unknown00    *uint64  `json:"unknown00"`
			TargetKey    uint64   `json:"target_key"`
			HasRoster    bool     `json:"has_roster"`
			HasMember    bool     `json:"has_member"`
			MemberKey    uint64   `json:"member_key"`
			MemberEmblem int16    `json:"member_emblem"`
			MemberUnits  []uint16 `json:"member_units"`
			Hex          string   `json:"hex"`
		}
	}
	if err := json.Unmarshal(resourceDetailsNativeFixtures, &document); err != nil {
		t.Fatal(err)
	}
	if len(document.Fixtures) != 7 {
		t.Fatal("native fixture count changed")
	}
	for _, fixture := range document.Fixtures {
		t.Run(fixture.Name, func(t *testing.T) {
			var body []byte
			if fixture.Schema == "808018dc" {
				body = (ResourceDetailsLink{Unknown00: fixture.Unknown00, TargetKey: fixture.TargetKey}).Marshal()
			} else {
				var roster *ParticipationRoster
				if fixture.HasRoster {
					roster = &ParticipationRoster{}
				}
				if fixture.HasMember {
					members := new([20]ParticipationMember)
					var name [17]uint16
					if len(fixture.MemberUnits) != len(name) {
						t.Fatal("native name width changed")
					}
					copy(name[:], fixture.MemberUnits)
					members[0] = ParticipationMember{AccountKey: &fixture.MemberKey, Emblem: &fixture.MemberEmblem, DisplayName: &name}
					roster.Members = members
				}
				var err error
				body, err = (ResourcePlayerDetails{Unknown00: fixture.Unknown00, Roster: roster}).Marshal()
				if err != nil {
					t.Fatal(err)
				}
			}
			want, err := hex.DecodeString(fixture.Hex)
			if err != nil || !bytes.Equal(body, want) {
				t.Fatalf("native record mismatch: got%x want%x error%v", body, want, err)
			}
		})
	}
}
