package bap

import (
	"context"
	"encoding/binary"
	"reflect"
	"testing"
)

func admissionStreamForTest(t *testing.T, body []byte) (sensorInitializationRecords, *int32, uint32, bool) {
	t.Helper()
	parsed, err := parseSensorInitializationRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	r := newBubbleReader(body)
	r.u(8)
	var count *int32
	if r.bit() {
		for range 65 {
			r.bit()
		}
		if r.bit() {
			if r.bit() {
				v := int32(uint32(r.u(32)) ^ 0x80000000)
				count = &v
			}
			for range 65 {
				if r.bit() {
					r.u(64)
				}
				if r.bit() {
					r.u(16)
				}
				r.bit()
			}
		}
	}
	sequence, start := uint32(r.u(32)), r.bit()
	if r.err != nil {
		t.Fatal(r.err)
	}
	return parsed, count, sequence, start
}

func TestSelectedAccountAdmissionInitializesOnlyOwnedGlobalSensors(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, selection := range []DirectorSelection{guardianActivity, towerActivity, warmindActivity, cityArrivalActivity, moonDarkBeyondActivity, marsExclusionZoneActivity, cosmodromePatrolActivity} {
		for _, role := range []SelectedAccountStreamRole{SelectedAccountPrimaryStream, SelectedAccountCurrentWorldStream, SelectedAccountTargetWorldStream} {
			join := SelectedAccountJoin{ServiceToken: 700 + uint64(role), Identity: SelectedAccountJoinIdentity{CharacterKey: 900 + uint64(role), HardwareID: [8]byte{3, 2, 1}}}
			body, err := join.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			var token [8]byte
			binary.BigEndian.PutUint64(token[:], join.ServiceToken)
			req := NewSelectedAccountRequest(token, SAJoinRequest, body, 0)
			s := &Session{role: "activity", resourceJoinRole: role}
			rows, err := s.admitSelectedAccountCore(context.Background(), req, selection)
			if err != nil {
				t.Fatal(err)
			}
			initial, count, sequence, start := admissionStreamForTest(t, rows[1].Body)
			if !start || count == nil || *count != s.selectedCore.Definition.BubbleCount {
				t.Fatal("admission did not initialize stream and authored count")
			}
			if role == SelectedAccountPrimaryStream {
				if len(initial.Records) != 1 || initial.Records[0].Key.Variant != 15 {
					t.Fatal("admission requires only its global scoreboard")
				}
				board, reset, err := parseActivityScoreboard(initial.Records[0].initialSensorRecord)
				if err != nil || !reset || board.Players == nil || len(*board.Players) != 1 || *(*board.Players)[0].CharacterKey != join.Identity.CharacterKey {
					t.Fatal("scoreboard lost admitted player/reset", err)
				}
				if s.selectedCore.Definition.GameplayClockInitiallyPaused {
					if board.ClockReference == nil || board.ClockReference.Ticks != 0 || board.ClockReference.WorldID == nil || *board.ClockReference.WorldID != join.ServiceToken {
						t.Fatal("fresh paused gameplay clock lost its admitted world reference")
					}
				} else if board.ClockReference != nil {
					t.Fatal("running social clock invented an admission sample")
				}
				playerCount, totalCount := 23, 20
				if selection.ActivityType == directorActivityTypeCinematic {
					playerCount, totalCount = 0, 0
				}
				if (*board.Players)[0].Statistics == nil || len(*(*board.Players)[0].Statistics) != playerCount || board.Unknown43D4 == nil || len(*board.Unknown43D4) != totalCount {
					t.Fatal("initial scoreboard does not follow authored statistic layout")
				}
			} else if len(initial.Records) != 0 {
				t.Fatal("auxiliary stream initialized activity-owned sensors")
			}
			for _, owner := range s.towerBubble.sensorOwners {
				if owner.enabled {
					t.Fatal("admission acquired sensor ownership prematurely")
				}
			}
			published, err := s.publishSelectedAccountCore(req)
			if err != nil {
				t.Fatal(err)
			}
			_, count, acquiredSequence, start := admissionStreamForTest(t, published[2].Body)
			if start || count != nil || acquiredSequence <= sequence {
				t.Fatal("acquisition restarted stream/count or rewound sequence")
			}
			if selection == cosmodromePatrolActivity && role == SelectedAccountPrimaryStream {
				if clock, _ := s.selectedCore.publicationGameplayClock(); clock.started {
					t.Fatal("open-world clock started before the scene write receipt")
				}
				last := published[len(published)-1]
				if last.missionPublication == nil {
					t.Fatal("open-world scene omitted its clock receipt")
				}
				s.commitMissionPublication(last.missionPublication)
				clock, world := s.selectedCore.publicationGameplayClock()
				if !clock.started || clock.paused || world != join.ServiceToken {
					t.Fatal("open-world clock waited for a scripted mission Playing command")
				}
			}
			owners := s.towerBubble.sensorOwners
			sequence = s.towerBubble.sensorSequence
			repeated, err := s.admitSelectedAccountCore(context.Background(), req, selection)
			if err != nil || len(repeated) != 2 || s.towerBubble.sensorSequence != sequence || s.towerBubble.sensorOwners != owners {
				t.Fatal("duplicate join reset sensor lifetime", err)
			}
			if rows, err := s.publishSelectedAccountCore(req); err != nil || len(rows) != 0 {
				t.Fatal("repeated publication reset admission", err)
			}
		}
	}
}

func TestSelectedAccountSensorAdmissionRetainsResumedScoreboard(t *testing.T) {
	definition, err := activityGlobalDefinition(guardianActivity)
	if err != nil {
		t.Fatal(err)
	}
	board := initialActivityScoreboard([20]uint64{901}, true)
	*(*(*board.Players)[0].Statistics)[0] = 17
	*(*board.Unknown43D4)[0] = 17
	rewards := []missionRewardItem{{State: RuntimeItemState{Key: 42, RawKind: 123}, Quantity: 2, Kind: 123}}
	(*board.Players)[0].Rewards = &rewards
	(*board.Players)[0].ClearRewards = false
	board.ClockReference = &ActivityClockReference{Ticks: 456, WorldID: resourcePointer(uint64(789))}
	key := StorySensorKey{0x4786c0e0, 15, 0}
	core := &selectedAccountCore{Catalog: "guardian", Definition: definition, ResumedMission: true, MissionAuthority: map[StorySensorKey]missionSensorState{key: board}}
	records, err := core.admissionSensorRecords()
	if err != nil || len(records) != 1 {
		t.Fatal("resumed global admission", err)
	}
	got, reset, err := parseActivityScoreboard(records[0].initialSensorRecord)
	if err != nil || !reset || !reflect.DeepEqual(got, board) || !reflect.DeepEqual(core.MissionAuthority[key], board) {
		t.Fatal("new client initialization lost retained scoreboard state", err)
	}
}
