package signon

import (
	"crypto/rand"
	"encoding/binary"
	"math/bits"
	"net"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/internal/wire"
)

const DefaultRefreshSeconds uint64 = 4 * 60 * 60

type Options struct {
	// Optional session metadata. NormalizeOptions supplies the current clock and
	// refresh policy; callers may inject explicit timestamps for deterministic use.
	ServerTime           time.Time
	SessionExpires       time.Time
	RetailRefreshSeconds uint64
	RootFeatureFlags     *uint32

	SiloID            uint64
	ContentVersion    string
	SessionBlob       []byte
	RefreshSeconds    uint64
	FeatureFlags      uint32
	FeatureFlagsSet   bool
	SuppressRootFlags bool
	Mode              string
	BAPIP             net.IP
	// ObservedClientIP is root field 14, in network byte order. Unlike the
	// advertised BAP endpoint, it has no default and is omitted unless IPv4.
	ObservedClientIP     net.IP
	BAPPort              uint16
	DisableBAP           bool
	RetailContent        bool
	RetailKeys           bool
	RetailRoot           bool
	RetailContentBaseURL string
	RetailContentPath    string
}

const (
	ModeSuccess           = "success"
	ModeAccountDetail     = "account-detail"
	ModeAccountDetailOnce = "account-detail-once"
)

func ResponseForRequest(opts Options, attempt uint64, requestBody []byte) []byte {
	if SignOnOptOutRequest(requestBody) {
		opts.SuppressRootFlags = true
	}
	return Response(opts, attempt)
}

func SignOnOptOutRequest(body []byte) bool {
	fields, err := wire.Parse(body)
	if err != nil {
		return false
	}
	for _, field := range fields {
		if field.Number == 11 && field.Type == wire.TypeBytes && len(field.Bytes) == 0 {
			return true
		}
	}
	return false
}

func Response(opts Options, attempt uint64) []byte {
	switch opts.Mode {
	case ModeAccountDetail:
		return AccountDetailResponse(opts)
	case ModeAccountDetailOnce:
		if attempt == 1 {
			return AccountDetailResponse(opts)
		}

	}
	return SuccessResponse(opts)
}

func AccountDetailResponse(opts Options) []byte {
	opts = NormalizeOptions(opts)
	opts.FeatureFlags = normalizedFeatureFlags(opts)

	detail := wire.NewEncoder()
	detail.Varint(1, 0)
	detail.Varint(2, 0)
	detail.Varint(3, opts.RefreshSeconds)
	detail.Varint(5, 1)
	// Diagnostic compatibility only: native field 4 uses a nonstandard blob
	// codec that is not recovered. This mode is not used by live authentication.
	detail.Bytes(4, fixedBytes("d1-local-account-ready", 0x100))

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
	if opts.RetailContent {
		root.Bytes(4, retailContentConfig(opts))
	}
	root.Varint(5, opts.SiloID)
	root.Bytes(6, []byte(opts.ContentVersion))
	root.Varint(8, uint64(opts.FeatureFlags))
	return root.BytesValue()
}

func SuccessResponse(opts Options) []byte {
	opts = NormalizeOptions(opts)
	if opts.SiloID == 0 {
		opts.SiloID = 1
	}
	if opts.ContentVersion == "" {
		opts.ContentVersion = "d1-local"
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

	success := successPayload(opts)

	root := wire.NewEncoder()
	root.Varint(1, 0)
	root.Bytes(2, success)
	if opts.RetailContent || opts.RetailRoot {
		if opts.RetailContent {
			root.Bytes(4, retailContentConfig(opts))
		}
		root.Varint(5, retailRootMetadata.SiloID)
		root.Bytes(6, []byte(opts.ContentVersion))
		if !opts.SuppressRootFlags {
			flags := uint64(8)
			if opts.RootFeatureFlags != nil {
				flags = uint64(*opts.RootFeatureFlags)
			}
			root.Varint(8, flags)
		}
		root.Bytes(10, retailRootParameters.Marshal())
		root.Varint(12, uint64(opts.ServerTime.Unix()))
		root.Bytes(13, []byte(retailRootMetadata.Environment))
		if ip := opts.ObservedClientIP.To4(); ip != nil {
			root.Varint(14, uint64(binary.BigEndian.Uint32(ip)))
		}
		return root.BytesValue()
	}
	root.Varint(5, opts.SiloID)
	root.Bytes(6, []byte(opts.ContentVersion))
	if !opts.SuppressRootFlags {
		root.Varint(8, uint64(opts.FeatureFlags))
	}
	return root.BytesValue()
}

func successPayload(opts Options) []byte {
	success := wire.NewEncoder()
	if opts.RetailContent || opts.RetailKeys {
		success.Bytes(1, nil)
		key, macKey := bapwire.DefaultTokenKeys()
		success.Bytes(2, key)
		success.Bytes(3, macKey)
		success.Bytes(4, opts.SessionBlob)
		success.Varint(5, uint64(opts.SessionExpires.Unix()))
		if opts.DisableBAP {
			success.Varint(6, 0)
			success.Varint(7, 0)
		} else {
			success.Varint(6, uint64(signOnIPv4(opts.BAPIP)))
			success.Varint(7, uint64(opts.BAPPort))
		}
		success.Bytes(9, retailSessionParameters.Marshal())
		success.Varint(11, opts.RetailRefreshSeconds)
		return success.BytesValue()
	}

	success.Bytes(1, fixedBytes("d1-local-token-a", 0x10))
	success.Bytes(2, fixedBytes("d1-local-token-b", 0x10))
	success.Bytes(3, fixedBytes("d1-local-token-c", 0x10))
	success.Bytes(4, opts.SessionBlob)
	expires := uint64(0)
	if !opts.SessionExpires.IsZero() {
		expires = uint64(opts.SessionExpires.Unix())
	}
	success.Varint(5, expires)
	if opts.DisableBAP {
		success.Varint(6, 0)
		success.Varint(7, 0)
	} else {
		success.Varint(6, uint64(signOnIPv4(opts.BAPIP)))
		success.Varint(7, uint64(opts.BAPPort))
	}
	success.Varint(11, opts.RefreshSeconds)
	return success.BytesValue()
}

const retailContentBaseURL = "http://cdn.deadorbit.net/retail"
const retailContentPath = "/content_manifest/Playstation3/English/Digital/51273-14-2743670/NorthAmerica/51273.16.07.06.1706-14_02d6012764c74bdb.pb?d=636053246375711299"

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

// Session material is a local opaque bearer. SignOn/C19 transport it unchanged;
// it is not the retail sealed ticket's unknown internal plaintext format.
func defaultSessionBlob() []byte {
	blob := make([]byte, 32)
	if _, err := rand.Read(blob); err != nil {
		panic(err)
	}
	return blob
}

func fixedBytes(s string, size int) []byte {
	out := make([]byte, size)
	copy(out, []byte(s))
	return out
}
