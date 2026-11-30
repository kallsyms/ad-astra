package bap

import (
	"context"
	"testing"
	"time"
)

// A Guardian trigger that arrives while an earlier mission publication is
// still owed is deferred like every other generated-mission input. It must
// not surface as a frame-handling error, which closes the client connection.
func TestGuardianInputDuringPendingPublicationKeepsConnection(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, "guardian-pending-input")
	_, _ = main.resourceActivity.selectActivity(guardianActivity)
	a := &activityInstance{kind: "guardian-intro", id: "guardian-pending-input"}
	main.activity = a
	s, req := admitGeneratedMissionForTest(t, main, "guardian-pending", guardianActivity)
	if err := s.attachGeneratedMission(a.kind); err != nil {
		t.Fatal(err)
	}
	if _, err := s.publishSelectedAccountCore(req); err != nil {
		t.Fatal(err)
	}
	s.restorationSent = map[string]bool{"guardian-gameplay-current": true}
	s.selectedCore.MissionPublishing = true
	character, err := s.guardianCharacterKey(ctx)
	if err != nil {
		t.Fatal(err)
	}
	outside := StorySensorKey{0x992bb471, 29, 42}
	input := NewSelectedAccountRequest(req.ServiceToken, SAIncident, triggerIncidentBody(t, character, outside), 0)
	if err := s.handleGuardianSelectedAccount(ctx, Plaintext{Payload: input.Marshal()}, input, -1); err != nil {
		t.Fatal("pending Guardian input closed the connection:", err)
	}
	if s.restorationSent["guardian-effect/outside"] {
		t.Fatal("deferred input claimed its effect before the earlier publication finished")
	}
}
