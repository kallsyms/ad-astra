package bap

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"os"
	"testing"
)

func TestDirectorStatusCanonicalizesTokenVarint(t *testing.T) {
	req, err := ParseDirectorActivityRequest([]byte{
		0x08, 0x02,
		0x10, 0x04,
		0x18, 0x81, 0x00,
		0x5a, 0x04, 0x08, 0xcb, 0x01, 0x10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if req.Subtype != DirectorActivitySubtypeDirectorSelection {
		t.Fatalf("subtype = %d", req.Subtype)
	}
	if req.Token != 1 {
		t.Fatalf("token = %d", req.Token)
	}
	if got := BuildLaunchGateDirectorStatus(req); !bytes.Equal(got, []byte{0, 200, 8, 4, 16, 1, 42, 0}) {
		t.Fatalf("status = %x", got)
	}
	if !bytes.Equal(req.SelectionRaw, []byte{0x08, 0xcb, 0x01, 0x10}) {
		t.Fatalf("selection raw = %x", req.SelectionRaw)
	}
}

func TestParseDirectorActivityPeerSetupHandle(t *testing.T) {
	source := "captures/ps3/traffic/20260728-122404/decrypted/decrypted_bap.jsonl"

	phaseZero := loadFixtureBAPFrameForTest(t, source, MsgDirectorActivityReq, 13958)
	req, err := ParseDirectorActivityRequest(phaseZero.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if !req.PeerSetupPhasePresent || req.PeerSetupPhase != 0 || len(req.PeerSetupIdentityState) != 20 ||
		bytes.Equal(req.PeerSetupIdentityState, make([]byte, 20)) {
		t.Fatalf("phase-zero peer setup state = phase:%d present:%v identity:%x", req.PeerSetupPhase, req.PeerSetupPhasePresent, req.PeerSetupIdentityState)
	}

	withHandle := loadFixtureBAPFrameForTest(t, source, MsgDirectorActivityReq, 14071)
	req, err = ParseDirectorActivityRequest(withHandle.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if req.Subtype != DirectorActivitySubtypePeerSetup || !req.PeerSetupHandlePresent || req.PeerSetupHandle != 0x02757555 {
		t.Fatalf("peer setup handle = %#x present=%v subtype=%d", req.PeerSetupHandle, req.PeerSetupHandlePresent, req.Subtype)
	}
	if !req.PeerSetupPhasePresent || req.PeerSetupPhase != 1 || len(req.PeerSetupIdentityState) != 20 ||
		bytes.Equal(req.PeerSetupIdentityState, make([]byte, 20)) {
		t.Fatalf("phase-one peer setup state = phase:%d present:%v identity:%x", req.PeerSetupPhase, req.PeerSetupPhasePresent, req.PeerSetupIdentityState)
	}

	withoutHandle := loadFixtureBAPFrameForTest(t, source, MsgDirectorActivityReq, 14152)
	req, err = ParseDirectorActivityRequest(withoutHandle.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if req.Subtype != DirectorActivitySubtypePeerSetup || req.PeerSetupHandlePresent {
		t.Fatalf("simple peer setup unexpectedly carried handle %#x", req.PeerSetupHandle)
	}
}

func TestRewriteDirectorActivityStatusToken(t *testing.T) {
	payload, err := hex.DecodeString("00c808041081002200")
	if err != nil {
		t.Fatal(err)
	}
	rewritten, ok := RewriteDirectorActivityStatusToken(payload, []byte{0xac, 0x02})
	if !ok {
		t.Fatal("rewrite failed")
	}
	if got := hex.EncodeToString(rewritten[:8]); got != "00c8080410ac0222" {
		t.Fatalf("rewritten head = %s", got)
	}
	if subtype, ok := DirectorActivityStatusSubtype(rewritten); !ok || subtype != DirectorActivitySubtypeDirectorSelection {
		t.Fatalf("rewritten subtype = %d ok=%v", subtype, ok)
	}
}

func TestApplicationChallengeCaptureRoundTrip(t *testing.T) {
	source := "captures/ps3/traffic/20260529-001245/decrypted/decrypted_bap.jsonl"
	challengeRow := loadFixtureBAPFrameForTest(t, source, MsgApplicationChallenge, 11462)
	challenge, err := ParseApplicationChallenge(challengeRow.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if len(challenge.Body) != 80 {
		t.Fatalf("challenge body len = %d, want 80", len(challenge.Body))
	}
	if !bytes.Equal(challenge.Marshal(), challengeRow.Payload) {
		t.Fatal("challenge marshal did not preserve captured opaque body")
	}

	responseRow := loadFixtureBAPFrameForTest(t, source, MsgApplicationResponse, 11464)
	response, err := ParseApplicationChallengeResponse(responseRow.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if len(response.Body) != 80 {
		t.Fatalf("challenge response body len = %d, want 80", len(response.Body))
	}
	if !bytes.Equal(response.Marshal(), responseRow.Payload) {
		t.Fatal("challenge response marshal did not preserve captured opaque body")
	}
	if bytes.Equal(challenge.Body, response.Body) {
		t.Fatal("challenge and response opaque bodies should stay distinct")
	}
	if _, err := ParseApplicationChallenge([]byte{0, 0, 0, 2, 0}); err == nil {
		t.Fatal("malformed challenge length was accepted")
	}
}

func TestRetailPrefaceOpaqueMaterialCaptureRoundTrip(t *testing.T) {
	source := "captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl"
	requestRow := loadFixtureBAPFrameForTest(t, source, MsgRetailPrefaceReq, 98)
	request, err := ParseRetailPrefaceRequest(requestRow.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(request.Marshal(), requestRow.Payload) {
		t.Fatal("retail preface request marshal did not preserve captured opaque material")
	}
	if request.RandomPadding == [60]uint16{} {
		t.Fatal("retail preface request opaque material is all zero")
	}

	responseRow := loadFixtureBAPFrameForTest(t, source, MsgRetailPrefaceResp, 99)
	response, err := ParseRetailPrefaceResponse(responseRow.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(response.Marshal(), responseRow.Payload) {
		t.Fatal("retail preface response marshal did not preserve captured opaque material")
	}
	zeroResponse := NewRetailPrefaceResponse(nil)
	if response.RandomPadding == zeroResponse.RandomPadding {
		t.Fatal("retail preface response opaque material matches synthetic zero fallback")
	}
	fixture, ok, err := LoadRetailPrefaceFixture("")
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("retail preface fixture not loaded")
	}
	if !bytes.Equal(responseRow.Payload, fixture.Payload) {
		t.Fatal("retail preface fixture does not match capture row 99")
	}
}

func TestSelectedAccountStatus05BodyCaptureRoundTrip(t *testing.T) {
	source := "captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl"
	row := loadFixtureBAPFrameForTest(t, source, MsgSelectedAccountResp, 379)
	response, err := ParseSelectedAccountResponse(row.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if response.RowKind != 0x05 {
		t.Fatalf("selected-account response kind = %#x, want 0x05", response.RowKind)
	}
	body, err := ParseSelectedAccountStatus05Body(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if body.SelectorOrStatus != 0 || len(body.OpaqueTail) != 59 {
		t.Fatalf("status body selector/tail = %#x/%d, want 0/59", body.SelectorOrStatus, len(body.OpaqueTail))
	}
	if !bytes.Equal(body.Marshal(), response.Body) {
		t.Fatal("status 0x05 body marshal did not preserve capture body")
	}
	if !bytes.Equal(response.Marshal(), row.Payload) {
		t.Fatal("selected-account response marshal did not preserve captured envelope")
	}

	rebuilt := NewSelectedAccountResponse(response.ServiceToken, response.RowKind, response.Body)
	if !bytes.Equal(rebuilt.Marshal(), row.Payload) {
		t.Fatal("selected-account response constructor did not preserve captured packet")
	}
	if _, err := ParseSelectedAccountStatus05Body([]byte{0, 1, 2}); err == nil {
		t.Fatal("short status 0x05 body was accepted")
	}
}

func loadFixtureBAPFrameForTest(t *testing.T, source string, id uint16, frameOrder int) fixtureFrameRow {
	t.Helper()
	return loadFixtureBAPFrameMatchingForTest(t, source, func(row fixtureFrameRow) bool {
		return row.ID == int(id) && row.FrameOrder == frameOrder
	}, "frame id %#x order %d not found in %s", id, frameOrder, source)
}

func loadFixtureBAPFrameMatchingForTest(t *testing.T, source string, match func(fixtureFrameRow) bool, notFound string, args ...any) fixtureFrameRow {
	t.Helper()
	path, err := resolveRepoRelativePath(source)
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 8*1024*1024)
	for lineNo := 1; scanner.Scan(); lineNo++ {
		row, err := parseFixtureFrame(scanner.Bytes())
		if err != nil {
			t.Fatalf("%s:%d: %v", source, lineNo, err)
		}
		if row.Kind == "bap_frame" && match(row) {
			return row
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	t.Fatalf(notFound, args...)
	return fixtureFrameRow{}
}
