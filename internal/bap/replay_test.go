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

	frames, ok := session.framesForClient(0x79, 2)
	if !ok {
		t.Fatal("missing 0x79 replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0x7a})

	frames, ok = session.framesForClient(0x0a, 4)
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
	frames, ok := session.framesForClient(0x79, 2)
	if !ok {
		t.Fatal("missing 0x79 replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0x7a})

	frames, ok = session.framesForClient(0x0c, 6)
	if !ok {
		t.Fatal("missing 0x0c timeline replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0x0d, 0x7b})

	frames, ok = session.framesForClient(0x20, 7)
	if !ok {
		t.Fatal("missing 0x20 timeline replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0x21})

	frames, ok = session.framesForClient(0x0a, 8)
	if !ok {
		t.Fatal("missing 0x0a timeline replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x0b})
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
	frames, ok := session.framesForClient(0x06, 2)
	if !ok {
		t.Fatal("missing 0x06 replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0x07})

	frames, ok = session.framesForClient(0x08, 3)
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
