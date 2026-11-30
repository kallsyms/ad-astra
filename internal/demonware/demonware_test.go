package demonware

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"strings"
	"testing"
)

func TestParseAuthRequest(t *testing.T) {
	t.Run("empty body returns defaults", func(t *testing.T) {
		got := ParseAuthRequest(nil)
		if got.AuthTask != 18 || got.IVSeed != 1 || got.TitleID != "5378" {
			t.Fatalf("unexpected defaults: %+v", got)
		}
		if got.Token != "" || len(got.DecodedToken) != 0 {
			t.Fatalf("expected empty token, got %q / %x", got.Token, got.DecodedToken)
		}
	})

	t.Run("valid envelope with object extra_data", func(t *testing.T) {
		rawToken := append(make([]byte, 64), []byte("guardian_one\x00rest")...)
		encoded := base64.StdEncoding.EncodeToString(rawToken)
		payload, err := json.Marshal(map[string]any{
			"auth_task": 42,
			"iv_seed":   987654321,
			"title_id":  "9999",
			"extra_data": map[string]any{
				"token":   encoded,
				"version": 1,
			},
		})
		if err != nil {
			t.Fatal(err)
		}

		got := ParseAuthRequest(payload)
		if got.AuthTask != 42 || got.IVSeed != 987654321 || got.TitleID != "9999" {
			t.Fatalf("unexpected parsed fields: %+v", got)
		}
		if got.Token != encoded {
			t.Fatalf("token = %q, want %q", got.Token, encoded)
		}
		if !bytes.Equal(got.DecodedToken, rawToken) {
			t.Fatalf("decoded token mismatch: got %x, want %x", got.DecodedToken, rawToken)
		}
	})

	t.Run("stringified numeric fields and stringified extra_data", func(t *testing.T) {
		rawToken := []byte("hello-token")
		encoded := base64.StdEncoding.EncodeToString(rawToken)
		extraStr, err := json.Marshal(map[string]string{"token": encoded})
		if err != nil {
			t.Fatal(err)
		}
		payload, err := json.Marshal(map[string]any{
			"auth_task":  "27",
			"iv_seed":    "55",
			"title_id":   "5378",
			"extra_data": string(extraStr),
		})
		if err != nil {
			t.Fatal(err)
		}

		got := ParseAuthRequest(payload)
		if got.AuthTask != 27 || got.IVSeed != 55 {
			t.Fatalf("unexpected parsed numeric fields: %+v", got)
		}
		if !bytes.Equal(got.DecodedToken, rawToken) {
			t.Fatalf("decoded token = %q, want %q", got.DecodedToken, rawToken)
		}
	})

	t.Run("truncated or malformed json returns defaults", func(t *testing.T) {
		got := ParseAuthRequest([]byte(`{"auth_task": 99, "iv_seed":`))
		if got.AuthTask != 18 || got.IVSeed != 1 || got.TitleID != "5378" {
			t.Fatalf("expected defaults for malformed JSON, got %+v", got)
		}
	})

	t.Run("invalid base64 token preserves envelope fields", func(t *testing.T) {
		payload := []byte(`{"auth_task":19,"iv_seed":7,"title_id":"5378","extra_data":{"token":"!!!not-base64!!!"}}`)
		got := ParseAuthRequest(payload)
		if got.AuthTask != 19 || got.IVSeed != 7 {
			t.Fatalf("envelope fields lost: %+v", got)
		}
		if got.Token != "!!!not-base64!!!" {
			t.Fatalf("token = %q", got.Token)
		}
		if len(got.DecodedToken) != 0 {
			t.Fatalf("expected empty DecodedToken for invalid base64, got %x", got.DecodedToken)
		}
	})
}

func TestNewClientTicketAndMarshal(t *testing.T) {
	var key [24]byte
	for i := range key {
		key[i] = byte(i + 1)
	}
	const now uint32 = 1700000000
	const userID uint64 = 0x0102030405060708

	ticket := NewClientTicket("cayde6", userID, key, now)
	raw := ticket.Marshal()

	if len(raw) != 0x91 {
		t.Fatalf("marshaled ClientTicket length = %#x, want 0x91", len(raw))
	}
	if gotMagic := binary.LittleEndian.Uint32(raw[0:4]); gotMagic != 0xefbdadde {
		t.Fatalf("little-endian magic = %#x, want 0xefbdadde", gotMagic)
	}
	if gotIssued := binary.BigEndian.Uint32(raw[9:13]); gotIssued != now {
		t.Fatalf("issued_at = %d, want %d", gotIssued, now)
	}
	if gotExpires := binary.BigEndian.Uint32(raw[13:17]); gotExpires != now+30000 {
		t.Fatalf("expires_at = %d, want %d", gotExpires, now+30000)
	}
	if gotUserID := binary.BigEndian.Uint64(raw[25:33]); gotUserID != userID {
		t.Fatalf("user_id = %#x, want %#x", gotUserID, userID)
	}
	if !bytes.HasPrefix(raw[33:97], []byte("cayde6\x00")) {
		t.Fatalf("username field = %q", raw[33:45])
	}
	if !bytes.Equal(raw[97:121], key[:]) {
		t.Fatalf("session key mismatch: got %x, want %x", raw[97:121], key[:])
	}
	if !bytes.Equal(raw[len(raw)-6:], []byte{'D', '1', 'P', 'S', '3', 0}) {
		t.Fatalf("service suffix = %q", raw[len(raw)-6:])
	}

	// Oversized username truncates cleanly to 64 bytes without panicking.
	longName := strings.Repeat("a", 80)
	longTicket := NewClientTicket(longName, userID, key, now)
	if string(longTicket.Username[:]) != strings.Repeat("a", 64) {
		t.Fatalf("oversized username not truncated to 64 bytes")
	}
}

func TestNewServerTicketAndMarshal(t *testing.T) {
	var key [24]byte
	for i := range key {
		key[i] = byte(0xA0 + i)
	}
	const seed uint64 = 0x1122334455667788

	ticket := NewServerTicket(key, seed)
	raw := ticket.Marshal()

	if len(raw) != 0x80 {
		t.Fatalf("marshaled ServerTicket length = %#x, want 0x80", len(raw))
	}
	if !bytes.HasPrefix(raw[:32], []byte("d1-local-server-ticket\x00")) {
		t.Fatalf("label = %q", raw[:32])
	}
	if !bytes.Equal(raw[32:56], key[:]) {
		t.Fatalf("session key mismatch: got %x, want %x", raw[32:56], key[:])
	}
	if gotSeed := binary.BigEndian.Uint64(raw[120:128]); gotSeed != seed {
		t.Fatalf("iv_seed = %#x, want %#x", gotSeed, seed)
	}
}

func TestTokenUsername(t *testing.T) {
	validToken := append(make([]byte, 64), []byte("ikora_rey\x00trailing")...)
	noNullToken := append(make([]byte, 64), []byte("unterminated")...)
	emptyNameToken := append(make([]byte, 64), 0, 'x')

	cases := []struct {
		name  string
		token []byte
		want  string
	}{
		{name: "valid null-terminated username", token: validToken, want: "ikora_rey"},
		{name: "empty token", token: nil, want: "d1-local"},
		{name: "too short token", token: make([]byte, 64), want: "d1-local"},
		{name: "missing null terminator", token: noNullToken, want: "d1-local"},
		{name: "empty username at offset 64", token: emptyNameToken, want: "d1-local"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := TokenUsername(tc.token); got != tc.want {
				t.Fatalf("TokenUsername() = %q, want %q", got, tc.want)
			}
		})
	}

	// AuthRequest.ClientTicket prefers explicit Username over DecodedToken.
	req := AuthRequest{
		UserID:       7,
		DecodedToken: validToken,
	}
	fromToken := req.ClientTicket(100)
	if !bytes.HasPrefix(fromToken.Username[:], []byte("ikora_rey\x00")) {
		t.Fatalf("expected token username, got %q", fromToken.Username[:16])
	}
	req.Username = "zavala"
	overridden := req.ClientTicket(100)
	if !bytes.HasPrefix(overridden.Username[:], []byte("zavala\x00")) {
		t.Fatalf("expected override username, got %q", overridden.Username[:16])
	}
}
