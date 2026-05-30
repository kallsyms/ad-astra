package bap

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"testing"
)

func TestCaptureReplaySchedulesStartupFramesInServerStreamOrder(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":2,"id":30,"context":0,"payload_hex":"aa"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":2,"id":25,"context":1,"payload_hex":"bb"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":121,"context":2,"payload_hex":""}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":4,"payload_hex":"02bd"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":2,"id":31,"context":0,"payload_hex":"00c8aa"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":2,"id":26,"context":1,"payload_hex":"00c8bb"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":122,"context":2,"payload_hex":"00c8"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":1,"payload_hex":"aabb"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":4,"payload_hex":"00c802bd1800000140"}
`)

	session := replay.newSession()
	clear, ok := session.clearResponse(0x1e)
	if !ok {
		t.Fatal("missing clear 0x1f response")
	}
	if clear.id != 0x1f || clear.context != 0 || hex.EncodeToString(clear.payload) != "00c8aa" {
		t.Fatalf("clear response = id %#x context %d payload %x, want 0x1f/0/00c8aa", clear.id, clear.context, clear.payload)
	}

	frames, ok := session.framesForClient(0x79, 2, nil)
	if !ok {
		t.Fatal("missing 0x79 replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0x7a})

	frames, ok = session.framesForClient(0x0a, 4, []byte{0x02, 0xbd})
	if !ok {
		t.Fatal("missing 0x0a replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x0b})
	if got := hex.EncodeToString(frames[1].payload); got != "00c802bd1800000140" {
		t.Fatalf("0x0b payload = %s, want captured payload", got)
	}
}

func TestCaptureReplayTimelineSendsFramesBetweenCapturedClientFrames(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":121,"context":2,"payload_hex":"","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":122,"context":2,"payload_hex":"00c8","frame_ts":1.020,"frame_order":11,"frame_offset":0}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":12,"context":6,"payload_hex":"044000000007bad13f","frame_ts":2.000,"frame_order":20,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":13,"context":6,"payload_hex":"00c8","frame_ts":2.020,"frame_order":21,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":1,"payload_hex":"aabb","frame_ts":2.500,"frame_order":22,"frame_offset":130}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":32,"context":7,"payload_hex":"","frame_ts":2.700,"frame_order":23,"frame_offset":120}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":33,"context":7,"payload_hex":"00c82000","frame_ts":2.730,"frame_order":24,"frame_offset":160}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":8,"payload_hex":"02bd","frame_ts":3.000,"frame_order":25,"frame_offset":140}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":2,"payload_hex":"ccdd","frame_ts":3.010,"frame_order":26,"frame_offset":180}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":8,"payload_hex":"00c802bd1800000140","frame_ts":3.020,"frame_order":27,"frame_offset":210}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x79, 2, nil)
	if !ok {
		t.Fatal("missing 0x79 replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0x7a})

	frames, ok = session.framesForClient(0x0c, 6, mustDecodeHexForTest(t, "044000000007bad13f"))
	if !ok {
		t.Fatal("missing 0x0c timeline replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0x0d, 0x7b})

	frames, ok = session.framesForClient(0x20, 7, nil)
	if !ok {
		t.Fatal("missing 0x20 timeline replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0x21})

	frames, ok = session.framesForClient(0x0a, 8, []byte{0x02, 0xbd})
	if !ok {
		t.Fatal("missing 0x0a timeline replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x0b})
}

func TestCaptureReplayCanForceNextCapturedExchange(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":9,"payload_hex":"","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":9,"payload_hex":"00c8","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":12,"payload_hex":"01f8200000000ef35ec800","frame_ts":2.000,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":2,"payload_hex":"aabb","frame_ts":2.020,"frame_order":13,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":12,"payload_hex":"00c801f81800000130","frame_ts":2.030,"frame_order":14,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":13,"payload_hex":"","frame_ts":3.000,"frame_order":15,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":13,"payload_hex":"00c8","frame_ts":3.010,"frame_order":16,"frame_offset":60}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0xfa, 9, nil)
	if !ok {
		t.Fatal("missing first keepalive replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0xfb})

	exchange, ok := session.forceNextEncryptedExchange()
	if !ok {
		t.Fatal("missing forced captured exchange")
	}
	if exchange.clientFrame.id != 0x0a || exchange.clientFrame.context != 12 {
		t.Fatalf("forced client = %#x/%d, want 0x0a/12", exchange.clientFrame.id, exchange.clientFrame.context)
	}
	assertCapturedIDs(t, exchange.serverFrames, []uint16{0x7b, 0x0b})

	frames, ok = session.framesForClient(0xfa, 13, nil)
	if !ok {
		t.Fatal("missing post-force keepalive replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0xfb})
}

func TestCaptureReplayForceBatchesConsecutiveClientFrames(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":18,"payload_hex":"","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":18,"payload_hex":"00c8","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":19,"payload_hex":"00cd80","frame_ts":2.000,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":171,"context":20,"payload_hex":"aabbcc","frame_ts":2.001,"frame_order":13,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":19,"payload_hex":"00c800cd1bfffffffffffffffc","frame_ts":2.020,"frame_order":14,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":21,"payload_hex":"","frame_ts":3.000,"frame_order":15,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":21,"payload_hex":"00c8","frame_ts":3.010,"frame_order":16,"frame_offset":60}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0xfa, 18, nil)
	if !ok {
		t.Fatal("missing first keepalive replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0xfb})

	exchange, ok := session.forceNextEncryptedExchange()
	if !ok {
		t.Fatal("missing forced captured exchange")
	}
	if exchange.clientFrame.id != 0x0a || exchange.clientFrame.context != 19 {
		t.Fatalf("forced primary client = %#x/%d, want 0x0a/19", exchange.clientFrame.id, exchange.clientFrame.context)
	}
	if len(exchange.clientFrames) != 2 {
		t.Fatalf("forced client frame count = %d, want 2", len(exchange.clientFrames))
	}
	assertCapturedIDs(t, exchange.clientFrames, []uint16{0x0a, 0xab})
	assertCapturedIDs(t, exchange.serverFrames, []uint16{0x0b})

	frames, ok = session.framesForClient(0xfa, 21, nil)
	if !ok {
		t.Fatal("missing post-force keepalive replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0xfb})
}

func TestCaptureReplayServerOnlySplitUsesBatchedClientResponses(t *testing.T) {
	clientFrames := []capturedBAPFrame{
		{id: 0x12, context: 21, payload: mustDecodeHexForTest(t, "004c5486fb7e3c00")},
		{id: 0x0a, context: 22, payload: mustDecodeHexForTest(t, "006880e600")},
	}
	serverFrames := []capturedBAPFrame{
		{id: 0x13, context: 21, payload: mustDecodeHexForTest(t, "00c8080111888a82d679be7c1000")},
		{id: 0x7b, context: 6, payload: mustDecodeHexForTest(t, "00000000")},
		{id: 0x0b, context: 22, payload: mustDecodeHexForTest(t, "00c800681800000170")},
	}

	forced, responses := splitCapturedForcedFramesForClients(clientFrames, serverFrames)
	assertCapturedIDs(t, forced, nil)
	if len(responses) != 2 {
		t.Fatalf("response exchange count = %d, want 2", len(responses))
	}
	if responses[0].clientFrame.id != 0x12 || responses[0].clientFrame.context != 21 {
		t.Fatalf("response[0] client = %#x/%d, want 0x12/21", responses[0].clientFrame.id, responses[0].clientFrame.context)
	}
	assertCapturedIDs(t, responses[0].serverFrames, []uint16{0x13, 0x7b})
	if responses[1].clientFrame.id != 0x0a || responses[1].clientFrame.context != 22 {
		t.Fatalf("response[1] client = %#x/%d, want 0x0a/22", responses[1].clientFrame.id, responses[1].clientFrame.context)
	}
	assertCapturedIDs(t, responses[1].serverFrames, []uint16{0x0b})
}

func TestCaptureReplayServerOnlySplitQueuesTenElevenResponse(t *testing.T) {
	clientFrames := []capturedBAPFrame{
		{id: 0x10, context: 28, payload: mustDecodeHexForTest(t, "0000000000000000")},
	}
	serverFrames := []capturedBAPFrame{
		{id: 0x11, context: 28, payload: mustDecodeHexForTest(t, "00c80000000000000000ac61387500007531")},
		{id: 0x7b, context: 8, payload: mustDecodeHexForTest(t, "00000000")},
		{id: 0x7b, context: 9, payload: mustDecodeHexForTest(t, "00000000")},
	}

	forced, responses := splitCapturedForcedFramesForClients(clientFrames, serverFrames)
	assertCapturedIDs(t, forced, nil)
	if len(responses) != 1 {
		t.Fatalf("response exchange count = %d, want 1", len(responses))
	}
	assertCapturedIDs(t, responses[0].serverFrames, []uint16{0x11, 0x7b, 0x7b})
}

func TestCaptureReplayServerOnlySplitKeepsPostResponseFramesQueued(t *testing.T) {
	clientFrames := []capturedBAPFrame{
		{id: 0x0a, context: 29, payload: mustDecodeHexForTest(t, "02bee000")},
	}
	serverFrames := []capturedBAPFrame{
		{id: 0x7b, context: 10, payload: mustDecodeHexForTest(t, "00000000")},
		{id: 0x7b, context: 11, payload: mustDecodeHexForTest(t, "00000000")},
		{id: 0x0b, context: 29, payload: mustDecodeHexForTest(t, "00c802be1800000190")},
		{id: 0x7b, context: 12, payload: mustDecodeHexForTest(t, "00000000")},
	}

	forced, responses := splitCapturedForcedFramesForClients(clientFrames, serverFrames)
	assertCapturedIDs(t, forced, []uint16{0x7b, 0x7b})
	if len(responses) != 1 {
		t.Fatalf("response exchange count = %d, want 1", len(responses))
	}
	assertCapturedIDs(t, responses[0].serverFrames, []uint16{0x0b, 0x7b})
}

func TestCaptureReplayQueuesNoResponseForcedClientFrames(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":19,"payload_hex":"00cd00","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":171,"context":20,"payload_hex":"aabbcc","frame_ts":1.001,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":19,"payload_hex":"00c800cd1bfffffffffffffffc","frame_ts":1.020,"frame_order":12,"frame_offset":20}
`)

	session := replay.newSession()
	session.selectConnection(0x0a)
	exchange, ok := session.forceNextEncryptedExchange()
	if !ok {
		t.Fatal("missing forced captured exchange")
	}
	_, responses := splitCapturedForcedFramesForClients(exchange.allClientFrames(), exchange.serverFrames)
	if len(responses) != 2 {
		t.Fatalf("response exchange count = %d, want 2", len(responses))
	}
	assertCapturedIDs(t, responses[0].serverFrames, []uint16{0x0b})
	assertCapturedIDs(t, responses[1].serverFrames, nil)
	session.queueForcedResponseExchanges(responses)

	frames, ok := session.framesForClient(0xab, 25, mustDecodeHexForTest(t, "aabbccddee"))
	if !ok {
		t.Fatal("missing queued no-response 0xab match")
	}
	if len(frames) != 0 {
		t.Fatalf("0xab response frame count = %d, want 0", len(frames))
	}
}

func TestCaptureReplayConsumesSyntheticIdentityLookupWithDynamicPayload(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":23,"context":14,"payload_hex":"000107ff73706f6f6b792d6f63746f70757334300000000062337573707333000100000000000000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":24,"context":14,"payload_hex":"00c8000107ff73706f6f6b792d6f63746f707573343000000000623375737073330001000000000000004000000007bad13f","frame_ts":1.020,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":12,"context":15,"payload_hex":"004000000007bad13f","frame_ts":2.000,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":13,"context":15,"payload_hex":"00c8","frame_ts":2.020,"frame_order":13,"frame_offset":30}
`)

	session := replay.newSession()
	liveIdentityPayload := mustDecodeHexForTest(t, "000107ff52504353335f374b434a3055495563550000000000000000000000000000000000000000")
	if !session.consumeSyntheticResponse(0x17, 55, liveIdentityPayload) {
		t.Fatal("synthetic 0x17 should consume captured dynamic identity lookup")
	}

	frames, ok := session.framesForClient(0x0c, 56, mustDecodeHexForTest(t, "004000000007bad13f"))
	if !ok {
		t.Fatal("missing post-identity 0x0c response")
	}
	assertCapturedIDs(t, frames, []uint16{0x0d})
	if frames[0].context != 56 {
		t.Fatalf("0x0d context = %d, want live context 56", frames[0].context)
	}
}

func TestCaptureReplayQueuesSkippedResponsesWhenMatchingFutureClient(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":23,"context":14,"payload_hex":"000107ff73706f6f6b792d6f63746f70757334300000000062337573707333000100000000000000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":24,"context":14,"payload_hex":"00c8000107ff73706f6f6b792d6f63746f707573343000000000623375737073330001000000000000004000000007bad13f","frame_ts":1.020,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":12,"context":15,"payload_hex":"004000000007bad13f","frame_ts":2.000,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":12,"context":16,"payload_hex":"024000000007bad13f","frame_ts":2.001,"frame_order":13,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":13,"context":15,"payload_hex":"00c8","frame_ts":2.020,"frame_order":14,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":13,"context":16,"payload_hex":"00c8","frame_ts":2.021,"frame_order":15,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":4,"payload_hex":"aabb","frame_ts":2.500,"frame_order":16,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":5,"payload_hex":"ccdd","frame_ts":2.501,"frame_order":17,"frame_offset":70}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":17,"payload_hex":"02bee000","frame_ts":3.000,"frame_order":18,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":6,"payload_hex":"eeff","frame_ts":3.020,"frame_order":19,"frame_offset":90}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":7,"payload_hex":"1122","frame_ts":3.021,"frame_order":20,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":17,"payload_hex":"00c802be1800000190","frame_ts":3.022,"frame_order":21,"frame_offset":110}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":26,"payload_hex":"02bee000","frame_ts":4.000,"frame_order":22,"frame_offset":120}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":9,"payload_hex":"3344","frame_ts":4.020,"frame_order":23,"frame_offset":130}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":26,"payload_hex":"00c802be18000001a0","frame_ts":4.021,"frame_order":24,"frame_offset":140}
`)

	session := replay.newSession()
	liveIdentityPayload := mustDecodeHexForTest(t, "000107ff52504353335f374b434a3055495563550000000000000000000000000000000000000000")
	if !session.consumeSyntheticResponse(0x17, 55, liveIdentityPayload) {
		t.Fatal("synthetic 0x17 should consume captured identity lookup")
	}

	frames, ok := session.framesForClient(0x0a, 56, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("early 0x02be should match but defer its response behind pending 0x0c ACKs")
	}
	if len(frames) != 0 {
		t.Fatalf("early 0x02be returned %d frames, want deferred response", len(frames))
	}

	frames, ok = session.framesForClient(0x0c, 57, mustDecodeHexForTest(t, "004000000007bad13f"))
	if !ok {
		t.Fatal("missing queued first 0x0c response")
	}
	assertCapturedIDs(t, frames, []uint16{0x0d})
	if frames[0].context != 57 {
		t.Fatalf("first 0x0d context = %d, want live context 57", frames[0].context)
	}

	frames, ok = session.framesForClient(0x0c, 58, mustDecodeHexForTest(t, "024000000007bad13f"))
	if !ok {
		t.Fatal("missing queued second 0x0c response")
	}
	assertCapturedIDs(t, frames, []uint16{0x0d, 0x7b, 0x7b, 0x7b, 0x7b, 0x0b})
	if frames[0].context != 58 {
		t.Fatalf("second 0x0d context = %d, want live context 58", frames[0].context)
	}
	if frames[5].context != 56 {
		t.Fatalf("deferred 0x02be response context = %d, want live context 56", frames[5].context)
	}

	frames, ok = session.framesForClient(0x0a, 59, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("missing next 0x02be replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x0b})
	if frames[1].context != 59 {
		t.Fatalf("next 0x0b context = %d, want live context 59", frames[1].context)
	}
}

func TestCaptureReplayCanQueueSkippedForcedResponses(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":9,"payload_hex":"","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":9,"payload_hex":"00c8","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":12,"payload_hex":"01f8200000000ef35ec800","frame_ts":2.000,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":2,"payload_hex":"aabb","frame_ts":2.020,"frame_order":13,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":12,"payload_hex":"00c801f81800000130","frame_ts":2.030,"frame_order":14,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":13,"payload_hex":"02bee0","frame_ts":3.000,"frame_order":15,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":13,"payload_hex":"00c801f91800000131","frame_ts":3.010,"frame_order":16,"frame_offset":60}
`)

	session := replay.newSession()
	if _, ok := session.framesForClient(0xfa, 9, nil); !ok {
		t.Fatal("missing first keepalive replay response")
	}
	exchange, ok := session.forceNextEncryptedExchange()
	if !ok {
		t.Fatal("missing forced captured exchange")
	}

	_, responseFrames := splitCapturedForcedFrames(exchange.clientFrame, exchange.serverFrames)
	session.queueForcedResponseFrames(exchange.clientFrame, responseFrames)

	frames, ok := session.framesForClient(0x0a, 12, mustDecodeHexForTest(t, "01f8200000000ef35ec800"))
	if !ok {
		t.Fatal("missing queued forced 0x0a replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})

	frames, ok = session.framesForClient(0x0a, 13, []byte{0x02, 0xbe, 0xe0})
	if !ok {
		t.Fatal("missing next timeline 0x0a replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
}

func TestCaptureReplayZeroATokenMatchAllowsDynamicProfileBody(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":4,"payload_hex":"01f773706f6f6b79","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":4,"payload_hex":"00c801f71800000004","frame_ts":1.010,"frame_order":11,"frame_offset":10}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x0a, 4, mustDecodeHexForTest(t, "01f75250435333"))
	if !ok {
		t.Fatal("missing token-matched 0x0a replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
}

func TestCaptureReplayZeroALargeGeneratedMatchAllowsDynamicBodySameLength(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":25,"payload_hex":"02bee0000102","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":25,"payload_hex":"00c802be1800000180","frame_ts":1.010,"frame_order":11,"frame_offset":10}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x0a, 31, mustDecodeHexForTest(t, "02bee000ffff"))
	if !ok {
		t.Fatal("missing length-matched dynamic 0x02be replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if frames[0].context != 31 {
		t.Fatalf("rewritten context = %d, want live context 31", frames[0].context)
	}
}

func TestCaptureReplayDoesNotConsumeForcedResponseForDifferentZeroAPayload(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":9,"payload_hex":"","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":9,"payload_hex":"00c8","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":12,"payload_hex":"01f8200000000ef35ec800","frame_ts":2.000,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":2,"payload_hex":"aabb","frame_ts":2.020,"frame_order":13,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":12,"payload_hex":"00c801f81800000130","frame_ts":2.030,"frame_order":14,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":13,"payload_hex":"02bd","frame_ts":3.000,"frame_order":15,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":13,"payload_hex":"00c802bd1800000140","frame_ts":3.010,"frame_order":16,"frame_offset":60}
`)

	session := replay.newSession()
	if _, ok := session.framesForClient(0xfa, 9, nil); !ok {
		t.Fatal("missing first keepalive replay response")
	}
	exchange, ok := session.forceNextEncryptedExchange()
	if !ok {
		t.Fatal("missing forced captured exchange")
	}

	_, responseFrames := splitCapturedForcedFrames(exchange.clientFrame, exchange.serverFrames)
	session.queueForcedResponseFrames(exchange.clientFrame, responseFrames)

	frames, ok := session.framesForClient(0x0a, 12, []byte{0x02, 0xbd})
	if !ok {
		t.Fatal("missing payload-matched timeline response")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if got := hex.EncodeToString(frames[0].payload); got != "00c802bd1800000140" {
		t.Fatalf("0x0b payload = %s, want 02bd response, not skipped 01f8 response", got)
	}
	if frames[0].context != 12 {
		t.Fatalf("rewritten context = %d, want live context 12", frames[0].context)
	}
}

func TestCaptureReplayDefersBatchedClientFramesAndRewritesContexts(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":13,"payload_hex":"02bd","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":14,"payload_hex":"02be","frame_ts":1.001,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":3,"payload_hex":"aabb","frame_ts":1.020,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":13,"payload_hex":"00c802bd1800000140","frame_ts":1.021,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":4,"payload_hex":"ccdd","frame_ts":1.022,"frame_order":14,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":14,"payload_hex":"00c802be1800000150","frame_ts":1.023,"frame_order":15,"frame_offset":100}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x0a, 12, []byte{0x02, 0xbd})
	if !ok {
		t.Fatal("first batched request should match")
	}
	if len(frames) != 0 {
		t.Fatalf("first batched request returned %d frames, want deferred", len(frames))
	}

	frames, ok = session.framesForClient(0x0a, 13, []byte{0x02, 0xbe})
	if !ok {
		t.Fatal("second batched request should match")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x0b, 0x7b, 0x0b})
	if frames[1].context != 12 {
		t.Fatalf("first 0x0b context = %d, want rewritten live context 12", frames[1].context)
	}
	if frames[3].context != 13 {
		t.Fatalf("second 0x0b context = %d, want rewritten live context 13", frames[3].context)
	}
}

func TestCaptureReplayKeepaliveDoesNotSkipPendingNonKeepaliveClientFrame(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":18,"payload_hex":"006980e600","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":18,"payload_hex":"00c800691800000160","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":31,"payload_hex":"","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":31,"payload_hex":"00c8","frame_ts":2.010,"frame_order":21,"frame_offset":30}
`)

	session := replay.newSession()
	if frames, ok := session.framesForClient(0xfa, 14, nil); ok || len(frames) != 0 {
		t.Fatalf("keepalive matched across pending 0x0a: ok=%v frames=%d, want miss", ok, len(frames))
	}

	frames, ok := session.framesForClient(0x0a, 18, mustDecodeHexForTest(t, "006980e600"))
	if !ok {
		t.Fatal("pending 0x0a should still be matchable")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
}

func TestCaptureReplayEmptyTwentyRequestMatchesShiftedContext(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":32,"context":18,"payload_hex":"","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":19,"payload_hex":"006800","frame_ts":1.000,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":18,"context":20,"payload_hex":"004c5486fb7e3c00","frame_ts":1.010,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":33,"context":18,"payload_hex":"00c82000","frame_ts":1.020,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":8,"payload_hex":"00000000","frame_ts":1.021,"frame_order":14,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":19,"payload_hex":"00c800681800001050","frame_ts":1.022,"frame_order":15,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":19,"context":20,"payload_hex":"00c80880f8f8dbef9095261000","frame_ts":1.023,"frame_order":16,"frame_offset":120}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x20, 22, nil)
	if !ok {
		t.Fatal("empty 0x20 should match with shifted context")
	}
	if len(frames) != 0 {
		t.Fatalf("0x20 returned %d frames, want deferred until batched request cluster completes", len(frames))
	}

	frames, ok = session.framesForClient(0x0a, 23, mustDecodeHexForTest(t, "006800"))
	if !ok {
		t.Fatal("0x0068 generated request should match after deferred 0x20")
	}
	if len(frames) != 0 {
		t.Fatalf("0x0068 returned %d frames, want deferred until following 0x12", len(frames))
	}

	frames, ok = session.framesForClient(0x12, 24, mustDecodeHexForTest(t, "004c5486fb7e3c00"))
	if !ok {
		t.Fatal("0x12 should complete captured 0x20/0x0068/0x12 cluster")
	}
	assertCapturedIDs(t, frames, []uint16{0x21, 0x7b, 0x0b, 0x13})
	if frames[0].context != 22 {
		t.Fatalf("0x21 context = %d, want live 0x20 context 22", frames[0].context)
	}
	if frames[2].context != 23 {
		t.Fatalf("0x0b context = %d, want live 0x0068 context 23", frames[2].context)
	}
	if frames[3].context != 24 {
		t.Fatalf("0x13 context = %d, want live 0x12 context 24", frames[3].context)
	}
}

func TestCaptureReplayQueuesSkippedCompletionWhenLiveBatchOrderDiffers(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":32,"context":18,"payload_hex":"","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":19,"payload_hex":"006800","frame_ts":1.000,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":18,"context":20,"payload_hex":"004c5486fb7e3c00","frame_ts":1.010,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":33,"context":18,"payload_hex":"00c82000","frame_ts":1.020,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":8,"payload_hex":"00000000","frame_ts":1.021,"frame_order":14,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":19,"payload_hex":"00c800681800001050","frame_ts":1.022,"frame_order":15,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":19,"context":20,"payload_hex":"00c80880f8f8dbef9095261000","frame_ts":1.023,"frame_order":16,"frame_offset":120}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x20, 22, nil)
	if !ok {
		t.Fatal("empty 0x20 should match with shifted context")
	}
	if len(frames) != 0 {
		t.Fatalf("0x20 returned %d frames, want deferred until batched request cluster completes", len(frames))
	}

	frames, ok = session.framesForClient(0x12, 24, mustDecodeHexForTest(t, "004c5486fb7e3c00"))
	if !ok {
		t.Fatal("0x12 should match even when live 0x0068 arrives after it")
	}
	assertCapturedIDs(t, frames, []uint16{0x21, 0x7b, 0x13})
	if frames[0].context != 22 {
		t.Fatalf("0x21 context = %d, want live 0x20 context 22", frames[0].context)
	}
	if frames[2].context != 24 {
		t.Fatalf("0x13 context = %d, want live 0x12 context 24", frames[2].context)
	}

	frames, ok = session.framesForClient(0x0a, 23, mustDecodeHexForTest(t, "006800"))
	if !ok {
		t.Fatal("late live 0x0068 should receive queued captured response")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if frames[0].context != 23 {
		t.Fatalf("0x0b context = %d, want live 0x0068 context 23", frames[0].context)
	}
}

func TestCaptureReplayIndexedMatchStaysInCurrentPhase(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":11,"payload_hex":"02bee000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":11,"payload_hex":"00c802be1800000111","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":32,"context":18,"payload_hex":"","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":19,"payload_hex":"006800","frame_ts":2.001,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":18,"context":20,"payload_hex":"004c5486fb7e3c00","frame_ts":2.010,"frame_order":22,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":33,"context":18,"payload_hex":"00c82000","frame_ts":2.020,"frame_order":23,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":19,"payload_hex":"00c800681800001050","frame_ts":2.021,"frame_order":24,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":19,"context":20,"payload_hex":"00c80880f8f8dbef9095261000","frame_ts":2.022,"frame_order":25,"frame_offset":70}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":25,"payload_hex":"02bee000","frame_ts":3.000,"frame_order":30,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":25,"payload_hex":"00c802be1800000222","frame_ts":3.010,"frame_order":31,"frame_offset":90}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x0a, 29, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("missing pre-director 0x02be response")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if got := hex.EncodeToString(frames[0].payload); got != "00c802be1800000111" {
		t.Fatalf("pre-director 0x02be response payload = %s, want pre-director response", got)
	}

	frames, ok = session.framesForClient(0x20, 30, nil)
	if !ok {
		t.Fatal("missing director 0x20 response")
	}
	if len(frames) != 0 {
		t.Fatalf("0x20 returned %d frames, want deferred", len(frames))
	}
	frames, ok = session.framesForClient(0x0a, 31, mustDecodeHexForTest(t, "006800"))
	if !ok {
		t.Fatal("missing director 0x0068 response")
	}
	if len(frames) != 0 {
		t.Fatalf("0x0068 returned %d frames, want deferred", len(frames))
	}
	frames, ok = session.framesForClient(0x12, 32, mustDecodeHexForTest(t, "004c5486fb7e3c00"))
	if !ok {
		t.Fatal("missing director 0x12 response")
	}
	assertCapturedIDs(t, frames, []uint16{0x21, 0x0b, 0x13})

	frames, ok = session.framesForClient(0x0a, 33, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("missing post-director 0x02be response")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if got := hex.EncodeToString(frames[0].payload); got != "00c802be1800000222" {
		t.Fatalf("0x02be response payload = %s, want post-director response", got)
	}
	if frames[0].context != 33 {
		t.Fatalf("post-director 0x0b context = %d, want live context 33", frames[0].context)
	}
}

func TestCaptureReplayRepeatsLast02BEStatusWhenCaptureTailExhausted(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":26,"payload_hex":"02bee000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":9,"payload_hex":"aabb","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":26,"payload_hex":"00c802be1800001060","frame_ts":1.011,"frame_order":12,"frame_offset":20}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x0a, 29, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("missing captured 0x02be response")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x0b})
	if frames[1].context != 29 {
		t.Fatalf("captured 0x0b context = %d, want live context 29", frames[1].context)
	}

	frames, ok = session.framesForClient(0x0a, 39, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("missing repeated 0x02be status")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if frames[0].context != 39 {
		t.Fatalf("repeated 0x0b context = %d, want live context 39", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c802be1800001060" {
		t.Fatalf("repeated 0x0b payload = %s, want previous status payload", got)
	}
}

func TestCaptureReplaySkipsResponsesForUnobservedClientRequests(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":171,"context":20,"payload_hex":"aabb","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":19,"payload_hex":"00c800cd1bfffffffffffffffc","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":7,"payload_hex":"ccdd","frame_ts":1.020,"frame_order":12,"frame_offset":20}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0xab, 21, []byte{0xaa, 0xbb})
	if !ok {
		t.Fatal("0xab should match by payload despite shifted context")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b})
}

func TestCaptureReplaySelectsConnectionByFirstEncryptedClientMessage(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":121,"context":2,"payload_hex":""}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":122,"context":2,"payload_hex":"00c8"}
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":2,"id":30,"context":0,"payload_hex":"cc"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":2,"id":25,"context":1,"payload_hex":"dd"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":6,"context":2,"payload_hex":""}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"01"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":2,"id":31,"context":0,"payload_hex":"00c8cc"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":2,"id":26,"context":1,"payload_hex":"00c8dd"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":7,"context":2,"payload_hex":"00c8"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":0,"payload_hex":"b001"}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x06, 2, nil)
	if !ok {
		t.Fatal("missing 0x06 replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0x07})

	frames, ok = session.framesForClient(0x08, 3, []byte{0x01})
	if !ok {
		t.Fatal("missing 0x08 replay response with retail server-local context")
	}
	assertCapturedIDs(t, frames, []uint16{0x09})
	if frames[0].context != 0 {
		t.Fatalf("0x09 context = %d, want captured server-local context 0", frames[0].context)
	}
}

func TestSessionCryptoFromCapturedLoginResponse(t *testing.T) {
	payload, err := hex.DecodeString("00c800000050b804eda63c35fdf14698e095be2bf3a925f84fb035a9ff03cbebd656ebc0aaf18cf91194bc07b02699a7726d2c40eb07446531cdb0314e13cbaddc43ce1bd24691b218596760081e2f22404234c7272d")
	if err != nil {
		t.Fatal(err)
	}
	crypto, ok, err := sessionCryptoFromLoginPayload(payload, retailBAPTokenKey, retailBAPTokenMACKey)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("captured login response did not produce session crypto")
	}
	if got := hex.EncodeToString(crypto.txNonce); got != "19811b1f2cae96736a3e82e0" {
		t.Fatalf("tx nonce = %s, want captured server nonce", got)
	}
	if got := hex.EncodeToString(crypto.rxNonce); got != "19811b1f2cae96736a3e82e1" {
		t.Fatalf("rx nonce = %s, want captured client nonce", got)
	}
	sum := sha256.Sum256(crypto.key)
	if got := hex.EncodeToString(sum[:8]); got != "f53973378f71197a" {
		t.Fatalf("session key sha256 prefix = %s, want captured key prefix", got)
	}
}

func loadCaptureReplayForTest(t *testing.T, body string) *captureReplay {
	t.Helper()

	path := t.TempDir() + "/capture.jsonl"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	replay, err := loadCaptureReplay(path)
	if err != nil {
		t.Fatal(err)
	}
	return replay
}

func assertCapturedIDs(t *testing.T, frames []capturedBAPFrame, want []uint16) {
	t.Helper()

	if len(frames) != len(want) {
		t.Fatalf("frame count = %d, want %d", len(frames), len(want))
	}
	for i, frame := range frames {
		if frame.id != want[i] {
			t.Fatalf("frame[%d] id = %#x, want %#x", i, frame.id, want[i])
		}
	}
}

func mustDecodeHexForTest(t *testing.T, text string) []byte {
	t.Helper()

	out, err := hex.DecodeString(text)
	if err != nil {
		t.Fatal(err)
	}
	return out
}
