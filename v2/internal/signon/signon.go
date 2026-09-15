package signon

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/bits"
	"net"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/wire"
)

const DefaultRefreshSeconds uint64 = 4 * 60 * 60

type Options struct {
	ServerTime           time.Time
	SessionExpires       time.Time
	SiloID               uint64
	ContentVersion       string
	SessionBlob          []byte
	RefreshSeconds       uint64
	FeatureFlags         uint32
	FeatureFlagsSet      bool
	SuppressRootFlags    bool
	Mode                 string
	BAPIP                net.IP
	BAPPort              uint16
	DisableBAP           bool
	RetailContent        bool
	RetailKeys           bool
	RetailRoot           bool
	RetailContentBaseURL string
	RetailContentPath    string
	RetailLocalSession   bool
}

const (
	ModeSuccess                 = "success"
	ModeAccountDetail           = "account-detail"
	ModeAccountDetailOnce       = "account-detail-once"
	ModeAccountDetailMatrix     = "account-detail-matrix"
	ModeAccountDetailMatrixOnce = "account-detail-matrix-once"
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
		opts.RefreshSeconds = DefaultRefreshSeconds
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
	if opts.RetailContent {
		root.Bytes(4, retailContentConfig(opts))
	}
	root.Varint(5, opts.SiloID)
	root.Bytes(6, []byte(opts.ContentVersion))
	root.Varint(8, uint64(opts.FeatureFlags))
	return root.BytesValue()
}

func SuccessResponse(opts Options) []byte {
	if opts.ServerTime.IsZero() {
		opts.ServerTime = time.Now()
	}
	if opts.RefreshSeconds == 0 {
		opts.RefreshSeconds = DefaultRefreshSeconds
	}
	if opts.SessionExpires.IsZero() {
		opts.SessionExpires = opts.ServerTime.Add(time.Duration(opts.RefreshSeconds) * time.Second)
	}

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
		root.Varint(5, 10441370370567307264)
		root.Bytes(6, []byte(opts.ContentVersion))
		if !opts.SuppressRootFlags {
			flags := uint64(8)
			if opts.FeatureFlagsSet {
				flags = uint64(opts.FeatureFlags)
			}
			root.Varint(8, flags)
		}
		root.Bytes(10, decodeRetailB64(retailRootField10B64))
		root.Varint(12, uint64(opts.ServerTime.Unix()))
		root.Bytes(13, []byte("ProdRetail:500"))
		root.Varint(14, 1803707146)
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
		success.Bytes(2, decodeRetailB64(retailBAPTokenKeyB64))
		success.Bytes(3, decodeRetailB64(retailBAPTokenMACKeyB64))
		if opts.RetailContent && !opts.RetailLocalSession {
			success.Bytes(4, decodeRetailB64(retailSessionBlobB64))
		} else {
			success.Bytes(4, opts.SessionBlob)
		}
		success.Varint(5, uint64(opts.SessionExpires.Unix()))
		if opts.DisableBAP {
			success.Varint(6, 0)
			success.Varint(7, 0)
		} else {
			success.Varint(6, uint64(signOnIPv4(opts.BAPIP)))
			success.Varint(7, uint64(opts.BAPPort))
		}
		success.Bytes(9, decodeRetailB64(retailSuccessField9B64))
		success.Varint(11, opts.RefreshSeconds)
		return success.BytesValue()
	}

	success.Bytes(1, fixedBytes("d1-local-token-a", 0x10))
	success.Bytes(2, fixedBytes("d1-local-token-b", 0x10))
	success.Bytes(3, fixedBytes("d1-local-token-c", 0x10))
	success.Bytes(4, opts.SessionBlob)
	success.Varint(5, uint64(opts.SessionExpires.Unix()))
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

func retailContentConfig(opts Options) []byte {
	config := decodeRetailB64(retailContentConfigB64)
	baseURL := strings.TrimSpace(opts.RetailContentBaseURL)
	path := strings.TrimSpace(opts.RetailContentPath)
	if baseURL == "" && path == "" {
		return config
	}
	return replaceRetailContentFields(config, baseURL, path)
}

func replaceRetailContentFields(config []byte, baseURL string, path string) []byte {
	fields, err := wire.Parse(config)
	if err != nil {
		panic(fmt.Sprintf("parse retail content config: %v", err))
	}
	if len(fields) != 3 || fields[2].Number != 3 || fields[2].Type != wire.TypeBytes {
		panic(fmt.Sprintf("unexpected retail content config shape: %s", wire.Summary(fields)))
	}

	payload := fields[2].Bytes
	if path != "" {
		payload = replaceVarintLengthPrefixedASCII(payload, retailContentPath, path)
	}
	if baseURL != "" {
		payload = replaceLengthPrefixedASCII(payload, retailContentBaseURL, baseURL)
	}
	enc := wire.NewEncoder()
	for i, field := range fields {
		switch field.Type {
		case wire.TypeVarint:
			enc.Varint(field.Number, field.Value)
		case wire.TypeBytes:
			if i == 2 {
				enc.Bytes(field.Number, payload)
			} else {
				enc.Bytes(field.Number, field.Bytes)
			}
		default:
			panic(fmt.Sprintf("unexpected retail content config field type %d", field.Type))
		}
	}
	return enc.BytesValue()
}

func replaceLengthPrefixedASCII(data []byte, oldValue string, newValue string) []byte {
	oldBytes := []byte(oldValue)
	newBytes := []byte(newValue)
	idx := bytes.Index(data, oldBytes)
	if idx < 4 {
		panic(fmt.Sprintf("retail content config URL %q not found", oldValue))
	}
	if got := binary.BigEndian.Uint32(data[idx-4 : idx]); got != uint32(len(oldBytes)) {
		panic(fmt.Sprintf("retail content config URL length prefix = %d, want %d", got, len(oldBytes)))
	}

	out := make([]byte, 0, len(data)-len(oldBytes)+len(newBytes))
	out = append(out, data[:idx]...)
	out = append(out, newBytes...)
	out = append(out, data[idx+len(oldBytes):]...)
	binary.BigEndian.PutUint32(out[idx-4:idx], uint32(len(newBytes)))
	return out
}

func replaceVarintLengthPrefixedASCII(data []byte, oldValue string, newValue string) []byte {
	oldBytes := []byte(oldValue)
	newBytes := []byte(newValue)
	idx := bytes.Index(data, oldBytes)
	if idx < 1 {
		panic(fmt.Sprintf("retail content config value %q not found", oldValue))
	}
	oldLen := varintBytes(uint64(len(oldBytes)))
	if idx < len(oldLen) || !bytes.Equal(data[idx-len(oldLen):idx], oldLen) {
		panic(fmt.Sprintf("retail content config varint length prefix for %q not found", oldValue))
	}
	newLen := varintBytes(uint64(len(newBytes)))

	out := make([]byte, 0, len(data)-len(oldLen)-len(oldBytes)+len(newLen)+len(newBytes))
	out = append(out, data[:idx-len(oldLen)]...)
	out = append(out, newLen...)
	out = append(out, newBytes...)
	out = append(out, data[idx+len(oldBytes):]...)
	return out
}

func varintBytes(value uint64) []byte {
	var out []byte
	for value >= 0x80 {
		out = append(out, byte(value)|0x80)
		value >>= 7
	}
	return append(out, byte(value))
}

func decodeRetailB64(encoded string) []byte {
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		panic(err)
	}
	return data
}

const retailSessionBlobB64 = "AAAA9CcrViWEftFxkVCYlnwFwYyDng7Q1vojJAjN36d3Hx5jpE/SThjjn/e4nli0XToCW6L9s7wQ7yMN2K0Gos6iSbODHbnwtTsRtZLFj/K+aga9LwUbIRY7KOjExJI3gGrWx7yBCkrKYUff2D2Spc/p7F3eozTn5GYjM6Fqyfhsv8UPBBYSHs1MzfhwCx5r8HWEdBYmEqlPhUR5x/S4GmdOk4En1c5YhloOiJCLUQaTsHxQBPeR0v8U/EC9pGwRWdSltKQsjlfXHkHcyZAReur64yPAKD+2icTbRp++gywca4T2r+glnzPS7gXQelJ68W4TrwYAAAA="
const retailBAPTokenKeyB64 = "sjF12vQLD4ATuK+GebWxKw=="
const retailBAPTokenMACKeyB64 = "VvISeueRYLH3sKk5sN2wQw=="
const retailSuccessField9B64 = "DZfe08QVuqAnxR3jPhhF"
const retailRootField10B64 = "CIKAgIAOCIGAgIAO"
const retailContentBaseURL = "http://cdn.deadorbit.net/retail"
const retailContentPath = "/content_manifest/Playstation3/English/Digital/51273-14-2743670/NorthAmerica/51273.16.07.06.1706-14_02d6012764c74bdb.pb?d=636053246375711299"
const retailContentConfigB64 = "CID4+NvvkJUmEAAakgRWNBIAOwMAAB1kbS10aWdlci51cGxvYWQuZGVhZG9yYml0Lm5ldDGDDgATMjA1LjIzNC4xMTguOTE6MzA3NBMyMDUuMjM0LjExOS45MTozMDc0EjIwNS4yMDkuMTcuOTE6MzA3NBIyMDUuMjA5LjE4LjkxOjMwNzQAAAAAkwAAAAGSAAAAAQAAAJAAAAADAAAAkQAAAAEAAACPAAAAAgAAAHyZTgABhgAAAABIEA8AACgEAACmm8Q7KQQAAAAEAAAnBAAAppvEO2UAAAAkMDJkNjAxMjctNjRjNy00YmRiLTkyZmQtZjExNzhiOTYxYmZhZAAAAIwBL2NvbnRlbnRfbWFuaWZlc3QvUGxheXN0YXRpb24zL0VuZ2xpc2gvRGlnaXRhbC81MTI3My0xNC0yNzQzNjcwL05vcnRoQW1lcmljYS81MTI3My4xNi4wNy4wNi4xNzA2LTE0XzAyZDYwMTI3NjRjNzRiZGIucGI/ZD02MzYwNTMyNDYzNzU3MTEyOTlmAAAAH2h0dHA6Ly9jZG4uZGVhZG9yYml0Lm5ldC9yZXRhaWxSBAAAAEkEAAAAAAAAUwQAAABRBAAAAEMEAAAARwQAAAA+BAAAAEsEAAAAUAQAAABNBAAAAFQEAAAASAQAAABMBAAAAOYEAAAA5QQAAABKBAAAAAAAAEIEAAAAoAEAAAAAAACAOHwAAAAAAA=="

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
