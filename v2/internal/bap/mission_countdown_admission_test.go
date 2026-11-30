package bap

import (
	"context"
	"testing"
	"time"
)

func TestMissionCountdownUsesAdmittedRaidTimer(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	scene, err := destinationPackageScene("crotas-end", 32)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := destinationAdmissionLayout(scene)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Admission: &layout}
	s := &Session{selectedCore: core, restorationSocket: 1, outbound: make(chan outboundBatch, 1),
		conn: &storyPartialWriteConn{}, cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	a := &activityInstance{kind: "crotas-end", startedAt: time.Now().Add(-time.Minute), sockets: [4]*Session{s}}
	done := make(chan error, 1)
	go func() { done <- a.sendMissionCountdown(ctx, 30) }()
	batch := nextStoryBatch(t, ctx, s)
	rows := feedbackBatchRows(t, batch)
	if len(rows) != 1 {
		t.Fatal("expected one countdown publication", len(rows))
	}
	records, err := readInitialSensorRecords(rows[0].Body)
	if err != nil {
		t.Fatal(err)
	}
	// Independent authored raid common layout8108eae9: timer2. Story's
	// 4786c0e0 registry does not exist in this scene and silently loses the UI.
	expected := StorySensorKey{0x24c67333, 17, 2}
	if len(records) != 1 {
		t.Fatal("unexpected countdown records", records)
	}
	if _, ok := records[expected]; !ok {
		t.Fatal("countdown addressed foreign registry", records)
	}
	if err := finishStoryBatch(s, batch); err != nil {
		t.Fatal(err)
	}
	if err := waitStartupDelivery(t, ctx, done); err != nil {
		t.Fatal(err)
	}
	if _, ok := core.MissionAuthority[expected].(missionTimerState); !ok {
		t.Fatal("replacement observer loses countdown")
	}
}
