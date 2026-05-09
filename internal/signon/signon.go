package signon

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/bits"
	"net"
	"strings"

	"github.com/kallsyms/d1-server/internal/wire"
)

type Options struct {
	SiloID         uint64
	ContentVersion string
	SessionBlob    []byte
	RefreshSeconds uint64
	BAPIP          net.IP
	BAPPort        uint16
	DisableBAP     bool
}

func SuccessResponse(opts Options) []byte {
	if opts.SiloID == 0 {
		opts.SiloID = 1
	}
	if opts.ContentVersion == "" {
		opts.ContentVersion = "d1-local"
	}
	if opts.RefreshSeconds == 0 {
		opts.RefreshSeconds = 4 * 60 * 60
	}
	if len(opts.SessionBlob) == 0 {
		opts.SessionBlob = defaultSessionBlob()
	}
	if len(opts.SessionBlob) > 0x200 {
		opts.SessionBlob = opts.SessionBlob[:0x200]
	}
	if !opts.DisableBAP && opts.BAPIP == nil {
		opts.BAPIP = net.IPv4(127, 0, 0, 1)
	}
	if !opts.DisableBAP && opts.BAPPort == 0 {
		opts.BAPPort = 10000
	}

	success := wire.NewEncoder()
	success.Bytes(1, fixedBytes("d1-local-token-a", 0x10))
	success.Bytes(2, fixedBytes("d1-local-token-b", 0x10))
	success.Bytes(3, fixedBytes("d1-local-token-c", 0x10))
	success.Bytes(4, opts.SessionBlob)
	success.Varint(5, 0)
	if opts.DisableBAP {
		success.Varint(6, 0)
		success.Varint(7, 0)
	} else {
		success.Varint(6, uint64(signOnIPv4(opts.BAPIP)))
		success.Varint(7, uint64(opts.BAPPort))
	}
	success.Varint(11, opts.RefreshSeconds)

	root := wire.NewEncoder()
	root.Varint(1, 0)
	root.Bytes(2, success.BytesValue())
	root.Varint(5, opts.SiloID)
	root.Bytes(6, []byte(opts.ContentVersion))
	return root.BytesValue()
}

func signOnIPv4(ip net.IP) uint32 {
	ip4 := ip.To4()
	if ip4 == nil {
		ip4 = net.IPv4(127, 0, 0, 1).To4()
	}

	// The PS3 client byte-swaps success.field6 before storing the BAP address.
	// Emit the inverse value so the stored endpoint remains normal network order.
	return bits.ReverseBytes32(binary.BigEndian.Uint32(ip4))
}

func SessionBlobFromHexOrDefault(raw string) ([]byte, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return defaultSessionBlob(), nil
	}
	raw = strings.TrimPrefix(raw, "0x")
	decoded, err := hex.DecodeString(raw)
	if err != nil {
		return nil, err
	}
	if len(decoded) == 0 {
		return nil, fmt.Errorf("session blob must not be empty")
	}
	if len(decoded) > 0x200 {
		return nil, fmt.Errorf("session blob is %d bytes, max is 512", len(decoded))
	}
	return decoded, nil
}

func defaultSessionBlob() []byte {
	blob := make([]byte, 0x40)
	copy(blob, []byte("game_authority\x00d1-local-private-server\x00"))
	return blob
}

func fixedBytes(s string, size int) []byte {
	out := make([]byte, size)
	copy(out, []byte(s))
	return out
}
