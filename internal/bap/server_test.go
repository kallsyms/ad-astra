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
	list := oneRecordListPayload(true)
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
	if got := binary.BigEndian.Uint32(list[21:25]); got != 0 {
		t.Fatalf("0x7b child count = %d, want 0", got)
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
}

func TestBuildBootstrapWith14Modes(t *testing.T) {
	tests := []struct {
		mode string
		want uint32
	}{
		{mode: "direct-bootstrap-valid-14-zero", want: 0},
		{mode: "direct-bootstrap-valid-14-minus1", want: 0xffffffff},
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
