package bap

import (
	"bytes"

	"context"

	"errors"
	"fmt"
	"io"

	"testing"
	"time"
)

func rulingHouseRegisterForTest(t *testing.T) {
	t.Helper()
	prior, existed := activityDefinitions[rulingHouseSelection]
	activityDefinitions[rulingHouseSelection] = rulingHouseDefinition()
	t.Cleanup(func() {
		if existed {
			activityDefinitions[rulingHouseSelection] = prior
		} else {
			delete(activityDefinitions, rulingHouseSelection)
		}
	})
}

func TestRulingHouseEveryActualColdConstructorPublishesOwnMap(t *testing.T) {
	rulingHouseRegisterForTest(t)
	d := rulingHouseDefinition()
	scenes, err := rulingHouseSpec().resolve()
	if err != nil || len(scenes) != 22 {
		t.Fatal("all declared scenes failed resolution", err)
	}
	for index := range scenes {
		t.Run(fmt.Sprint(index), func(t *testing.T) {
			scene, err := destinationPackageScene(d.Catalog, index)
			if err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Catalog: d.Catalog, Selection: rulingHouseSelection, Definition: d.Global, Role: SelectedAccountPrimaryStream}
			if err := d.Adapter.InitializeScene(core, scene); err != nil {
				t.Fatal(err)
			}
			body, err := core.destinationSensorSnapshot(index, true)
			if err != nil {
				t.Fatal(err)
			}
			stream, err := parseSensorInitializationRecords(body)
			if err != nil {
				t.Fatal(err)
			}
			count := 0
			for _, record := range stream.Records {
				if record.Key != (StorySensorKey{storyCommonRegistry, 16, 3}) {
					continue
				}
				count++
				life, err := readActivityLifetimeRecord(record.initialSensorRecord)
				if err != nil || life.MapBubble != scene.MapBubble || life.Phase != ActivityLifetimeInitial || life.SpawnOverrideSlice != -1 {
					t.Fatal("cold wholeS05/F16 changed map/readiness", life, err)
				}
			}
			if count != 1 {
				t.Fatal("cold lifetime missing or duplicated")
			}
			for _, state := range core.MissionAuthority {
				if squad, ok := state.(SquadSensorState); ok && squad.DesiredMemberCounts != nil {
					for _, n := range *squad.DesiredMemberCounts {
						if n > 0 {
							t.Fatal("cold constructor populated before Started")
						}
					}
				}
			}
		})
	}
}

func TestRulingHouseLocalTriggersAndFuturePopulationStaySceneScoped(t *testing.T) {
	for _, name := range []string{"", "foreign", "route-15", "route-4suffix", "refinery", "rocketyard", "route-0"} {
		if _, err := rulingHousePopulation("servitor-a", map[string]any{"scene": name}); err == nil {
			t.Fatal("foreign/absent scene acquired Grottos quota", name)
		}
	}
	for _, entry := range []struct {
		name   string
		family int
		index  int
	}{{"grottos", 29, 40}, {"kings-watch", 29, 47}} {
		commands := rulingHouseTriggers(map[string]any{"scene": entry.name}, true, true)
		found := false
		for _, command := range commands {
			key, err := command.sensorKey("ruling-house")
			if err != nil {
				t.Fatal(err)
			}
			if key.Key == rulingHouseMission && key.Index == entry.index && key.Variant == entry.family {
				found = true
			}
		}
		if !found {
			t.Fatal("missing original mission trigger", entry.name)
		}
	}
	for _, command := range rulingHouseTriggers(map[string]any{"scene": "refinery"}, true, true) {
		if command.Registry != rulingHouseRefinery {
			t.Fatal("Refinery projected a foreign mission trigger")
		}
	}
	commands, err := rulingHousePopulation("servitor-a", map[string]any{"scene": "grottos", "servitorACleared": true})
	if err != nil {
		t.Fatal(err)
	}
	if counts := *commands[0].State.(SquadSensorState).DesiredMemberCounts; len(counts) != 1 || counts[0] != 0 {
		t.Fatal("earned alias recreated Servitor", counts)
	}
}

func TestRulingHouseFailedWholeWriteRetainsExactPopulationRetry(t *testing.T) {
	rulingHouseRegisterForTest(t)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	d := rulingHouseDefinition()
	scene, err := destinationPackageScene(d.Catalog, 32)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: d.Catalog, Selection: rulingHouseSelection, Definition: d.Global, Role: SelectedAccountPrimaryStream}
	if err := d.Adapter.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	connection := &storyPartialWriteConn{fail: true}
	activity := &activityInstance{kind: d.Kind}
	session := &Session{selectedCore: core, selectedCoreOwned: true, activity: activity, restorationSocket: 1, outbound: make(chan outboundBatch, 1), conn: connection, cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	activity.sockets[0] = session
	commands, err := rulingHousePopulation("barons", map[string]any{"scene": "kings-watch"})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- activity.projectStoryCommands(ctx, "barons", commands) }()
	failed := nextStoryBatch(t, ctx, session)
	receipt := failed.messages[0].missionPublication
	if receipt == nil || receipt.written.Load() {
		t.Fatal("reserved demand became published")
	}
	if err := finishStoryBatch(session, failed); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := <-done; !errors.Is(err, io.ErrClosedPipe) || activity.storyApplied["barons"] {
		t.Fatal("partial write committed", err)
	}
	connection.fail = false
	go func() { done <- activity.projectStoryCommands(ctx, "barons", commands) }()
	retry := nextStoryBatch(t, ctx, session)
	if len(retry.messages) != len(failed.messages) {
		t.Fatal("retry changed packet count")
	}
	for i := range retry.messages {
		if retry.messages[i].context != failed.messages[i].context || !bytes.Equal(retry.messages[i].payload, failed.messages[i].payload) {
			t.Fatal("retry changed bytes/context", i)
		}
	}
	if err := finishStoryBatch(session, retry); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil || !receipt.written.Load() || !activity.storyApplied["barons"] {
		t.Fatal("whole retry did not commit", err)
	}
	if err := activity.projectStoryCommands(ctx, "barons", commands); err != nil || len(session.outbound) != 0 {
		t.Fatal("committed population duplicated", err)
	}
}
