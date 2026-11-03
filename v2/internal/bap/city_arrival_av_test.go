package bap

import "testing"

// Hardware3683 publishes the applied second-scene load; only the subsequent
// current C24 at3688 releases F6:1 at3689. This case writes that load before
// delivering any acknowledgement, unlike the pending-write cases. History41
// and first-film retirement are declared prior state, not newly earned here.
func TestCityArrivalAVWrittenLoadWaitsForCurrentAcknowledgement(t *testing.T) {
	var written []SelectedAccountResponse
	token := [8]byte{7: 9}
	join := SelectedAccountJoin{ServiceToken: 9, Identity: SelectedAccountJoinIdentity{AccountKey: 11, CharacterKey: 42, ConnectionIdentity: 33}}
	s, req, ctx := startupSessionWithJoin(t, cityArrivalActivity, token, join, func(batch outboundBatch) {
		written = append(written, feedbackBatchRows(t, batch)...)
	})
	a := &activityInstance{kind: "city-arrival"}
	a.sockets[0] = s
	s.activity, s.restorationSocket, s.serviceToken = a, 1, token
	defer s.retireSelectedAccountCore()
	core := s.selectedCore
	citySecondScenePrior(t, core)
	if core.City.Keys != [2]StorySensorKey{{0x2fe7dbe6, 6, 0}, {0x2fe7dbe6, 6, 1}} {
		t.Fatal("City controllers differ from the hardware/source inventory")
	}
	startupLoad(t, s, req, ctx, 3, core.Load.Goal)
	if _, err := s.handleSelectedAccountCore(ctx, startupLoadRequest(req, 0, core.Load.Goal)); err != nil {
		t.Fatal(err)
	}
	if err := s.flushSelectedAccountPublication(ctx, core); err != nil {
		t.Fatal(err)
	}
	revision := core.City.loadRevision
	if revision == 0 || core.Publication.loadPending() || core.City.StartAcknowledged {
		t.Fatal("fixture did not write an applied load without its acknowledgement")
	}
	playing := func() (int, int32) {
		t.Helper()
		count, activation := 0, int32(0)
		for _, row := range written {
			if row.RowKind != SASensorAuthUpdate {
				continue
			}
			stream, _, sequence, _ := admissionStreamForTest(t, row.Body)
			for _, record := range stream.Records {
				if record.Key.Variant == 5 || record.Key.Variant == 11 {
					t.Fatal("City film publication introduced another audio controller", record.Key)
				}
				if record.Key != core.City.Keys[1] {
					continue
				}
				movie, err := readCinematicSensorRecord(record.initialSensorRecord)
				if err != nil {
					t.Fatal(err)
				}
				if movie.Revision == cinematicStartRevision {
					if movie.Unknown00 != int32(sequence-1) {
						t.Fatal("fly-in activation lost its actual publication clock")
					}
					count++
					activation = movie.Unknown00
				}
			}
		}
		return count, activation
	}
	refresh := NewSelectedAccountRequest(token, SARefreshInspirations, []byte{0x80, 0, 0, 0}, 0)
	for _, input := range []SelectedAccountRequest{refresh, cityAcknowledgement(req, revision-1), cityAcknowledgement(req, revision+1), refresh} {
		if err := s.handleSelectedAccount(ctx, Plaintext{Payload: input.Marshal()}); err != nil {
			t.Fatal(err)
		}
		if count, _ := playing(); count != 0 || core.City.Movies[1].Revision != cinematicInitialRevision {
			t.Fatal("written load/unrelated traffic started fly-in before its current C24")
		}
	}
	if err := s.handleSelectedAccount(ctx, Plaintext{Payload: cityAcknowledgement(req, revision).Marshal()}); err != nil {
		t.Fatal(err)
	}
	count, activation := playing()
	if count != 1 || core.MissionAuthority[core.City.Keys[1]].(CinematicSensorState).Unknown00 != activation {
		t.Fatal("current C24 did not write exactly one owned fly-in")
	}
	for _, input := range []SelectedAccountRequest{refresh, cityAcknowledgement(req, revision), refresh} {
		if err := s.handleSelectedAccount(ctx, Plaintext{Payload: input.Marshal()}); err != nil {
			t.Fatal(err)
		}
	}
	if count, retained := playing(); count != 1 || retained != activation || core.City.Movies[1].Unknown00 != activation {
		t.Fatal("duplicate C24/refresh restarted or repeated fly-in")
	}
}
