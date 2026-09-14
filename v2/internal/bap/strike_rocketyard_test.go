package bap

import "testing"

func TestStrikeInitialRocketyardAuthority(t *testing.T) {
	for _, socket := range []int{1, 2} {
		prefix := "strike-"
		if socket == 2 {
			prefix += "secondary-"
		}
		s := &Session{activity: &activityInstance{kind: "devils-lair"}, restorationSocket: socket}
		for _, suffix := range []string{"rocketyard-ready", "rocketyard-clear"} {
			name := prefix + suffix
			f := loadSelectedAccountBurstFixtureForTest(t, name)
			req, err := ParseSelectedAccountRequest(f.CapturedRequestPayload)
			if err != nil {
				t.Fatal(err)
			}
			if got := s.strikePhase(req, ""); got != name {
				t.Fatalf("%s: %s", name, got)
			}
			if len(f.Responses) < 3 {
				t.Fatalf("%s: lost membership/account/world responses (%d)", name, len(f.Responses))
			}
		}
	}
}
