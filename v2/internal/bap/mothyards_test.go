package bap

import (
	"bytes"
	"testing"
)

func TestMothyardsPreparationRequiresCurrentReferenceAndBootstrap(t *testing.T) {
	requested := loadSelectedAccountBurstFixtureForTest(t, "restoration-steppes-authority-1")
	ready := loadSelectedAccountBurstFixtureForTest(t, "mothyards-primary-prepare")
	request, _ := ParseSelectedAccountRequest(requested.CapturedRequestPayload)
	state, _ := ParseSelectedAccountRequest(ready.CapturedRequestPayload)
	for _, role := range []int{1, 2} {
		s := &Session{restorationSocket: role, restorationSent: make(map[string]bool)}
		if name := s.mothyardsPreparation(state); name != "" {
			t.Fatal("unsolicited readiness classified as public admission")
		}
		s.mothyardsPreparation(request)
		if name := s.mothyardsPreparation(state); name != "" {
			t.Fatal("public admission bypassed insertion bootstrap")
		}
		key, want := "restoration-steppes-authority-2", "mothyards-primary-prepare"
		if role == 2 {
			key, want = "restoration-secondary-steppes-2", "mothyards-secondary-prepare"
		}
		s.restorationSent[key] = true
		if got := s.mothyardsPreparation(state); got != want {
			t.Fatalf("role %d: %q != %q", role, got, want)
		}
		boundaryPayload := append([]byte(nil), ready.CapturedRequestPayload...)
		boundaryPayload[len(boundaryPayload)-1] = 0xa0
		boundary, _ := ParseSelectedAccountRequest(boundaryPayload)
		if got := s.mothyardsPreparation(boundary); got != want {
			t.Fatalf("boundary-ready retry: %q != %q", got, want)
		}
		other := append([]byte(nil), requested.CapturedRequestPayload...)
		writeMSBUintBits(other[21:], 5, 10, 105)
		changed, _ := ParseSelectedAccountRequest(other)
		s.mothyardsPreparation(changed)
		if got := s.mothyardsPreparation(state); got != "" {
			t.Fatalf("another reference reused Mothyards admission: %s", got)
		}
	}
}

func TestMothyardsPreparationPreservesMissionAndAdvancesMembership(t *testing.T) {
	for _, name := range []string{"mothyards-primary-prepare", "mothyards-secondary-prepare"} {
		f := loadSelectedAccountBurstFixtureForTest(t, name)
		if len(f.Responses) != 3 || f.Responses[0].RowKind != SAReplicateMembership || f.Responses[1].RowKind != SAGlobalActivityState || f.Responses[2].RowKind != 0x02 {
			t.Fatalf("unexpected %s response burst", name)
		}
		setup := loadSelectedAccountBurstFixtureForTest(t, "restoration-setup")
		s := &Session{activity: &activityInstance{}, restorationSocket: 1}
		s.noteSelectedAccountSetup(setup.CapturedRequestPayload, setup.CapturedRequestPayload)
		global := loadSelectedAccountBurstFixtureForTest(t, "restoration-heartbeat-1").Responses[0].Body
		// Exercise the actual outbound observer, rather than manually seeding
		// its cache. It historically retained only Tower's descriptor.
		s.selectedAccountResponseMessages([]SelectedAccountResponse{{RowKind: SAGlobalActivityState, Body: global}})
		if s.restorationWire().tower {
			t.Fatal("Restoration incorrectly enabled Tower transition handling")
		}
		s.restorationWire().revision = 40
		got, err := s.rewriteMothyardsPreparation(name, f.ResponsesForLiveRequest(f.CapturedRequestPayload))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got[1].Body, global) || readMSBUintBits(got[0].Body, 1, 32) != 41 {
			t.Fatal("preparation changed the mission or rewound membership")
		}
		if readMSBUintBits(f.Responses[0].Body, 1, 32) == 41 {
			t.Fatal("fixture was mutated")
		}
	}
}
