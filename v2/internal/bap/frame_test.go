package bap

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"io"
	"testing"
)

func TestFrameAndPlaintextRoundTrip(t *testing.T) {
	wire := BuildFrame(FrameKindClear, BuildPlaintext(0x1e, 0x12345678, []byte{1, 2, 3}))
	frame, err := ReadFrame(bytes.NewReader(wire), 1024)
	if err != nil {
		t.Fatal(err)
	}
	if frame.Kind != FrameKindClear {
		t.Fatalf("frame kind = %d, want clear", frame.Kind)
	}
	plain, err := ParsePlaintext(frame.Body)
	if err != nil {
		t.Fatal(err)
	}
	if plain.ID != 0x1e || plain.Context != 0x12345678 || !bytes.Equal(plain.Payload, []byte{1, 2, 3}) {
		t.Fatalf("plaintext = %+v", plain)
	}
}

func TestReadFrameBuffersShortReads(t *testing.T) {
	wire := BuildFrame(FrameKindClear, BuildPlaintext(0xfa, 7, nil))
	reader := &oneByteReader{data: wire}
	frame, err := ReadFrame(reader, 1024)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := ParsePlaintext(frame.Body)
	if err != nil {
		t.Fatal(err)
	}
	if plain.ID != 0xfa || plain.Context != 7 {
		t.Fatalf("plaintext = %+v", plain)
	}
}

func TestEncryptedRoundTripWithSessionCrypto(t *testing.T) {
	serverCrypto := newSessionCrypto()
	clientCrypto := newTestClientCrypto()
	frame, err := encryptedBAPMessage(&clientCrypto, MsgKeepaliveReq, 9, []byte{0xaa})
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := ReadFrame(bytes.NewReader(frame), 1024)
	if err != nil {
		t.Fatal(err)
	}
	plaintext, err := serverCrypto.openClientFrame(parsed.Body[:bapGCMTagSize], parsed.Body[bapGCMTagSize:])
	if err != nil {
		t.Fatal(err)
	}
	plain, err := ParsePlaintext(plaintext)
	if err != nil {
		t.Fatal(err)
	}
	if plain.ID != MsgKeepaliveReq || plain.Context != 9 || !bytes.Equal(plain.Payload, []byte{0xaa}) {
		t.Fatalf("decrypted plaintext = %+v", plain)
	}
}

func TestBuildApplicationChallengePayloadUsesSessionTokenEnvelope(t *testing.T) {
	iv := []byte("d1-venus-app-iv!")
	payload, err := buildApplicationChallengePayload(
		venusMissionApplicationChallengePlaintext,
		iv,
		retailBAPTokenKey,
		retailBAPTokenMACKey,
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(payload) != 84 || binary.BigEndian.Uint32(payload[:4]) != 80 {
		t.Fatalf("challenge payload len=%d record_len=%d, want 84/80", len(payload), binary.BigEndian.Uint32(payload[:4]))
	}

	loginPayload := make([]byte, 2+len(payload))
	binary.BigEndian.PutUint16(loginPayload[:2], StatusOK)
	copy(loginPayload[2:], payload)
	plaintext, ok, err := sessionPlaintextFromLoginPayload(loginPayload, retailBAPTokenKey, retailBAPTokenMACKey)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("challenge envelope did not pass the session-record verifier")
	}
	if !bytes.Equal(plaintext[:len(venusMissionApplicationChallengePlaintext)], venusMissionApplicationChallengePlaintext) {
		t.Fatalf("challenge plaintext = %x", plaintext)
	}
	padding := plaintext[len(venusMissionApplicationChallengePlaintext):]
	if !bytes.Equal(padding, []byte{3, 3, 3}) {
		t.Fatalf("challenge padding = %x, want 030303", padding)
	}
}

func TestResourceListRoundTrip(t *testing.T) {
	list := ResourceList{Parents: []ResourceParent{{
		Type:     4,
		Key:      0x4000000007bad13f,
		Sequence: 0x62,
		Flags:    1,
		Children: []ResourceChild{{
			Token: 0x0eb6ac38,
			Key:   0x60000019d4579372,
			Body:  []byte{0x80},
		}},
	}}}
	payload, err := list.MarshalPayload()
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := ParseResourceListPayload(payload)
	if err != nil {
		t.Fatal(err)
	}
	roundTrip, err := parsed.MarshalPayload()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(roundTrip, payload) {
		t.Fatalf("resource roundtrip = %x, want %x", roundTrip, payload)
	}
}

func TestGeneratedStatusBuilder(t *testing.T) {
	got := hex.EncodeToString(NewGeneratedStatus(0x0195, 0x7b).Marshal())
	if want := "00c80195180000007b"; got != want {
		t.Fatalf("generated status = %s, want %s", got, want)
	}
}

func TestCreateCharacterStatusBuilder(t *testing.T) {
	got := hex.EncodeToString(NewCreateCharacterStatus(0x01f5, 0x232, 0x200000000ef38648))
	if want := "00c801f5180000023200000000ef386480"; got != want {
		t.Fatalf("create-character status = %s, want %s", got, want)
	}
}

func TestGeneratedRequestParsers(t *testing.T) {
	usePackagePayload, err := hex.DecodeString("019200000000000000004af14000000080")
	if err != nil {
		t.Fatal(err)
	}
	usePackage, ok := ParseUseRewardPackageRequest(usePackagePayload)
	if !ok || usePackage.PackageKey != 0 || hex.EncodeToString(usePackage.Tail) != "4af14000000080" {
		t.Fatalf("use-package parser = %+v ok=%v", usePackage, ok)
	}
	questProgressionPayload, err := hex.DecodeString("038896800180008000004400")
	if err != nil {
		t.Fatal(err)
	}
	questProgression, ok := ParseQuestProgressionRequest(questProgressionPayload)
	if !ok || questProgression.Marker != QuestProgressionInitial975BTo98B4 {
		t.Fatalf("quest-progression parser = %+v ok=%v", questProgression, ok)
	}
	otherQuestProgression, ok := ParseQuestProgressionRequest([]byte{0x03, 0x88, 0x89, 0x80, 0x23, 0x80, 0x00, 0x7f, 0xff, 0xff, 0xff, 0x00})
	if !ok || otherQuestProgression.Marker != QuestProgressionZavalaRestoration {
		t.Fatalf("other quest-progression parser = %+v ok=%v, want Zavala marker", otherQuestProgression, ok)
	}
	rahoolPayload, err := hex.DecodeString("0385918071800000003518f33e80")
	if err != nil {
		t.Fatal(err)
	}
	rahool, ok := ParseRahoolDecryptionRequest(rahoolPayload)
	if !ok || rahool.Marker != RahoolDecryptionEngramTo8149 {
		t.Fatalf("rahool parser = %+v ok=%v", rahool, ok)
	}
	otherRahool, ok := ParseRahoolDecryptionRequest([]byte{0x03, 0x85, 0x91, 0x80, 0xc6, 0x80, 0x00, 0x00, 0x00, 0x35, 0x18, 0xf3, 0x3a, 0x80})
	if !ok || otherRahool.Marker != "" {
		t.Fatalf("other rahool parser = %+v ok=%v, want unrecognized marker", otherRahool, ok)
	}
	equip, ok := ParseEquipItemRequest([]byte{0x01, 0x93, 0x60, 0x00, 0x00, 0x19, 0xd4, 0x57, 0x93, 0x72, 0x00})
	if !ok || equip.ItemKey != 0x60000019d4579372 || equip.Tail != 0 {
		t.Fatalf("equip parser = %+v ok=%v", equip, ok)
	}
	claimPayload, err := hex.DecodeString("01959495000000000000000096158000000100")
	if err != nil {
		t.Fatal(err)
	}
	claim, ok := ParseVaultTransferRequest(claimPayload)
	if !ok || claim.Operation != 0x9495 || claim.ItemKey != 0 || hex.EncodeToString(claim.Tail) != "96158000000100" {
		t.Fatalf("claim/container parser = %+v ok=%v", claim, ok)
	}
	createPayload, err := hex.DecodeString("01f5c0603050491010101125b127f111712d912db12dcfffeffff12a3122502393b8af9f877f7f5fcd6f7f1fa77f87af9da58400")
	if err != nil {
		t.Fatal(err)
	}
	create, ok := ParseCreateCharacterRequest(createPayload)
	if !ok || create.Class != "warlock" || create.Race != "human" || create.Gender != "masculine" || len(create.RawBody) != len(createPayload)-2 {
		t.Fatalf("create-character parser = %+v ok=%v", create, ok)
	}
	titanCreatePayload, err := hex.DecodeString("01f5c06070104870501051109113d111b11cb11cd11cefffeffff116510e702393b8ae96861e9d9efdbe5e1e5586ae4eaf1eac00")
	if err != nil {
		t.Fatal(err)
	}
	titanCreate, ok := ParseCreateCharacterRequest(titanCreatePayload)
	if !ok || titanCreate.Class != "titan" || titanCreate.Race != "human" || titanCreate.Gender != "masculine" || len(titanCreate.RawBody) != len(titanCreatePayload)-2 {
		t.Fatalf("titan create-character parser = %+v ok=%v", titanCreate, ok)
	}
	selectCharacter, ok := ParseSelectCharacterRequest([]byte{0x01, 0xf8, 0x20, 0x00, 0x00, 0x00, 0x0e, 0xf3, 0x5e, 0xc8, 0x00})
	if !ok || selectCharacter.CharacterKey != 0x200000000ef35ec8 || selectCharacter.Tail != 0 {
		t.Fatalf("select-character parser = %+v ok=%v", selectCharacter, ok)
	}
	change, ok := ParseChangeCharacterRequest([]byte{0x01, 0xf9, 0x00})
	if !ok || change.Tail != 0 {
		t.Fatalf("change-character parser = %+v ok=%v", change, ok)
	}
}

func TestRetailPrefaceResponseShape(t *testing.T) {
	payload := NewRetailPrefaceResponse([]byte{0xaa, 0xbb}).Marshal()
	if len(payload) != 130 {
		t.Fatalf("preface response len = %d, want 130", len(payload))
	}
	if got := hex.EncodeToString(payload[:12]); got != "00c844455354494e5901aabb" {
		t.Fatalf("preface response head = %s", got)
	}
}

func TestSelectedAccountEnvelopeRoundTrip(t *testing.T) {
	raw, err := hex.DecodeString("0001020304050607010000002500000002aabbcafebabe")
	if err != nil {
		t.Fatal(err)
	}
	req, err := ParseSelectedAccountRequest(raw)
	if err != nil {
		t.Fatal(err)
	}
	if req.Kind != SASendClientHeartbeat || req.Variant != 1 || !bytes.Equal(req.Body, []byte{0xaa, 0xbb}) {
		t.Fatalf("selected account request = %+v", req)
	}
	resp := SelectedAccountResponse{
		Variant:      req.Variant,
		ServiceToken: req.ServiceToken,
		RowKind:      0x05,
		Body:         []byte{0, 0, 0, 0, 0x15, 0x80},
	}
	if got := hex.EncodeToString(resp.Marshal()); got != "0100010203040506070000000500000006000000001580" {
		t.Fatalf("selected account response = %s", got)
	}
}

func TestServiceSelectBuilder(t *testing.T) {
	var token [8]byte
	copy(token[:], []byte{1, 2, 3, 4, 5, 6, 7, 8})
	payload := NewServiceSelectStatus(token, "locator").Marshal()
	if len(payload) != 139 {
		t.Fatalf("service select len = %d, want 139", len(payload))
	}
	if got := hex.EncodeToString(payload[:18]); got != "00c80201020304050607086c6f6361746f72" {
		t.Fatalf("service select head = %s", got)
	}
}

func TestActivityHandoffBuilder(t *testing.T) {
	status, err := NewActivityHandoffStatus(ActivityHandoffRequest{Token: 0xac61387500007531}, "127.0.0.1:30001")
	if err != nil {
		t.Fatal(err)
	}
	payload := status.Marshal()
	if len(payload) != 18 {
		t.Fatalf("handoff len = %d, want 18", len(payload))
	}
	if got := hex.EncodeToString(payload); got != "00c8ac613875000075317f00000100007531" {
		t.Fatalf("handoff payload = %s", got)
	}
}

func TestIdentityLookupStatusBuilder(t *testing.T) {
	request, err := hex.DecodeString("000107ff52504353335f374b434a3055495563550000000000000000000000000000000000000000")
	if err != nil {
		t.Fatal(err)
	}
	payload := NewIdentityLookupStatus(request, 0x4000000007bad13f).Marshal()
	if got, want := hex.EncodeToString(payload), "00c8"+hex.EncodeToString(request)+"4000000007bad13f"; got != want {
		t.Fatalf("identity lookup status = %s, want %s", got, want)
	}
	for _, length := range []int{40, 76, 112, 148, 256} {
		if !IsKnownIdentityLookupRequestLen(length) {
			t.Fatalf("identity lookup length %d rejected", length)
		}
	}
}

func TestActivityStateReportAndCapturedState(t *testing.T) {
	raw, err := hex.DecodeString("0024c0a80066020c00ff00ff000000ff00ff0000aa505f07020c280dfcf836cd0200000000000002")
	if err != nil {
		t.Fatal(err)
	}
	report, err := ParseActivityStateReport40(raw)
	if err != nil {
		t.Fatal(err)
	}
	if report.Marker != 0x24 || report.PrivateEndpoint.PortLE != 0x0c02 || report.PublicEndpoint.PortLE != 0x0c02 {
		t.Fatalf("activity report = %+v", report)
	}
	if !bytes.Equal(report.Marshal(), raw) {
		t.Fatalf("activity report roundtrip = %x, want %x", report.Marshal(), raw)
	}

	payload := make([]byte, 0x74)
	copy(payload[0x18:0x40], raw)
	binary.BigEndian.PutUint32(payload[0x68:0x6c], 0x0c020004)
	copy(payload[0x6c:0x70], []byte{3, 0xed, 0xf6, 0xcd})
	binary.BigEndian.PutUint32(payload[0x70:0x74], 0x50caaa8d)
	state, err := ParseCapturedActivityState116(payload)
	if err != nil {
		t.Fatal(err)
	}
	endpoint, err := SockAddrForEndpoint("127.0.0.1:3074")
	if err != nil {
		t.Fatal(err)
	}
	state.RewriteWorldEndpoint(endpoint)
	rewritten := state.Marshal()
	if got := hex.EncodeToString(rewritten[0x1a:0x20]); got != "7f000001020c" {
		t.Fatalf("private endpoint = %s", got)
	}
	if got := hex.EncodeToString(rewritten[0x6c:0x70]); got != "7f000001" {
		t.Fatalf("world IP = %s", got)
	}
}

func TestSyntheticActivityStateBuilders(t *testing.T) {
	mode4 := BuildActivityStateMode4()
	if len(mode4) != 0x74 || binary.BigEndian.Uint16(mode4[0x18:0x1a]) != 0x24 || binary.BigEndian.Uint16(mode4[0x6a:0x6c]) != 4 {
		t.Fatalf("mode4 payload malformed")
	}
	mode16 := BuildActivityStateMode16()
	if len(mode16) != 0x80 || binary.BigEndian.Uint16(mode16[0x18:0x1a]) != 0x24 || binary.BigEndian.Uint16(mode16[0x6a:0x6c]) != 0x10 {
		t.Fatalf("mode16 payload malformed")
	}
}

type oneByteReader struct {
	data []byte
}

func (r *oneByteReader) Read(p []byte) (int, error) {
	if len(r.data) == 0 {
		return 0, io.EOF
	}
	p[0] = r.data[0]
	r.data = r.data[1:]
	return 1, nil
}
