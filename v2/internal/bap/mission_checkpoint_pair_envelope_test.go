package bap

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

type pairResetEnvelope struct {
	Frame             int
	LogicalSlot       int `json:"logical_slot"`
	Kind              SelectedAccountKind
	UnknownHeader     uint32 `json:"unknown_header"`
	EnvelopeHex       string `json:"envelope_hex"`
	EnvelopeSHA       string `json:"envelope_sha256"`
	ResponseDependent bool   `json:"response_dependent"`
}

func pairResetEnvelopes(t *testing.T) []pairResetEnvelope {
	t.Helper()
	raw, err := os.ReadFile("testdata/dark-within-pair14c-reset-envelopes.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Source  string `json:"source_sha256"`
		Packets []pairResetEnvelope
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Source != "82fadfdfff304803181ece25f9d539a89a5c784f88c00bc0a6108b188a7e329c" || len(fixture.Packets) != 26 {
		t.Fatal("paired native reset provenance changed", len(fixture.Packets))
	}
	return fixture.Packets
}

func (p pairResetEnvelope) request(t *testing.T, trial darknessParticipantTrial) SelectedAccountRequest {
	t.Helper()
	payload, err := hex.DecodeString(p.EnvelopeHex)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(payload)) != p.EnvelopeSHA {
		t.Fatal("paired full envelope changed", p.Frame, err)
	}
	request, err := ParseSelectedAccountRequest(payload)
	if err != nil || request.Kind != p.Kind || request.UnknownHeader != p.UnknownHeader || p.UnknownHeader != uint32(2-p.LogicalSlot) {
		t.Fatal("paired native envelope metadata lost", p.Frame, err)
	}
	request.ServiceToken = trial.session.currentServiceToken()
	return request
}

func nativeEnvelopeCheckpointPair(t *testing.T) []darknessParticipantTrial {
	t.Helper()
	// Its initial Current reference is the exact captured reset target. The
	// common fixture subsequently admits it through C15 and own F12 as usual.
	trials := liveAsymmetricCheckpointPair(t, 0xf6b24ff4)
	host := trials[0]
	participantRestrictionEvent(t, host, "sensor.signal", map[string]any{"sensor": "ff4a0c1a:29:13"})
	participantRestrictionEvent(t, host, "interaction.evidence", map[string]any{"incident": 2934})
	participantRestrictionEvent(t, host, "interaction.evidence", map[string]any{"incident": 2805})
	participantRestrictionEvent(t, host, "interaction.evidence", map[string]any{"sensor": true})
	for _, trial := range trials {
		if !trial.activity.effectiveRespawnRestriction(trial.session) {
			t.Fatalf("native reset precondition lacks effective restriction for slot%d", trial.session.selectedCore.MissionGroupSlot)
		}
	}
	driveCapturedPairDeaths(t, trials)
	for _, trial := range trials {
		if trial.activity.checkpoint.state == nil {
			t.Fatalf("actual pair death did not arm slot%d: interrupted%v dead%v ready%v", trial.session.selectedCore.MissionGroupSlot, trial.activity.game.Snapshot().State["interrupted"], trial.activity.checkpointLife.dead, trial.activity.checkpointLife.readyWitness)
		}
		localTargetStopCountdown(t, trial)
		trial.activity.mu.Lock()
		err := trial.activity.checkpoint.beginNow(t.Context(), trial.activity, trial.session)
		trial.activity.mu.Unlock()
		if err != nil {
			t.Fatal(err)
		}
	}
	waitCheckpointMembershipPublisher(t, trials[0].activity.group)
	return trials
}

// The original complete C08 envelope is retained, including host bitmask2 and
// guest bitmask1. Only the outer service token is rebound. C15/C11 and each own
// epoch1 F12 are unchanged native bodies; there is no synthetic ready/player.
func TestPartyCheckpointFullNativeEnvelopesReachSharedRetry(t *testing.T) {
	for _, order := range []string{"captured", "host-first", "guest-first"} {
		t.Run(order, func(t *testing.T) {
			trials := nativeEnvelopeCheckpointPair(t)
			packets := orderPairResetEnvelopes(pairResetEnvelopes(t), order)
			runPairResetEnvelopes(t, trials, packets)
			assertPairResetNativeBoundary(t, trials)
			if trials[1].activity.checkpoint.release.Seen20 || !trials[1].activity.checkpoint.release.Seen19 || !trials[0].activity.checkpoint.release.Seen20 {
				t.Fatal("view release invented simulator C20 or lost actual C19")
			}
		})
	}
}

func orderPairResetEnvelopes(packets []pairResetEnvelope, order string) []pairResetEnvelope {
	if order == "captured" {
		return packets
	}
	first := 0
	if order == "guest-first" {
		first = 1
	}
	var result []pairResetEnvelope
	for _, slot := range []int{first, 1 - first} {
		for _, packet := range packets {
			if packet.Frame < 6722 && packet.LogicalSlot == slot {
				result = append(result, packet)
			}
		}
	}
	// Extra4 and the later State0 reports follow both independently admitted
	// player/Extra3 paths, as required by the server's shared Load3 barrier.
	for _, packet := range packets {
		if packet.Frame >= 6722 {
			result = append(result, packet)
		}
	}
	return result
}

func runPairResetEnvelopes(t *testing.T, trials []darknessParticipantTrial, packets []pairResetEnvelope) {
	t.Helper()
	for _, packet := range packets {
		if packet.ResponseDependent {
			// Original C1a acknowledges S17 from the faulty ordinary route.
			// The fixed owned path sends direct S18, so no such S17 is emitted.
			continue
		}
		trial := trials[packet.LogicalSlot]
		if err := trial.session.handleGeneratedStory(t.Context(), packet.request(t, trial)); err != nil {
			t.Fatalf("native envelope frame%d slot%d: %v", packet.Frame, packet.LogicalSlot, err)
		}
		waitCheckpointMembershipPublisher(t, trial.activity.group)
	}
}

func assertPairResetNativeBoundary(t *testing.T, trials []darknessParticipantTrial) {
	t.Helper()
	for _, trial := range trials {
		c := &trial.activity.checkpoint
		if c.state == nil || c.state.step != 6 || c.player.sequence == 0 || !c.player.ready() || trial.session.closed.Load() {
			t.Fatalf("native recipient did not reach Load4: slot%d state%+v player%+v", trial.session.selectedCore.MissionGroupSlot, c.state, c.player)
		}
		if trial.wipe(t).RespawnRestricted {
			t.Fatal("restriction rearmed before unobserved native Extra0")
		}
	}
	events := fallbackLifecycleTrial(t, trials[0]).events(t, "strike.checkpoint.retry")
	if len(events) != 1 || trials[0].activity.game.Snapshot().State["interrupted"] != false {
		t.Fatal("actual envelopes did not perform one shared retry", len(events))
	}
	if len(fallbackLifecycleTrial(t, trials[0]).events(t, "legacy.observation.restarted")) != 0 {
		t.Fatal("ordinary restore replaced pending paired reset")
	}
	assertCheckpointPairSimulator(t, trials)
}

func TestPartyCheckpointViewAbandonmentIsOptionalAndIndependent(t *testing.T) {
	for _, order := range []string{"no-eligible-report", "after-withdrawal"} {
		t.Run(order, func(t *testing.T) {
			trials := nativeEnvelopeCheckpointPair(t)
			var packets []pairResetEnvelope
			var abandonment pairResetEnvelope
			for _, packet := range pairResetEnvelopes(t) {
				if packet.Frame == 6578 {
					abandonment = packet
					continue
				}
				packets = append(packets, packet)
				if order == "after-withdrawal" && packet.Frame == 6595 {
					// Same native operation/source, after the first empty withdrawal
					// purge and before Goal3 can acquire a new allocation lifetime.
					packets = append(packets, abandonment, abandonment)
				}
			}
			runPairResetEnvelopes(t, trials, packets)
			assertPairResetNativeBoundary(t, trials)
			guest := trials[1]
			if guest.activity.checkpoint.release.Seen20 {
				t.Fatal("view invented C20")
			}
			if guest.activity.checkpoint.release.Seen19 != (order == "after-withdrawal") {
				t.Fatal("optional received abandonment fact changed")
			}
			before := checkpointPurgeMasks(t, guest)
			mask := guest.activity.checkpoint.release.Mask
			if before != mask {
				t.Fatal("purge included unreceived bits or lost actual abandonment")
			}
			// The same generationless contribution, even with extra bits, cannot
			// purge this slot again after its new allocation was acquired.
			request := abandonment.request(t, guest)
			request.Body[1] ^= 1
			if err := guest.session.handleGeneratedStory(t.Context(), request); err != nil {
				t.Fatal(err)
			}
			if checkpointPurgeMasks(t, guest) != before || guest.activity.checkpoint.release.Mask != mask {
				t.Fatal("late old C19 purged the new allocation")
			}
		})
	}
}

func checkpointPurgeMasks(t *testing.T, trial darknessParticipantTrial) [entityMaskBytes]byte {
	t.Helper()
	trial.conn.mu.Lock()
	defer trial.conn.mu.Unlock()
	var combined [entityMaskBytes]byte
	for _, row := range trial.conn.responses {
		if row.RowKind != 0x18 {
			continue
		}
		r := newBubbleReader(row.Body)
		r.u(3)
		r.u(8)
		for i := range combined {
			combined[i] |= byte(r.u(8))
		}
		if !r.padding() {
			t.Fatal("malformed emitted purge")
		}
	}
	return combined
}

func TestPartyCheckpointSimulatorStillRequiresActualAbdication(t *testing.T) {
	trials := nativeEnvelopeCheckpointPair(t)
	host := trials[0]
	var abandon, phase pairResetEnvelope
	for _, packet := range pairResetEnvelopes(t) {
		if packet.Frame == 6590 {
			abandon = packet
		}
		if packet.Frame == 6597 {
			phase = packet
		}
	}
	if err := host.session.handleGeneratedStory(t.Context(), abandon.request(t, host)); err != nil {
		t.Fatal(err)
	}
	if host.activity.checkpoint.releaseReady() || host.activity.checkpoint.release.Seen20 {
		t.Fatal("simulator C19 replaced mandatory authored C20")
	}
	if err := host.session.handleGeneratedStory(t.Context(), phase.request(t, host)); err == nil {
		t.Fatal("phase2 without simulator abdication advanced reset")
	}
	if host.activity.checkpoint.state.step != 1 || len(fallbackLifecycleTrial(t, host).events(t, "strike.checkpoint.retry")) != 0 {
		t.Fatal("missing simulator release escaped its barrier")
	}
}

func TestPartyCheckpointOneShotPhaseSurvivesFailedWholeWrite(t *testing.T) {
	for _, failedFrame := range []int{6595, 6679} {
		t.Run(fmt.Sprintf("frame%d", failedFrame), func(t *testing.T) {
			trials := nativeEnvelopeCheckpointPair(t)
			for _, packet := range pairResetEnvelopes(t) {
				if packet.ResponseDependent {
					continue
				}
				trial := trials[packet.LogicalSlot]
				beforeStep := trial.activity.checkpoint.state.step
				if packet.Frame == failedFrame {
					trial.conn.mu.Lock()
					trial.conn.fail = true
					trial.conn.mu.Unlock()
				}
				err := trial.session.handleGeneratedStory(t.Context(), packet.request(t, trial))
				if packet.Frame == failedFrame {
					c := &trial.activity.checkpoint
					pending := c.pending
					if err == nil || pending == nil || pending.batch == nil || pending.batch.receipt.written.Load() || c.state.step != beforeStep {
						t.Fatal("failed native phase committed", err)
					}
					if failedFrame == 6679 && (!c.player.ready() || pending.resetScene) {
						t.Fatal("same-epoch failed scene lost the received native F12")
					}
					trial.conn.mu.Lock()
					trial.conn.fail = false
					trial.conn.mu.Unlock()
					continue // No native phase, abandonment or player report repeats.
				}
				if err != nil {
					t.Fatalf("frame%d: %v", packet.Frame, err)
				}
				waitCheckpointMembershipPublisher(t, trial.activity.group)
			}
			assertPairResetNativeBoundary(t, trials)
		})
	}
}

func TestPartyCheckpointFreshPlayerCannotBorrowOldOrNonliveProof(t *testing.T) {
	for _, change := range []string{"old-load-epoch", "not-live", "wrong-map", "other-player"} {
		t.Run(change, func(t *testing.T) {
			trials := nativeEnvelopeCheckpointPair(t)
			for _, packet := range pairResetEnvelopes(t) {
				if packet.ResponseDependent {
					continue
				}
				trial := trials[packet.LogicalSlot]
				request := packet.request(t, trial)
				if packet.Frame == 6665 {
					update, err := DecodeStorySense(request.Body)
					if err != nil || len(update.Records) != 1 || update.Records[0].PlayerState == nil {
						t.Fatal("missing raw native player", err)
					}
					record := update.Records[0]
					state := *record.PlayerState
					switch change {
					case "old-load-epoch":
						update.Prefix &^= 0x1fe
					case "not-live":
						state.Core.Unknown0A = true
					case "wrong-map":
						state.Core.ContentOrdinal++
					case "other-player":
						record.Sensor.Index++
					}
					var writer SchemaBitWriter
					writer.WriteUint(uint64(update.Prefix), 10)
					writer.WriteBit(true)
					writer.WriteUint(uint64(record.Sensor.Key), 32)
					writer.WriteUint(uint64(record.Sensor.Variant+1), 7)
					writer.WriteUint(uint64(record.Sensor.Index+32768), 16)
					writer.WriteBit(true)
					if err := state.write(&writer); err != nil {
						t.Fatal(err)
					}
					writer.WriteUint(uint64(record.Sequence), 32)
					writer.WriteBit(false)
					request.Body = writer.Bytes()
				}
				err := trial.session.handleGeneratedStory(t.Context(), request)
				if packet.Frame == 6665 && change == "other-player" {
					if err == nil {
						t.Fatal("foreign player record did not retain structural rejection")
					}
				} else if err != nil {
					t.Fatalf("frame%d: %v", packet.Frame, err)
				}
				waitCheckpointMembershipPublisher(t, trial.activity.group)
			}
			if trials[0].activity.checkpoint.player.ready() || len(fallbackLifecycleTrial(t, trials[0]).events(t, "strike.checkpoint.retry")) != 0 {
				t.Fatal("invalid fresh player released shared retry")
			}
			for _, trial := range trials {
				if trial.wipe(t).RespawnRestricted {
					t.Fatal("invalid player proof rearmed restriction")
				}
			}
		})
	}
}

func TestPartyCheckpointOpaqueMaskCannotBorrowSourceAdmission(t *testing.T) {
	for _, change := range []string{"source-slot", "core", "generation"} {
		t.Run(change, func(t *testing.T) {
			trials := nativeEnvelopeCheckpointPair(t)
			host := trials[0]
			var packet pairResetEnvelope
			for _, candidate := range pairResetEnvelopes(t) {
				if candidate.Frame == 6582 {
					packet = candidate
				}
			}
			request := packet.request(t, host)
			before := host.activity.checkpoint.release
			host.session.mu.Lock()
			switch change {
			case "source-slot":
				request.Body[0]--
			case "core":
				copy := *host.session.selectedCore
				host.session.selectedCore = &copy
			case "generation":
				host.session.resourceJoinGeneration++
			}
			host.session.mu.Unlock()
			host.activity.mu.Lock()
			owned := host.activity.checkpoint.ownsEntityRelease(host.activity, host.session, request)
			host.activity.mu.Unlock()
			if owned || host.activity.checkpoint.release != before {
				t.Fatal("opaque native mask authorized foreign source/admission")
			}
		})
	}
}

// C11 and F12 must describe the armed resource-map, not merely agree with
// each other. Leave actual Current/Goal64 and all native envelope metadata.
func TestPartyCheckpointMatchingPlayerAndRefreshCannotBorrowWrongMap(t *testing.T) {
	trials := nativeEnvelopeCheckpointPair(t)
	for _, packet := range pairResetEnvelopes(t) {
		if packet.ResponseDependent {
			continue
		}
		trial := trials[packet.LogicalSlot]
		request := packet.request(t, trial)
		if packet.LogicalSlot == 0 && packet.Kind == SAActivityClientRequestRefresh {
			refresh, err := ParseActivityClientRefresh(request.Body)
			if err != nil {
				t.Fatal(err)
			}
			if refresh.MapBubbleIndex >= 0 {
				writeMSBUintBits(request.Body, 32, 32, uint64(uint32(9)^0x80000000))
			}
		}
		if packet.Frame == 6665 {
			// The single native F12 starts its fixed PlayerCore after bit67.
			writeMSBUintBits(request.Body, 67, 32, uint64(uint32(9)^0x80000000))
		}
		if err := trial.session.handleGeneratedStory(t.Context(), request); err != nil {
			t.Fatalf("frame%d: %v", packet.Frame, err)
		}
		waitCheckpointMembershipPublisher(t, trial.activity.group)
	}
	if !trials[0].activity.checkpoint.player.ready() || trials[0].activity.checkpoint.playerReady() {
		t.Fatal("fixture must agree on its foreign map while target qualification rejects it")
	}
	if len(fallbackLifecycleTrial(t, trials[0]).events(t, "strike.checkpoint.retry")) != 0 {
		t.Fatal("matching foreign-map C11/F12 released target64 retry")
	}
	for _, trial := range trials {
		if trial.wipe(t).RespawnRestricted {
			t.Fatal("wrong-map player pair rearmed restriction")
		}
	}
}
