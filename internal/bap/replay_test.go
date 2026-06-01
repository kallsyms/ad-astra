package bap

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/kallsyms/d1-server/internal/wire"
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

func TestRewriteCaptureReplayPeerUDPEndpointRewritesDemonwarePeerRecord(t *testing.T) {
	payload := mustDecodeHexForTest(t, "00c8080110e5fe9ab1a2da8dfd191a570a520a3e0a3ccb270b4d732282dac0a800f8020c00ff00ff000000ff00ff0000422c1866020cfc0fe6dbe73501000000000041f4a260cc5968903ed83ec371bcc00f120641424d322d351db63e783f2d0000803f109003")
	rewritten, ok := (&Server{ReplayPeerUDPEndpoint: "127.0.0.2:3074"}).rewriteCaptureReplayPeerUDPEndpoint(0x2b, payload)
	if !ok {
		t.Fatal("expected peer UDP endpoint rewrite")
	}
	if bytes.Contains(rewritten, mustDecodeHexForTest(t, "c0a800f8020c")) {
		t.Fatalf("rewritten payload still contains captured private endpoint: %x", rewritten)
	}
	if bytes.Contains(rewritten, mustDecodeHexForTest(t, "422c1866020c")) {
		t.Fatalf("rewritten payload still contains captured public endpoint: %x", rewritten)
	}
	if got := bytes.Count(rewritten, mustDecodeHexForTest(t, "7f000002020c")); got != 2 {
		t.Fatalf("rewritten local endpoint count = %d, want 2 in %x", got, rewritten)
	}
	if bytes.Contains(payload, mustDecodeHexForTest(t, "7f000002020c")) {
		t.Fatal("rewrite mutated original payload")
	}
}

func TestRewriteCaptureReplayPeerUDPEndpointNoneUsesNoPeerResponse(t *testing.T) {
	payload := mustDecodeHexForTest(t, "00c8080110e5fe9ab1a2da8dfd191a570a520a3e0a3ccb270b4d732282dac0a800f8020c00ff00ff000000ff00ff0000422c1866020cfc0fe6dbe73501000000000041f4a260cc5968903ed83ec371bcc00f120641424d322d351db63e783f2d0000803f109003")
	rewritten, ok := (&Server{ReplayPeerUDPEndpoint: "none"}).rewriteCaptureReplayPeerUDPEndpoint(0x2b, payload)
	if !ok {
		t.Fatal("expected peer UDP endpoint no-peer rewrite")
	}
	if got, want := hex.EncodeToString(rewritten), "00c8080110e5fe9ab1a2da8dfd191a03109003"; got != want {
		t.Fatalf("rewritten no-peer payload = %s, want %s", got, want)
	}
	if bytes.Contains(payload, mustDecodeHexForTest(t, "1a03109003")) {
		t.Fatal("rewrite mutated original payload")
	}
}

func TestRewriteCaptureReplayPeerUDPEndpointZeroesDemonwarePeerRecord(t *testing.T) {
	payload := mustDecodeHexForTest(t, "00c8080110e5fe9ab1a2da8dfd191a570a520a3e0a3ccb270b4d732282dac0a800f8020c00ff00ff000000ff00ff0000422c1866020cfc0fe6dbe73501000000000041f4a260cc5968903ed83ec371bcc00f120641424d322d351db63e783f2d0000803f109003")
	rewritten, ok := (&Server{ReplayPeerUDPEndpoint: "zero"}).rewriteCaptureReplayPeerUDPEndpoint(0x2b, payload)
	if !ok {
		t.Fatal("expected peer UDP endpoint zero rewrite")
	}
	if bytes.Contains(rewritten, mustDecodeHexForTest(t, "c0a800f8020c")) {
		t.Fatalf("rewritten payload still contains captured private endpoint: %x", rewritten)
	}
	if bytes.Contains(rewritten, mustDecodeHexForTest(t, "422c1866020c")) {
		t.Fatalf("rewritten payload still contains captured public endpoint: %x", rewritten)
	}
	if got := bytes.Count(rewritten, mustDecodeHexForTest(t, "000000000000")); got != 2 {
		t.Fatalf("rewritten zero endpoint count = %d, want 2 in %x", got, rewritten)
	}
	if bytes.Contains(payload, mustDecodeHexForTest(t, "000000000000")) {
		t.Fatal("rewrite mutated original payload")
	}
}

func TestSuppressCaptureReplayPeerUDPFrame(t *testing.T) {
	payload := mustDecodeHexForTest(t, "00c8080110e5fe9ab1a2da8dfd191a570a520a3e0a3ccb270b4d732282dac0a800f8020c00ff00ff000000ff00ff0000422c1866020cfc0fe6dbe73501000000000041f4a260cc5968903ed83ec371bcc00f120641424d322d351db63e783f2d0000803f109003")
	srv := &Server{ReplayPeerUDPEndpoint: "drop"}
	if !srv.suppressCaptureReplayPeerUDPFrame(0x2b, payload) {
		t.Fatal("expected Demonware peer 0x2b frame to be suppressed")
	}
	if srv.suppressCaptureReplayPeerUDPFrame(0x2a, payload) {
		t.Fatal("unexpected suppression for non-0x2b frame")
	}
	if (&Server{}).suppressCaptureReplayPeerUDPFrame(0x2b, payload) {
		t.Fatal("unexpected suppression without drop mode")
	}
	if srv.suppressCaptureReplayPeerUDPFrame(0x2b, mustDecodeHexForTest(t, "00c8080310e3d89180d8fceda1d3012a00")) {
		t.Fatal("unexpected suppression for non-peer 0x2b frame")
	}
}

func TestCaptureReplayRepeatsLastTwoBSubtypeResponseWithLiveContextAndToken(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":80,"payload_hex":"0802100118aa01","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":80,"payload_hex":"00c8080110aa011a01ff","frame_ts":1.010,"frame_order":11,"frame_offset":10}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x2a, 80, mustDecodeHexForTest(t, "0802100118aa01"))
	if !ok {
		t.Fatal("missing captured 0x2a subtype-1 response")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})

	frames, ok = session.framesForClient(0x2a, 81, mustDecodeHexForTest(t, "0802100118bb01"))
	if !ok {
		t.Fatal("missing repeated 0x2a subtype-1 response")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})
	if frames[0].context != 81 {
		t.Fatalf("repeated 0x2b context = %d, want live context 81", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c8080110bb011a01ff" {
		t.Fatalf("repeated 0x2b payload = %s, want live token rewritten", got)
	}
}

func TestCaptureReplaySynthesizesSubtypeThreeTwoBStatus(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":32,"context":7,"payload_hex":"","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":33,"context":7,"payload_hex":"00c82000","frame_ts":1.010,"frame_order":11,"frame_offset":10}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x2a, 40, mustDecodeHexForTest(t, "0802100318bb01"))
	if !ok {
		t.Fatal("missing synthetic 0x2a subtype-3 response")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})
	if frames[0].context != 40 {
		t.Fatalf("synthetic 0x2b context = %d, want live context 40", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c8080310bb012a00" {
		t.Fatalf("synthetic 0x2b payload = %s, want live subtype-3 token", got)
	}
}

func TestCaptureReplaySyntheticSubtypeThreePromotesFutureLaunchTail(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":171,"context":20,"payload_hex":"aa","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":30,"payload_hex":"01","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":18,"context":21,"payload_hex":"bb","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":19,"context":21,"payload_hex":"00c8","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":31,"payload_hex":"02","frame_ts":2.020,"frame_order":22,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":22,"payload_hex":"0802100118aa01","frame_ts":3.000,"frame_order":30,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":22,"payload_hex":"00c8080110aa011a01ff","frame_ts":3.010,"frame_order":31,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":32,"payload_hex":"03","frame_ts":3.020,"frame_order":32,"frame_offset":70}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":23,"payload_hex":"0000000000000000","frame_ts":4.000,"frame_order":40,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":23,"payload_hex":"00c80000000000000000ac61387500007531","frame_ts":4.010,"frame_order":41,"frame_offset":90}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0xab, 20, []byte{0xaa})
	if !ok {
		t.Fatal("missing captured 0xab response")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b})

	frames, ok = session.framesForClient(0x2a, 24, mustDecodeHexForTest(t, "0802100318bb01"))
	if !ok {
		t.Fatal("missing synthetic subtype-3 response")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b, 0x7b, 0x7b})
	if session.eventIndex != 8 {
		t.Fatalf("eventIndex = %d, want next endpoint index 8", session.eventIndex)
	}

	frames, ok = session.framesForClient(0x10, 25, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("endpoint should remain matchable after synthetic subtype-3 promotion")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})
}

func TestCaptureReplayRepeatedSubtypeThreePromotesFutureLaunchTail(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":171,"context":20,"payload_hex":"bb","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":30,"payload_hex":"01","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":18,"context":21,"payload_hex":"cc","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":19,"context":21,"payload_hex":"00c8","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":31,"payload_hex":"02","frame_ts":2.020,"frame_order":22,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":22,"payload_hex":"0802100118cc01","frame_ts":3.000,"frame_order":30,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":22,"payload_hex":"00c8080110cc011a01ff","frame_ts":3.010,"frame_order":31,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":32,"payload_hex":"03","frame_ts":3.020,"frame_order":32,"frame_offset":70}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":23,"payload_hex":"0000000000000000","frame_ts":4.000,"frame_order":40,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":23,"payload_hex":"00c80000000000000000ac61387500007531","frame_ts":4.010,"frame_order":41,"frame_offset":90}
`)

	session := replay.newSession()
	session.rememberReusableResponsesFromFrames([]capturedBAPFrame{{
		direction: "server_to_client",
		frameKind: 1,
		id:        0x2b,
		context:   10,
		payload:   mustDecodeHexForTest(t, "00c8080310aa012a00"),
	}})

	frames, ok := session.framesForClient(0xab, 20, []byte{0xbb})
	if !ok {
		t.Fatal("missing captured post-activity 0xab response")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b})

	frames, ok = session.framesForClient(0x2a, 24, mustDecodeHexForTest(t, "0802100318dd01"))
	if !ok {
		t.Fatal("missing repeated subtype-3 response")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b, 0x7b, 0x7b})
	if got := hex.EncodeToString(frames[0].payload); got != "00c8080310dd012a00" {
		t.Fatalf("repeated subtype-3 payload = %s, want live token rewritten", got)
	}
	if session.eventIndex != 8 {
		t.Fatalf("eventIndex = %d, want next endpoint index 8", session.eventIndex)
	}

	frames, ok = session.framesForClient(0x10, 25, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("endpoint should remain matchable after repeated subtype-3 promotion")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})
}

func TestCaptureReplayRepeatedSubtypeThreeReleasesDeferredEndpointTail(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":80,"payload_hex":"0802100318aa01","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":80,"payload_hex":"00c8080310aa012a00","frame_ts":1.010,"frame_order":11,"frame_offset":10}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x2a, 80, mustDecodeHexForTest(t, "0802100318aa01"))
	if !ok {
		t.Fatal("missing captured 0x2a subtype-3 response")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})
	session.pendingEndpointLaunchTail = []capturedBAPFrame{{
		direction: "server_to_client",
		frameKind: 1,
		id:        0x7b,
		context:   81,
		payload:   []byte{0xaa},
	}}

	frames, ok = session.framesForClient(0x2a, 81, mustDecodeHexForTest(t, "0802100318bb01"))
	if !ok {
		t.Fatal("missing repeated 0x2a subtype-3 response")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b, 0x7b})
	if len(session.pendingEndpointLaunchTail) != 0 {
		t.Fatal("deferred endpoint tail was not released")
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

func TestCaptureReplayPreservesUntimedFileOrder(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":1,"payload_hex":"","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":1,"payload_hex":"00c8","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":18,"context":77,"payload_hex":"004c5486fb7e3c00"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":19,"context":77,"payload_hex":"00c80880f8f8dbef9095261000"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":78,"payload_hex":"0802100418aaaaaaaa"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":78,"payload_hex":"00c8080410aaaaaaaa"}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0xfa, 1, nil)
	if !ok {
		t.Fatal("missing initial timed keepalive response")
	}
	assertCapturedIDs(t, frames, []uint16{0xfb})

	frames, ok = session.framesForClient(0x12, 150, mustDecodeHexForTest(t, "004c5486fb7e3c00"))
	if !ok {
		t.Fatal("missing untimed 0x12 replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0x13})
	if frames[0].context != 150 {
		t.Fatalf("0x13 context = %d, want live context 150", frames[0].context)
	}

	frames, ok = session.framesForClient(0x2a, 151, mustDecodeHexForTest(t, "0802100418bbbbbbbb"))
	if !ok {
		t.Fatal("missing untimed 0x2a replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})
	if frames[0].context != 151 {
		t.Fatalf("0x2b context = %d, want live context 151", frames[0].context)
	}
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

func TestCaptureReplaySplitsEarly02BEPollAroundSkippedAcks(t *testing.T) {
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
		t.Fatal("early 0x02be should match across pending 0x0c ACKs")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if frames[0].context != 56 {
		t.Fatalf("early 0x0b context = %d, want live 0x02be context 56", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c802be1800000190" {
		t.Fatalf("early 0x0b payload = %s, want captured status", got)
	}

	frames, ok = session.framesForClient(0x0c, 57, mustDecodeHexForTest(t, "004000000007bad13f"))
	if !ok {
		t.Fatal("missing queued first 0x0c response")
	}
	assertCapturedIDs(t, frames, []uint16{0x0d})
	if frames[0].context != 57 {
		t.Fatalf("first delayed 0x0d context = %d, want live context 57", frames[0].context)
	}

	frames, ok = session.framesForClient(0x0c, 58, mustDecodeHexForTest(t, "024000000007bad13f"))
	if !ok {
		t.Fatal("missing queued second 0x0c response")
	}
	assertCapturedIDs(t, frames, []uint16{0x0d, 0x7b, 0x7b, 0x7b, 0x7b})
	if frames[0].context != 58 {
		t.Fatalf("second delayed 0x0d context = %d, want live context 58", frames[0].context)
	}

	frames, ok = session.framesForClient(0x0a, 59, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("missing next captured 0x02be response after skipped ACKs")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x0b})
	if frames[1].context != 59 {
		t.Fatalf("next 0x0b context = %d, want live context 59", frames[1].context)
	}
	if got := hex.EncodeToString(frames[1].payload); got != "00c802be18000001a0" {
		t.Fatalf("next 0x0b payload = %s, want next captured status", got)
	}

	frames, ok = session.framesForClient(0x0a, 60, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("missing repeated 0x02be response after capture tail")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if frames[0].context != 60 {
		t.Fatalf("repeated 0x0b context = %d, want live context 60", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c802be18000001a0" {
		t.Fatalf("repeated 0x0b payload = %s, want last captured status", got)
	}
}

func TestCaptureReplaySplitsEarly02BEPollBeforeSkippedAcksWithLastStatus(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":10,"payload_hex":"02bee000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":10,"payload_hex":"00c802be1800001030","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":23,"context":14,"payload_hex":"000107ff73706f6f6b792d6f63746f70757334300000000062337573707333000100000000000000","frame_ts":2.000,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":24,"context":14,"payload_hex":"00c8000107ff73706f6f6b792d6f63746f707573343000000000623375737073330001000000000000004000000007bad13f","frame_ts":2.020,"frame_order":13,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":12,"context":15,"payload_hex":"004000000007bad13f","frame_ts":3.000,"frame_order":14,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":12,"context":16,"payload_hex":"024000000007bad13f","frame_ts":3.001,"frame_order":15,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":13,"context":15,"payload_hex":"00c8","frame_ts":3.020,"frame_order":16,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":13,"context":16,"payload_hex":"00c8","frame_ts":3.021,"frame_order":17,"frame_offset":70}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":4,"payload_hex":"aabb","frame_ts":3.500,"frame_order":18,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":5,"payload_hex":"ccdd","frame_ts":3.501,"frame_order":19,"frame_offset":90}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":17,"payload_hex":"02bee000","frame_ts":4.000,"frame_order":20,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":6,"payload_hex":"eeff","frame_ts":4.020,"frame_order":21,"frame_offset":110}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":7,"payload_hex":"1122","frame_ts":4.021,"frame_order":22,"frame_offset":120}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":17,"payload_hex":"00c802be1800001040","frame_ts":4.022,"frame_order":23,"frame_offset":130}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x0a, 40, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("missing initial 0x02be response")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if got := hex.EncodeToString(frames[0].payload); got != "00c802be1800001030" {
		t.Fatalf("initial 0x0b payload = %s, want captured status", got)
	}

	liveIdentityPayload := mustDecodeHexForTest(t, "000107ff52504353335f374b434a3055495563550000000000000000000000000000000000000000")
	if !session.consumeSyntheticResponse(0x17, 55, liveIdentityPayload) {
		t.Fatal("synthetic 0x17 should consume captured identity lookup")
	}

	frames, ok = session.framesForClient(0x0a, 56, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("early 0x02be should be accepted before skipped ACKs")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if frames[0].context != 56 {
		t.Fatalf("early 0x0b context = %d, want live 0x02be context 56", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c802be1800001040" {
		t.Fatalf("early 0x0b payload = %s, want captured future status", got)
	}

	frames, ok = session.framesForClient(0x0c, 57, mustDecodeHexForTest(t, "004000000007bad13f"))
	if !ok {
		t.Fatal("missing first 0x0c response after early poll")
	}
	assertCapturedIDs(t, frames, []uint16{0x0d})
	if frames[0].context != 57 {
		t.Fatalf("first delayed 0x0d context = %d, want live context 57", frames[0].context)
	}

	frames, ok = session.framesForClient(0x0c, 58, mustDecodeHexForTest(t, "024000000007bad13f"))
	if !ok {
		t.Fatal("missing second 0x0c response after early poll")
	}
	assertCapturedIDs(t, frames, []uint16{0x0d, 0x7b, 0x7b, 0x7b, 0x7b})
	if frames[0].context != 58 {
		t.Fatalf("second delayed 0x0d context = %d, want live context 58", frames[0].context)
	}
	frames, ok = session.framesForClient(0x0a, 59, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("missing repeated 0x02be response after skipped ACKs")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if frames[0].context != 59 {
		t.Fatalf("repeated 0x0b context = %d, want live context 59", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c802be1800001040" {
		t.Fatalf("repeated 0x0b payload = %s, want captured future status", got)
	}
}

func TestCaptureReplayRemembers02BEStatusFromStatusReportFlushedBatch(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":13,"payload_hex":"02bee000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":14,"payload_hex":"00cd00","frame_ts":1.001,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":171,"context":15,"payload_hex":"aabbcc","frame_ts":1.002,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":3,"payload_hex":"aabb","frame_ts":1.020,"frame_order":13,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":13,"payload_hex":"00c802be1800001030","frame_ts":1.021,"frame_order":14,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":14,"payload_hex":"00c800cd1bfffffffffffffffc","frame_ts":1.022,"frame_order":15,"frame_offset":50}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":23,"context":16,"payload_hex":"000107ff73706f6f6b792d6f63746f70757334300000000062337573707333000100000000000000","frame_ts":2.000,"frame_order":20,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":24,"context":16,"payload_hex":"00c8000107ff73706f6f6b792d6f63746f707573343000000000623375737073330001000000000000004000000007bad13f","frame_ts":2.020,"frame_order":21,"frame_offset":70}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":12,"context":18,"payload_hex":"004000000007bad13f","frame_ts":3.000,"frame_order":30,"frame_offset":80}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":12,"context":19,"payload_hex":"024000000007bad13f","frame_ts":3.001,"frame_order":31,"frame_offset":90}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":13,"context":18,"payload_hex":"00c8","frame_ts":3.020,"frame_order":32,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":13,"context":19,"payload_hex":"00c8","frame_ts":3.021,"frame_order":33,"frame_offset":110}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":4,"payload_hex":"ccdd","frame_ts":3.500,"frame_order":34,"frame_offset":120}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":5,"payload_hex":"eeff","frame_ts":3.501,"frame_order":35,"frame_offset":130}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":20,"payload_hex":"02bee000","frame_ts":4.000,"frame_order":40,"frame_offset":140}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":6,"payload_hex":"1122","frame_ts":4.020,"frame_order":41,"frame_offset":150}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":7,"payload_hex":"3344","frame_ts":4.021,"frame_order":42,"frame_offset":160}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":20,"payload_hex":"00c802be1800001040","frame_ts":4.022,"frame_order":43,"frame_offset":170}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x0a, 13, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("initial 0x02be should be accepted while waiting for status-report batch")
	}
	if len(frames) != 0 {
		t.Fatalf("initial 0x02be returned %d frames, want deferred", len(frames))
	}

	frames, ok = session.framesForClient(0x0a, 14, mustDecodeHexForTest(t, "00cd00"))
	if !ok {
		t.Fatal("0x00cd should be accepted while waiting for status-report batch")
	}
	if len(frames) != 0 {
		t.Fatalf("0x00cd returned %d frames, want deferred", len(frames))
	}

	frames, ok = session.framesForClient(0xab, 15, mustDecodeHexForTest(t, "aabbcc"))
	if !ok {
		t.Fatal("0xab status report should flush captured batch")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x0b, 0x0b})

	liveIdentityPayload := mustDecodeHexForTest(t, "000107ff52504353335f374b434a3055495563550000000000000000000000000000000000000000")
	if !session.consumeSyntheticResponse(0x17, 16, liveIdentityPayload) {
		t.Fatal("synthetic 0x17 should consume captured identity lookup")
	}

	frames, ok = session.framesForClient(0x0a, 17, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("early 0x02be should be accepted before skipped ACKs")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if frames[0].context != 17 {
		t.Fatalf("early 0x0b context = %d, want live 0x02be context 17", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c802be1800001040" {
		t.Fatalf("early 0x02be payload = %s, want captured future status", got)
	}

	frames, ok = session.framesForClient(0x0c, 18, mustDecodeHexForTest(t, "004000000007bad13f"))
	if !ok {
		t.Fatal("missing first 0x0c response after early poll")
	}
	assertCapturedIDs(t, frames, []uint16{0x0d})
	if frames[0].context != 18 {
		t.Fatalf("first delayed 0x0d context = %d, want live context 18", frames[0].context)
	}

	frames, ok = session.framesForClient(0x0c, 19, mustDecodeHexForTest(t, "024000000007bad13f"))
	if !ok {
		t.Fatal("missing second 0x0c response after early poll")
	}
	assertCapturedIDs(t, frames, []uint16{0x0d, 0x7b, 0x7b, 0x7b, 0x7b})
	if frames[0].context != 19 {
		t.Fatalf("second delayed 0x0d context = %d, want live context 19", frames[0].context)
	}
	frames, ok = session.framesForClient(0x0a, 20, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("missing repeated 0x02be response after skipped ACKs")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if frames[0].context != 20 {
		t.Fatalf("repeated 0x0b context = %d, want live context 20", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c802be1800001040" {
		t.Fatalf("repeated 0x02be payload = %s, want captured future status", got)
	}
}

func TestCaptureReplayDefersRepeated02BEPollBeforeIdentityLookup(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":10,"payload_hex":"02bee000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":10,"payload_hex":"00c802be1800001030","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":23,"context":14,"payload_hex":"000107ff73706f6f6b792d6f63746f70757334300000000062337573707333000100000000000000","frame_ts":2.000,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":24,"context":14,"payload_hex":"00c8000107ff73706f6f6b792d6f63746f707573343000000000623375737073330001000000000000004000000007bad13f","frame_ts":2.020,"frame_order":13,"frame_offset":30}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x0a, 40, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("missing initial 0x02be response")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if got := hex.EncodeToString(frames[0].payload); got != "00c802be1800001030" {
		t.Fatalf("initial 0x0b payload = %s, want captured status", got)
	}

	frames, ok = session.framesForClient(0x0a, 41, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("repeated 0x02be before identity lookup should be accepted")
	}
	if len(frames) != 0 {
		t.Fatalf("repeated 0x02be before identity lookup returned %d frames, want deferred", len(frames))
	}

	liveIdentityPayload := mustDecodeHexForTest(t, "000107ff52504353335f374b434a3055495563550000000000000000000000000000000000000000")
	frames, ok = session.framesForClient(0x17, 42, liveIdentityPayload)
	if !ok {
		t.Fatal("identity lookup should still match after deferred repeated 0x02be")
	}
	assertCapturedIDs(t, frames, []uint16{0x18})
	if frames[0].context != 42 {
		t.Fatalf("identity response context = %d, want live context 42", frames[0].context)
	}
}

func TestCaptureReplayRepeats02BEStatusAfterActivityEndpointBeforeSkippedAck(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":9,"payload_hex":"00c8","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":12,"context":21,"payload_hex":"004000000007bad13f","frame_ts":2.000,"frame_order":20,"frame_offset":10}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":13,"context":21,"payload_hex":"00c8","frame_ts":2.010,"frame_order":21,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":22,"payload_hex":"02bee000","frame_ts":3.000,"frame_order":30,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":22,"payload_hex":"00c802be1800001040","frame_ts":3.010,"frame_order":31,"frame_offset":40}
`)

	session := replay.newSession()
	session.selectConnection(0x0a)
	session.eventIndex = 1
	payload := mustDecodeHexForTest(t, "02bee000")
	if !session.generated02BEPollShouldDefer(payload) {
		t.Fatal("pre-endpoint 0x02be before skipped ACK should defer")
	}

	session.activityEndpointEnd = 1
	if session.generated02BEPollShouldDefer(payload) {
		t.Fatal("post-endpoint 0x02be before skipped ACK should not defer")
	}
	session.last02BEStatus = &capturedBAPFrame{
		direction: "server_to_client",
		frameKind: 1,
		id:        0x0b,
		context:   10,
		payload:   mustDecodeHexForTest(t, "00c802be1800001030"),
	}
	frames, ok := session.repeatedGenerated02BEStatus(44, payload)
	if !ok {
		t.Fatal("missing repeated post-endpoint 0x02be status")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if frames[0].context != 44 {
		t.Fatalf("repeated post-endpoint 0x02be context = %d, want live context 44", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c802be1800001030" {
		t.Fatalf("repeated post-endpoint 0x02be payload = %s, want previous status", got)
	}
}

func TestCaptureReplayDefersFiltered02BEStatusBeforeIdentityLookup(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":11,"payload_hex":"02bee000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":12,"payload_hex":"00cd00","frame_ts":1.001,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":171,"context":13,"payload_hex":"aabbcc","frame_ts":1.002,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":3,"payload_hex":"aabb","frame_ts":1.020,"frame_order":13,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":11,"payload_hex":"00c802be1800001030","frame_ts":1.021,"frame_order":14,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":12,"payload_hex":"00c800cd1bfffffffffffffffc","frame_ts":1.022,"frame_order":15,"frame_offset":50}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":23,"context":14,"payload_hex":"000107ff73706f6f6b792d6f63746f70757334300000000062337573707333000100000000000000","frame_ts":2.000,"frame_order":20,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":24,"context":14,"payload_hex":"00c8000107ff73706f6f6b792d6f63746f707573343000000000623375737073330001000000000000004000000007bad13f","frame_ts":2.020,"frame_order":21,"frame_offset":70}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x0a, 13, mustDecodeHexForTest(t, "00cd00"))
	if !ok {
		t.Fatal("live 0x00cd should match after skipping the captured 0x02be client frame")
	}
	if len(frames) != 0 {
		t.Fatalf("live 0x00cd returned %d frames, want deferred", len(frames))
	}

	frames, ok = session.framesForClient(0xab, 14, mustDecodeHexForTest(t, "aabbcc"))
	if !ok {
		t.Fatal("0xab status report should flush the captured status batch")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x0b})
	if got := hex.EncodeToString(frames[1].payload); got != "00c800cd1bfffffffffffffffc" {
		t.Fatalf("visible 0xab-flushed status = %s, want 0x00cd response", got)
	}

	frames, ok = session.framesForClient(0x0a, 15, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("late live 0x02be before identity lookup should be accepted")
	}
	if len(frames) != 0 {
		t.Fatalf("late live 0x02be returned %d frames, want deferred before identity lookup", len(frames))
	}

	liveIdentityPayload := mustDecodeHexForTest(t, "000107ff52504353335f374b434a3055495563550000000000000000000000000000000000000000")
	frames, ok = session.framesForClient(0x17, 16, liveIdentityPayload)
	if !ok {
		t.Fatal("identity lookup should still match after deferred filtered 0x02be")
	}
	assertCapturedIDs(t, frames, []uint16{0x18})
	if frames[0].context != 16 {
		t.Fatalf("identity response context = %d, want live context 16", frames[0].context)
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

func TestCaptureReplayRepeats02BEStatusBeforePendingActionBoundary(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":26,"payload_hex":"02bee000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":9,"payload_hex":"aabb","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":26,"payload_hex":"00c802be1800001060","frame_ts":1.011,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":18,"context":77,"payload_hex":"004c5486fb7e3c00","frame_ts":2.000,"frame_order":20,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":19,"context":77,"payload_hex":"00c80880f8f8dbef9095261000","frame_ts":2.010,"frame_order":21,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":78,"payload_hex":"0802100418aaaaaaaa","frame_ts":2.020,"frame_order":22,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":78,"payload_hex":"00c8080410aaaaaaaa","frame_ts":2.030,"frame_order":23,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":81,"payload_hex":"02bee000","frame_ts":2.040,"frame_order":24,"frame_offset":70}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":26,"payload_hex":"ccdd","frame_ts":2.050,"frame_order":25,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":81,"payload_hex":"00c802be1800000c00","frame_ts":2.051,"frame_order":26,"frame_offset":90}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x0a, 29, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("missing initial captured 0x02be response")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x0b})

	frames, ok = session.framesForClient(0x0a, 40, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("missing repeated 0x02be status before action boundary")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if got := hex.EncodeToString(frames[0].payload); got != "00c802be1800001060" {
		t.Fatalf("pre-boundary repeated payload = %s, want previous status", got)
	}
	if frames[0].context != 40 {
		t.Fatalf("pre-boundary repeated context = %d, want live context 40", frames[0].context)
	}

	frames, ok = session.framesForClient(0x12, 41, mustDecodeHexForTest(t, "004c5486fb7e3c00"))
	if !ok {
		t.Fatal("pending 0x12 should remain matchable")
	}
	assertCapturedIDs(t, frames, []uint16{0x13})

	frames, ok = session.framesForClient(0x2a, 42, mustDecodeHexForTest(t, "0802100418bbbbbbbb"))
	if !ok {
		t.Fatal("0x2a should match by subtype despite dynamic payload")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})

	frames, ok = session.framesForClient(0x0a, 43, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("post-boundary 0x02be should match captured launch status")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x0b})
	if got := hex.EncodeToString(frames[1].payload); got != "00c802be1800000c00" {
		t.Fatalf("post-boundary payload = %s, want launch status", got)
	}
}

func TestCaptureReplayStatusReportDoesNotJumpPastLaunchBootstrap(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":81,"payload_hex":"02bee000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":26,"payload_hex":"aaaa","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":81,"payload_hex":"00c802be1800000c00","frame_ts":1.011,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":23,"context":82,"payload_hex":"000207ff41424d322d35000000000000000000000000000062377573707333000100000000000000","frame_ts":2.000,"frame_order":20,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":24,"context":82,"payload_hex":"00c8000207ff41424d322d350000000000000000000000000000623775737073330001000000000000004000000007b1957b4a","frame_ts":2.010,"frame_order":21,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":83,"payload_hex":"0802100318e3d89180d8fceda1d301200028fbf5a0f90d4a0508dbe9d80d","frame_ts":2.020,"frame_order":22,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":83,"payload_hex":"00c8080310e3d89180d8fceda1d3012a00","frame_ts":2.030,"frame_order":23,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":12,"context":84,"payload_hex":"0040000000019de606","frame_ts":2.040,"frame_order":24,"frame_offset":70}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":13,"context":84,"payload_hex":"00c8","frame_ts":2.050,"frame_order":25,"frame_offset":80}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":2.060,"frame_order":26,"frame_offset":90}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":2.070,"frame_order":27,"frame_offset":100}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":171,"context":111,"payload_hex":"aabbcc","frame_ts":3.000,"frame_order":30,"frame_offset":110}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":47,"payload_hex":"bbbb","frame_ts":3.010,"frame_order":31,"frame_offset":120}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x0a, 91, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("missing captured launch 0x02be response")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x0b})

	if frames, ok := session.framesForClient(0xab, 92, mustDecodeHexForTest(t, "112233")); ok || len(frames) != 0 {
		t.Fatalf("early 0xab matched across launch bootstrap: ok=%v frames=%d, want miss", ok, len(frames))
	}

	frames, ok = session.framesForClient(0x2a, 93, mustDecodeHexForTest(t, "0802100318bbbbbbbbbbbbbbbbbbbb"))
	if !ok {
		t.Fatal("0x2a subtype 3 should remain matchable after ignored 0xab")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})
	if frames[0].context != 93 {
		t.Fatalf("0x2b context = %d, want live context 93", frames[0].context)
	}

	frames, ok = session.framesForClient(0x0c, 94, mustDecodeHexForTest(t, "0040000000019de606"))
	if !ok {
		t.Fatal("0x0c should remain matchable after ignored 0xab")
	}
	assertCapturedIDs(t, frames, []uint16{0x0d})
	if frames[0].context != 94 {
		t.Fatalf("0x0d context = %d, want live context 94", frames[0].context)
	}

	frames, ok = session.framesForClient(0x10, 95, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("0x10 activity endpoint request should remain matchable with a live token after ignored 0xab")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})
	if frames[0].context != 95 {
		t.Fatalf("0x11 context = %d, want live context 95", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c80000000000000000ac61387500007531" {
		t.Fatalf("0x11 payload = %s, want zero live endpoint token copied into response", got)
	}

	frames, ok = session.framesForClient(0xab, 96, mustDecodeHexForTest(t, "445566"))
	if !ok {
		t.Fatal("later captured 0xab should still match at its own boundary")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b})
}

func TestCaptureReplayLaunchCompletionSuppressesPreActivityRecordLists(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":18,"context":77,"payload_hex":"004c5486fb7e3c00","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":19,"context":77,"payload_hex":"00c80880f8f8dbef9095261000","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":78,"payload_hex":"0802100418aaaaaaaa","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":78,"payload_hex":"00c8080410aaaaaaaa2a00","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":79,"payload_hex":"0802100218bbbbbbbb","frame_ts":3.000,"frame_order":30,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":79,"payload_hex":"00c8080210bbbbbbbb2a00","frame_ts":3.010,"frame_order":31,"frame_offset":50}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":80,"payload_hex":"0802100118cccccccc","frame_ts":4.000,"frame_order":40,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":80,"payload_hex":"00c8080110cccccccc2a00","frame_ts":4.010,"frame_order":41,"frame_offset":70}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":81,"payload_hex":"02bee000","frame_ts":5.000,"frame_order":50,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":26,"payload_hex":"aaaa","frame_ts":5.010,"frame_order":51,"frame_offset":90}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":81,"payload_hex":"00c802be1800000c00","frame_ts":5.020,"frame_order":52,"frame_offset":100}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":23,"context":82,"payload_hex":"000207ff41424d322d35000000000000000000000000000062377573707333000100000000000000","frame_ts":6.000,"frame_order":60,"frame_offset":110}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":24,"context":82,"payload_hex":"00c8000207ff41424d322d3500000000000000000000000000006237757370733300010000000000000040000000019de606","frame_ts":6.010,"frame_order":61,"frame_offset":120}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":36,"payload_hex":"bbbb","frame_ts":6.020,"frame_order":62,"frame_offset":130}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":83,"payload_hex":"08021003189501","frame_ts":7.000,"frame_order":70,"frame_offset":140}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":83,"payload_hex":"00c808031095012a00","frame_ts":7.010,"frame_order":71,"frame_offset":150}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":301,"context":46,"payload_hex":"11223344","frame_ts":7.020,"frame_order":72,"frame_offset":160}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":171,"context":111,"payload_hex":"aabbcc","frame_ts":8.000,"frame_order":80,"frame_offset":170}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":47,"payload_hex":"cccc","frame_ts":8.010,"frame_order":81,"frame_offset":180}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":129,"payload_hex":"08021003189501","frame_ts":9.000,"frame_order":90,"frame_offset":190}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":129,"payload_hex":"00c808031095012a00","frame_ts":9.010,"frame_order":91,"frame_offset":200}
`)

	session := replay.newSession()
	for _, request := range []struct {
		id      uint16
		context uint32
		payload string
	}{
		{0x12, 32, "004c5486fb7e3c00"},
		{0x2a, 33, "0802100418aaaaaaaa"},
		{0x2a, 34, "0802100218bbbbbbbb"},
		{0x2a, 35, "0802100118cccccccc"},
	} {
		if _, ok := session.framesForClient(request.id, request.context, mustDecodeHexForTest(t, request.payload)); !ok {
			t.Fatalf("missing setup response for 0x%x", request.id)
		}
	}
	frames, ok := session.framesForClient(0x0a, 36, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("launch 0x02be should match")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})

	if frames, ok := session.framesForClient(0xab, 37, mustDecodeHexForTest(t, "112233")); ok || len(frames) != 0 {
		t.Fatalf("pre-activity 0xab crossed the endpoint boundary: ok=%v frames=%d", ok, len(frames))
	}

	frames, ok = session.framesForClient(0x2a, 38, mustDecodeHexForTest(t, "0802100318ac02"))
	if !ok {
		t.Fatal("launch subtype 3 should remain reachable after ignored pre-activity status")
	}
	if !containsCapturedID(frames, 0x2b) {
		t.Fatalf("launch subtype 3 response ids = %v, want a 0x2b response", capturedIDs(frames))
	}
}

func TestCaptureReplayPostActivityStatusReportCanSkipPollNoise(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":28,"payload_hex":"aaaa","frame_ts":1.020,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":89,"payload_hex":"","frame_ts":2.000,"frame_order":20,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":89,"payload_hex":"00c8","frame_ts":2.010,"frame_order":21,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":90,"payload_hex":"02bee000","frame_ts":3.000,"frame_order":30,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":90,"payload_hex":"00c802be1800000c40","frame_ts":3.010,"frame_order":31,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":36,"payload_hex":"cccc","frame_ts":3.020,"frame_order":32,"frame_offset":70}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":171,"context":111,"payload_hex":"aabbcc","frame_ts":4.000,"frame_order":40,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":47,"payload_hex":"bbbb","frame_ts":4.010,"frame_order":41,"frame_offset":90}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x10, 37, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("0x10 activity endpoint request should match")
	}
	assertCapturedIDs(t, frames, []uint16{0x11, 0x7b})
	if session.activityEndpointEnd == 0 {
		t.Fatal("activity endpoint boundary was not recorded")
	}

	frames, ok = session.framesForClient(0xab, 38, mustDecodeHexForTest(t, "112233"))
	if !ok {
		t.Fatal("post-activity 0xab status report should skip poll noise to the next captured 0xab")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x7b})
	assertCapturedContexts(t, frames, []uint32{36, 47})
}

func TestCaptureReplayPostActivityStatusReportCanSuppressSkippedPromotion(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":28,"payload_hex":"aaaa","frame_ts":1.020,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":89,"payload_hex":"","frame_ts":2.000,"frame_order":20,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":89,"payload_hex":"00c8","frame_ts":2.010,"frame_order":21,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":90,"payload_hex":"02bee000","frame_ts":3.000,"frame_order":30,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":90,"payload_hex":"00c802be1800000c40","frame_ts":3.010,"frame_order":31,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":36,"payload_hex":"cccc","frame_ts":3.020,"frame_order":32,"frame_offset":70}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":171,"context":111,"payload_hex":"aabbcc","frame_ts":4.000,"frame_order":40,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":47,"payload_hex":"bbbb","frame_ts":4.010,"frame_order":41,"frame_offset":90}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{SuppressStatusReportPromotion: true})
	frames, ok := session.framesForClient(0x10, 37, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("0x10 activity endpoint request should match")
	}
	assertCapturedIDs(t, frames, []uint16{0x11, 0x7b})

	frames, ok = session.framesForClient(0xab, 38, mustDecodeHexForTest(t, "112233"))
	if !ok {
		t.Fatal("post-activity 0xab status report should skip poll noise to the next captured 0xab")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b})
	assertCapturedContexts(t, frames, []uint32{47})
}

func TestCaptureReplayPostActivityStatusReportDoesNotCrossNextEndpoint(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":89,"payload_hex":"","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":89,"payload_hex":"00c8","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":90,"payload_hex":"0000f1346a30ca84","frame_ts":3.000,"frame_order":30,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":90,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":3.010,"frame_order":31,"frame_offset":50}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":171,"context":111,"payload_hex":"aabbcc","frame_ts":4.000,"frame_order":40,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":47,"payload_hex":"bbbb","frame_ts":4.010,"frame_order":41,"frame_offset":70}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x10, 37, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("0x10 activity endpoint request should match")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})

	if frames, ok := session.framesForClient(0xab, 38, mustDecodeHexForTest(t, "112233")); ok || len(frames) != 0 {
		t.Fatalf("post-activity 0xab crossed another endpoint boundary: ok=%v frames=%d", ok, len(frames))
	}
}

func TestCaptureReplayPostLaunchStatusReportCrossesPromotedEndpointTail(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":129,"payload_hex":"0802100318aaaaaaaa","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":129,"payload_hex":"00c8080310aaaaaaaa2a00","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":56,"payload_hex":"1111","frame_ts":2.020,"frame_order":22,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":137,"payload_hex":"0000f1346a30ca84","frame_ts":3.000,"frame_order":30,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":137,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":3.010,"frame_order":31,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":28,"context":62,"payload_hex":"2222","frame_ts":3.020,"frame_order":32,"frame_offset":70}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":29,"context":138,"payload_hex":"aa","frame_ts":4.000,"frame_order":40,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":63,"payload_hex":"3333","frame_ts":4.010,"frame_order":41,"frame_offset":90}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":300,"context":139,"payload_hex":"bb","frame_ts":5.000,"frame_order":50,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":301,"context":64,"payload_hex":"4444","frame_ts":5.010,"frame_order":51,"frame_offset":110}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":140,"payload_hex":"02bee000","frame_ts":6.000,"frame_order":60,"frame_offset":120}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":140,"payload_hex":"00c802be1800000c40","frame_ts":6.010,"frame_order":61,"frame_offset":130}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":141,"payload_hex":"","frame_ts":7.000,"frame_order":70,"frame_offset":140}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":141,"payload_hex":"00c8","frame_ts":7.010,"frame_order":71,"frame_offset":150}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":147,"payload_hex":"0000f1346a30ca84","frame_ts":8.000,"frame_order":80,"frame_offset":160}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":147,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":8.010,"frame_order":81,"frame_offset":170}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":149,"payload_hex":"00cd00","frame_ts":9.000,"frame_order":90,"frame_offset":180}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":149,"payload_hex":"00c800cd1bfffffffffffffffc","frame_ts":9.010,"frame_order":91,"frame_offset":190}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":171,"context":150,"payload_hex":"aabbcc","frame_ts":10.000,"frame_order":100,"frame_offset":200}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":80,"payload_hex":"5555","frame_ts":10.010,"frame_order":101,"frame_offset":210}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SuppressStatusReportPromotion: true,
	})
	frames, ok := session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("missing initial endpoint response")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})

	frames, ok = session.framesForClient(0x2a, 37, mustDecodeHexForTest(t, "0802100318bbbbbbbb"))
	if !ok {
		t.Fatal("missing subtype-3 launch response")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b, 0x7b})
	session.eventIndex = findCapturedClientEventForTest(t, session.conn, 0x10, 137)
	session.syncServerIndexToEventIndex(session.eventIndex)
	session.launchPromotionStoppedAtEndpoint = true

	session.pendingForcedResponses = append(session.pendingForcedResponses, forcedCapturedExchange{
		clientFrame: capturedBAPFrame{
			direction: "client_to_server",
			frameKind: 1,
			id:        0xab,
			context:   111,
			payload:   []byte{0xaa},
		},
		endIndex: session.eventIndex,
	})
	frames, ok = session.framesForClient(0xab, 38, mustDecodeHexForTest(t, "ddeeff"))
	if !ok {
		t.Fatal("post-launch 0xab should yield stale empty defer and use the future captured 0xab")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b})
	assertCapturedContexts(t, frames, []uint32{80})
	if session.launchPromotionStoppedAtEndpoint {
		t.Fatal("launch-promotion endpoint bypass flag remained set after 0xab match")
	}
}

func TestCaptureReplayZeroActivityEndpointPrefersApplicationChallenge(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":89,"payload_hex":"","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":89,"payload_hex":"00c8","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":137,"payload_hex":"0000f1346a30ca84","frame_ts":3.000,"frame_order":30,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":137,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":3.010,"frame_order":31,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":28,"context":62,"payload_hex":"000000502f03f54ea8ce2bb828126799f033e144843a5fdbb19b5675678c6db01c3ac5f35bc6082788ac1d49b92a7c19","frame_ts":3.010,"frame_order":32,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":29,"context":138,"payload_hex":"00000050000000006a193e006e6e6e6e6e6e6e6e9c113b92e057eb1813228c772db5d1ddabeb0d9c89a347b422cf913a","frame_ts":3.080,"frame_order":33,"frame_offset":70}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":63,"payload_hex":"0000000100000000","frame_ts":4.000,"frame_order":40,"frame_offset":80}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		PreferNoPeerApplicationChallenge: true,
	})
	frames, ok := session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("0x10 activity endpoint request should match")
	}
	assertCapturedIDs(t, frames, []uint16{0x11, 0x1c})
	if frames[0].context != 36 {
		t.Fatalf("0x11 context = %d, want live endpoint context 36", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c80000000000000000ac61387500007531" {
		t.Fatalf("0x11 payload = %s, want zero live endpoint token copied into response", got)
	}

	frames, ok = session.framesForClient(0x1d, 37, mustDecodeHexForTest(t, "00000050000000006a193e006e6e6e6e6e6e6e6e9c113b92e057eb1813228c772db5d1ddabeb0d9c89a347b422cf913a"))
	if !ok {
		t.Fatal("0x1d application response should match after preferred endpoint challenge")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b})
}

func TestCaptureReplayQueuedZeroActivityEndpointYieldsToApplicationChallenge(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":89,"payload_hex":"","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":89,"payload_hex":"00c8","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":137,"payload_hex":"0000f1346a30ca84","frame_ts":3.000,"frame_order":30,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":137,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":3.010,"frame_order":31,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":28,"context":62,"payload_hex":"000000502f03f54ea8ce2bb828126799f033e144843a5fdbb19b5675678c6db01c3ac5f35bc6082788ac1d49b92a7c19","frame_ts":3.010,"frame_order":32,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":29,"context":138,"payload_hex":"00000050000000006a193e006e6e6e6e6e6e6e6e9c113b92e057eb1813228c772db5d1ddabeb0d9c89a347b422cf913a","frame_ts":3.080,"frame_order":33,"frame_offset":70}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":63,"payload_hex":"0000000100000000","frame_ts":4.000,"frame_order":40,"frame_offset":80}
`)

	conn := &replay.connections[0]
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		PreferNoPeerApplicationChallenge: true,
	})
	session.conn = conn
	session.pendingForcedResponses = []forcedCapturedExchange{{
		clientFrame:  conn.events[0],
		serverFrames: []capturedBAPFrame{conn.events[1]},
		endIndex:     2,
	}}

	frames, ok := session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("queued 0x10 endpoint should yield to the challenge-bearing timeline exchange")
	}
	assertCapturedIDs(t, frames, []uint16{0x11, 0x1c})
	if frames[0].context != 36 {
		t.Fatalf("0x11 context = %d, want live endpoint context 36", frames[0].context)
	}
	for _, exchange := range session.pendingForcedResponses {
		if exchange.clientFrame.id == 0x10 && !capturedExchangeIncludesServerID(exchange, 0x1c) {
			t.Fatalf("stale endpoint exchange remained queued after challenge selection")
		}
	}

	frames, ok = session.framesForClient(0x1d, 37, mustDecodeHexForTest(t, "00000050000000006a193e006e6e6e6e6e6e6e6e9c113b92e057eb1813228c772db5d1ddabeb0d9c89a347b422cf913a"))
	if !ok {
		t.Fatal("0x1d application response should remain aligned after yielding stale endpoint")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b})
}

func TestCaptureReplayQueuedEndpointCanUsePastApplicationChallenge(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":89,"payload_hex":"","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":89,"payload_hex":"00c8","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":137,"payload_hex":"0000f1346a30ca84","frame_ts":3.000,"frame_order":30,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":137,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":3.010,"frame_order":31,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":28,"context":62,"payload_hex":"000000502f03f54ea8ce2bb828126799f033e144843a5fdbb19b5675678c6db01c3ac5f35bc6082788ac1d49b92a7c19","frame_ts":3.010,"frame_order":32,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":29,"context":138,"payload_hex":"00000050000000006a193e006e6e6e6e6e6e6e6e9c113b92e057eb1813228c772db5d1ddabeb0d9c89a347b422cf913a","frame_ts":3.080,"frame_order":33,"frame_offset":70}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":63,"payload_hex":"0000000100000000","frame_ts":4.000,"frame_order":40,"frame_offset":80}
`)

	conn := &replay.connections[0]
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		PreferNoPeerApplicationChallenge: true,
	})
	session.conn = conn
	session.eventIndex = len(conn.events)
	session.pendingForcedResponses = []forcedCapturedExchange{{
		clientFrame:  conn.events[0],
		serverFrames: []capturedBAPFrame{conn.events[1]},
		endIndex:     2,
	}}

	frames, ok := session.framesForClient(0x10, 109, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("stale queued 0x10 endpoint should use the challenge-bearing exchange")
	}
	assertCapturedIDs(t, frames, []uint16{0x11, 0x1c})
	if frames[0].context != 109 {
		t.Fatalf("0x11 context = %d, want live endpoint context 109", frames[0].context)
	}
	if frames[1].context != 177 {
		t.Fatalf("0x1c context = %d, want captured May 28 no-peer context 177", frames[1].context)
	}
	wantChallenge := "00000050c51ef01c40a62b4e0054ed6d848f07d74eec3d0f5291369c1be7079c87f3d8c8aba7991b5368e40b4fdf36c5222fc8485499d2a142932449b22f5af354d5482681cab7e3c12fa6107372dbb5467dbea7"
	if got := hex.EncodeToString(frames[1].payload); got != wantChallenge {
		t.Fatalf("0x1c challenge payload = %s, want May 28 no-peer challenge", got)
	}
}

func TestCaptureReplayPreservedZeroEndpointTokenKeepsCapturedApplicationChallenge(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":89,"payload_hex":"","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":89,"payload_hex":"00c8","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":137,"payload_hex":"0000f1346a30ca84","frame_ts":3.000,"frame_order":30,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":137,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":3.010,"frame_order":31,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":28,"context":62,"payload_hex":"000000502f03f54ea8ce2bb828126799f033e144843a5fdbb19b5675678c6db01c3ac5f35bc6082788ac1d49b92a7c19","frame_ts":3.010,"frame_order":32,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":29,"context":138,"payload_hex":"00000050000000006a193e006e6e6e6e6e6e6e6e9c113b92e057eb1813228c772db5d1ddabeb0d9c89a347b422cf913a","frame_ts":3.080,"frame_order":33,"frame_offset":70}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":63,"payload_hex":"0000000100000000","frame_ts":4.000,"frame_order":40,"frame_offset":80}
`)

	conn := &replay.connections[0]
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		PreferNoPeerApplicationChallenge:  true,
		PreserveZeroActivityEndpointToken: true,
	})
	session.conn = conn
	session.eventIndex = len(conn.events)
	session.pendingForcedResponses = []forcedCapturedExchange{{
		clientFrame:  conn.events[0],
		serverFrames: []capturedBAPFrame{conn.events[1]},
		endIndex:     2,
	}}

	frames, ok := session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("stale queued 0x10 endpoint should use the challenge-bearing exchange")
	}
	assertCapturedIDs(t, frames, []uint16{0x11, 0x1c})
	if got := hex.EncodeToString(frames[0].payload); got != "00c80000f1346a30ca84ac61387500007531" {
		t.Fatalf("0x11 payload = %s, want captured token preserved", got)
	}
	if frames[1].context != 62 {
		t.Fatalf("0x1c context = %d, want captured context 62", frames[1].context)
	}
	wantChallenge := "000000502f03f54ea8ce2bb828126799f033e144843a5fdbb19b5675678c6db01c3ac5f35bc6082788ac1d49b92a7c19"
	if got := hex.EncodeToString(frames[1].payload); got != wantChallenge {
		t.Fatalf("0x1c challenge payload = %s, want captured challenge", got)
	}
}

func TestCaptureReplayNoPeerNonTimelineEndpointPrefersApplicationChallenge(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":89,"payload_hex":""}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":89,"payload_hex":"00c8"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":137,"payload_hex":"0000f1346a30ca84"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":137,"payload_hex":"00c80000f1346a30ca84ac61387500007531"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":28,"context":62,"payload_hex":"000000502f03f54ea8ce2bb828126799f033e144843a5fdbb19b5675678c6db01c3ac5f35bc6082788ac1d49b92a7c19"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":29,"context":138,"payload_hex":"00000050000000006a193e006e6e6e6e6e6e6e6e9c113b92e057eb1813228c772db5d1ddabeb0d9c89a347b422cf913a"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":63,"payload_hex":"0000000100000000"}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		PreferNoPeerApplicationChallenge: true,
	})
	if session.conn != nil && session.conn.hasTimeline {
		t.Fatal("test capture should exercise the non-timeline path")
	}
	frames, ok := session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("0x10 activity endpoint request should match")
	}
	assertCapturedIDs(t, frames, []uint16{0x11, 0x1c})
	if frames[0].context != 36 {
		t.Fatalf("0x11 context = %d, want live endpoint context 36", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c80000000000000000ac61387500007531" {
		t.Fatalf("0x11 payload = %s, want zero live endpoint token copied into response", got)
	}

	frames, ok = session.framesForClient(0x1d, 37, []byte{0xaa})
	if !ok {
		t.Fatal("0x1d application response should match queued challenge follow-up")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b})
}

func TestStaleQueuedEndpointAnchorsActivityPromotionAtCurrentTimeline(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":89,"payload_hex":"","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":89,"payload_hex":"00c8","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":90,"payload_hex":"02bee000","frame_ts":3.000,"frame_order":30,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":90,"payload_hex":"00c802be1800000c40","frame_ts":3.010,"frame_order":31,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":301,"context":46,"payload_hex":"11223344","frame_ts":3.020,"frame_order":32,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":171,"context":111,"payload_hex":"aabbcc","frame_ts":4.000,"frame_order":40,"frame_offset":70}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":47,"payload_hex":"bbbb","frame_ts":4.010,"frame_order":41,"frame_offset":80}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":129,"payload_hex":"0802100318aaaaaaaa","frame_ts":5.000,"frame_order":50,"frame_offset":90}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":129,"payload_hex":"00c8080310aaaaaaaa2a00","frame_ts":5.010,"frame_order":51,"frame_offset":100}
`)

	conn := &replay.connections[0]
	session := replay.newSession()
	session.conn = conn
	session.eventIndex = 4
	session.pendingForcedResponses = []forcedCapturedExchange{{
		clientFrame:  conn.events[0],
		serverFrames: []capturedBAPFrame{conn.events[1]},
		endIndex:     2,
	}}

	frames, ok := session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("stale queued endpoint should still answer live endpoint request")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})
	if session.activityEndpointEnd != 4 {
		t.Fatalf("activityEndpointEnd = %d, want current timeline cursor 4", session.activityEndpointEnd)
	}

	frames, ok = session.framesForClient(0xab, 37, mustDecodeHexForTest(t, "aabbcc"))
	if !ok {
		t.Fatal("post-activity status report should match current timeline")
	}
	assertCapturedIDs(t, frames, []uint16{0x12d, 0x7b})

	frames, ok = session.framesForClient(0x2a, 38, mustDecodeHexForTest(t, "0802100318bbbbbbbb"))
	if !ok {
		t.Fatal("post-status subtype 3 should match current timeline")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})
}

func TestCaptureReplaySubtypeOneRepeatDoesNotJumpPastLaunchBootstrap(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":80,"payload_hex":"0802100118aaaaaaaa","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":80,"payload_hex":"00c8080110aaaaaaaa2a00","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":81,"payload_hex":"02bee000","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":81,"payload_hex":"00c802be1800000c00","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":23,"context":82,"payload_hex":"000207ff41424d322d35000000000000000000000000000062377573707333000100000000000000","frame_ts":3.000,"frame_order":30,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":24,"context":82,"payload_hex":"00c8000207ff41424d322d3500000000000000000000000000006237757370733300010000000000000040000000019de606","frame_ts":3.010,"frame_order":31,"frame_offset":50}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":83,"payload_hex":"0802100318e3d89180d8fceda1d301200028fbf5a0f90d4a0508dbe9d80d","frame_ts":3.020,"frame_order":32,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":83,"payload_hex":"00c8080310e3d89180d8fceda1d3012a00","frame_ts":3.030,"frame_order":33,"frame_offset":70}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":12,"context":84,"payload_hex":"0040000000019de606","frame_ts":3.040,"frame_order":34,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":13,"context":84,"payload_hex":"00c8","frame_ts":3.050,"frame_order":35,"frame_offset":90}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":3.060,"frame_order":36,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":3.070,"frame_order":37,"frame_offset":110}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":28,"payload_hex":"01020304","frame_ts":3.080,"frame_order":38,"frame_offset":120}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":127,"payload_hex":"0802100118bbbbbbbb","frame_ts":4.000,"frame_order":40,"frame_offset":130}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":127,"payload_hex":"00c8080110bbbbbbbb2a00","frame_ts":4.010,"frame_order":41,"frame_offset":140}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x2a, 31, mustDecodeHexForTest(t, "0802100118aaaaaaaa"))
	if !ok {
		t.Fatal("initial subtype 1 should match captured peer response")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})

	frames, ok = session.framesForClient(0x0a, 32, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("launch status should match captured 0x02be")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	bootstrapIndex := session.eventIndex

	frames, ok = session.framesForClient(0x2a, 34, mustDecodeHexForTest(t, "0802100118cccccccc"))
	if !ok {
		t.Fatal("repeated subtype 1 should be answered from cached 0x2b status")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})
	if frames[0].context != 34 {
		t.Fatalf("repeated subtype 1 context = %d, want live context 34", frames[0].context)
	}
	if session.eventIndex != bootstrapIndex {
		t.Fatalf("repeated subtype 1 advanced replay index to %d, want %d", session.eventIndex, bootstrapIndex)
	}

	frames, ok = session.framesForClient(0x10, 35, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("endpoint request should be deferred behind pending subtype 3")
	}
	if len(frames) != 0 {
		t.Fatalf("endpoint response should be delayed behind subtype 3, got ids %v", capturedIDs(frames))
	}

	frames, ok = session.framesForClient(0x2a, 37, mustDecodeHexForTest(t, "0802100318dddddddd"))
	if !ok {
		t.Fatal("subtype 3 should receive delayed activity endpoint batch")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b, 0x11, 0x7b})
	if frames[1].context != 35 {
		t.Fatalf("0x11 context = %d, want deferred endpoint context 35", frames[1].context)
	}
}

func TestCaptureReplayNoPeerEndpointSynthesizesBeforeLaunchSubtypeGate(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":80,"payload_hex":"0802100118aaaaaaaa","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":80,"payload_hex":"00c8080110aaaaaaaa2a00","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":81,"payload_hex":"02bee000","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":81,"payload_hex":"00c802be1800000c00","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":23,"context":82,"payload_hex":"000207ff41424d322d35000000000000000000000000000062377573707333000100000000000000","frame_ts":3.000,"frame_order":30,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":24,"context":82,"payload_hex":"00c8000207ff41424d322d3500000000000000000000000000006237757370733300010000000000000040000000019de606","frame_ts":3.010,"frame_order":31,"frame_offset":50}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":83,"payload_hex":"0802100318e3d89180d8fceda1d301200028fbf5a0f90d4a0508dbe9d80d","frame_ts":3.020,"frame_order":32,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":83,"payload_hex":"00c8080310e3d89180d8fceda1d3012a00","frame_ts":3.030,"frame_order":33,"frame_offset":70}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":12,"context":84,"payload_hex":"0040000000019de606","frame_ts":3.040,"frame_order":34,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":13,"context":84,"payload_hex":"00c8","frame_ts":3.050,"frame_order":35,"frame_offset":90}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":3.060,"frame_order":36,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":3.070,"frame_order":37,"frame_offset":110}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":28,"payload_hex":"01020304","frame_ts":3.080,"frame_order":38,"frame_offset":120}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		BypassLaunchSubtypeForEndpoint: true,
	})
	if _, ok := session.framesForClient(0x2a, 31, mustDecodeHexForTest(t, "0802100118aaaaaaaa")); !ok {
		t.Fatal("initial subtype 1 should match captured peer response")
	}
	if _, ok := session.framesForClient(0x0a, 32, mustDecodeHexForTest(t, "02bee000")); !ok {
		t.Fatal("launch status should match captured 0x02be")
	}
	if _, ok := session.framesForClient(0x2a, 34, mustDecodeHexForTest(t, "0802100118cccccccc")); !ok {
		t.Fatal("repeated subtype 1 should be answered from cached 0x2b status")
	}

	frames, ok := session.framesForClient(0x10, 35, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("no-peer endpoint request should synthesize an early activity endpoint")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})
	if frames[0].context != 35 {
		t.Fatalf("0x11 context = %d, want live endpoint context 35", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c800000000000000000000000000000000" {
		t.Fatalf("synthetic 0x11 payload = %s, want zero-token endpoint shell", got)
	}

	frames, ok = session.framesForClient(0x2a, 36, mustDecodeHexForTest(t, "0802100318dbe9d80d"))
	if !ok {
		t.Fatal("later live subtype-3 request should still match the captured launch gate")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})
	if frames[0].context != 36 {
		t.Fatalf("subtype-3 context = %d, want live context 36", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c8080310dbe9d80d2a00" {
		t.Fatalf("subtype-3 payload = %s, want live token rewritten", got)
	}

	frames, ok = session.framesForClient(0x10, 37, mustDecodeHexForTest(t, "0000f1346a30ca84"))
	if !ok {
		t.Fatal("captured token endpoint should remain reachable after subtype-3")
	}
	assertCapturedIDs(t, frames, []uint16{0x11, 0x7b})
	if frames[0].context != 37 {
		t.Fatalf("token 0x11 context = %d, want live endpoint context 37", frames[0].context)
	}
}

func TestCaptureReplayTowerNoPeerEndpointBypassAfterRepeatedSubtypeOne(t *testing.T) {
	replay, err := loadCaptureReplay("tower-launch-20260529")
	if err != nil {
		t.Fatalf("load tower replay: %v", err)
	}
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		BypassLaunchSubtypeForEndpoint: true,
		SelectedAccountTerminalMode:    selectedAccountTerminalModeMinimal,
	})
	if !session.selectConnectionByIndex(0) {
		t.Fatal("missing primary tower replay connection")
	}
	session.eventIndex = findCapturedClientEventForTest(t, session.conn, 0x12, 77)
	session.syncServerIndexToEventIndex(session.eventIndex)

	if _, ok := session.framesForClient(0x12, 30, mustDecodeHexForTest(t, "004c5486fb7e3c00")); !ok {
		t.Fatal("director status should match")
	}
	if _, ok := session.framesForClient(0x2a, 31, mustDecodeHexForTest(t, "080210041801")); !ok {
		t.Fatal("subtype 4 should match")
	}
	if _, ok := session.framesForClient(0x2a, 32, mustDecodeHexForTest(t, "080210021801")); !ok {
		t.Fatal("subtype 2 should match")
	}
	if _, ok := session.framesForClient(0x2a, 33, mustDecodeHexForTest(t, "080210011801")); !ok {
		t.Fatal("subtype 1 should match")
	}
	if _, ok := session.framesForClient(0x0a, 34, towerReplayStatusPayloadForTest()); !ok {
		t.Fatal("launch status should match")
	}
	if _, ok := session.framesForClient(0x2a, 35, mustDecodeHexForTest(t, "080210011802")); !ok {
		t.Fatal("repeated subtype 1 should use cached status")
	}
	if _, ok := session.framesForClient(0x2a, 37, mustDecodeHexForTest(t, "080210011803")); !ok {
		t.Fatal("second repeated subtype 1 should use cached status")
	}

	frames, ok := session.framesForClient(0x10, 38, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("no-peer endpoint request should match")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})
	if frames[0].context != 38 {
		t.Fatalf("0x11 context = %d, want live endpoint context 38", frames[0].context)
	}

	frames, ok = session.framesForClient(0x2a, 39, mustDecodeHexForTest(t, "0802100318dbe9d80d"))
	if !ok {
		t.Fatal("deferred subtype-3 launch gate should still match after synthetic endpoint")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})

	frames, ok = session.framesForClient(0x10, 40, mustDecodeHexForTest(t, "0000f1346a30ca84"))
	if !ok {
		t.Fatal("captured token endpoint should remain reachable after launch gate")
	}
	assertCapturedIDs(t, frames, []uint16{0x11, 0x7b, 0x7b, 0x7b, 0x7b, 0x7b, 0x7b, 0x7b, 0x7b})
}

func TestCaptureReplayDoesNotTreat0ABAsRepeatedTwoAStatus(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":79,"payload_hex":"0802100218aaaaaaaa2000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":79,"payload_hex":"00c8080210aaaaaaaa2a0508dbe9d80d","frame_ts":1.010,"frame_order":11,"frame_offset":10}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x2a, 31, mustDecodeHexForTest(t, "0802100218bbbbbbbb2000"))
	if !ok {
		t.Fatal("0x2a subtype 2 should match")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})

	frames, ok = session.framesForClient(0xab, 37, mustDecodeHexForTest(t, "0802100222100806120a08011001"))
	if ok || len(frames) != 0 {
		t.Fatalf("0xab was answered as repeated 0x2a status: ok=%v ids=%v", ok, capturedIDs(frames))
	}
}

func TestCaptureReplayPromotesSkippedActivityStatePush(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":89,"payload_hex":"","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":89,"payload_hex":"00c8","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":90,"payload_hex":"02bee000","frame_ts":2.020,"frame_order":22,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":36,"payload_hex":"aabb","frame_ts":2.030,"frame_order":23,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":90,"payload_hex":"00c802be1800000c40","frame_ts":2.031,"frame_order":24,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":301,"context":46,"payload_hex":"11223344","frame_ts":2.032,"frame_order":25,"frame_offset":70}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":125,"payload_hex":"0802100318aaaaaaaa","frame_ts":3.000,"frame_order":30,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":125,"payload_hex":"00c8080310aaaaaaaa2a00","frame_ts":3.010,"frame_order":31,"frame_offset":90}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x10, 95, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("missing 0x10 activity endpoint response")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})

	frames, ok = session.framesForClient(0x2a, 96, mustDecodeHexForTest(t, "0802100318bbbbbbbb"))
	if !ok {
		t.Fatal("0x2a subtype 3 should match after skipped status traffic")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x12d, 0x2b})
	if frames[2].context != 96 {
		t.Fatalf("0x2b context = %d, want live context 96", frames[2].context)
	}

	frames, ok = session.framesForClient(0x0a, 97, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("skipped 0x02be completion should remain queued for a later live request")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if frames[0].context != 97 {
		t.Fatalf("0x0b context = %d, want live context 97", frames[0].context)
	}
}

func TestCaptureReplayRewritesTwoBTokenFromLiveTwoARequest(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":125,"payload_hex":"08021003189501","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":125,"payload_hex":"00c808031095012a00","frame_ts":1.010,"frame_order":11,"frame_offset":10}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x2a, 96, mustDecodeHexForTest(t, "0802100318ac02"))
	if !ok {
		t.Fatal("0x2a subtype 3 should match")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})
	if got := hex.EncodeToString(frames[0].payload); got != "00c8080310ac022a00" {
		t.Fatalf("0x2b payload = %s, want live request token copied into response", got)
	}
	if frames[0].context != 96 {
		t.Fatalf("0x2b context = %d, want live context 96", frames[0].context)
	}
}

func TestPendingForcedResponseAdvancesReplayCursor(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":83,"payload_hex":"0802100318aaaaaaaa","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":83,"payload_hex":"00c8080310aaaaaaaa2a00","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":129,"payload_hex":"0802100318bbbbbbbb","frame_ts":3.000,"frame_order":30,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":129,"payload_hex":"00c8080310bbbbbbbb2a00","frame_ts":3.010,"frame_order":31,"frame_offset":50}
`)

	conn := &replay.connections[0]
	session := replay.newSession()
	session.conn = conn
	session.pendingForcedResponses = []forcedCapturedExchange{{
		clientFrame:  conn.events[2],
		serverFrames: []capturedBAPFrame{conn.events[3]},
		endIndex:     4,
	}}

	frames, ok := session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("missing queued 0x10 activity endpoint response")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})
	if session.eventIndex != 4 {
		t.Fatalf("eventIndex after queued endpoint = %d, want 4", session.eventIndex)
	}

	frames, ok = session.framesForClient(0x2a, 38, mustDecodeHexForTest(t, "0802100318cccccccc"))
	if !ok {
		t.Fatal("missing post-endpoint 0x2a subtype 3 response")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})
	if got := hex.EncodeToString(frames[0].payload); got != "00c8080310bbbbbbbb2a00" {
		t.Fatalf("0x2b payload = %s, want post-endpoint subtype 3 response", got)
	}
}

func TestStaleQueuedSubtype3YieldsToCurrentTimeline(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":83,"payload_hex":"0802100318aaaaaaaa","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":83,"payload_hex":"00c8080310aaaaaaaa2a00","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":129,"payload_hex":"0802100318bbbbbbbb","frame_ts":3.000,"frame_order":30,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":129,"payload_hex":"00c8080310bbbbbbbb2a00","frame_ts":3.010,"frame_order":31,"frame_offset":50}
`)

	conn := &replay.connections[0]
	session := replay.newSession()
	session.conn = conn
	session.eventIndex = 4
	session.pendingForcedResponses = []forcedCapturedExchange{{
		clientFrame:  conn.events[0],
		serverFrames: []capturedBAPFrame{conn.events[1]},
		endIndex:     2,
	}}

	frames, ok := session.framesForClient(0x2a, 38, mustDecodeHexForTest(t, "0802100318cccccccc"))
	if !ok {
		t.Fatal("missing current timeline subtype 3 response")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})
	if got := hex.EncodeToString(frames[0].payload); got != "00c8080310bbbbbbbb2a00" {
		t.Fatalf("0x2b payload = %s, want current timeline subtype 3 response", got)
	}
	if len(session.pendingForcedResponses) != 0 {
		t.Fatalf("stale pending exchanges remaining = %d, want none", len(session.pendingForcedResponses))
	}
}

func TestSubtype3PromotesPastActivityStatePush(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":90,"payload_hex":"02bee000","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":90,"payload_hex":"00c802be1800000c40","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":301,"context":46,"payload_hex":"11223344","frame_ts":2.020,"frame_order":22,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":129,"payload_hex":"0802100318bbbbbbbb","frame_ts":3.000,"frame_order":30,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":129,"payload_hex":"00c8080310bbbbbbbb2a00","frame_ts":3.010,"frame_order":31,"frame_offset":60}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("missing endpoint response")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})

	frames, ok = session.framesForClient(0x2a, 38, mustDecodeHexForTest(t, "0802100318cccccccc"))
	if !ok {
		t.Fatal("missing current timeline subtype 3 response")
	}
	assertCapturedIDs(t, frames, []uint16{0x12d, 0x2b})

	frames, ok = session.framesForClient(0x2a, 39, mustDecodeHexForTest(t, "0802100318cccccccc"))
	if ok && containsCapturedID(frames, 0x12d) {
		t.Fatal("past activity state push should be promoted only once")
	}

	session = replay.newSessionWithOptions(captureReplaySessionOptions{SuppressActivityStatePromotion: true})
	frames, ok = session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("missing endpoint response with activity-state promotion suppressed")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})

	frames, ok = session.framesForClient(0x2a, 38, mustDecodeHexForTest(t, "0802100318cccccccc"))
	if !ok {
		t.Fatal("missing current timeline subtype 3 response with activity-state promotion suppressed")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})

	session = replay.newSessionWithOptions(captureReplaySessionOptions{SuppressLaunchSubtypePromotion: true})
	frames, ok = session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("missing endpoint response with launch promotion suppressed")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})

	frames, ok = session.framesForClient(0x2a, 38, mustDecodeHexForTest(t, "0802100318cccccccc"))
	if !ok {
		t.Fatal("missing current timeline subtype 3 response with launch promotion suppressed")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})
}

func TestSubtype3DoesNotPromoteStandaloneApplicationChallenge(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":90,"payload_hex":"02bee000","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":90,"payload_hex":"00c802be1800000c40","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":301,"context":46,"payload_hex":"11223344","frame_ts":2.020,"frame_order":22,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":28,"context":62,"payload_hex":"000000502f03f54ea8ce2bb828126799f033e144843a5fdbb19b5675678c6db01c3ac5f35bc6082788ac1d49b92a7c19","frame_ts":2.030,"frame_order":23,"frame_offset":50}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":129,"payload_hex":"0802100318bbbbbbbb","frame_ts":3.000,"frame_order":30,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":129,"payload_hex":"00c8080310bbbbbbbb2a00","frame_ts":3.010,"frame_order":31,"frame_offset":70}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("missing endpoint response")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})

	frames, ok = session.framesForClient(0x2a, 38, mustDecodeHexForTest(t, "0802100318cccccccc"))
	if !ok {
		t.Fatal("missing current timeline subtype 3 response")
	}
	assertCapturedIDs(t, frames, []uint16{0x12d, 0x2b})
	if containsCapturedID(frames, 0x1c) {
		t.Fatal("standalone application challenge should not be promoted")
	}
}

func TestCaptureReplayDoesNotPromoteActivityStateBeforeLaunchSubtype(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":90,"payload_hex":"02bee000","frame_ts":2.020,"frame_order":22,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":36,"payload_hex":"aabb","frame_ts":2.030,"frame_order":23,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":90,"payload_hex":"00c802be1800000c40","frame_ts":2.031,"frame_order":24,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":301,"context":46,"payload_hex":"11223344","frame_ts":2.032,"frame_order":25,"frame_offset":70}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":125,"payload_hex":"0802100118aaaaaaaa","frame_ts":3.000,"frame_order":30,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":125,"payload_hex":"00c8080110aaaaaaaa2a00","frame_ts":3.010,"frame_order":31,"frame_offset":90}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x10, 95, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("missing 0x10 activity endpoint response")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})

	frames, ok = session.framesForClient(0x2a, 96, mustDecodeHexForTest(t, "0802100118bbbbbbbb"))
	if !ok {
		t.Fatal("0x2a subtype 1 should match")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})
}

func TestCaptureReplayDelaysEndpointBehindSkippedLaunchSubtype3(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":83,"payload_hex":"0802100318aaaaaaaa","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":83,"payload_hex":"00c8080310aaaaaaaa2a00","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":28,"payload_hex":"01020304","frame_ts":2.020,"frame_order":22,"frame_offset":40}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x10, 35, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("0x10 endpoint request should match captured endpoint")
	}
	if len(frames) != 0 {
		t.Fatalf("0x10 endpoint response should be delayed, got ids %v", capturedIDs(frames))
	}

	frames, ok = session.framesForClient(0x2a, 37, mustDecodeHexForTest(t, "0802100318bbbbbbbb"))
	if !ok {
		t.Fatal("skipped launch subtype 3 should receive delayed endpoint response")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b, 0x11, 0x7b})
	if frames[0].context != 37 {
		t.Fatalf("0x2b context = %d, want live subtype 3 context 37", frames[0].context)
	}
	if frames[1].context != 35 {
		t.Fatalf("0x11 context = %d, want original live endpoint context 35", frames[1].context)
	}
	if got := hex.EncodeToString(frames[1].payload); got != "00c80000000000000000ac61387500007531" {
		t.Fatalf("0x11 payload = %s, want zero live endpoint token copied into response", got)
	}
	if session.activityEndpointEnd == 0 {
		t.Fatal("delayed endpoint response should mark the activity endpoint boundary")
	}
}

func TestCaptureReplayDelaysEndpointBehindPendingLaunchSubtype3(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":83,"payload_hex":"0802100318aaaaaaaa","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":83,"payload_hex":"00c8080310aaaaaaaa2a00","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":2.010,"frame_order":21,"frame_offset":30}
`)

	conn := &replay.connections[0]
	session := replay.newSession()
	session.conn = conn
	session.eventIndex = 2
	session.pendingForcedResponses = []forcedCapturedExchange{{
		clientFrame:  conn.events[0],
		serverFrames: []capturedBAPFrame{conn.events[1]},
		endIndex:     2,
	}}

	frames, ok := session.framesForClient(0x10, 35, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("0x10 endpoint request should match captured endpoint")
	}
	if len(frames) != 0 {
		t.Fatalf("0x10 endpoint response should be delayed behind pending subtype 3, got ids %v", capturedIDs(frames))
	}

	frames, ok = session.framesForClient(0x2a, 37, mustDecodeHexForTest(t, "0802100318bbbbbbbb"))
	if !ok {
		t.Fatal("pending launch subtype 3 should receive delayed endpoint response")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b, 0x11})
	if frames[1].context != 35 {
		t.Fatalf("0x11 context = %d, want original live endpoint context 35", frames[1].context)
	}
}

func TestSubtype3PromotesFutureLaunchServerPushesBeforeEndpoint(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":83,"payload_hex":"0802100318aaaaaaaa","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":83,"payload_hex":"00c8080310aaaaaaaa2a00","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":23,"context":84,"payload_hex":"000207ff41424d322d35000000000000000000000000000062377573707333000100000000000000","frame_ts":1.020,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":24,"context":84,"payload_hex":"00c8000207ff41424d322d3500000000000000000000000000006237757370733300010000000000000040000000019de606","frame_ts":1.030,"frame_order":13,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":12,"context":85,"payload_hex":"0040000000019de606","frame_ts":1.040,"frame_order":14,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":13,"context":85,"payload_hex":"00c8","frame_ts":1.050,"frame_order":15,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":56,"payload_hex":"01020304","frame_ts":1.060,"frame_order":16,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":57,"payload_hex":"05060708","frame_ts":1.070,"frame_order":17,"frame_offset":70}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":2.000,"frame_order":20,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":2.010,"frame_order":21,"frame_offset":90}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x2a, 37, mustDecodeHexForTest(t, "0802100318bbbbbbbb"))
	if !ok {
		t.Fatal("subtype 3 should match captured launch handoff")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b, 0x7b, 0x7b})
	if frames[0].context != 37 {
		t.Fatalf("0x2b context = %d, want live subtype 3 context 37", frames[0].context)
	}
	if session.eventIndex != 8 {
		t.Fatalf("eventIndex after promoted future pushes = %d, want next 0x10 index 8", session.eventIndex)
	}

	frames, ok = session.framesForClient(0x10, 38, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("endpoint request should remain reachable after future-push promotion")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})
	if frames[0].context != 38 {
		t.Fatalf("0x11 context = %d, want live endpoint context 38", frames[0].context)
	}
}

func TestSubtype3CanSuppressSkippedPrefixButKeepFutureLaunchTail(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000000000000000ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":90,"payload_hex":"02bee000","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":48,"payload_hex":"aabb","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":90,"payload_hex":"00c802be1800000c40","frame_ts":2.020,"frame_order":22,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":301,"context":46,"payload_hex":"ccdd","frame_ts":2.030,"frame_order":23,"frame_offset":50}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":83,"payload_hex":"0802100318aaaaaaaa","frame_ts":3.000,"frame_order":30,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":83,"payload_hex":"00c8080310aaaaaaaa2a00","frame_ts":3.010,"frame_order":31,"frame_offset":70}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":23,"context":84,"payload_hex":"000207ff41424d322d35000000000000000000000000000062377573707333000100000000000000","frame_ts":3.020,"frame_order":32,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":24,"context":84,"payload_hex":"00c8000207ff41424d322d3500000000000000000000000000006237757370733300010000000000000040000000019de606","frame_ts":3.030,"frame_order":33,"frame_offset":90}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":56,"payload_hex":"01020304","frame_ts":3.040,"frame_order":34,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":57,"payload_hex":"05060708","frame_ts":3.050,"frame_order":35,"frame_offset":110}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":91,"payload_hex":"0000f1346a30ca84","frame_ts":4.000,"frame_order":40,"frame_offset":120}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":91,"payload_hex":"00c80000000000000000ac61387500007531","frame_ts":4.010,"frame_order":41,"frame_offset":130}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("missing initial endpoint response")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})
	frames, ok = session.framesForClient(0x2a, 37, mustDecodeHexForTest(t, "0802100318bbbbbbbb"))
	if !ok {
		t.Fatal("missing subtype 3 response with default promotion")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x12d, 0x2b, 0x7b, 0x7b})

	session = replay.newSessionWithOptions(captureReplaySessionOptions{
		SuppressLaunchSkippedPromotion: true,
	})
	frames, ok = session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("missing initial endpoint response with skipped-prefix suppression")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})
	frames, ok = session.framesForClient(0x2a, 37, mustDecodeHexForTest(t, "0802100318bbbbbbbb"))
	if !ok {
		t.Fatal("missing subtype 3 response with skipped-prefix suppression")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b, 0x7b, 0x7b})
}

func TestNoPeerEndpointDefersSameExchangeLaunchTail(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000000000000000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000000000000000ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":56,"payload_hex":"01020304","frame_ts":1.020,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":301,"context":57,"payload_hex":"05060708","frame_ts":1.030,"frame_order":13,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":89,"payload_hex":"0802100318aaaaaaaa","frame_ts":2.000,"frame_order":20,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":89,"payload_hex":"00c8080310aaaaaaaa2a00","frame_ts":2.010,"frame_order":21,"frame_offset":50}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		BypassLaunchSubtypeForEndpoint: true,
		SuppressLaunchSkippedPromotion: true,
	})
	frames, ok := session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("missing no-peer endpoint response")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})

	frames, ok = session.framesForClient(0x2a, 37, mustDecodeHexForTest(t, "0802100318bbbbbbbb"))
	if !ok {
		t.Fatal("missing subtype 3 response")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b, 0x7b, 0x12d})
	if frames[0].context != 37 {
		t.Fatalf("0x2b context = %d, want live subtype 3 context 37", frames[0].context)
	}
}

func TestNoPeerEndpointReleasesDeferredLaunchTailOnPostEndpointPoll(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000000000000000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000000000000000ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":56,"payload_hex":"01020304","frame_ts":1.020,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":301,"context":57,"payload_hex":"05060708","frame_ts":1.030,"frame_order":13,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":90,"payload_hex":"02bee000","frame_ts":2.000,"frame_order":20,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":90,"payload_hex":"00c802be1800000c40","frame_ts":2.010,"frame_order":21,"frame_offset":50}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":91,"payload_hex":"0802100318aaaaaaaa","frame_ts":3.000,"frame_order":30,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":91,"payload_hex":"00c8080310aaaaaaaa2a00","frame_ts":3.010,"frame_order":31,"frame_offset":70}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		BypassLaunchSubtypeForEndpoint: true,
		SuppressLaunchSkippedPromotion: true,
	})
	frames, ok := session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("missing no-peer endpoint response")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})

	frames, ok = session.framesForClient(0x0a, 37, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("missing post-endpoint poll response")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x12d, 0x0b})
	if frames[2].context != 37 {
		t.Fatalf("0x0b context = %d, want live poll context 37", frames[2].context)
	}

	frames, ok = session.framesForClient(0x2a, 38, mustDecodeHexForTest(t, "0802100318bbbbbbbb"))
	if !ok {
		t.Fatal("missing subtype 3 response")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})
}

func TestNoPeerSyntheticEndpointQueuesFutureLaunchTailForRepeatedPoll(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":80,"payload_hex":"0802100118aaaaaaaa","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":80,"payload_hex":"00c8080110aaaaaaaa2a00","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":81,"payload_hex":"02bee000","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":81,"payload_hex":"00c802be1800000c40","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":82,"payload_hex":"0802100318bbbbbbbb","frame_ts":3.000,"frame_order":30,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":82,"payload_hex":"00c8080310bbbbbbbb2a00","frame_ts":3.010,"frame_order":31,"frame_offset":50}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":83,"payload_hex":"0000000000000000","frame_ts":4.000,"frame_order":40,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":83,"payload_hex":"00c80000000000000000ac61387500007531","frame_ts":4.010,"frame_order":41,"frame_offset":70}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":56,"payload_hex":"01020304","frame_ts":4.020,"frame_order":42,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":301,"context":57,"payload_hex":"05060708","frame_ts":4.030,"frame_order":43,"frame_offset":90}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		BypassLaunchSubtypeForEndpoint: true,
		SuppressLaunchSkippedPromotion: true,
	})
	if _, ok := session.framesForClient(0x2a, 34, mustDecodeHexForTest(t, "0802100118aaaaaaaa")); !ok {
		t.Fatal("initial subtype 1 should match")
	}
	if _, ok := session.framesForClient(0x0a, 35, mustDecodeHexForTest(t, "02bee000")); !ok {
		t.Fatal("initial 0x02be should match")
	}

	frames, ok := session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("no-peer endpoint request should synthesize")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})

	frames, ok = session.framesForClient(0x0a, 37, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("repeated post-endpoint 0x02be should receive queued launch tail")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x12d, 0x0b})
	if frames[2].context != 37 {
		t.Fatalf("0x0b context = %d, want live poll context 37", frames[2].context)
	}

	frames, ok = session.framesForClient(0x2a, 38, mustDecodeHexForTest(t, "0802100318bbbbbbbb"))
	if !ok {
		t.Fatal("captured subtype 3 should remain reachable")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})
}

func TestNoPeerSyntheticEndpointStatusReportCrossesSkippedLaunchBootstrap(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":80,"payload_hex":"0802100118aaaaaaaa","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":80,"payload_hex":"00c8080110aaaaaaaa2a00","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":81,"payload_hex":"02bee000","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":81,"payload_hex":"00c802be1800000c40","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":82,"payload_hex":"0802100318bbbbbbbb","frame_ts":3.000,"frame_order":30,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":82,"payload_hex":"00c8080310bbbbbbbb2a00","frame_ts":3.010,"frame_order":31,"frame_offset":50}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":12,"context":83,"payload_hex":"0040000000019de606","frame_ts":3.020,"frame_order":32,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":13,"context":83,"payload_hex":"00c8","frame_ts":3.030,"frame_order":33,"frame_offset":70}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":84,"payload_hex":"0000000000000000","frame_ts":4.000,"frame_order":40,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":84,"payload_hex":"00c80000000000000000ac61387500007531","frame_ts":4.010,"frame_order":41,"frame_offset":90}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":56,"payload_hex":"01020304","frame_ts":4.020,"frame_order":42,"frame_offset":100}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":85,"payload_hex":"","frame_ts":5.000,"frame_order":50,"frame_offset":110}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":85,"payload_hex":"00c8","frame_ts":5.010,"frame_order":51,"frame_offset":120}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":86,"payload_hex":"02bee000","frame_ts":6.000,"frame_order":60,"frame_offset":130}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":86,"payload_hex":"00c802be1800000c41","frame_ts":6.010,"frame_order":61,"frame_offset":140}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":23,"context":87,"payload_hex":"000107ff73706f6f6b792d6f63746f70757334300000000062337573707333000100000000000000","frame_ts":7.000,"frame_order":70,"frame_offset":150}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":24,"context":87,"payload_hex":"00c8000107ff73706f6f6b792d6f63746f707573343000000000623375737073330001000000000000004000000007bad13f","frame_ts":7.010,"frame_order":71,"frame_offset":160}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":88,"payload_hex":"00cd00","frame_ts":8.000,"frame_order":80,"frame_offset":170}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":88,"payload_hex":"00c800cd1bfffffffffffffffc","frame_ts":8.010,"frame_order":81,"frame_offset":180}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":171,"context":89,"payload_hex":"aabbcc","frame_ts":9.000,"frame_order":90,"frame_offset":190}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":80,"payload_hex":"05060708","frame_ts":9.010,"frame_order":91,"frame_offset":200}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		BypassLaunchSubtypeForEndpoint: true,
		SuppressLaunchSkippedPromotion: true,
		SuppressStatusReportPromotion:  true,
	})
	if _, ok := session.framesForClient(0x2a, 34, mustDecodeHexForTest(t, "0802100118aaaaaaaa")); !ok {
		t.Fatal("initial subtype 1 should match")
	}
	if _, ok := session.framesForClient(0x0a, 35, mustDecodeHexForTest(t, "02bee000")); !ok {
		t.Fatal("initial 0x02be should match")
	}
	if _, ok := session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000")); !ok {
		t.Fatal("no-peer endpoint request should synthesize")
	}
	if _, ok := session.framesForClient(0x0a, 37, mustDecodeHexForTest(t, "02bee000")); !ok {
		t.Fatal("repeated post-endpoint 0x02be should receive queued launch tail")
	}

	frames, ok := session.framesForClient(0xab, 38, mustDecodeHexForTest(t, "112233"))
	if !ok {
		t.Fatal("synthetic no-peer post-endpoint status report should cross skipped launch bootstrap")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b})
	assertCapturedContexts(t, frames, []uint32{80})
}

func TestNoPeerStatusReportDropsSkippedLaunchSubtypeForFutureTail(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":80,"payload_hex":"0802100118aa01","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":80,"payload_hex":"00c8080110aa012a00","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":81,"payload_hex":"02bee000","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":81,"payload_hex":"00c802be1800000c40","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":82,"payload_hex":"0802100318bb01","frame_ts":3.000,"frame_order":30,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":82,"payload_hex":"00c8080310bb012a00","frame_ts":3.010,"frame_order":31,"frame_offset":50}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":83,"payload_hex":"0000000000000000","frame_ts":4.000,"frame_order":40,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":83,"payload_hex":"00c80000000000000000ac61387500007531","frame_ts":4.010,"frame_order":41,"frame_offset":70}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":56,"payload_hex":"01","frame_ts":4.020,"frame_order":42,"frame_offset":80}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":171,"context":84,"payload_hex":"aabb","frame_ts":5.000,"frame_order":50,"frame_offset":90}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":80,"payload_hex":"02","frame_ts":5.010,"frame_order":51,"frame_offset":100}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":18,"context":85,"payload_hex":"cc","frame_ts":6.000,"frame_order":60,"frame_offset":110}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":19,"context":85,"payload_hex":"00c8","frame_ts":6.010,"frame_order":61,"frame_offset":120}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":81,"payload_hex":"03","frame_ts":6.020,"frame_order":62,"frame_offset":130}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":86,"payload_hex":"0000000000000000","frame_ts":7.000,"frame_order":70,"frame_offset":140}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":86,"payload_hex":"00c80000000000000000ac61387500007531","frame_ts":7.010,"frame_order":71,"frame_offset":150}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		BypassLaunchSubtypeForEndpoint: true,
		SuppressLaunchSkippedPromotion: true,
		SuppressStatusReportPromotion:  true,
	})
	if _, ok := session.framesForClient(0x2a, 34, mustDecodeHexForTest(t, "0802100118aa01")); !ok {
		t.Fatal("initial subtype 1 should match")
	}
	if _, ok := session.framesForClient(0x0a, 35, mustDecodeHexForTest(t, "02bee000")); !ok {
		t.Fatal("initial 0x02be should match")
	}
	if _, ok := session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000")); !ok {
		t.Fatal("no-peer endpoint request should synthesize")
	}
	if _, ok := session.framesForClient(0x0a, 37, mustDecodeHexForTest(t, "02bee000")); !ok {
		t.Fatal("post-endpoint 0x02be should release queued launch tail")
	}
	if _, ok := session.framesForClient(0xab, 38, mustDecodeHexForTest(t, "aabb")); !ok {
		t.Fatal("post-endpoint status report should match")
	}

	frames, ok := session.framesForClient(0x2a, 39, mustDecodeHexForTest(t, "0802100318dd01"))
	if !ok {
		t.Fatal("post-status subtype 3 should use cached status and future tail")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b, 0x7b})
	if got := hex.EncodeToString(frames[0].payload); got != "00c8080310dd012a00" {
		t.Fatalf("subtype-3 payload = %s, want live token rewritten", got)
	}
	assertCapturedContexts(t, frames[1:], []uint32{81})
}

func TestNoPeerDeferredLaunchTailDoesNotPromoteTwiceForStatusReport(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":80,"payload_hex":"0802100118aaaaaaaa","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":80,"payload_hex":"00c8080110aaaaaaaa2a00","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":81,"payload_hex":"02bee000","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":81,"payload_hex":"00c802be1800000c40","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":82,"payload_hex":"0802100318bbbbbbbb","frame_ts":3.000,"frame_order":30,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":82,"payload_hex":"00c8080310bbbbbbbb2a00","frame_ts":3.010,"frame_order":31,"frame_offset":50}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":83,"payload_hex":"0000000000000000","frame_ts":4.000,"frame_order":40,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":83,"payload_hex":"00c80000000000000000ac61387500007531","frame_ts":4.010,"frame_order":41,"frame_offset":70}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":56,"payload_hex":"01020304","frame_ts":4.020,"frame_order":42,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":301,"context":57,"payload_hex":"05060708","frame_ts":4.030,"frame_order":43,"frame_offset":90}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":84,"payload_hex":"02bee000","frame_ts":5.000,"frame_order":50,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":84,"payload_hex":"00c802be1800000c41","frame_ts":5.010,"frame_order":51,"frame_offset":110}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":171,"context":85,"payload_hex":"aabbcc","frame_ts":6.000,"frame_order":60,"frame_offset":120}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":80,"payload_hex":"09090909","frame_ts":6.010,"frame_order":61,"frame_offset":130}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		BypassLaunchSubtypeForEndpoint: true,
		SuppressLaunchSkippedPromotion: true,
	})
	if _, ok := session.framesForClient(0x2a, 34, mustDecodeHexForTest(t, "0802100118aaaaaaaa")); !ok {
		t.Fatal("initial subtype 1 should match")
	}
	if _, ok := session.framesForClient(0x0a, 35, mustDecodeHexForTest(t, "02bee000")); !ok {
		t.Fatal("initial 0x02be should match")
	}
	frames, ok := session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("no-peer endpoint request should synthesize")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})

	frames, ok = session.framesForClient(0x0a, 37, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("repeated post-endpoint 0x02be should receive queued launch tail")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x12d, 0x0b})

	frames, ok = session.framesForClient(0xab, 38, mustDecodeHexForTest(t, "aabbcc"))
	if !ok {
		t.Fatal("post-endpoint status report should cross skipped launch bootstrap")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b})
	assertCapturedContexts(t, frames, []uint32{80})
}

func TestCaptureReplayCanPreserveCapturedActivityEndpointTokenOnZero(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{PreserveZeroActivityEndpointToken: true})
	frames, ok := session.framesForClient(0x10, 95, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("0x10 activity endpoint request should match")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})
	if got := hex.EncodeToString(frames[0].payload); got != "00c80000f1346a30ca84ac61387500007531" {
		t.Fatalf("0x11 payload = %s, want captured endpoint token preserved", got)
	}
}

func TestCaptureReplayCopiesNonzeroLiveActivityEndpointToken(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x10, 95, mustDecodeHexForTest(t, "0000112233445566"))
	if !ok {
		t.Fatal("0x10 activity endpoint request should match")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})
	if frames[0].context != 95 {
		t.Fatalf("0x11 context = %d, want live context 95", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c80000112233445566ac61387500007531" {
		t.Fatalf("0x11 payload = %s, want nonzero live token copied into endpoint response", got)
	}
}

func TestCaptureReplayActivityPacing(t *testing.T) {
	server := &Server{
		ReplayActivityPacing:    true,
		ReplayActivityPacingMax: 500 * time.Millisecond,
	}
	frames := []capturedBAPFrame{
		{id: 0x11, hasTiming: true, frameTS: 1.0},
		{id: 0x7b, hasTiming: true, frameTS: 2.0},
	}
	if !server.shouldPaceCaptureReplayActivityEndpoint(frames) {
		t.Fatal("activity endpoint batch should be paced")
	}
	if got := server.captureReplayPacingDelay(frames[0], frames[1]); got != 500*time.Millisecond {
		t.Fatalf("pacing delay = %s, want capped 500ms", got)
	}

	server.ReplayActivityPacingMax = 0
	if got := server.captureReplayPacingDelay(frames[0], frames[1]); got != time.Second {
		t.Fatalf("uncapped pacing delay = %s, want 1s", got)
	}

	server.ReplayActivityPacing = false
	if server.shouldPaceCaptureReplayActivityEndpoint(frames) {
		t.Fatal("activity endpoint pacing should require the explicit flag")
	}
	if got := server.captureReplayPacingDelay(capturedBAPFrame{id: 0x11}, frames[1]); got != 0 {
		t.Fatalf("untimed pacing delay = %s, want zero", got)
	}
}

func TestCaptureReplayLaunchSubtypeDelay(t *testing.T) {
	server := &Server{ReplayLaunchSubtypeDelay: 250 * time.Millisecond}
	if got := server.captureReplayLaunchSubtypeDelay(0x2a, mustDecodeHexForTest(t, "0802100318bbbbbbbb")); got != 250*time.Millisecond {
		t.Fatalf("launch subtype delay = %s, want 250ms", got)
	}
	if got := server.captureReplayLaunchSubtypeDelay(0x2a, mustDecodeHexForTest(t, "0802100218bbbbbbbb")); got != 0 {
		t.Fatalf("subtype-2 delay = %s, want zero", got)
	}
	if got := server.captureReplayLaunchSubtypeDelay(0xab, mustDecodeHexForTest(t, "0802100318bbbbbbbb")); got != 0 {
		t.Fatalf("non-0x2a delay = %s, want zero", got)
	}
}

func TestCaptureReplayMergeLoadsTimingSidecarWithoutTimelineSort(t *testing.T) {
	dir := t.TempDir()
	sidecarPath := dir + "/decrypted_bap.jsonl"
	mergePath := dir + "/decrypted_bap_titan_light8_tower_merge.jsonl"

	sidecar := `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":2.000,"frame_order":20,"frame_offset":200}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":2.010,"frame_order":21,"frame_offset":210}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":28,"payload_hex":"aabb","frame_ts":2.125,"frame_order":22,"frame_offset":220}
`
	merge := `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":1,"payload_hex":"02bd"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":1,"payload_hex":"00c802bd1800000140"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":99,"payload_hex":"aabb"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":2,"payload_hex":"0000f1346a30ca84"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":2,"payload_hex":"00c80000f1346a30ca84ac61387500007531"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":3,"payload_hex":"aabb"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":4,"payload_hex":"0000f1346a30ca84"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":4,"payload_hex":"00c80000f1346a30ca84ac61387500007531"}
`
	if err := os.WriteFile(sidecarPath, []byte(sidecar), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mergePath, []byte(merge), 0o600); err != nil {
		t.Fatal(err)
	}

	replay, err := loadCaptureReplay(mergePath)
	if err != nil {
		t.Fatal(err)
	}
	conn := &replay.connections[0]
	if conn.hasTimeline {
		t.Fatal("merged replay should not become timeline-matched from a sparse activity sidecar")
	}
	if conn.events[0].id != 0x0a {
		t.Fatalf("first event id = %#x, want original file-order 0x0a", conn.events[0].id)
	}
	if conn.events[2].hasTiming {
		t.Fatalf("pre-activity merged 0x7b unexpectedly inherited sidecar timing")
	}
	if !conn.events[4].hasTiming || conn.events[4].frameTS != 2.010 {
		t.Fatalf("first merged 0x11 timing = has=%v ts=%v, want sidecar timing", conn.events[4].hasTiming, conn.events[4].frameTS)
	}
	if !conn.events[5].hasTiming || conn.events[5].frameOrder != 22 {
		t.Fatalf("merged 0x7b timing = has=%v order=%d, want sidecar timing", conn.events[5].hasTiming, conn.events[5].frameOrder)
	}
	if !conn.events[7].hasTiming || conn.events[7].frameTS != 2.010 {
		t.Fatalf("duplicate merged 0x11 timing = has=%v ts=%v, want reused sidecar timing", conn.events[7].hasTiming, conn.events[7].frameTS)
	}
	if !conn.serverFrames[2].hasTiming || conn.serverFrames[2].frameOffset != 210 {
		t.Fatalf("server frame timing mirror = has=%v offset=%d, want sidecar timing", conn.serverFrames[2].hasTiming, conn.serverFrames[2].frameOffset)
	}
}

func TestCaptureReplaySidecarTimingDoesNotReorderMixedTimelineMerge(t *testing.T) {
	dir := t.TempDir()
	sidecarPath := dir + "/decrypted_bap.jsonl"
	mergePath := dir + "/decrypted_bap_tower_merge.jsonl"

	sidecar := `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":2.000,"frame_order":20,"frame_offset":200}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":2.010,"frame_order":21,"frame_offset":210}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":28,"payload_hex":"aabb","frame_ts":2.125,"frame_order":22,"frame_offset":220}
`
	merge := `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":1,"payload_hex":"","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":1,"payload_hex":"00c8","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":2,"payload_hex":"0802100318bbbbbbbb"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":2,"payload_hex":"00c8080310bbbbbbbb2a00"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":3,"payload_hex":"0000f1346a30ca84"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":3,"payload_hex":"00c80000f1346a30ca84ac61387500007531"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":4,"payload_hex":"aabb"}
`
	if err := os.WriteFile(sidecarPath, []byte(sidecar), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mergePath, []byte(merge), 0o600); err != nil {
		t.Fatal(err)
	}

	replay, err := loadCaptureReplay(mergePath)
	if err != nil {
		t.Fatal(err)
	}
	conn := &replay.connections[0]
	if !conn.hasTimeline {
		t.Fatal("directly timestamped merge prefix should keep timeline matching enabled")
	}
	assertCapturedIDs(t, conn.events, []uint16{0xfa, 0xfb, 0x2a, 0x2b, 0x10, 0x11, 0x7b})
	if !conn.events[4].hasTiming || !conn.events[4].timingFromSidecar {
		t.Fatalf("sidecar 0x10 timing = has %v fromSidecar %v, want sidecar pacing metadata", conn.events[4].hasTiming, conn.events[4].timingFromSidecar)
	}

	session := replay.newSession()
	frames, ok := session.framesForClient(0xfa, 1, nil)
	if !ok {
		t.Fatal("missing timed prefix keepalive")
	}
	assertCapturedIDs(t, frames, []uint16{0xfb})
	frames, ok = session.framesForClient(0x2a, 2, mustDecodeHexForTest(t, "0802100318cccccccc"))
	if !ok {
		t.Fatal("sidecar timing reordered the untimed subtype-3 request before matching")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})
	frames, ok = session.framesForClient(0x10, 3, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("missing sidecar-timed endpoint after subtype-3 request")
	}
	assertCapturedIDs(t, frames, []uint16{0x11, 0x7b})
}

func TestCaptureReplaySelectsConnectionByCapturedServerPort(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":2,"id":31,"context":0,"payload_hex":"00c87501"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":2,"id":26,"context":1,"payload_hex":"00c87501"}
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":2,"id":31,"context":0,"payload_hex":"00c83001"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":2,"id":26,"context":1,"payload_hex":"00c83001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":2,"payload_hex":"aabb","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":0,"payload_hex":"ccdd","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_connection","client":"192.0.2.10:3333","server":"198.51.100.22:30001"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":2,"id":31,"context":0,"payload_hex":"00c83002"}
`)

	session := replay.newSession()
	if !session.selectConnectionForServerPort("30001") {
		t.Fatal("failed to select captured activity connection")
	}
	clear, ok := session.clearResponse(0x1e)
	if !ok {
		t.Fatal("missing selected clear response")
	}
	if got := hex.EncodeToString(clear.payload); got != "00c83001" {
		t.Fatalf("selected clear payload = %s, want activity connection response", got)
	}
	frames, ok := session.framesForClient(0x08, 44, mustDecodeHexForTest(t, "aabb"))
	if !ok {
		t.Fatal("missing activity 0x08 response")
	}
	assertCapturedIDs(t, frames, []uint16{0x09})

	lastSession := replay.newSession()
	if !lastSession.selectConnectionForServerPortOccurrence("30001", -1) {
		t.Fatal("failed to select last captured activity connection")
	}
	if got := lastSession.selectedConnectionIndex(); got != 2 {
		t.Fatalf("last selected connection index = %d, want 2", got)
	}
	lastClear, ok := lastSession.clearResponse(0x1e)
	if !ok {
		t.Fatal("missing last selected clear response")
	}
	if got := hex.EncodeToString(lastClear.payload); got != "00c83002" {
		t.Fatalf("last selected clear payload = %s, want activity connection response", got)
	}
}

func TestRewriteCaptureReplaySelectedAccountPayloadEchoesLiveRequest(t *testing.T) {
	capturedRequest := mustDecodeHexForTest(t, "0000f1346a30ca840100000003000000ee00000000d6f490e20000f1346a30ca8400248d7586d40000bd01d5920b741760")
	liveRequest := append([]byte(nil), capturedRequest...)
	copy(liveRequest[0x15:0x19], mustDecodeHexForTest(t, "7b5a5f08"))
	copy(liveRequest[0x22:0x27], mustDecodeHexForTest(t, "0000000000"))
	copy(liveRequest[0x29:0x31], mustDecodeHexForTest(t, "22c66d3b4b9c8d06"))

	payload := mustDecodeHexForTest(t, "010000f1346a30ca8400000004000001d6f490e20000000000248d7586d40000bd01d5920b741760d6f490e2")
	got, rewritten := rewriteCaptureReplaySelectedAccountPayload(0x09, payload, capturedRequest, liveRequest)
	if !rewritten {
		t.Fatal("selected-account payload was not rewritten")
	}
	if bytes.Contains(got, mustDecodeHexForTest(t, "d6f490e2")) {
		t.Fatalf("selected-account payload still contains captured run field: %s", hex.EncodeToString(got))
	}
	if count := bytes.Count(got, mustDecodeHexForTest(t, "7b5a5f08")); count != 2 {
		t.Fatalf("live short field count = %d, want 2 in %s", count, hex.EncodeToString(got))
	}
	if !bytes.Contains(got, mustDecodeHexForTest(t, "22c66d3b4b9c8d06")) {
		t.Fatalf("selected-account payload missing live long field: %s", hex.EncodeToString(got))
	}
}

func TestRewriteCaptureReplaySelectedAccountPayloadRewritesServiceToken(t *testing.T) {
	capturedRequest := mustDecodeHexForTest(t, "0000f1346a30ca11010000000e000000140000000000000000000000190000000000000000ca9e9751")
	liveRequest := mustDecodeHexForTest(t, "0000f1346a30ca84010000000e0000001400000000000000000000004f0000000000000000ca9e9751")
	payload := mustDecodeHexForTest(t, "010000f1346a30ca11000000050000003000000000")

	got, rewritten := rewriteCaptureReplaySelectedAccountPayload(0x09, payload, capturedRequest, liveRequest)
	if !rewritten {
		t.Fatal("selected-account payload token was not rewritten")
	}
	if bytes.Contains(got, mustDecodeHexForTest(t, "0000f1346a30ca11")) {
		t.Fatalf("selected-account payload still contains captured service token: %s", hex.EncodeToString(got))
	}
	if !bytes.Contains(got, mustDecodeHexForTest(t, "0000f1346a30ca84")) {
		t.Fatalf("selected-account payload missing live service token: %s", hex.EncodeToString(got))
	}
}

func TestRewriteCaptureReplaySelectedAccountPayloadDoesNotBroadlyRewriteStateBodySelector(t *testing.T) {
	capturedRequest := mustDecodeHexForTest(t, "0000f1346a30ca8401000000300000000400000003")
	liveRequest := mustDecodeHexForTest(t, "0000f1346a30ca8501000000300000000400000000")
	payload := mustDecodeHexForTest(t, "010000f1346a30ca8400000005000000080000000300000003")

	got, rewritten := rewriteCaptureReplaySelectedAccountPayload(0x09, payload, capturedRequest, liveRequest)
	if !rewritten {
		t.Fatal("selected-account payload token was not rewritten")
	}
	if bytes.Contains(got, mustDecodeHexForTest(t, "0000f1346a30ca84")) {
		t.Fatalf("selected-account payload still contains captured service token: %s", hex.EncodeToString(got))
	}
	if gotCount := bytes.Count(got, mustDecodeHexForTest(t, "00000003")); gotCount != 2 {
		t.Fatalf("selected-account kind 0x05 body selector count = %d, want preserved 2 in %s", gotCount, hex.EncodeToString(got))
	}
}

func TestAnnotateSelectedAccountReplayFrameKeepsMismatchedRequestProvenance(t *testing.T) {
	frame := capturedBAPFrame{
		direction: "server_to_client",
		frameKind: 1,
		id:        0x09,
		payload:   mustDecodeHexForTest(t, "010000f1346a30ca840000000500000006000000001580"),
	}
	capturedRequest := mustDecodeHexForTest(t, "0000f1346a30ca840100000023000000080000000300248df694270000")
	liveRequest := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000051f00000000000000")

	got := annotateSelectedAccountReplayFrame(frame, 0x08, capturedRequest, liveRequest)
	if !bytes.Equal(got.selectedAccountCapturedRequest, capturedRequest) {
		t.Fatalf("captured request provenance = %s, want %s", hex.EncodeToString(got.selectedAccountCapturedRequest), hex.EncodeToString(capturedRequest))
	}
	if !bytes.Equal(got.selectedAccountLiveRequest, liveRequest) {
		t.Fatalf("live request provenance = %s, want %s", hex.EncodeToString(got.selectedAccountLiveRequest), hex.EncodeToString(liveRequest))
	}
	if _, rewritten := rewriteCaptureReplaySelectedAccountPayload(got.id, got.payload, got.selectedAccountCapturedRequest, got.selectedAccountLiveRequest); rewritten {
		t.Fatal("mismatched selected-account request lengths should not trigger payload rewriting")
	}
}

func TestCaptureReplaySelectedAccountBatchRepliesAfterLastRequest(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000001100000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":4,"payload_hex":"0000f1346a30ca8401000000250000051f00000000000000","frame_ts":1.001,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":4,"payload_hex":"010000f1346a30ca84000000010000012ec00000","frame_ts":1.020,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":5,"payload_hex":"010000f1346a30ca840000000200000005a16400","frame_ts":1.021,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":5,"payload_hex":"0000f1346a30ca84010000002300000008000000000000000080000003","frame_ts":2.000,"frame_order":20,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":201,"payload_hex":"010000f1346a30ca8400000005000000","frame_ts":2.020,"frame_order":21,"frame_offset":20}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000001100000008000000000000000080000003"))
	if !ok {
		t.Fatal("first selected-account request should match")
	}
	if len(frames) != 0 {
		t.Fatalf("first selected-account request returned %d frames, want deferred", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000051f00000000000000"))
	if !ok {
		t.Fatal("last selected-account request should release the response burst")
	}
	assertCapturedIDs(t, frames, []uint16{0x09, 0x09})

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca84010000002300000008000000000000000080000003"))
	if !ok {
		t.Fatal("later selected-account request should remain reachable after the batch")
	}
	assertCapturedIDs(t, frames, []uint16{0x09})
}

func TestCaptureReplaySelectedAccountRequiresShapeMatch(t *testing.T) {
	if capturedSelectedAccountPayloadsMatch(
		mustDecodeHexForTest(t, "0000f1346a30ca84010000001100000008000000000000000080000003"),
		mustDecodeHexForTest(t, "0000f1346a30ca84010000001100000008000000000000000080000003"),
	) != true {
		t.Fatal("same selected-account shape should match")
	}
	if capturedSelectedAccountPayloadsMatch(
		mustDecodeHexForTest(t, "0000f1346a30ca840100000015000000ab00000000e7d4e8f5dfb0b5b2b8b2b0000000"),
		mustDecodeHexForTest(t, "0000f1346a30ca840100000015000000a300000000e7d3f5eedfb0b5b3b1b2b0"),
	) != true {
		t.Fatal("non-terminal selected-account shape should match across payload length changes")
	}
	if capturedSelectedAccountPayloadsMatch(
		mustDecodeHexForTest(t, "0000f1346a30ca11010000001100000008000000000000000080000003"),
		mustDecodeHexForTest(t, "0000f1346a30ca84010000001100000008000000000000000080000003"),
	) != true {
		t.Fatal("selected-account shape should match across service-token captures")
	}
	if capturedSelectedAccountPayloadsMatch(
		mustDecodeHexForTest(t, "0000f1346a30ca84010000001100000008000000000000000080000003"),
		mustDecodeHexForTest(t, "0000f1346a30ca84010000000e000000140000000000000000000000190000000000000000ca9e9751"),
	) != false {
		t.Fatal("different selected-account shape should not match")
	}
	if capturedSelectedAccountPayloadsMatch(
		mustDecodeHexForTest(t, "0000f1346a30ca84010000001100000008000000000000000080000003"),
		mustDecodeHexForTest(t, "0000f1346a30ca84010000002300000008000000000000000080000003"),
	) != false {
		t.Fatal("same-length selected-account requests with different selectors should not match")
	}
	if capturedSelectedAccountPayloadsMatch(
		mustDecodeHexForTest(t, "0000f1346a30ca11010000000e0000001400000000000000000000001400248d7586d4000003cfbb27"),
		mustDecodeHexForTest(t, "0000f1346a30ca11010000000e000000140000000000000000000000060000000000000000ca9e9751"),
	) != false {
		t.Fatal("same 0x0e selected-account selector with different tail fields should not match")
	}
	if capturedSelectedAccountPayloadsMatch(
		mustDecodeHexForTest(t, "0000f1346a30ca11010000000e0000001400000000000000000000001400248d7586d4000003cfbb27"),
		mustDecodeHexForTest(t, "0000f1346a30ca84010000000e0000001400000000000000000000001400248d7586d4000003cfbb27"),
	) != true {
		t.Fatal("0x0e selected-account requests should match across service-token changes")
	}
}

func TestCaptureReplaySelectedAccountMissPromotesNextServerBurst(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000001100000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":4,"payload_hex":"010000f1346a30ca84000000010000012ec00000","frame_ts":1.020,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":4,"payload_hex":"0000f1346a30ca84010000002300000008000000000000000080000003","frame_ts":2.000,"frame_order":20,"frame_offset":0}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":5,"payload_hex":"0000f1346a30ca8401000000240000000400000003800000fb","frame_ts":2.001,"frame_order":21,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":201,"payload_hex":"010000f1346a30ca8400000005000000","frame_ts":2.020,"frame_order":22,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":202,"payload_hex":"010000f1346a30ca840000000b000000","frame_ts":2.021,"frame_order":23,"frame_offset":60}
`)

	session := replay.newSession()
	if frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000001100000008000000000000000080000003")); !ok || len(frames) != 1 {
		t.Fatalf("initial selected-account match ok=%v frames=%d, want one response", ok, len(frames))
	}
	frames, ok := session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000c000000280000000000000003000000000000000000000000000000779af642cf3fe02f553ee680"))
	if !ok {
		t.Fatal("selected-account 0x0c miss should receive a synthetic status")
	}
	assertCapturedIDs(t, frames, []uint16{0x09})
	if kind, ok := capturedSelectedAccountResponseKind(frames[0].payload); !ok || kind != 0x05 {
		t.Fatalf("selected-account 0x0c synthetic response kind = %#x ok=%v, want 0x05", kind, ok)
	}

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("selected-account 0x0f poll miss should be accepted")
	}
	if len(frames) != 0 {
		t.Fatalf("selected-account 0x0f poll miss produced %d frames, want deferred", len(frames))
	}
}

func TestCaptureReplaySelectedAccountProbeDeferMode(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000001100000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":4,"payload_hex":"010000f1346a30ca84000000010000012ec00000","frame_ts":1.020,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":4,"payload_hex":"0000f1346a30ca8401000000250000051f00000000000000","frame_ts":2.000,"frame_order":20,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":5,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":2.010,"frame_order":21,"frame_offset":60}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountProbeMode: selectedAccountProbeModeDefer,
	})
	if frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000001100000008000000000000000080000003")); !ok || len(frames) != 1 {
		t.Fatalf("initial selected-account match ok=%v frames=%d, want one response", ok, len(frames))
	}

	frames, ok := session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000c000000280000000000000003000000000000000000000000000000779af642cf3fe02f553ee680"))
	if !ok {
		t.Fatal("selected-account 0x0c probe should be accepted in defer mode")
	}
	if len(frames) != 0 {
		t.Fatalf("selected-account 0x0c defer produced %d frames, want none", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000051f00000000000000"))
	if !ok {
		t.Fatal("deferred 0x0c probe should not consume the future 0x25 exchange")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
}

func TestCaptureReplaySelectedAccountEarlyPollDoesNotSeekToFuturePoll(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000000300000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":0,"payload_hex":"010000f1346a30ca84000000040000000400000000","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":4,"payload_hex":"0000f1346a30ca84010000001500000008000000000000000080000003","frame_ts":2.000,"frame_order":20,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":10,"payload_hex":"010000f1346a30ca840000000b0000069380000003000000","frame_ts":2.010,"frame_order":21,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":5,"payload_hex":"0000f1346a30ca8401000000240000000400000003800000fb","frame_ts":3.000,"frame_order":30,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":11,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":3.010,"frame_order":31,"frame_offset":100}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":6,"payload_hex":"0000f1346a30ca84010000000f000000010000000300","frame_ts":4.000,"frame_order":40,"frame_offset":120}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":12,"payload_hex":"010000f1346a30ca840000000500000006000000005980","frame_ts":4.010,"frame_order":41,"frame_offset":140}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000000300000008000000000000000080000003"))
	if !ok {
		t.Fatal("initial selected-account request should match")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x04})
	if session.eventIndex != 2 {
		t.Fatalf("initial selected-account eventIndex=%d, want 2", session.eventIndex)
	}

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000300"))
	if !ok {
		t.Fatal("early selected-account 0x0f poll should be accepted")
	}
	if len(frames) != 0 {
		t.Fatalf("early selected-account 0x0f returned %d frames, want deferred", len(frames))
	}
	if session.eventIndex != 2 {
		t.Fatalf("early selected-account 0x0f advanced eventIndex=%d, want 2", session.eventIndex)
	}

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca84010000001500000008000000000000000080000003"))
	if !ok {
		t.Fatal("post-poll selected-account 0x15 should still match the pending captured request")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
}

func TestCaptureReplaySelectedAccountContinuityPollPost15SynthesizesEarlyPollStatus(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000000300000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":0,"payload_hex":"010000f1346a30ca84000000040000000400000000","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":4,"payload_hex":"0000f1346a30ca84010000001500000008000000000000000080000003","frame_ts":2.000,"frame_order":20,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":10,"payload_hex":"010000f1346a30ca840000000b0000069380000003000000","frame_ts":2.010,"frame_order":21,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":5,"payload_hex":"0000f1346a30ca8401000000240000000400000003800000fb","frame_ts":3.000,"frame_order":30,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":11,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":3.010,"frame_order":31,"frame_offset":100}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":6,"payload_hex":"0000f1346a30ca84010000000f000000010000000300","frame_ts":4.000,"frame_order":40,"frame_offset":120}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":12,"payload_hex":"010000f1346a30ca840000000500000006000000005980","frame_ts":4.010,"frame_order":41,"frame_offset":140}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeContinuityPollPost15,
	})
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000000300000008000000000000000080000003"))
	if !ok {
		t.Fatal("initial selected-account request should match")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x04})
	if session.eventIndex != 2 {
		t.Fatalf("initial selected-account eventIndex=%d, want 2", session.eventIndex)
	}

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000300"))
	if !ok {
		t.Fatal("early selected-account 0x0f poll should receive a synthetic status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != 23 {
		t.Fatalf("early selected-account 0x0f response len=%d, want minimal status", len(frames[0].payload))
	}
	if session.eventIndex != 2 {
		t.Fatalf("early selected-account 0x0f advanced eventIndex=%d, want 2", session.eventIndex)
	}

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca84010000001500000008000000000000000080000003"))
	if !ok {
		t.Fatal("post-poll selected-account 0x15 should still match the pending captured request")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
}

func TestCaptureReplaySelectedAccountShort15MismatchUsesMinimalStatus(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca1101000000150000000200000000a1a0","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"010000f1346a30ca110000000b0000069380000003000000","frame_ts":1.010,"frame_order":11,"frame_offset":20}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca1101000000150000000300000000ee0000"))
	if !ok {
		t.Fatal("unmatched short selected-account 0x15 should receive a synthetic status")
	}
	assertCapturedIDs(t, frames, []uint16{0x09})
	if kind, ok := capturedSelectedAccountResponseKind(frames[0].payload); !ok || kind != 0x05 {
		t.Fatalf("unmatched short 0x15 response kind = %#x ok=%v, want 0x05", kind, ok)
	}
	if len(frames[0].payload) != 23 {
		t.Fatalf("unmatched short 0x15 response len = %d, want minimal status", len(frames[0].payload))
	}

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca1101000000150000000200000000a1a0"))
	if !ok {
		t.Fatal("exact short selected-account 0x15 should still match capture")
	}
	assertCapturedIDs(t, frames, []uint16{0x09})
	if kind, ok := capturedSelectedAccountResponseKind(frames[0].payload); !ok || kind != 0x0b {
		t.Fatalf("exact short 0x15 response kind = %#x ok=%v, want captured 0x0b", kind, ok)
	}
}

func TestCaptureReplaySelectedAccountTailMismatchDefersInsteadOfPromotingCapturedTail(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000001100000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":4,"payload_hex":"010000f1346a30ca84000000010000012ec00000","frame_ts":1.020,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":4,"payload_hex":"0000f1346a30ca84010000002300000008000000000000000080000003","frame_ts":2.000,"frame_order":20,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":201,"payload_hex":"010000f1346a30ca8400000005000000","frame_ts":2.020,"frame_order":21,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":5,"payload_hex":"0000f1346a30ca8401000000240000000400000003800000fb","frame_ts":2.030,"frame_order":22,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":202,"payload_hex":"010000f1346a30ca840000000b000000","frame_ts":2.040,"frame_order":23,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":6,"payload_hex":"0000f1346a30ca8401000000250000051f00000000000000","frame_ts":2.050,"frame_order":24,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":203,"payload_hex":"010000f1346a30ca8400000002000000","frame_ts":2.060,"frame_order":25,"frame_offset":100}
`)

	session := replay.newSession()
	if frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000001100000008000000000000000080000003")); !ok || len(frames) != 1 {
		t.Fatalf("initial selected-account match ok=%v frames=%d, want one response", ok, len(frames))
	}
	frames, ok := session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e0000001400000000000000000000001a0000000000000000ca9e9751"))
	if !ok {
		t.Fatal("terminal selected-account mismatch should be handled as deferred")
	}
	if len(frames) != 0 {
		t.Fatalf("terminal selected-account mismatch returned %d frames, want deferred", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000f00000000ee01400811c9dc57fffffff5200900"))
	if !ok {
		t.Fatal("post-deferred-terminal selected-account 0x15 should be handled")
	}
	if len(frames) != 0 {
		t.Fatalf("post-deferred-terminal 0x15 returned %d frames, want deferred/no response", len(frames))
	}
}

func TestCaptureReplaySelectedAccountMinimalTerminalFallbackWithoutCapturedBurst(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000001100000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":4,"payload_hex":"010000f1346a30ca84000000010000012ec00000","frame_ts":1.020,"frame_order":11,"frame_offset":20}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimal,
	})
	if frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000001100000008000000000000000080000003")); !ok || len(frames) != 1 {
		t.Fatalf("initial selected-account match ok=%v frames=%d, want one response", ok, len(frames))
	}

	frames, ok := session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e00000014000000000000000000004f0000000000000000ca9e9751"))
	if !ok {
		t.Fatal("minimal terminal mode should handle terminal requests even when the selected capture has no terminal burst")
	}
	assertCapturedIDs(t, frames, []uint16{0x09})
	if frames[0].context != 5 {
		t.Fatalf("minimal terminal context = %d, want next selected-account context 5", frames[0].context)
	}
	if kind, ok := capturedSelectedAccountResponseKind(frames[0].payload); !ok || kind != 0x05 {
		t.Fatalf("minimal terminal response kind = %#x ok=%v, want 0x05", kind, ok)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000500000006000000001580" {
		t.Fatalf("minimal terminal payload = %s", got)
	}
}

func TestCaptureReplaySelectedAccountFallbackDoesNotConsumeDifferentKindBurst(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":10,"payload_hex":"0000f1346a30ca8401000000150000000a00000000c40003c4d1a8c32a1000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":11,"payload_hex":"0000f1346a30ca8401000000250000000400000000","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":12,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":1.020,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":13,"payload_hex":"0000f1346a30ca8401000000300000000400000003","frame_ts":2.000,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":14,"payload_hex":"010000f1346a30ca84000000120000000800000003abcd1234","frame_ts":2.020,"frame_order":14,"frame_offset":80}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000"))
	if !ok {
		t.Fatal("selected-account 0x25 should match while skipping earlier client-only 0x15")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000a00000000c40003c4d1a8c32a1000"))
	if !ok {
		t.Fatal("late client-only selected-account 0x15 should be handled")
	}
	if len(frames) != 0 {
		t.Fatalf("late client-only selected-account 0x15 returned %d frames, want no response", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca8401000000300000000400000000"))
	if !ok {
		t.Fatal("selected-account 0x30 should still receive its captured burst")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x12})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca84000000120000000800000003abcd1234" {
		t.Fatalf("selected-account 0x30 response = %s", got)
	}
	rewritten, ok := rewriteCaptureReplaySelectedAccountPayload(frames[0].id, frames[0].payload, frames[0].selectedAccountCapturedRequest, frames[0].selectedAccountLiveRequest)
	if !ok {
		t.Fatal("selected-account fallback response was not annotated for live-request rewrite")
	}
	if got := hex.EncodeToString(rewritten); got != "010000f1346a30ca84000000120000000800000000abcd1234" {
		t.Fatalf("rewritten selected-account 0x30 response = %s", got)
	}
}

func TestCaptureReplaySelectedAccount25DoesNotConsumeCaptured15Burst(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":10,"payload_hex":"0000f1346a30ca8401000000150000000a00000000c40003c4d1a8c32a1000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":11,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":1.020,"frame_order":11,"frame_offset":20}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000"))
	if !ok {
		t.Fatal("selected-account 0x25 should be accepted without consuming captured 0x15")
	}
	if len(frames) != 0 {
		t.Fatalf("selected-account 0x25 consumed %d captured 0x15 frames", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000a00000000c40003c4d1a8c32a1000"))
	if !ok {
		t.Fatal("captured 0x15 burst should remain available for live 0x15")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
}

func TestCaptureReplaySelectedAccountFallbackScansPastNonmatchingBurst(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":10,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":11,"payload_hex":"010000f1346a30ca840000000b0000000400000000","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":12,"payload_hex":"010000f1346a30ca840000000100000004c0000000","frame_ts":1.020,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":13,"payload_hex":"0000f1346a30ca8401000000250000000400000000","frame_ts":2.000,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":14,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":2.010,"frame_order":14,"frame_offset":80}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000"))
	if !ok {
		t.Fatal("selected-account 0x25 should scan past the nonmatching 0x0f burst")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
}

func TestCaptureReplaySelectedAccount25After30DoesNotConsumeCaptured23BurstByDefault(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":10,"payload_hex":"0000f1346a30ca8401000000300000000400000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":11,"payload_hex":"010000f1346a30ca84000000120000000800000003abcd1234","frame_ts":1.020,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca840100000023000000080000000300248df694270000","frame_ts":2.020,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":2.030,"frame_order":13,"frame_offset":60}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca8401000000300000000400000000"))
	if !ok {
		t.Fatal("live 0x30 should promote captured 0x30 burst")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x12})

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000051f00000000000000"))
	if !ok {
		t.Fatal("live 0x25 should be accepted without consuming captured 0x23 by default")
	}
	if len(frames) != 0 {
		t.Fatalf("live 0x25 consumed %d captured 0x23 frames by default", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca840100000023000000080000000300248df694270000"))
	if !ok {
		t.Fatal("captured 0x23 burst should remain available for live 0x23")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
}

func TestCaptureReplaySelectedAccount25After30CanConsumeCaptured23BurstWhenEnabled(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":10,"payload_hex":"0000f1346a30ca8401000000300000000400000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":11,"payload_hex":"010000f1346a30ca84000000120000000800000003abcd1234","frame_ts":1.020,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca84010000001200000008000000030000000080000000","frame_ts":2.000,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":13,"payload_hex":"0000f1346a30ca84010000000600000008000000030000000080000000","frame_ts":2.010,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca840100000023000000080000000300248df694270000","frame_ts":2.020,"frame_order":14,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":2.030,"frame_order":15,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca840000000500000006000000002580","frame_ts":2.040,"frame_order":16,"frame_offset":120}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":3.000,"frame_order":17,"frame_offset":140}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":18,"payload_hex":"010000f1346a30ca840000000500000006000000003580","frame_ts":3.020,"frame_order":18,"frame_offset":160}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{SelectedAccountAllow25To23: true})
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca8401000000300000000400000000"))
	if !ok {
		t.Fatal("live 0x30 should promote captured 0x30 burst")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x12})

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000051f00000000000000"))
	if !ok {
		t.Fatal("live 0x25 after promoted 0x30 should consume captured 0x23 burst")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05, 0x05})

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("captured 0x0f should remain reachable after the 0x23 burst")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
}

func TestCaptureReplaySelectedAccountTerminalAfterPromoted23PrependsMissedState(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":10,"payload_hex":"0000f1346a30ca8401000000300000000400000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":11,"payload_hex":"010000f1346a30ca84000000120000000800000003abcd1234","frame_ts":1.020,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca840100000023000000080000000300248df694270000","frame_ts":2.000,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":2.010,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":3.000,"frame_order":14,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca840000000500000006000000002580","frame_ts":3.020,"frame_order":15,"frame_offset":100}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca84010000002c0000000400000003","frame_ts":4.000,"frame_order":16,"frame_offset":120}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"010000f1346a30ca840000002a000000020b80","frame_ts":4.020,"frame_order":17,"frame_offset":140}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":18,"payload_hex":"010000f1346a30ca840000000100000004c0000000","frame_ts":4.030,"frame_order":18,"frame_offset":160}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllow25To23:  true,
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimal,
	})
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca8401000000300000000400000000"))
	if !ok {
		t.Fatal("live 0x30 should promote captured 0x30 burst")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x12})

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000051f00000000000000"))
	if !ok {
		t.Fatal("live 0x25 after promoted 0x30 should consume captured 0x23 burst")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e0000001400000000000000000000004b0000000000000000ca9e9751"))
	if !ok {
		t.Fatal("live terminal should receive missed preterminal state plus minimal terminal status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05, 0x2a, 0x01, 0x05})

	frames, ok = session.framesForClient(0x08, 43, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000051f00000000000000"))
	if !ok {
		t.Fatal("post-terminal 0x25 should be handled as deferred")
	}
	if len(frames) != 0 {
		t.Fatalf("post-terminal 0x25 returned %d frames, want deferred/no response", len(frames))
	}
}

func TestCaptureReplaySelectedAccountNoPeerKeepsTerminalTailBurst(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":60,"payload_hex":"0000f1346a30ca8401000000250000051f00000000000000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":61,"payload_hex":"0000f1346a30ca84010000000e0000001400000000000000000000001400248d7586d4000003cfbb27","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":81,"payload_hex":"010000f1346a30ca84000000050000002f00f000","frame_ts":1.020,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":82,"payload_hex":"010000f1346a30ca840000000b0000069c800000","frame_ts":1.021,"frame_order":13,"frame_offset":60}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000051f00000000000000"))
	if !ok {
		t.Fatal("account data request should match")
	}
	if len(frames) != 0 {
		t.Fatalf("account data request returned %d frames, want deferred", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000001500000008000000000000000080000004"))
	if !ok {
		t.Fatal("intervening no-peer selected-account request should be handled as deferred")
	}
	if len(frames) != 0 {
		t.Fatalf("intervening no-peer request returned %d frames, want deferred", len(frames))
	}
	if session.eventIndex != 1 {
		t.Fatalf("intervening no-peer request consumed terminal burst: eventIndex=%d, want 1", session.eventIndex)
	}

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e0000001400000000000000000000000e0000000000000000ca9e9751"))
	if !ok {
		t.Fatal("terminal selected-account request should match dynamic-tail capture")
	}
	assertCapturedContexts(t, frames, []uint32{81, 82})
}

func TestCaptureReplaySelectedAccountTerminalDropsSkippedSelectedAccountBursts(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000000300000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":0,"payload_hex":"010000f1346a30ca84000000040000000400000000","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":4,"payload_hex":"0000f1346a30ca8401000000150000000f00000000ee01400811c9dc57fffffff5200900","frame_ts":2.000,"frame_order":20,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":5,"payload_hex":"010000f1346a30ca840000000b0000000400000000","frame_ts":2.010,"frame_order":21,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":6,"payload_hex":"0000f1346a30ca84010000000e0000001400000000000000000000001400248d7586d4000003cfbb27","frame_ts":3.000,"frame_order":30,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":81,"payload_hex":"010000f1346a30ca84000000050000002f00f000","frame_ts":3.010,"frame_order":31,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":82,"payload_hex":"010000f1346a30ca84000000170000000400000000","frame_ts":3.011,"frame_order":32,"frame_offset":120}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000000300000008000000000000000080000003"))
	if !ok {
		t.Fatal("initial selected-account request should match")
	}
	assertCapturedContexts(t, frames, []uint32{0})

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e0000001400000000000000000000000e0000000000000000ca9e9751"))
	if !ok {
		t.Fatal("terminal selected-account request should match dynamic-tail capture")
	}
	assertCapturedContexts(t, frames, []uint32{1, 2})
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05, 0x17})

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("post-terminal selected-account 0x0f request should receive a synthetic status")
	}
	assertCapturedContexts(t, frames, []uint32{3})
	if kind, ok := capturedSelectedAccountResponseKind(frames[0].payload); !ok || kind != 0x05 {
		t.Fatalf("post-terminal response kind = %#x ok=%v, want synthetic 0x05", kind, ok)
	}
	if len(frames[0].payload) != 23 {
		t.Fatalf("post-terminal response len = %d, want minimal status", len(frames[0].payload))
	}

	frames, ok = session.framesForClient(0x08, 43, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000f00000000ee01400811c9dc57fffffff5200900"))
	if !ok {
		t.Fatal("post-terminal selected-account 0x15 request should be handled")
	}
	if len(frames) != 0 {
		t.Fatalf("post-terminal 0x15 returned %d frames, want deferred/no response", len(frames))
	}
}

func TestCaptureReplaySelectedAccountContinuityPost15Status(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000000300000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":0,"payload_hex":"010000f1346a30ca84000000040000000400000000","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":61,"payload_hex":"0000f1346a30ca84010000000e0000001400000000000000000000001400248d7586d4000003cfbb27","frame_ts":2.000,"frame_order":20,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":81,"payload_hex":"010000f1346a30ca84000000050000002f00f000000000000000600400000000000000000000000000000000000000000000000000000000000000000001f600","frame_ts":2.010,"frame_order":21,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":82,"payload_hex":"010000f1346a30ca840000000b0000069c800000","frame_ts":2.011,"frame_order":22,"frame_offset":80}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeContinuityPost15Status,
	})
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000000300000008000000000000000080000003"))
	if !ok {
		t.Fatal("initial selected-account request should match")
	}
	assertCapturedContexts(t, frames, []uint32{0})

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e000000140000000000000000000000060000000000000000ca9e9751"))
	if !ok {
		t.Fatal("terminal selected-account request should match dynamic-tail capture")
	}
	assertCapturedContexts(t, frames, []uint32{1, 2})
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05, 0x0b})

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000f00000000ee01400811c9dc57fffffff5200900"))
	if !ok {
		t.Fatal("post-terminal selected-account 0x15 request should receive a synthetic status")
	}
	assertCapturedContexts(t, frames, []uint32{3})
	if kind, ok := capturedSelectedAccountResponseKind(frames[0].payload); !ok || kind != 0x05 {
		t.Fatalf("post-terminal 0x15 response kind = %#x ok=%v, want 0x05", kind, ok)
	}
	if len(frames[0].payload) != 23 {
		t.Fatalf("post-terminal 0x15 response len = %d, want minimal status", len(frames[0].payload))
	}

	session.selectedAccountPromoted23After30 = true
	frames, ok = session.framesForClient(0x08, 43, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000"))
	if !ok {
		t.Fatal("post-terminal selected-account 0x25 request should be accepted")
	}
	if len(frames) != 0 {
		t.Fatalf("continuity-post15 0x25 returned %d frames, want deferred/no response", len(frames))
	}
}

func TestCaptureReplaySelectedAccountContinuityPost1525Status(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000000300000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":0,"payload_hex":"010000f1346a30ca84000000040000000400000000","frame_ts":1.010,"frame_order":11,"frame_offset":20}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeContinuityPost1525Status,
	})
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000000300000008000000000000000080000003"))
	if !ok {
		t.Fatal("initial selected-account request should match")
	}
	assertCapturedContexts(t, frames, []uint32{0})

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e000000140000000000000000000000060000000000000000ca9e9751"))
	if !ok {
		t.Fatal("continuity-post15-25 terminal mismatch should use the terminal fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000f00000000ee01400811c9dc57fffffff5200900"))
	if !ok {
		t.Fatal("post-terminal selected-account 0x15 request should receive a synthetic status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	session.selectedAccountPromoted23After30 = true
	frames, ok = session.framesForClient(0x08, 43, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000"))
	if !ok {
		t.Fatal("post-terminal selected-account 0x25 request should receive a synthetic status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != 23 {
		t.Fatalf("post-terminal 0x25 response len = %d, want minimal status", len(frames[0].payload))
	}
}

func TestCaptureReplaySelectedAccountContinuityPost15StatusUsesTerminalFallback(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000000300000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":0,"payload_hex":"010000f1346a30ca84000000040000000400000000","frame_ts":1.010,"frame_order":11,"frame_offset":20}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeContinuityPost15Status,
	})
	if frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000000300000008000000000000000080000003")); !ok || len(frames) != 1 {
		t.Fatalf("initial selected-account match ok=%v frames=%d, want one response", ok, len(frames))
	}

	frames, ok := session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e000000140000000000000000000000060000000000000000ca9e9751"))
	if !ok {
		t.Fatal("continuity-post15 terminal mismatch should use the terminal fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != 23 {
		t.Fatalf("terminal fallback response len = %d, want minimal status", len(frames[0].payload))
	}

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000f00000000ee01400811c9dc57fffffff5200900"))
	if !ok {
		t.Fatal("post-terminal 0x15 should receive a synthetic status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
}

func TestCaptureReplaySelectedAccountContinuityPost15State(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeContinuityPost15State,
	})
	session.selectedAccountTerminalSeen = true
	session.selectedAccountPromoted23After30 = true

	frames, ok := session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000f00000000ee01400811c9dc57fffffff5200900"))
	if !ok {
		t.Fatal("post-terminal selected-account 0x15 should receive a generated state row")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
	if frames[0].context != 0 {
		t.Fatalf("generated state context = %d, want first selected-account context 0", frames[0].context)
	}
	if got, want := hex.EncodeToString(frames[0].payload), "010000f1346a30ca840000000b0000001f800000270000000080ee01400811c9dc57fffffff520090000000000000000"; got != want {
		t.Fatalf("generated post-terminal state row = %s, want %s", got, want)
	}
}

func TestCaptureReplaySelectedAccountMinimalPost15State(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
`)

	if selectedAccountTerminalModeUsesContinuity(selectedAccountTerminalModeMinimalPost15State) {
		t.Fatal("minimal-post15-state should preserve the non-continuity pre-terminal path")
	}
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPost15State,
	})
	session.selectedAccountTerminalSeen = true
	session.selectedAccountPromoted23After30 = true

	frames, ok := session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000f00000000ee01400811c9dc57fffffff5200900"))
	if !ok {
		t.Fatal("minimal post-terminal selected-account 0x15 should receive a generated state row")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
	if frames[0].context != 0 {
		t.Fatalf("generated state context = %d, want first selected-account context 0", frames[0].context)
	}
	if got, want := hex.EncodeToString(frames[0].payload), "010000f1346a30ca840000000b0000001f800000270000000080ee01400811c9dc57fffffff520090000000000000000"; got != want {
		t.Fatalf("generated minimal post-terminal state row = %s, want %s", got, want)
	}
}

func TestCaptureReplaySelectedAccountMinimalPollPost15State(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
`)

	if selectedAccountTerminalModeUsesContinuity(selectedAccountTerminalModeMinimalPollPost15State) {
		t.Fatal("minimal-poll-post15-state should preserve the non-continuity path")
	}
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost2FPoll: true,
		SelectedAccountTerminalMode:    selectedAccountTerminalModeMinimalPollPost15State,
	})
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("pre-terminal selected-account 0x0f should receive a synthetic status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != 23 {
		t.Fatalf("pre-terminal 0x0f response len = %d, want minimal status", len(frames[0].payload))
	}

	session.selectedAccountTerminalSeen = true
	session.selectedAccountPromoted23After30 = true
	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000f00000000ee01400811c9dc57fffffff5200900"))
	if !ok {
		t.Fatal("post-terminal selected-account 0x15 should receive a generated state row")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
}

func TestCaptureReplaySelectedAccountFallbackAllows2F(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":10,"payload_hex":"0000f1346a30ca840100000015000000020000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":11,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca84010000002f000000240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780","frame_ts":1.020,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":1.030,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":14,"payload_hex":"010000f1346a30ca840000000b0000000401020304","frame_ts":1.031,"frame_order":14,"frame_offset":80}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost2FPoll: true,
		SelectedAccountTerminalMode:    selectedAccountTerminalModeMinimalPollPost15State,
	})
	frames, ok := session.framesForClient(0x08, 99, mustDecodeHexForTest(t, "0000f1346a30ca84010000002f000001240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780"))
	if !ok {
		t.Fatal("selected-account 0x2f request should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05, 0x0b})
}

func TestCaptureReplaySelectedAccountPollUsesCaptureAfter2F(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca84010000002f000000240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780","frame_ts":1.020,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":1.030,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca8400000005000000080000000011223344","frame_ts":1.050,"frame_order":15,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca840000000b0000000401020304","frame_ts":1.051,"frame_order":16,"frame_offset":120}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost2FPoll: true,
		SelectedAccountTerminalMode:    selectedAccountTerminalModeMinimalPollPost15State,
	})
	frames, ok := session.framesForClient(0x08, 98, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("pre-0x2f selected-account 0x0f should receive a synthetic status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != 23 {
		t.Fatalf("pre-0x2f 0x0f response len = %d, want minimal status", len(frames[0].payload))
	}

	frames, ok = session.framesForClient(0x08, 99, mustDecodeHexForTest(t, "0000f1346a30ca84010000002f000001240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780"))
	if !ok {
		t.Fatal("selected-account 0x2f request should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("post-0x2f selected-account 0x0f should receive captured frames")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05, 0x0b})
	if len(frames[0].payload) == 23 {
		t.Fatal("post-0x2f 0x0f response used the minimal status instead of captured frames")
	}
}

func TestCaptureReplaySelectedAccountPollUsesCaptureAfter25Promotion(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca84000000050000000455667788","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})
	frames, ok := session.framesForClient(0x08, 98, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("pre-0x25 selected-account 0x0f should receive a synthetic status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != 23 {
		t.Fatalf("pre-0x25 0x0f response len = %d, want minimal status", len(frames[0].payload))
	}

	frames, ok = session.framesForClient(0x08, 99, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000"))
	if !ok {
		t.Fatal("selected-account 0x25 request should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("post-0x25 selected-account 0x0f should receive captured frames")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca84000000050000000455667788" {
		t.Fatalf("post-0x25 0x0f response = %s, want captured continuation", got)
	}
}

func TestCaptureReplaySelectedAccountPollUsesMinimalStatusAfter25CaptureExhausted(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca84000000050000000455667788","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})
	frames, ok := session.framesForClient(0x08, 99, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000"))
	if !ok {
		t.Fatal("selected-account 0x25 request should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("first post-0x25 selected-account 0x0f should receive captured frames")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) == 23 {
		t.Fatal("first post-0x25 0x0f response used minimal status instead of captured frames")
	}

	frames, ok = session.framesForClient(0x08, 101, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("exhausted post-0x25 selected-account 0x0f should still be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != 23 {
		t.Fatalf("exhausted post-0x25 0x0f response len = %d, want minimal status", len(frames[0].payload))
	}
}

func TestCaptureReplaySelectedAccountUnmatched25UsesMinimalStatusAfterPromotion(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})
	frames, ok := session.framesForClient(0x08, 99, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000"))
	if !ok {
		t.Fatal("first selected-account 0x25 request should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) == 23 {
		t.Fatal("first 0x25 response used minimal status instead of captured frames")
	}

	frames, ok = session.framesForClient(0x08, 100, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000004"))
	if !ok {
		t.Fatal("unmatched post-promotion selected-account 0x25 should receive a synthetic status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != 23 {
		t.Fatalf("unmatched post-promotion 0x25 response len = %d, want minimal status", len(frames[0].payload))
	}
}

func TestCaptureReplaySelectedAccountPollDrainsContinuationBurstsAfter2F(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca84010000002f000000240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000150000000d00000003a803a2c815ff00000000d01000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca840000000b0000000480000015","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca84010000002d00000005000000038000000080","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"010000f1346a30ca8400000005000000040000002d","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":18,"payload_hex":"0000f1346a30ca840100000023000000080000000300248df694270000","frame_ts":1.080,"frame_order":18,"frame_offset":160}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":19,"payload_hex":"010000f1346a30ca84000000050000000400000023","frame_ts":1.090,"frame_order":19,"frame_offset":180}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":20,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.100,"frame_order":20,"frame_offset":200}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":21,"payload_hex":"010000f1346a30ca8400000005000000040000000f","frame_ts":1.110,"frame_order":21,"frame_offset":220}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost2FPoll: true,
		SelectedAccountTerminalMode:    selectedAccountTerminalModeMinimalPollPost15State,
	})
	frames, ok := session.framesForClient(0x08, 99, mustDecodeHexForTest(t, "0000f1346a30ca84010000002f000001240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780"))
	if !ok {
		t.Fatal("selected-account 0x2f request should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	for _, want := range [][]uint32{{0x0b}, {0x05}, {0x05}, {0x05}} {
		frames, ok = session.framesForClient(0x08, 100, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
		if !ok {
			t.Fatalf("post-0x2f selected-account 0x0f should drain captured continuation burst %v", want)
		}
		assertCapturedSelectedAccountKinds(t, frames, want)
	}
}

func TestCaptureReplaySelectedAccountPost2FPollDoesNotConsumeCaptured15Or2DByDefault(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca84010000002f000000240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000150000000d00000003a803a2c815ff00000000d01000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca840000000b0000000480000015","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca84010000002d00000005000000038000000080","frame_ts":1.060,"frame_order":120,"frame_offset":120}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"010000f1346a30ca8400000005000000040000002d","frame_ts":1.070,"frame_order":140,"frame_offset":140}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})
	frames, ok := session.framesForClient(0x08, 99, mustDecodeHexForTest(t, "0000f1346a30ca84010000002f000001240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780"))
	if !ok {
		t.Fatal("selected-account 0x2f request should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("post-0x2f poll at captured 0x15 boundary should receive a synthetic status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != 23 {
		t.Fatalf("post-0x2f poll consumed captured 0x15 response len %d, want minimal status", len(frames[0].payload))
	}

	frames, ok = session.framesForClient(0x08, 101, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000d00000003a803a2c815ff00000000d01000"))
	if !ok {
		t.Fatal("captured 0x15 burst should remain available for a live 0x15 request")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000b0000000480000015" {
		t.Fatalf("live 0x15 response = %s, want captured 0x15 burst", got)
	}

	frames, ok = session.framesForClient(0x08, 102, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("post-0x2f poll at captured 0x2d boundary should receive a synthetic status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != 23 {
		t.Fatalf("post-0x2f poll consumed captured 0x2d response len %d, want minimal status", len(frames[0].payload))
	}
}

func TestCaptureReplaySelectedAccountPost2FPollDoesNotConsumeCaptured23(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca84010000002f000000240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca840100000023000000080000000300248df694270000","frame_ts":1.040,"frame_order":80,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca84000000050000000400000023","frame_ts":1.050,"frame_order":100,"frame_offset":100}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})
	frames, ok := session.framesForClient(0x08, 99, mustDecodeHexForTest(t, "0000f1346a30ca84010000002f000001240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780"))
	if !ok {
		t.Fatal("selected-account 0x2f request should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("live 0x0f poll at captured 0x23 boundary should still receive a synthetic status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != 23 {
		t.Fatalf("live 0x0f consumed captured 0x23 response payload len %d, want minimal status", len(frames[0].payload))
	}

	frames, ok = session.framesForClient(0x08, 101, mustDecodeHexForTest(t, "0000f1346a30ca840100000023000000080000000300248df694270000"))
	if !ok {
		t.Fatal("captured 0x23 burst should remain available for a live 0x23 request")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca84000000050000000400000023" {
		t.Fatalf("live 0x23 response = %s, want captured 0x23 burst", got)
	}
}

func TestCaptureReplaySelectedAccount25CanConsumeCaptured23After2F(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca84010000002f000000240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca840100000023000000080000000300248df694270000","frame_ts":1.040,"frame_order":80,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca84000000050000000400000023","frame_ts":1.050,"frame_order":100,"frame_offset":100}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.060,"frame_order":120,"frame_offset":120}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"010000f1346a30ca8400000005000000040000000f","frame_ts":1.070,"frame_order":140,"frame_offset":140}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllow25To23:  true,
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})
	frames, ok := session.framesForClient(0x08, 99, mustDecodeHexForTest(t, "0000f1346a30ca84010000002f000001240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780"))
	if !ok {
		t.Fatal("selected-account 0x2f request should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000051f00000003c04017a8200001fce0007dac"))
	if !ok {
		t.Fatal("live 0x25 after promoted 0x2f should consume captured 0x23 burst")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca84000000050000000400000023" {
		t.Fatalf("live 0x25 response = %s, want captured 0x23 burst", got)
	}

	frames, ok = session.framesForClient(0x08, 101, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("poll after captured 0x23 should drain following captured 0x0f")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca8400000005000000040000000f" {
		t.Fatalf("post-0x23 poll payload = %s, want captured 0x0f response", got)
	}
}

func TestCaptureReplaySelectedAccountPost2FPollDoesNotConsumeCaptured25(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca84010000002f000000240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca840000000b00000004aabbccdd","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca8401000000250000051f00000003c04017a8200001fce0007dac","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":18,"payload_hex":"0000f1346a30ca84010000002d00000005000000038000000080","frame_ts":1.080,"frame_order":18,"frame_offset":160}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":19,"payload_hex":"010000f1346a30ca8400000005000000040000002d","frame_ts":1.090,"frame_order":19,"frame_offset":180}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})
	frames, ok := session.framesForClient(0x08, 99, mustDecodeHexForTest(t, "0000f1346a30ca84010000002f000001240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780"))
	if !ok {
		t.Fatal("selected-account 0x2f request should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("first post-0x2f selected-account poll should consume captured poll")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})

	frames, ok = session.framesForClient(0x08, 101, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("poll at captured 0x25 boundary should receive a synthetic status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != 23 {
		t.Fatalf("poll at captured 0x25 boundary consumed captured 0x25 response len %d, want minimal status", len(frames[0].payload))
	}

	frames, ok = session.framesForClient(0x08, 102, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000051f00000003c04017a8200001fce0007dac"))
	if !ok {
		t.Fatal("captured 0x25 burst should remain available for a live 0x25 request")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca84000000050000000411223344" {
		t.Fatalf("live 0x25 response = %s, want captured 0x25 response", got)
	}

	frames, ok = session.framesForClient(0x08, 103, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("poll after captured 0x25 at captured 0x2d boundary should receive a synthetic status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != 23 {
		t.Fatalf("poll after captured 0x25 consumed captured 0x2d response len %d, want minimal status", len(frames[0].payload))
	}
}

func TestCaptureReplaySelectedAccountPollUsesMinimalStatusAfter2FCaptureExhausted(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca84010000002f000000240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780","frame_ts":1.020,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":1.030,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca8400000005000000080000000011223344","frame_ts":1.050,"frame_order":15,"frame_offset":100}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})
	frames, ok := session.framesForClient(0x08, 99, mustDecodeHexForTest(t, "0000f1346a30ca84010000002f000001240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780"))
	if !ok {
		t.Fatal("selected-account 0x2f request should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("first post-0x2f selected-account 0x0f should receive captured frames")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) == 23 {
		t.Fatal("first post-0x2f 0x0f response used minimal status instead of captured frames")
	}

	frames, ok = session.framesForClient(0x08, 101, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("exhausted post-0x2f selected-account 0x0f should still be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != 23 {
		t.Fatalf("exhausted post-0x2f 0x0f response len = %d, want minimal status", len(frames[0].payload))
	}
}

func TestCaptureReplaySelectedAccountSecond2FUsesMinimalStatusAfterCaptureExhausted(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca84010000002f000000240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca8400000005000000080000000011223344","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})
	frames, ok := session.framesForClient(0x08, 99, mustDecodeHexForTest(t, "0000f1346a30ca84010000002f000001240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780"))
	if !ok {
		t.Fatal("initial selected-account 0x2f request should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("post-0x2f selected-account 0x0f should receive captured frames")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 101, mustDecodeHexForTest(t, "0000f1346a30ca84010000002f000001240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780"))
	if !ok {
		t.Fatal("second selected-account 0x2f should receive a synthetic status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != 23 {
		t.Fatalf("second selected-account 0x2f response len = %d, want minimal status", len(frames[0].payload))
	}
}

func TestCaptureReplaySelectedAccountPollDefersAfter2FCaptureExhaustedInCaptureMode(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca84010000002f000000240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780","frame_ts":1.020,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":1.030,"frame_order":13,"frame_offset":60}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeCapture,
	})
	frames, ok := session.framesForClient(0x08, 99, mustDecodeHexForTest(t, "0000f1346a30ca84010000002f000001240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780"))
	if !ok {
		t.Fatal("selected-account 0x2f request should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("exhausted post-0x2f selected-account 0x0f should be accepted as deferred")
	}
	if len(frames) != 0 {
		t.Fatalf("capture-mode exhausted post-0x2f poll returned %d frames, want deferred/no response", len(frames))
	}
}

func TestCaptureReplaySelectedAccount2FSkipsEmptyCapturedMatch(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca84010000002f000000240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780","frame_ts":1.020,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":13,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.030,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":14,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":1.040,"frame_order":14,"frame_offset":80}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca84010000002f000000240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780","frame_ts":1.050,"frame_order":15,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca8400000005000000080000000011223344","frame_ts":1.060,"frame_order":16,"frame_offset":120}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"010000f1346a30ca840000000b0000000401020304","frame_ts":1.061,"frame_order":17,"frame_offset":140}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})
	frames, ok := session.framesForClient(0x08, 99, mustDecodeHexForTest(t, "0000f1346a30ca84010000002f000001240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780"))
	if !ok {
		t.Fatal("selected-account 0x2f request should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05, 0x0b})
	if len(frames[0].payload) == 23 {
		t.Fatal("selected-account 0x2f used stale minimal status instead of the later captured burst")
	}
}

func TestCaptureReplaySelectedAccountTerminalMismatchCanDrop0BFrames(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":60,"payload_hex":"0000f1346a30ca8401000000250000051f00000000000000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":61,"payload_hex":"0000f1346a30ca84010000000e0000001400000000000000000000001400248d7586d4000003cfbb27","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":81,"payload_hex":"010000f1346a30ca84000000050000002f00f000","frame_ts":1.020,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":82,"payload_hex":"010000f1346a30ca840000000b0000069c800000","frame_ts":1.021,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":83,"payload_hex":"010000f1346a30ca840000001700000602030000","frame_ts":1.022,"frame_order":14,"frame_offset":80}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeDrop0B,
	})
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000051f00000000000000"))
	if !ok {
		t.Fatal("account data request should match")
	}
	if len(frames) != 0 {
		t.Fatalf("account data request returned %d frames, want deferred", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e0000001400000000000000000000000e0000000000000000ca9e9751"))
	if !ok {
		t.Fatal("terminal selected-account request should match dynamic-tail capture")
	}
	assertCapturedContexts(t, frames, []uint32{81, 82})
	if len(frames) != 2 {
		t.Fatalf("filtered terminal frames = %d, want 2", len(frames))
	}
	if kind, ok := capturedSelectedAccountResponseKind(frames[1].payload); !ok || kind != 0x17 {
		t.Fatalf("second filtered frame kind = %#x ok=%v, want 0x17", kind, ok)
	}
}

func TestCaptureReplaySelectedAccountTerminalMismatchCanUseMinimal05Frame(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":58,"payload_hex":"0000f1346a30ca8401000000240000000400000006000000","frame_ts":0.900,"frame_order":8,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":80,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":0.910,"frame_order":9,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":60,"payload_hex":"0000f1346a30ca8401000000250000051f00000000000000","frame_ts":1.000,"frame_order":10,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":61,"payload_hex":"0000f1346a30ca84010000000e0000001400000000000000000000001400248d7586d4000003cfbb27","frame_ts":1.010,"frame_order":11,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":81,"payload_hex":"010000f1346a30ca84000000050000002f00f000000000000000600400000000000000000000000000000000000000000000000000000000000000000001f600","frame_ts":1.020,"frame_order":12,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":82,"payload_hex":"010000f1346a30ca840000000b0000069c800000","frame_ts":1.021,"frame_order":13,"frame_offset":100}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimal,
	})
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca8401000000240000000400000006000000"))
	if !ok {
		t.Fatal("initial selected-account request should match")
	}
	assertCapturedIDs(t, frames, []uint16{0x09})

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000051f00000000000000"))
	if !ok {
		t.Fatal("account data request should match")
	}
	if len(frames) != 0 {
		t.Fatalf("account data request returned %d frames, want deferred", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e000000140000000000000000000000060000000000000000ca9e9751"))
	if !ok {
		t.Fatal("terminal selected-account mismatch should be handled by minimal mode")
	}
	if len(frames) != 1 {
		t.Fatalf("minimal terminal response returned %d frames, want 1", len(frames))
	}
	if kind, ok := capturedSelectedAccountResponseKind(frames[0].payload); !ok || kind != 0x05 {
		t.Fatalf("minimal terminal response kind = %#x ok=%v, want 0x05", kind, ok)
	}
	if len(frames[0].payload) != 23 {
		t.Fatalf("minimal terminal response len = %d, want 23", len(frames[0].payload))
	}
}

func TestCaptureReplaySelectedAccountTerminalMismatchCanUseTerminalStatusTail(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":60,"payload_hex":"0000f1346a30ca8401000000250000051f00000000000000","frame_ts":1.000,"frame_order":10,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":61,"payload_hex":"0000f1346a30ca84010000000e0000001400000000000000000000001400248d7586d4000003cfbb27","frame_ts":1.010,"frame_order":11,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":81,"payload_hex":"010000f1346a30ca84000000050000002f00f000000000000000600400000000000000000000000000000000000000000000000000000000000000000001f600","frame_ts":1.020,"frame_order":12,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":82,"payload_hex":"010000f1346a30ca840000000b0000069c800000","frame_ts":1.021,"frame_order":13,"frame_offset":100}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeStatus,
	})
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca11010000000e000000140000000000000000000000060000000000000000ca9e9751"))
	if !ok {
		t.Fatal("terminal selected-account mismatch should be handled by terminal-status mode")
	}
	if len(frames) != 1 {
		t.Fatalf("terminal-status response returned %d frames, want 1", len(frames))
	}
	if kind, ok := capturedSelectedAccountResponseKind(frames[0].payload); !ok || kind != 0x05 {
		t.Fatalf("terminal-status response kind = %#x ok=%v, want 0x05", kind, ok)
	}
	if len(frames[0].payload) != 23 {
		t.Fatalf("terminal-status response len = %d, want 23", len(frames[0].payload))
	}
	if got := hex.EncodeToString(frames[0].payload[1:9]); got != "0000f1346a30ca11" {
		t.Fatalf("terminal-status token = %s, want live token", got)
	}
	if got := hex.EncodeToString(frames[0].payload[17:]); got != "00000001f600" {
		t.Fatalf("terminal-status body = %s, want captured terminal status tail", got)
	}
}

func TestCaptureReplaySelectedAccountTerminalMismatchFindsLaterTerminal(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000000300000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":0,"payload_hex":"010000f1346a30ca84000000040000018ed6f490","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":21,"payload_hex":"0000f1346a30ca84010000002400000004000000030000001a","frame_ts":2.000,"frame_order":20,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":22,"payload_hex":"0000f1346a30ca84010000001100000008000000000000000080000003","frame_ts":2.001,"frame_order":21,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":30,"payload_hex":"010000f1346a30ca8400000005000005d200f000","frame_ts":2.010,"frame_order":22,"frame_offset":80}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":60,"payload_hex":"0000f1346a30ca8401000000250000051f00000000000000","frame_ts":3.000,"frame_order":30,"frame_offset":100}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":61,"payload_hex":"0000f1346a30ca84010000000e0000001400000000000000000000001400248d7586d4000003cfbb27","frame_ts":3.010,"frame_order":31,"frame_offset":120}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":81,"payload_hex":"010000f1346a30ca84000000050000002f00f000000000000000600400000000000000000000000000000000000000000000000000000000000000000001f600","frame_ts":3.020,"frame_order":32,"frame_offset":140}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":82,"payload_hex":"010000f1346a30ca840000000b0000069c800000","frame_ts":3.021,"frame_order":33,"frame_offset":160}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimal,
	})
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000000300000008000000000000000080000003"))
	if !ok {
		t.Fatal("initial selected-account request should match")
	}
	assertCapturedContexts(t, frames, []uint32{0})

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e000000140000000000000000000000060000000000000000ca9e9751"))
	if !ok {
		t.Fatal("terminal selected-account mismatch should find later captured terminal")
	}
	if len(frames) != 1 {
		t.Fatalf("minimal terminal fallback returned %d frames, want 1", len(frames))
	}
	if kind, ok := capturedSelectedAccountResponseKind(frames[0].payload); !ok || kind != 0x05 {
		t.Fatalf("minimal terminal fallback kind = %#x ok=%v, want 0x05", kind, ok)
	}
	if frames[0].context != 1 {
		t.Fatalf("minimal terminal fallback context = %d, want 1", frames[0].context)
	}
}

func TestCaptureReplaySelectedAccount25DefersSkippedPreTerminalBurst(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000000300000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":0,"payload_hex":"010000f1346a30ca84000000040000018ed6f490","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":57,"payload_hex":"0000f1346a30ca84010000001200000008000000000000000080000004","frame_ts":2.000,"frame_order":20,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":78,"payload_hex":"010000f1346a30ca840000000500000026000000","frame_ts":2.010,"frame_order":21,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":79,"payload_hex":"010000f1346a30ca840000000500000063000000","frame_ts":2.011,"frame_order":22,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":80,"payload_hex":"010000f1346a30ca84000000050000003b000000","frame_ts":2.012,"frame_order":23,"frame_offset":100}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":58,"payload_hex":"0000f1346a30ca8401000000150000000d00000003a83302393b8b00000030c4","frame_ts":2.020,"frame_order":24,"frame_offset":120}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":59,"payload_hex":"0000f1346a30ca8401000000200000060100000000","frame_ts":2.021,"frame_order":25,"frame_offset":140}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":60,"payload_hex":"0000f1346a30ca8401000000250000051f00000000000000","frame_ts":2.022,"frame_order":26,"frame_offset":160}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":61,"payload_hex":"0000f1346a30ca84010000000e0000001400000000000000000000001400248d7586d4000003cfbb27","frame_ts":2.030,"frame_order":27,"frame_offset":180}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":81,"payload_hex":"010000f1346a30ca84000000050000002f00f000","frame_ts":2.040,"frame_order":28,"frame_offset":200}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":82,"payload_hex":"010000f1346a30ca840000000b0000069c800000","frame_ts":2.041,"frame_order":29,"frame_offset":220}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000000300000008000000000000000080000003"))
	if !ok {
		t.Fatal("initial selected-account request should match")
	}
	assertCapturedContexts(t, frames, []uint32{0})

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000051f00000000000000"))
	if !ok {
		t.Fatal("early selected-account 0x25 request should align to the future captured 0x25")
	}
	if len(frames) != 0 {
		t.Fatalf("early selected-account 0x25 returned %d frames, want deferred", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e000000140000000000000000000000080000000000000000ca9e9751"))
	if !ok {
		t.Fatal("terminal selected-account request should still match captured terminal")
	}
	assertCapturedContexts(t, frames, []uint32{1, 2, 3, 4, 5})
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05, 0x05, 0x05, 0x05, 0x0b})
}

func TestCaptureReplaySelectedAccount25ContinuityReturnsSkippedBurstImmediately(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000000300000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":0,"payload_hex":"010000f1346a30ca84000000040000018ed6f490","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":57,"payload_hex":"0000f1346a30ca84010000001200000008000000000000000080000004","frame_ts":2.000,"frame_order":20,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":78,"payload_hex":"010000f1346a30ca840000000500000026000000","frame_ts":2.010,"frame_order":21,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":79,"payload_hex":"010000f1346a30ca840000000500000063000000","frame_ts":2.011,"frame_order":22,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":80,"payload_hex":"010000f1346a30ca84000000050000003b000000","frame_ts":2.012,"frame_order":23,"frame_offset":100}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":58,"payload_hex":"0000f1346a30ca8401000000150000000d00000003a83302393b8b00000030c4","frame_ts":2.020,"frame_order":24,"frame_offset":120}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":59,"payload_hex":"0000f1346a30ca8401000000200000060100000000","frame_ts":2.021,"frame_order":25,"frame_offset":140}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":60,"payload_hex":"0000f1346a30ca8401000000250000051f00000000000000","frame_ts":2.022,"frame_order":26,"frame_offset":160}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":61,"payload_hex":"0000f1346a30ca84010000000e0000001400000000000000000000001400248d7586d4000003cfbb27","frame_ts":2.030,"frame_order":27,"frame_offset":180}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":81,"payload_hex":"010000f1346a30ca84000000050000002f00f000","frame_ts":2.040,"frame_order":28,"frame_offset":200}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":82,"payload_hex":"010000f1346a30ca840000000b0000069c800000","frame_ts":2.041,"frame_order":29,"frame_offset":220}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeContinuity,
	})
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000000300000008000000000000000080000003"))
	if !ok {
		t.Fatal("initial selected-account request should match")
	}
	assertCapturedContexts(t, frames, []uint32{0})

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000051f00000000000000"))
	if !ok {
		t.Fatal("early selected-account 0x25 request should align to the future captured 0x25")
	}
	assertCapturedContexts(t, frames, []uint32{1, 2, 3})
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05, 0x05, 0x05})

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e000000140000000000000000000000080000000000000000ca9e9751"))
	if !ok {
		t.Fatal("terminal selected-account request should still match captured terminal")
	}
	assertCapturedContexts(t, frames, []uint32{4, 5})
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05, 0x0b})
}

func TestCaptureReplaySelectedAccountTerminalFirstUsesTerminalPrototypeAfterDrift(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000000300000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":0,"payload_hex":"010000f1346a30ca84000000040000018ed6f490","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":60,"payload_hex":"0000f1346a30ca8401000000250000051f00000000000000","frame_ts":2.000,"frame_order":20,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":61,"payload_hex":"0000f1346a30ca84010000000e0000001400000000000000000000001400248d7586d4000003cfbb27","frame_ts":2.010,"frame_order":21,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":81,"payload_hex":"010000f1346a30ca84000000050000002f00f000000000000000600400000000000000000000000000000000000000000000000000000000000000000001f600","frame_ts":2.020,"frame_order":22,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":82,"payload_hex":"010000f1346a30ca840000000b0000069c800000","frame_ts":2.021,"frame_order":23,"frame_offset":100}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":90,"payload_hex":"0000f1346a30ca8401000000250000051f00000000000001","frame_ts":3.000,"frame_order":30,"frame_offset":120}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":91,"payload_hex":"010000f1346a30ca840000000b000006aa800000","frame_ts":3.010,"frame_order":31,"frame_offset":140}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeFirst,
	})
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000000300000008000000000000000080000003"))
	if !ok {
		t.Fatal("initial selected-account request should match")
	}
	assertCapturedContexts(t, frames, []uint32{0})
	session.eventIndex = len(session.conn.events)
	session.syncServerIndexToEventIndex(session.eventIndex)

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e000000140000000000000000000000040000000000000000ca9e9751"))
	if !ok {
		t.Fatal("terminal selected-account should use the captured terminal prototype after drift")
	}
	if len(frames) != 1 {
		t.Fatalf("terminal first-mode response returned %d frames, want 1", len(frames))
	}
	if kind, ok := capturedSelectedAccountResponseKind(frames[0].payload); !ok || kind != 0x05 {
		t.Fatalf("terminal first-mode response kind = %#x ok=%v, want 0x05", kind, ok)
	}
	if len(frames[0].payload) == 23 {
		t.Fatal("terminal first-mode response used minimal synthetic frame, want captured terminal prototype")
	}
	if frames[0].context != 1 {
		t.Fatalf("terminal first-mode context = %d, want 1", frames[0].context)
	}
}

func TestCaptureReplaySelectedAccountNoPeerTerminalPromotesCollapsedCapturedBurst(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000000300000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":0,"payload_hex":"010000f1346a30ca84000000040000018ed6f490","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca84010000002400000004000000030000001a","frame_ts":2.000,"frame_order":20,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca8401000000130000000400000003800000fb","frame_ts":2.001,"frame_order":21,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca8401000000150000000d00000003a83302393b8b00000030c4","frame_ts":2.002,"frame_order":22,"frame_offset":80}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":18,"payload_hex":"0000f1346a30ca8401000000250000051f00000000000000","frame_ts":2.003,"frame_order":23,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":24,"payload_hex":"010000f1346a30ca840000000500000036000000","frame_ts":2.010,"frame_order":24,"frame_offset":120}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":25,"payload_hex":"010000f1346a30ca840000000000000600000000","frame_ts":2.011,"frame_order":25,"frame_offset":140}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":26,"payload_hex":"010000f1346a30ca840000000b00000013800000","frame_ts":2.012,"frame_order":26,"frame_offset":160}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":27,"payload_hex":"010000f1346a30ca84000000050000002f000000","frame_ts":2.013,"frame_order":27,"frame_offset":180}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":28,"payload_hex":"010000f1346a30ca840000000b0000069b800000","frame_ts":2.014,"frame_order":28,"frame_offset":200}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000000300000008000000000000000080000003"))
	if !ok {
		t.Fatal("initial selected-account request should match")
	}
	assertCapturedContexts(t, frames, []uint32{0})

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e0000001400000000000000000000001a0000000000000000ca9e9751"))
	if !ok {
		t.Fatal("terminal selected-account request should promote collapsed no-peer capture burst")
	}
	assertCapturedContexts(t, frames, []uint32{1, 2, 3, 4, 5})
}

func TestCaptureReplaySelectedAccountTerminalSkipsAccountInfoCollapsedBurst(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000000300000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":0,"payload_hex":"010000f1346a30ca84000000040000018ed6f490","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":24,"payload_hex":"0000f1346a30ca84010000002400000004000000030000001a","frame_ts":2.000,"frame_order":20,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":25,"payload_hex":"0000f1346a30ca8401000000150000000d00000003a83302393b8b00000030c4","frame_ts":2.001,"frame_order":21,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":31,"payload_hex":"010000f1346a30ca84000000010000016fc00000","frame_ts":2.010,"frame_order":22,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":32,"payload_hex":"010000f1346a30ca840000000200000005a16400","frame_ts":2.011,"frame_order":23,"frame_offset":100}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":60,"payload_hex":"0000f1346a30ca8401000000250000051f00000000000000","frame_ts":3.000,"frame_order":30,"frame_offset":120}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":61,"payload_hex":"0000f1346a30ca84010000000e0000001400000000000000000000001400248d7586d4000003cfbb27","frame_ts":3.010,"frame_order":31,"frame_offset":140}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":81,"payload_hex":"010000f1346a30ca84000000050000002f00f000","frame_ts":3.020,"frame_order":32,"frame_offset":160}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":82,"payload_hex":"010000f1346a30ca840000000b0000069c800000","frame_ts":3.021,"frame_order":33,"frame_offset":180}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":83,"payload_hex":"010000f1346a30ca840000001700000602030000","frame_ts":3.022,"frame_order":34,"frame_offset":200}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000000300000008000000000000000080000003"))
	if !ok {
		t.Fatal("initial selected-account request should match")
	}
	assertCapturedContexts(t, frames, []uint32{0})

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e000000140000000000000000000000060000000000000000ca9e9751"))
	if !ok {
		t.Fatal("terminal selected-account request should skip non-terminal collapsed burst")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05, 0x0b, 0x17})
}

func TestCaptureReplaySelectedAccountTimelineMatchRenumbersSkippedTail(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000000300000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":0,"payload_hex":"010000f1346a30ca84000000010000012ec00000","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":1,"payload_hex":"010000f1346a30ca840000000200000005a16400","frame_ts":1.011,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":2,"payload_hex":"010000f1346a30ca840000000500000054008000","frame_ts":1.012,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":3,"payload_hex":"010000f1346a30ca840000000b0000001c800000","frame_ts":1.013,"frame_order":14,"frame_offset":80}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":4,"payload_hex":"0000f1346a30ca8401000000250000051f00000000000000","frame_ts":2.000,"frame_order":20,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":4,"payload_hex":"010000f1346a30ca84000000050000005900f800","frame_ts":2.010,"frame_order":21,"frame_offset":120}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":5,"payload_hex":"0000f1346a30ca84010000001500000008000000000000000080000003","frame_ts":3.000,"frame_order":30,"frame_offset":140}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":50,"payload_hex":"010000f1346a30ca84000000050000002f000000","frame_ts":3.010,"frame_order":31,"frame_offset":160}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":6,"payload_hex":"0000f1346a30ca8401000000250000051f00000000000000","frame_ts":4.000,"frame_order":40,"frame_offset":180}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":7,"payload_hex":"0000f1346a30ca84010000000e0000001400000000000000000000001a0000000000000000ca9e9751","frame_ts":5.000,"frame_order":50,"frame_offset":200}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":81,"payload_hex":"010000f1346a30ca84000000050000002f00f000","frame_ts":5.010,"frame_order":51,"frame_offset":220}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":82,"payload_hex":"010000f1346a30ca840000000b0000069c800000","frame_ts":5.011,"frame_order":52,"frame_offset":240}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000000300000008000000000000000080000003"))
	if !ok {
		t.Fatal("initial selected-account request should match")
	}
	assertCapturedContexts(t, frames, []uint32{0, 1, 2, 3})

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000051f00000000000000"))
	if !ok {
		t.Fatal("first account data request should match")
	}
	assertCapturedContexts(t, frames, []uint32{4})

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000051f00000000000000"))
	if !ok {
		t.Fatal("second account data request should be accepted without consuming the skipped 0x15 burst")
	}
	if len(frames) != 0 {
		t.Fatalf("second account data request consumed %d frames, want deferred", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 43, mustDecodeHexForTest(t, "0000f1346a30ca84010000001500000008000000000000000080000003"))
	if !ok {
		t.Fatal("matching 0x15 request should promote the skipped selected-account burst")
	}
	assertCapturedContexts(t, frames, []uint32{5})

	frames, ok = session.framesForClient(0x08, 44, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e0000001400000000000000000000001a0000000000000000ca9e9751"))
	if !ok {
		t.Fatal("terminal selected-account request should match captured tail")
	}
	assertCapturedContexts(t, frames, []uint32{6, 7})
}

func TestCaptureReplaySelectedAccountNoPeerMissPromotesNonterminalBursts(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000000300000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":0,"payload_hex":"010000f1346a30ca84000000010000012ec00000","frame_ts":1.010,"frame_order":11,"frame_offset":20}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":4,"payload_hex":"0000f1346a30ca840100000016000000240000000008000000200000000ef35ec8000000000000000000000000","frame_ts":2.000,"frame_order":20,"frame_offset":40}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":5,"payload_hex":"0000f1346a30ca84010000001500000008000000000000000080000003","frame_ts":2.001,"frame_order":21,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":6,"payload_hex":"0000f1346a30ca8401000000250000051f00000000000000","frame_ts":2.002,"frame_order":22,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":10,"payload_hex":"010000f1346a30ca8400000005000000aa000000","frame_ts":2.020,"frame_order":23,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":11,"payload_hex":"010000f1346a30ca840000000b000000bb000000","frame_ts":2.021,"frame_order":24,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":7,"payload_hex":"0000f1346a30ca840100000030000000040000000380000000","frame_ts":3.000,"frame_order":30,"frame_offset":140}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":12,"payload_hex":"010000f1346a30ca8400000005000000cc000000","frame_ts":3.020,"frame_order":31,"frame_offset":160}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":8,"payload_hex":"0000f1346a30ca84010000000f000000010000000300","frame_ts":4.000,"frame_order":40,"frame_offset":180}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca8400000005000000dd000000","frame_ts":4.020,"frame_order":41,"frame_offset":200}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":9,"payload_hex":"0000f1346a30ca84010000002400000004000000030000001a","frame_ts":5.000,"frame_order":50,"frame_offset":220}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":14,"payload_hex":"010000f1346a30ca8400000005000000ee000000","frame_ts":5.020,"frame_order":51,"frame_offset":240}
	`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000000300000008000000000000000080000003"))
	if !ok {
		t.Fatal("initial selected-account request should match")
	}
	assertCapturedContexts(t, frames, []uint32{0})

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000c000000280000000000000003000000000000000000000000000000779af642cf3fe02f553ee680"))
	if !ok {
		t.Fatal("unmatched no-peer 0x0c request should receive a synthetic status")
	}
	assertCapturedContexts(t, frames, []uint32{1})
	if kind, ok := capturedSelectedAccountResponseKind(frames[0].payload); !ok || kind != 0x05 {
		t.Fatalf("unmatched no-peer 0x0c response kind = %#x ok=%v, want 0x05", kind, ok)
	}
	if session.eventIndex != 2 {
		t.Fatalf("unmatched no-peer 0x0c advanced eventIndex=%d, want 2", session.eventIndex)
	}

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca84010000000d00000001000000010000000300248d7586d40000"))
	if !ok {
		t.Fatal("unmatched no-peer 0x0d request should receive a synthetic status")
	}
	assertCapturedContexts(t, frames, []uint32{2})
	if kind, ok := capturedSelectedAccountResponseKind(frames[0].payload); !ok || kind != 0x05 {
		t.Fatalf("unmatched no-peer 0x0d response kind = %#x ok=%v, want 0x05", kind, ok)
	}
	if session.eventIndex != 2 {
		t.Fatalf("unmatched no-peer 0x0d advanced eventIndex=%d, want 2", session.eventIndex)
	}

	frames, ok = session.framesForClient(0x08, 43, mustDecodeHexForTest(t, "0000f1346a30ca84010000001500000008000000000000000080000004"))
	if !ok {
		t.Fatal("unmatched no-peer 0x15 request should be handled as deferred")
	}
	if len(frames) != 0 {
		t.Fatalf("unmatched no-peer 0x15 returned %d frames, want deferred", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 44, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000051f00000000000000"))
	if !ok {
		t.Fatal("unmatched no-peer 0x25 request should promote the matching selected-account burst")
	}
	assertCapturedContexts(t, frames, []uint32{3, 4})

	frames, ok = session.framesForClient(0x08, 45, mustDecodeHexForTest(t, "0000f1346a30ca840100000030000000040000000380000000"))
	if !ok {
		t.Fatal("unmatched no-peer 0x30 request should promote the matching selected-account burst")
	}
	assertCapturedContexts(t, frames, []uint32{5})

	frames, ok = session.framesForClient(0x08, 46, mustDecodeHexForTest(t, "0000f1346a30ca84010000001200000008000000000000000080000004"))
	if !ok {
		t.Fatal("unhandled selected-account miss should still be treated as deferred")
	}
	if len(frames) != 0 {
		t.Fatalf("unhandled selected-account miss returned %d frames, want deferred", len(frames))
	}
}

func TestCaptureReplaySelectedAccountTailMissDefersWhenNoCapturedBurst(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000001100000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":4,"payload_hex":"010000f1346a30ca84000000010000012ec00000","frame_ts":1.020,"frame_order":11,"frame_offset":20}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000001100000008000000000000000080000003"))
	if !ok {
		t.Fatal("initial selected-account request should match")
	}
	assertCapturedIDs(t, frames, []uint16{0x09})
	if frames[0].context != 4 {
		t.Fatalf("initial selected-account context = %d, want captured context 4", frames[0].context)
	}

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e0000001400000000000000000000001a0000000000000000ca9e9751"))
	if !ok {
		t.Fatal("tail selected-account request should be handled as deferred")
	}
	if len(frames) != 0 {
		t.Fatalf("tail selected-account request returned %d frames, want deferred", len(frames))
	}
}

func TestRewriteCaptureReplayActivityEndpoint(t *testing.T) {
	server := &Server{ReplayActivityEndpoint: "127.0.0.1:30001"}
	payload := mustDecodeHexForTest(t, "00c80000f1346a30ca84ac61387500007531")

	got, rewritten := server.rewriteCaptureReplayActivityEndpoint(0x11, payload)
	if !rewritten {
		t.Fatal("activity endpoint was not rewritten")
	}
	if got := hex.EncodeToString(got); got != "00c80000f1346a30ca847f00000100007531" {
		t.Fatalf("rewritten activity endpoint = %s", got)
	}
	if got := hex.EncodeToString(payload); got != "00c80000f1346a30ca84ac61387500007531" {
		t.Fatalf("rewrite mutated original payload = %s", got)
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

func TestCaptureReplayHandlesUnknown0EAckPair(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":14,"context":112,"payload_hex":"024000000007b1957b","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":15,"context":112,"payload_hex":"00c8","frame_ts":1.010,"frame_order":11,"frame_offset":10}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x0e, 7, mustDecodeHexForTest(t, "024000000007b1957b"))
	if !ok {
		t.Fatal("missing 0x0e replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0x0f})
	if frames[0].context != 7 {
		t.Fatalf("0x0f context = %d, want live context 7", frames[0].context)
	}
}

func TestCaptureReplayFindsDecryptableLoginResponseAcrossConnections(t *testing.T) {
	const goodLoginPayload = "00c800000050b804eda63c35fdf14698e095be2bf3a925f84fb035a9ff03cbebd656ebc0aaf18cf91194bc07b02699a7726d2c40eb07446531cdb0314e13cbaddc43ce1bd24691b218596760081e2f22404234c7272d"
	badLoginPayload := "00c800000050" + strings.Repeat("00", 80)
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":2,"id":26,"context":1,"payload_hex":"`+goodLoginPayload+`"}
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":2,"id":26,"context":1,"payload_hex":"`+badLoginPayload+`"}
`)

	session := replay.newSession()
	if !session.selectConnectionForServerPort("30001") {
		t.Fatal("failed to select activity connection")
	}
	selected, ok := session.clearResponse(0x19)
	if !ok {
		t.Fatal("missing selected login response")
	}
	if got := hex.EncodeToString(selected.payload); got != badLoginPayload {
		t.Fatalf("selected login payload = %s, want activity-local bad payload", got)
	}

	frame, payload, crypto, ok, err := session.decryptableLoginResponse(retailBAPTokenKey, retailBAPTokenMACKey)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("missing decryptable fallback login response")
	}
	if frame.context != 1 {
		t.Fatalf("fallback frame context = %d, want 1", frame.context)
	}
	if got := hex.EncodeToString(payload); got != goodLoginPayload {
		t.Fatalf("fallback login payload = %s, want decryptable baseline", got)
	}
	if got := hex.EncodeToString(crypto.txNonce); got != "19811b1f2cae96736a3e82e0" {
		t.Fatalf("fallback tx nonce = %s, want captured baseline", got)
	}
}

func TestCaptureReplayRewrapsSelectedLoginResponseWithCaptureSignOnKeys(t *testing.T) {
	captureKey := mustDecodeHexForTest(t, "98e6eebad3f0a9af381851330b05bc32")
	captureMACKey := mustDecodeHexForTest(t, "5ade717ff872e80d76cefba0b713ce1e")
	activityPlaintext := mustDecodeHexForTest(t, "b27d5280c444e00fc69ac203f852038b2d3f25138cccaa72b560886004040404")
	capturedPayload := make([]byte, 2, 2+4+0x50)
	capturedPayload[0] = 0
	capturedPayload[1] = 200
	capturedPayload = append(capturedPayload, sessionRecordWithPlaintextAndKeys(activityPlaintext, captureKey, captureMACKey)...)

	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":2,"id":26,"context":1,"payload_hex":"`+hex.EncodeToString(capturedPayload)+`"}
`)
	replay.tokenPairs = []captureReplayTokenPair{{
		source: "capture-signon",
		key:    captureKey,
		macKey: captureMACKey,
	}}
	session := replay.newSession()
	if !session.selectConnectionForServerPort("30001") {
		t.Fatal("failed to select activity connection")
	}
	selected, ok := session.clearResponse(0x19)
	if !ok {
		t.Fatal("missing selected login response")
	}

	payload, crypto, source, ok, err := session.rewrappedLoginResponse(selected, retailBAPTokenKey, retailBAPTokenMACKey)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("selected login response was not rewrapped")
	}
	if source != "capture-signon" {
		t.Fatalf("source = %q, want capture-signon", source)
	}
	plaintext, ok, err := sessionPlaintextFromLoginPayload(payload, retailBAPTokenKey, retailBAPTokenMACKey)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("rewrapped login is not decryptable with local retail keys")
	}
	if !bytes.Equal(plaintext, activityPlaintext) {
		t.Fatalf("rewrapped plaintext = %x, want %x", plaintext, activityPlaintext)
	}
	if got := hex.EncodeToString(crypto.txNonce); got != "b27d5280c444e00fc69ac203" {
		t.Fatalf("activity tx nonce = %s, want captured activity nonce", got)
	}
}

func TestCaptureReplayLoadsSignOnTokenPairsFromHTTPSFlows(t *testing.T) {
	dir := t.TempDir()
	decryptedDir := dir + "/decrypted"
	if err := os.Mkdir(decryptedDir, 0o700); err != nil {
		t.Fatal(err)
	}
	key := mustDecodeHexForTest(t, "98e6eebad3f0a9af381851330b05bc32")
	macKey := mustDecodeHexForTest(t, "5ade717ff872e80d76cefba0b713ce1e")
	success := wire.NewEncoder()
	success.Bytes(2, key)
	success.Bytes(3, macKey)
	root := wire.NewEncoder()
	root.Varint(1, 0)
	root.Bytes(2, success.BytesValue())
	flow := `{"host":"www3.signon.gravityshavings.net","request":{"path":"/SignOn"},"response":{"body_b64":"` + base64.StdEncoding.EncodeToString(root.BytesValue()) + `"}}` + "\n"
	if err := os.WriteFile(dir+"/https_flows.jsonl", []byte(flow), 0o600); err != nil {
		t.Fatal(err)
	}
	capture := `{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}` + "\n"
	capturePath := decryptedDir + "/capture.jsonl"
	if err := os.WriteFile(capturePath, []byte(capture), 0o600); err != nil {
		t.Fatal(err)
	}

	replay, err := loadCaptureReplay(capturePath)
	if err != nil {
		t.Fatal(err)
	}
	if len(replay.tokenPairs) != 1 {
		t.Fatalf("loaded token pairs = %d, want 1", len(replay.tokenPairs))
	}
	if !bytes.Equal(replay.tokenPairs[0].key, key) || !bytes.Equal(replay.tokenPairs[0].macKey, macKey) {
		t.Fatalf("loaded token pair = %x/%x", replay.tokenPairs[0].key, replay.tokenPairs[0].macKey)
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
		t.Fatalf("frame count = %d, want %d: got ids %v", len(frames), len(want), capturedIDs(frames))
	}
	for i, frame := range frames {
		if frame.id != want[i] {
			t.Fatalf("frame[%d] id = %#x, want %#x: got ids %v", i, frame.id, want[i], capturedIDs(frames))
		}
	}
}

func capturedIDs(frames []capturedBAPFrame) []uint16 {
	out := make([]uint16, 0, len(frames))
	for _, frame := range frames {
		out = append(out, frame.id)
	}
	return out
}

func assertCapturedContexts(t *testing.T, frames []capturedBAPFrame, want []uint32) {
	t.Helper()

	if len(frames) != len(want) {
		t.Fatalf("frame count = %d, want %d: got contexts %v", len(frames), len(want), capturedContexts(frames))
	}
	for i, frame := range frames {
		if frame.context != want[i] {
			t.Fatalf("frame[%d] context = %d, want %d: got contexts %v", i, frame.context, want[i], capturedContexts(frames))
		}
	}
}

func capturedContexts(frames []capturedBAPFrame) []uint32 {
	out := make([]uint32, 0, len(frames))
	for _, frame := range frames {
		out = append(out, frame.context)
	}
	return out
}

func assertCapturedSelectedAccountKinds(t *testing.T, frames []capturedBAPFrame, want []uint32) {
	t.Helper()

	got := capturedSelectedAccountKinds(frames)
	if len(got) != len(want) {
		t.Fatalf("selected-account kind count = %d, want %d: got kinds %v", len(got), len(want), got)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("selected-account kind[%d] = %#x, want %#x: got kinds %v", i, got[i], want[i], got)
		}
	}
}

func capturedSelectedAccountKinds(frames []capturedBAPFrame) []uint32 {
	out := make([]uint32, 0, len(frames))
	for _, frame := range frames {
		kind, ok := capturedSelectedAccountResponseKind(frame.payload)
		if !ok {
			continue
		}
		out = append(out, kind)
	}
	return out
}

func findCapturedClientEventForTest(t *testing.T, conn *capturedBAPConnection, id uint16, context uint32) int {
	t.Helper()

	for i, frame := range conn.events {
		if frame.direction == "client_to_server" && frame.id == id && frame.context == context {
			return i
		}
	}
	t.Fatalf("missing captured client event id %#x context %d", id, context)
	return -1
}

func towerReplayStatusPayloadForTest() []byte {
	payload := make([]byte, 2403)
	binary.BigEndian.PutUint16(payload[:2], 0x02be)
	return payload
}

func containsCapturedID(frames []capturedBAPFrame, id uint16) bool {
	for _, frame := range frames {
		if frame.id == id {
			return true
		}
	}
	return false
}

func mustDecodeHexForTest(t *testing.T, text string) []byte {
	t.Helper()

	out, err := hex.DecodeString(text)
	if err != nil {
		t.Fatal(err)
	}
	return out
}
