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
	SiloID          uint64
	ContentVersion  string
	SessionBlob     []byte
	RefreshSeconds  uint64
	FeatureFlags    uint32
	FeatureFlagsSet bool
	Mode            string
	BAPIP           net.IP
	BAPPort         uint16
	DisableBAP      bool
}

const (
	ModeSuccess                 = "success"
	ModeAccountDetail           = "account-detail"
	ModeAccountDetailOnce       = "account-detail-once"
	ModeAccountDetailMatrix     = "account-detail-matrix"
	ModeAccountDetailMatrixOnce = "account-detail-matrix-once"
)

func Response(opts Options, attempt uint64) []byte {
	switch opts.Mode {
	case ModeAccountDetail:
		return AccountDetailResponse(opts)
	case ModeAccountDetailOnce:
		if attempt == 1 {
			return AccountDetailResponse(opts)
		}
	case ModeAccountDetailMatrix:
		return AccountDetailMatrixResponse(opts)
	case ModeAccountDetailMatrixOnce:
		if attempt == 1 {
			return AccountDetailMatrixResponse(opts)
		}
	}
	return SuccessResponse(opts)
}

func AccountDetailResponse(opts Options) []byte {
	if opts.SiloID == 0 {
		opts.SiloID = 1
	}
	if opts.ContentVersion == "" {
		opts.ContentVersion = "d1-local"
	}
	opts.FeatureFlags = normalizedFeatureFlags(opts)

	detail := wire.NewEncoder()
	detail.Varint(1, 0)
	detail.Varint(2, 0)
	detail.Varint(3, opts.RefreshSeconds)
	detail.Varint(5, 1)
	detail.Bytes(4, fixedBytes("d1-local-account-ready", 0x100))

	return accountDetailRoot(opts, detail.BytesValue())
}

func AccountDetailMatrixResponse(opts Options) []byte {
	if opts.RefreshSeconds == 0 {
		opts.RefreshSeconds = 4 * 60 * 60
	}

	detail := wire.NewEncoder()
	detail.Varint(1, 0)
	detail.Varint(2, 0)
	detail.Varint(3, opts.RefreshSeconds)

	// Diagnostic only: schema DAT_011d2480 says field 5 is the one-byte detail
	// status flag copied from r1+0x3f8. Emit it before field 4 because field 4's
	// schema type is not a normal length-delimited string and may stop parsing.
	detail.Varint(5, 1)
	detail.Fixed32(5, 1)
	detail.Fixed64(5, 1)
	detail.Bytes(5, []byte{1})

	detail.Bytes(4, fixedBytes("d1-local-account-ready", 0x100))
	detail.Varint(6, 1)
	detail.Fixed32(6, 1)
	detail.Fixed64(6, 1)
	detail.Bytes(6, []byte{1, 0, 0, 0})
	detail.Bytes(7, fixedBytes("d1-local-detail-extra", 0x104))

	return accountDetailRoot(opts, detail.BytesValue())
}

func accountDetailRoot(opts Options, detail []byte) []byte {
	if opts.SiloID == 0 {
		opts.SiloID = 1
	}
	if opts.ContentVersion == "" {
		opts.ContentVersion = "d1-local"
	}
	opts.FeatureFlags = normalizedFeatureFlags(opts)

	root := wire.NewEncoder()
	root.Varint(1, 1)
	root.Bytes(3, detail)
	root.Varint(5, opts.SiloID)
	root.Bytes(6, []byte(opts.ContentVersion))
	root.Varint(8, uint64(opts.FeatureFlags))
	return root.BytesValue()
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
	opts.FeatureFlags = normalizedFeatureFlags(opts)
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
	root.Varint(8, uint64(opts.FeatureFlags))
	return root.BytesValue()
}

func normalizedFeatureFlags(opts Options) uint32 {
	if opts.FeatureFlagsSet {
		return opts.FeatureFlags
	}
	if opts.FeatureFlags == 0 {
		return 0x10
	}
	return opts.FeatureFlags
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
