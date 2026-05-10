package bap

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/binary"
	"encoding/hex"
	"testing"
)

func TestLoginResponseShape(t *testing.T) {
	reply := loginResponse()
	if got := reply[0:2]; got[0] != 0x01 || got[1] != 0x02 {
		t.Fatalf("unexpected frame prefix %x", got)
	}

	bodyLen := binary.BigEndian.Uint32(reply[2:6])
	if int(bodyLen) != len(reply)-6 {
		t.Fatalf("body length = %d, want %d", bodyLen, len(reply)-6)
	}
	if got := binary.BigEndian.Uint16(reply[6:8]); got != 0x1a {
		t.Fatalf("message id = %#x, want 0x1a", got)
	}
	if got := binary.BigEndian.Uint16(reply[12:14]); got != 200 {
		t.Fatalf("status = %d, want 200", got)
	}

	remaining := reply[14:]
	blobLen := binary.BigEndian.Uint32(remaining[0:4])
	if int(blobLen) != len(remaining)-4 {
		t.Fatalf("blob length prefix = %d, want %d", blobLen, len(remaining)-4)
	}
	if blobLen > 0x5c {
		t.Fatalf("blob length = %#x, want <= 0x5c", blobLen)
	}
	if got := blobLen - 0x30; got%0x10 != 0 {
		t.Fatalf("encrypted blob body length = %#x, want AES block aligned", got)
	}

	iv := remaining[4:20]
	if got := string(iv[:15]); got != "d1-local-bap-iv" || iv[15] != 0 {
		t.Fatalf("iv = %x, want d1-local-bap-iv followed by NUL", iv)
	}
}

func TestOpenObservedClientEncryptedFrame(t *testing.T) {
	frame, err := hex.DecodeString("010100000016c3486628987510353689c5b060be6285b504eb4e1518")
	if err != nil {
		t.Fatal(err)
	}
	body := frame[6:]
	plaintext, err := newSessionCrypto().openClientFrame(body[:bapGCMTagSize], body[bapGCMTagSize:])
	if err != nil {
		t.Fatal(err)
	}
	if got := binary.BigEndian.Uint16(plaintext[0:2]); got == 0 {
		t.Fatalf("decoded empty BAP message id from plaintext %x", plaintext)
	}
	t.Logf("plaintext=%x", plaintext)
}

func TestEncryptedAppPushShape(t *testing.T) {
	crypto := newSessionCrypto()
	nonce := append([]byte(nil), crypto.txNonce...)
	frame, err := encryptedAppPush(&crypto, 0x12d, 7, []byte{0xaa, 0xbb})
	if err != nil {
		t.Fatal(err)
	}
	if got := frame[0:2]; got[0] != 0x01 || got[1] != 0x01 {
		t.Fatalf("unexpected encrypted frame prefix %x", got)
	}
	bodyLen := binary.BigEndian.Uint32(frame[2:6])
	if int(bodyLen) != len(frame)-6 {
		t.Fatalf("body length = %d, want %d", bodyLen, len(frame)-6)
	}

	body := frame[6:]
	plaintext := openServerFrameForTest(t, crypto.key, nonce, body[:bapGCMTagSize], body[bapGCMTagSize:])
	if got := binary.BigEndian.Uint16(plaintext[0:2]); got != 0x11 {
		t.Fatalf("message id = %#x, want 0x11", got)
	}
	if got := binary.BigEndian.Uint32(plaintext[2:6]); got != 0 {
		t.Fatalf("context = %#x, want 0", got)
	}

	payload := plaintext[6:]
	if got := payload[0]; got != 1 {
		t.Fatalf("application wrapper marker = %#x, want 1", got)
	}
	if got := binary.BigEndian.Uint32(payload[1:5]); got != 0x12d {
		t.Fatalf("application push id = %#x, want 0x12d", got)
	}
	if got := binary.BigEndian.Uint32(payload[5:9]); got != 2 {
		t.Fatalf("application payload length = %d, want 2", got)
	}
	if got := binary.BigEndian.Uint32(payload[9:13]); got != 7 {
		t.Fatalf("application sequence = %d, want 7", got)
	}
	if got := hex.EncodeToString(payload[13:]); got != "aabb" {
		t.Fatalf("application payload = %s, want aabb", got)
	}
}

func TestParserValidPayloadShapes(t *testing.T) {
	list := oneRecordListPayload(true, 0)
	if len(list) != 25 {
		t.Fatalf("0x7b one-record payload length = %#x, want 0x19", len(list))
	}
	if got := binary.BigEndian.Uint32(list[0:4]); got != 1 {
		t.Fatalf("0x7b record count = %d, want 1", got)
	}
	if got := binary.BigEndian.Uint32(list[4:8]); got != 1 {
		t.Fatalf("0x7b record id = %d, want 1", got)
	}
	if got := binary.BigEndian.Uint64(list[8:16]); got != 1 {
		t.Fatalf("0x7b record key = %d, want 1", got)
	}
	if got := list[20]; got != 0 {
		t.Fatalf("0x7b default record flags = %#x, want 0", got)
	}
	if got := binary.BigEndian.Uint32(list[21:25]); got != 0 {
		t.Fatalf("0x7b child count = %d, want 0", got)
	}
	flagged := oneRecordListPayload(true, 1)
	if got := flagged[20]; got != 1 {
		t.Fatalf("0x7b flagged record flags = %#x, want bit 0 set", got)
	}

	compact := compactRecordPayload(true)
	if len(compact) != 0x0e {
		t.Fatalf("0x7c compact payload length = %#x, want 0x0e", len(compact))
	}
	if got := binary.BigEndian.Uint32(compact[0:4]); got != 1 {
		t.Fatalf("0x7c record id = %d, want 1", got)
	}
	if got := binary.BigEndian.Uint64(compact[4:12]); got != 1 {
		t.Fatalf("0x7c record key = %d, want 1", got)
	}

	nine := compactNinePayload(0, 0xffffffff)
	if len(nine) != 9 {
		t.Fatalf("compact nine payload length = %#x, want 9", len(nine))
	}
	if got := binary.BigEndian.Uint32(nine[1:5]); got != 0xffffffff {
		t.Fatalf("compact nine payload value = %#x, want 0xffffffff", got)
	}

	bind := parentBindPayload(4, 1, 2)
	if len(bind) != 0x11 {
		t.Fatalf("parent bind payload length = %#x, want 0x11", len(bind))
	}
	if bind[0] != 4 {
		t.Fatalf("parent bind type = %#x, want 4", bind[0])
	}
	if got := binary.BigEndian.Uint64(bind[8:16]); got != 1 {
		t.Fatalf("parent bind key = %#x, want 1", got)
	}
	if bind[0x10] != 2 {
		t.Fatalf("parent bind state arg = %#x, want 2", bind[0x10])
	}

	snapshot := parentSnapshotPayload(4, 1, 0, 1)
	if len(snapshot) != 25 {
		t.Fatalf("parent snapshot payload length = %#x, want 25", len(snapshot))
	}
	if got := binary.BigEndian.Uint32(snapshot[4:8]); got != 4 {
		t.Fatalf("parent snapshot type = %#x, want 4", got)
	}
	if got := binary.BigEndian.Uint64(snapshot[8:16]); got != 1 {
		t.Fatalf("parent snapshot key = %#x, want 1", got)
	}
	if snapshot[20] != 1 {
		t.Fatalf("parent snapshot flags = %#x, want 1", snapshot[20])
	}

	mode4 := mode4ActivityPayload()
	if len(mode4) != 0x74 {
		t.Fatalf("0x12d mode-4 payload length = %#x, want 0x74", len(mode4))
	}
	if got := binary.BigEndian.Uint16(mode4[0x18:0x1a]); got != 0x24 {
		t.Fatalf("0x12d field at 0x18 = %#x, want 0x24", got)
	}
	if got := binary.BigEndian.Uint16(mode4[0x6a:0x6c]); got != 4 {
		t.Fatalf("0x12d mode field = %#x, want 4", got)
	}

	mode16 := mode16ActivityPayload()
	if len(mode16) != 0x80 {
		t.Fatalf("0x12d mode-16 payload length = %#x, want 0x80", len(mode16))
	}
	if got := binary.BigEndian.Uint16(mode16[0x18:0x1a]); got != 0x24 {
		t.Fatalf("0x12d mode-16 field at 0x18 = %#x, want 0x24", got)
	}
	if got := binary.BigEndian.Uint16(mode16[0x6a:0x6c]); got != 0x10 {
		t.Fatalf("0x12d mode-16 mode field = %#x, want 0x10", got)
	}
	if got := binary.BigEndian.Uint16(mode16[0x6c:0x6e]); got != 1 {
		t.Fatalf("0x12d mode-16 selected id = %#x, want 1", got)
	}
	if got := binary.BigEndian.Uint32(mode16[0x7c:0x80]); got != 1 {
		t.Fatalf("0x12d mode-16 record key = %#x, want 1", got)
	}
}

func TestBuildBootstrapWith14Modes(t *testing.T) {
	tests := []struct {
		mode string
		want uint32
	}{
		{mode: "direct-bootstrap-valid-14-zero", want: 0},
		{mode: "direct-bootstrap-valid-14-minus1", want: 0xffffffff},
		{mode: "direct-bootstrap-valid16-14-zero", want: 0},
	}

	for _, tt := range tests {
		pushes, err := buildPushes(tt.mode, "")
		if err != nil {
			t.Fatalf("%s build failed: %v", tt.mode, err)
		}
		if len(pushes) != 5 {
			t.Fatalf("%s push count = %d, want 5", tt.mode, len(pushes))
		}
		last := pushes[len(pushes)-1]
		if last.bapID != 0x14 {
			t.Fatalf("%s last push id = %#x, want 0x14", tt.mode, last.bapID)
		}
		if got := binary.BigEndian.Uint32(last.payload[1:5]); got != tt.want {
			t.Fatalf("%s 0x14 value = %#x, want %#x", tt.mode, got, tt.want)
		}
	}

	pushes, err := buildPushes("direct-bootstrap-valid-14-zero-12d16", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14-zero-12d16 build failed: %v", err)
	}
	if len(pushes) != 5 {
		t.Fatalf("direct-bootstrap-valid-14-zero-12d16 push count = %d, want 5", len(pushes))
	}
	if got := pushes[3].bapID; got != 0x14 {
		t.Fatalf("direct-bootstrap-valid-14-zero-12d16 fourth push id = %#x, want 0x14", got)
	}
	if got := binary.BigEndian.Uint32(pushes[3].payload[1:5]); got != 0 {
		t.Fatalf("direct-bootstrap-valid-14-zero-12d16 0x14 value = %#x, want 0", got)
	}
	if got := pushes[4].bapID; got != 0x12d {
		t.Fatalf("direct-bootstrap-valid-14-zero-12d16 final push id = %#x, want 0x12d", got)
	}
	if len(pushes[4].payload) != 0x80 {
		t.Fatalf("direct-bootstrap-valid-14-zero-12d16 0x12d payload len = %#x, want 0x80", len(pushes[4].payload))
	}

	pushes, err = buildPushes("direct-bootstrap-valid-12d4-14-zero-12d16", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-12d4-14-zero-12d16 build failed: %v", err)
	}
	if len(pushes) != 6 {
		t.Fatalf("direct-bootstrap-valid-12d4-14-zero-12d16 push count = %d, want 6", len(pushes))
	}
	if got := pushes[3].bapID; got != 0x12d {
		t.Fatalf("direct-bootstrap-valid-12d4-14-zero-12d16 fourth push id = %#x, want 0x12d", got)
	}
	if len(pushes[3].payload) != 0x74 {
		t.Fatalf("direct-bootstrap-valid-12d4-14-zero-12d16 mode4 payload len = %#x, want 0x74", len(pushes[3].payload))
	}
	if got := pushes[4].bapID; got != 0x14 {
		t.Fatalf("direct-bootstrap-valid-12d4-14-zero-12d16 fifth push id = %#x, want 0x14", got)
	}
	if got := pushes[5].bapID; got != 0x12d {
		t.Fatalf("direct-bootstrap-valid-12d4-14-zero-12d16 sixth push id = %#x, want 0x12d", got)
	}
	if len(pushes[5].payload) != 0x80 {
		t.Fatalf("direct-bootstrap-valid-12d4-14-zero-12d16 mode16 payload len = %#x, want 0x80", len(pushes[5].payload))
	}

	pushes, err = buildPushes("direct-bootstrap-valid-2c4-7b4-14-zero", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-2c4-7b4-14-zero build failed: %v", err)
	}
	if len(pushes) != 6 {
		t.Fatalf("direct-bootstrap-valid-2c4-7b4-14-zero push count = %d, want 6", len(pushes))
	}
	if got := pushes[2].bapID; got != 0x11 {
		t.Fatalf("direct-bootstrap-valid-2c4-7b4-14-zero third push BAP id = %#x, want 0x11", got)
	}
	if got := pushes[2].appID; got != 0x2c {
		t.Fatalf("direct-bootstrap-valid-2c4-7b4-14-zero third push app id = %#x, want 0x2c", got)
	}
	if !pushes[2].appWrapper {
		t.Fatalf("direct-bootstrap-valid-2c4-7b4-14-zero third push should use app wrapper")
	}
	if got := pushes[3].bapID; got != 0x7b {
		t.Fatalf("direct-bootstrap-valid-2c4-7b4-14-zero fourth push id = %#x, want 0x7b", got)
	}
	if got := pushes[5].bapID; got != 0x14 {
		t.Fatalf("direct-bootstrap-valid-2c4-7b4-14-zero final push id = %#x, want 0x14", got)
	}

	pushes, err = buildPushes("direct-bootstrap-valid-14bind-7b4", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4 build failed: %v", err)
	}
	if len(pushes) != 5 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4 push count = %d, want 5", len(pushes))
	}
	if got := pushes[3].bapID; got != 0x14 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4 fourth push id = %#x, want 0x14", got)
	}
	if got := pushes[4].bapID; got != 0x7b {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4 final push id = %#x, want 0x7b", got)
	}
	if got := binary.BigEndian.Uint32(pushes[4].payload[0:4]); got != 1 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4 0x7b record count = %#x, want 1", got)
	}
	if got := binary.BigEndian.Uint32(pushes[4].payload[4:8]); got != 4 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4 0x7b parent type = %#x, want 4", got)
	}

	pushes, err = buildPushes("direct-bootstrap-valid-14bind-7b4-childraw", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childraw build failed: %v", err)
	}
	if len(pushes) != 5 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childraw push count = %d, want 5", len(pushes))
	}
	childPayload := pushes[4].payload
	if got := binary.BigEndian.Uint32(childPayload[21:25]); got != 1 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childraw child count = %#x, want 1", got)
	}
	if got := binary.BigEndian.Uint32(childPayload[25:29]); got != 0x80801732 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childraw child type = %#x, want 0x80801732", got)
	}
	if got := binary.BigEndian.Uint64(childPayload[29:37]); got != 1 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childraw child key = %#x, want 1", got)
	}
	if got := binary.BigEndian.Uint32(childPayload[37:41]); got != 0x78 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childraw child body len = %#x, want 0x78", got)
	}

	pushes, err = buildPushes("direct-bootstrap-valid-14bind-7b4-childkey", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childkey build failed: %v", err)
	}
	if len(pushes) != 5 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childkey push count = %d, want 5", len(pushes))
	}
	childPayload = pushes[4].payload
	if got := binary.BigEndian.Uint32(childPayload[21:25]); got != 1 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childkey child count = %#x, want 1", got)
	}
	if got := binary.BigEndian.Uint32(childPayload[25:29]); got != 0x80801732 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childkey child type = %#x, want 0x80801732", got)
	}
	if got := binary.BigEndian.Uint32(childPayload[37:41]); got != 9 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childkey child body len = %#x, want 9", got)
	}
	if got := hex.EncodeToString(childPayload[41:50]); got != "800000000000000080" {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childkey child body = %s, want minimal key bitstream", got)
	}

	pushes, err = buildPushes("direct-bootstrap-valid-14bind-7b4-childkey-nopres", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childkey-nopres build failed: %v", err)
	}
	childPayload = pushes[4].payload
	if got := binary.BigEndian.Uint32(childPayload[37:41]); got != 8 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childkey-nopres child body len = %#x, want 8", got)
	}
	if got := hex.EncodeToString(childPayload[41:49]); got != "0000000000000001" {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childkey-nopres child body = %s, want raw key body", got)
	}

	pushes, err = buildPushes("direct-bootstrap-valid-14bind-7b4-childkey-delta", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childkey-delta build failed: %v", err)
	}
	if len(pushes) != 6 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childkey-delta push count = %d, want 6", len(pushes))
	}
	if got := pushes[4].bapID; got != 0x7b {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childkey-delta promotion push id = %#x, want 0x7b", got)
	}
	if got := pushes[4].payload[20]; got != 1 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childkey-delta promotion flags = %#x, want 1", got)
	}
	childPayload = pushes[5].payload
	if got := binary.BigEndian.Uint32(childPayload[16:20]); got != 1 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childkey-delta child sequence = %#x, want 1", got)
	}
	if got := childPayload[20]; got != 0 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childkey-delta child flags = %#x, want 0", got)
	}
	if got := hex.EncodeToString(childPayload[41:50]); got != "800000000000000080" {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childkey-delta child body = %s, want minimal key bitstream", got)
	}

	pushes, err = buildPushes("direct-bootstrap-valid-14bind-7b4-childschema", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childschema build failed: %v", err)
	}
	if len(pushes) != 5 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childschema push count = %d, want 5", len(pushes))
	}
	childPayload = pushes[4].payload
	if got := binary.BigEndian.Uint32(childPayload[25:29]); got != type4Class2ChildHeaderToken {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childschema child type = %#x, want %#x", got, type4Class2ChildHeaderToken)
	}
	if got := hex.EncodeToString(childPayload[41:50]); got != "800000000000000080" {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childschema child body = %s, want minimal key bitstream", got)
	}

	pushes, err = buildPushes("direct-bootstrap-valid-14bind-7b4-childschema-delta", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childschema-delta build failed: %v", err)
	}
	if len(pushes) != 6 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childschema-delta push count = %d, want 6", len(pushes))
	}
	childPayload = pushes[5].payload
	if got := binary.BigEndian.Uint32(childPayload[16:20]); got != 1 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childschema-delta child sequence = %#x, want 1", got)
	}
	if got := binary.BigEndian.Uint32(childPayload[25:29]); got != type4Class2ChildHeaderToken {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childschema-delta child type = %#x, want %#x", got, type4Class2ChildHeaderToken)
	}

	pushes, err = buildPushes("direct-bootstrap-valid-14bind-7b4-childschema-full-delta", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childschema-full-delta build failed: %v", err)
	}
	if len(pushes) != 6 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childschema-full-delta push count = %d, want 6", len(pushes))
	}
	childPayload = pushes[5].payload
	if got := binary.BigEndian.Uint32(childPayload[25:29]); got != type4Class2ChildHeaderToken {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childschema-full-delta child type = %#x, want %#x", got, type4Class2ChildHeaderToken)
	}
	if got := binary.BigEndian.Uint32(childPayload[37:41]); got != uint32(len(type4Class2FullBody())) {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childschema-full-delta child body len = %#x, want full body len", got)
	}
	if got := hex.EncodeToString(childPayload[41:74]); got != "8000000000000000c0000000000000006e00000007000000038001c000cc000901" {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childschema-full-delta child body = %s, want full schema trial body", got)
	}
}

func TestBuildRawAuthTrampolineMode(t *testing.T) {
	pushes, err := buildPushes("direct-raw-auth-trampoline", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(pushes) != 4 {
		t.Fatalf("push count = %d, want 4", len(pushes))
	}
	if got := pushes[2].bapID; got != 0x14 {
		t.Fatalf("third push id = %#x, want 0x14", got)
	}
	if got := hex.EncodeToString(pushes[2].payload[:3]); got != "000000" {
		t.Fatalf("raw 0x1d selector bytes = %s, want 000000", got)
	}
	if got := pushes[3].bapID; got != 0x12d {
		t.Fatalf("fourth push id = %#x, want 0x12d", got)
	}
	if len(pushes[3].payload) != 0x74 {
		t.Fatalf("raw 0x1e carrier payload length = %#x, want 0x74", len(pushes[3].payload))
	}
	if got := hex.EncodeToString(pushes[3].payload[:3]); got != "000000" {
		t.Fatalf("raw 0x1e selector bytes = %s, want 000000", got)
	}
	if got := string(pushes[3].payload[0x10:0x18]); got != "d1local0" {
		t.Fatalf("raw 0x1e token = %q, want d1local0", got)
	}
}

func TestBuildRawAuthCombined14Mode(t *testing.T) {
	pushes, err := buildPushes("direct-raw-auth-combined14", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(pushes) != 3 {
		t.Fatalf("push count = %d, want 3", len(pushes))
	}
	if got := pushes[2].bapID; got != 0x14 {
		t.Fatalf("third push id = %#x, want 0x14", got)
	}
	if got := hex.EncodeToString(pushes[2].payload[:3]); got != "000000" {
		t.Fatalf("raw 0x1d selector bytes = %s, want 000000", got)
	}
}

func openServerFrameForTest(t *testing.T, key []byte, nonce []byte, tag []byte, ciphertext []byte) []byte {
	t.Helper()
	block, err := aes.NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	gcm, err := cipher.NewGCMWithTagSize(block, bapGCMTagSize)
	if err != nil {
		t.Fatal(err)
	}
	sealed := make([]byte, 0, len(ciphertext)+len(tag))
	sealed = append(sealed, ciphertext...)
	sealed = append(sealed, tag...)
	plaintext, err := gcm.Open(nil, nonce, sealed, nil)
	if err != nil {
		t.Fatal(err)
	}
	return plaintext
}
