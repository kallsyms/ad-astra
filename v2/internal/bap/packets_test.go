package bap

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

func TestDirectorStatusCanonicalizesTokenVarint(t *testing.T) {
	t.Parallel()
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
	if got := BuildPeerSetupReleaseDirectorStatus(req); !bytes.Equal(got, []byte{0, 200, 8, 4, 16, 1, 42, 0}) {
		t.Fatalf("status = %x", got)
	}
	if !bytes.Equal(req.SelectionRaw, []byte{0x08, 0xcb, 0x01, 0x10}) {
		t.Fatalf("selection raw = %x", req.SelectionRaw)
	}
}

func TestDirectorPeerSetupStageNativeFixtures(t *testing.T) {
	t.Parallel()
	// The private1/2 capsules preserve actual scalar bytes and setup handles,
	// omitting opaque peer/name/member material. Retail3 contains only the
	// common fields and release handle. The statuses are complete originals.
	for _, tc := range []struct {
		name    string
		request string
		status  string
		subtype DirectorActivitySubtype
		value   uint64
		handle  uint64
	}{
		{
			name:    "private-reservation",
			request: "0802100118f587f9e4c1f7b0ca23200028fbf5a0f90d",
			status:  "00c8080110f587f9e4c1f7b0ca231a03109003",
			subtype: DirectorActivitySubtypePeerReservation,
			value:   1,
		},
		{
			name:    "private-setup-refresh",
			request: "0802100218c9b1aad2eab88eb5dc01200028fbf5a0f90d420b08b5e4d5131894fae7d50f",
			status:  "00c8080210c9b1aad2eab88eb5dc012a0508b5e4d513",
			subtype: DirectorActivitySubtypePeerSetup,
			value:   2,
			handle:  41251381,
		},
		{
			name:    "retail-setup-release",
			request: "0802100318caf3eca293dbe0a39601200028fbf5a0f90d4a050898b6c40f",
			status:  "00c8080310caf3eca293dbe0a396012a00",
			subtype: DirectorActivitySubtypePeerSetupRelease,
			value:   3,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request, err := hex.DecodeString(tc.request)
			if err != nil {
				t.Fatal(err)
			}
			wantStatus, err := hex.DecodeString(tc.status)
			if err != nil {
				t.Fatal(err)
			}
			req, err := ParseDirectorActivityRequest(request)
			if err != nil || req.Subtype != tc.subtype || uint64(tc.subtype) != tc.value {
				t.Fatalf("native stage = %d, want %d; error=%v", req.Subtype, tc.value, err)
			}
			var gotStatus []byte
			switch tc.subtype {
			case DirectorActivitySubtypePeerReservation:
				gotStatus = BuildNoPeerDirectorStatus(req)
			case DirectorActivitySubtypePeerSetup:
				if !req.PeerSetupHandlePresent || req.PeerSetupHandle != tc.handle {
					t.Fatalf("setup handle = %d, present=%v", req.PeerSetupHandle, req.PeerSetupHandlePresent)
				}
				gotStatus = BuildHandleDirectorStatus(req, tc.handle)
			case DirectorActivitySubtypePeerSetupRelease:
				gotStatus = BuildPeerSetupReleaseDirectorStatus(req)
			}
			if !bytes.Equal(gotStatus, wantStatus) {
				t.Fatalf("native status = %x, want %x", gotStatus, wantStatus)
			}
			if subtype, ok := DirectorActivityStatusSubtype(wantStatus); !ok || subtype != tc.subtype {
				t.Fatalf("native status stage = %d, valid=%v", subtype, ok)
			}
		})
	}
}

func TestDirectorPeerSetupStatusLegacyJSON(t *testing.T) {
	t.Parallel()
	const legacy = `{"Handle":41251381}`
	var status DirectorPeerSetupStatus
	if err := json.Unmarshal([]byte(legacy), &status); err != nil {
		t.Fatal(err)
	}
	if status.Handle == nil || *status.Handle != 41251381 {
		t.Fatalf("legacy setup handle = %v", status.Handle)
	}
	encoded, err := json.Marshal(status)
	if err != nil || string(encoded) != legacy {
		t.Fatalf("legacy setup JSON = %s, error=%v", encoded, err)
	}
}

func TestParseDirectorActivityPeerSetupHandle(t *testing.T) {
	t.Parallel()
	source := "captures/ps3/traffic/20260728-122404/decrypted/decrypted_bap.jsonl"

	field5Zero := loadFixtureBAPFrameForTest(t, source, MsgDirectorActivityReq, 13958)
	req, err := ParseDirectorActivityRequest(field5Zero.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if !req.PeerSetupUnknownField5Present || req.PeerSetupUnknownField5 != 0 || len(req.PeerSetupUnknownField4) != 20 ||
		bytes.Equal(req.PeerSetupUnknownField4, make([]byte, 20)) {
		t.Fatalf("field5-zero peer setup raw operands = field5:%d present:%v field4:%x", req.PeerSetupUnknownField5, req.PeerSetupUnknownField5Present, req.PeerSetupUnknownField4)
	}

	withHandle := loadFixtureBAPFrameForTest(t, source, MsgDirectorActivityReq, 14071)
	req, err = ParseDirectorActivityRequest(withHandle.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if req.Subtype != DirectorActivitySubtypePeerSetup || !req.PeerSetupHandlePresent || req.PeerSetupHandle != 0x02757555 {
		t.Fatalf("peer setup handle = %#x present=%v subtype=%d", req.PeerSetupHandle, req.PeerSetupHandlePresent, req.Subtype)
	}
	if !req.PeerSetupUnknownField5Present || req.PeerSetupUnknownField5 != 1 || len(req.PeerSetupUnknownField4) != 20 ||
		bytes.Equal(req.PeerSetupUnknownField4, make([]byte, 20)) {
		t.Fatalf("field5-one peer setup raw operands = field5:%d present:%v field4:%x", req.PeerSetupUnknownField5, req.PeerSetupUnknownField5Present, req.PeerSetupUnknownField4)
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

func TestDirectorPeerSetupUnknownFieldsLegacyJSON(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		legacy  string
		field4  []byte
		field5  uint64
		present bool
	}{
		{
			name:    "present-zero",
			legacy:  `{"PeerSetupIdentityState":"AAECf4D/","PeerSetupPhase":0,"PeerSetupPhasePresent":true}`,
			field4:  []byte{0, 1, 2, 127, 128, 255},
			present: true,
		},
		{
			// Preserve the existing Go/JSON uint64 domain; this is not a claim
			// that the native one-byte operand accepts this value.
			name:   "existing-uint64-domain",
			legacy: `{"PeerSetupIdentityState":null,"PeerSetupPhase":18446744073709551615,"PeerSetupPhasePresent":false}`,
			field5: ^uint64(0),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var request DirectorActivityRequest
			if err := json.Unmarshal([]byte(tc.legacy), &request); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(request.PeerSetupUnknownField4, tc.field4) ||
				request.PeerSetupUnknownField5 != tc.field5 || request.PeerSetupUnknownField5Present != tc.present {
				t.Fatalf("legacy operands changed: field4:%x field5:%d present:%v", request.PeerSetupUnknownField4,
					request.PeerSetupUnknownField5, request.PeerSetupUnknownField5Present)
			}
			encoded, err := json.Marshal(request)
			if err != nil {
				t.Fatal(err)
			}
			var got, want map[string]json.RawMessage
			if err := json.Unmarshal(encoded, &got); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(tc.legacy), &want); err != nil {
				t.Fatal(err)
			}
			for key, value := range want {
				if !bytes.Equal(got[key], value) {
					t.Fatalf("legacy JSON %s = %s, want %s", key, got[key], value)
				}
			}
			for _, key := range []string{"PeerSetupUnknownField4", "PeerSetupUnknownField5", "PeerSetupUnknownField5Present"} {
				if _, present := got[key]; present {
					t.Fatalf("neutral Go name leaked into JSON: %s", key)
				}
			}
		})
	}
}

func TestRewriteDirectorActivityStatusToken(t *testing.T) {
	t.Parallel()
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
	t.Parallel()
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
	t.Parallel()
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
	t.Parallel()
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
