package signon

import (
	"encoding/binary"
	"strings"

	"github.com/kallsyms/ad-astra/internal/wire"
)

// clientConfiguration is the tagged stream consumed by native 0x0028f254 and
// 0x00e12590. Tags select field types; they are not protobuf wire tags.
// Unknown names retain their native tag IDs. See notes/embedded-payload-layouts.md.
type clientConfiguration struct {
	UploadHost     string
	PeerEndpoints  [8]string
	Unknown0093    uint8
	Unknown0092    uint32
	Unknown0090    uint32
	Unknown0091    uint32
	Unknown008F    uint32
	Unknown4E997C  uint8
	Unknown0086    uint8
	UnknownF1048   uint8
	Unknown0428    uint32
	Unknown0429    uint32
	Unknown0427    uint32
	ManifestGUID   string
	ManifestPath   string
	ContentBaseURL string
	Unknown0452    uint8
	Unknown0449    uint32
	Unknown0453    uint8
	Unknown0451    uint8
	Unknown0443    uint8
	Unknown0447    uint8
	Unknown043E    uint8
	Unknown044B    uint8
	Unknown0450    uint8
	Unknown044D    uint8
	Unknown0454    uint8
	Unknown0448    uint8
	Unknown044C    uint8
	Unknown04E6    uint8
	Unknown04E5    uint8
	Unknown044A    uint32
	Unknown0442    uint8
	Unknown01A0    uint64
}

func (c clientConfiguration) Marshal() []byte {
	out := binary.LittleEndian.AppendUint32(nil, 0x123456)
	writeString := func(value string) {
		out = binary.AppendUvarint(out, uint64(len(value)))
		out = append(out, value...)
	}
	out = binary.LittleEndian.AppendUint32(out, 0x33b)
	writeString(c.UploadHost)
	out = binary.LittleEndian.AppendUint32(out, 0xe8331)
	for _, value := range c.PeerEndpoints {
		writeString(value)
	}
	out = binary.LittleEndian.AppendUint32(out, 0x93)
	out = append(out, c.Unknown0093)
	out = binary.LittleEndian.AppendUint32(out, 0x92)
	out = binary.LittleEndian.AppendUint32(out, c.Unknown0092)
	out = binary.LittleEndian.AppendUint32(out, 0x90)
	out = binary.LittleEndian.AppendUint32(out, c.Unknown0090)
	out = binary.LittleEndian.AppendUint32(out, 0x91)
	out = binary.LittleEndian.AppendUint32(out, c.Unknown0091)
	out = binary.LittleEndian.AppendUint32(out, 0x8f)
	out = binary.LittleEndian.AppendUint32(out, c.Unknown008F)
	out = binary.LittleEndian.AppendUint32(out, 0x4e997c)
	out = append(out, c.Unknown4E997C)
	out = binary.LittleEndian.AppendUint32(out, 0x86)
	out = append(out, c.Unknown0086)
	out = binary.LittleEndian.AppendUint32(out, 0xf1048)
	out = append(out, c.UnknownF1048)
	out = binary.LittleEndian.AppendUint32(out, 0x428)
	out = binary.LittleEndian.AppendUint32(out, c.Unknown0428)
	out = binary.LittleEndian.AppendUint32(out, 0x429)
	out = binary.LittleEndian.AppendUint32(out, c.Unknown0429)
	out = binary.LittleEndian.AppendUint32(out, 0x427)
	out = binary.LittleEndian.AppendUint32(out, c.Unknown0427)
	out = binary.LittleEndian.AppendUint32(out, 0x65)
	writeString(c.ManifestGUID)
	out = binary.LittleEndian.AppendUint32(out, 0x64)
	writeString(c.ManifestPath)
	out = binary.LittleEndian.AppendUint32(out, 0x66)
	writeString(c.ContentBaseURL)
	out = binary.LittleEndian.AppendUint32(out, 0x452)
	out = append(out, c.Unknown0452)
	out = binary.LittleEndian.AppendUint32(out, 0x449)
	out = binary.LittleEndian.AppendUint32(out, c.Unknown0449)
	out = binary.LittleEndian.AppendUint32(out, 0x453)
	out = append(out, c.Unknown0453)
	out = binary.LittleEndian.AppendUint32(out, 0x451)
	out = append(out, c.Unknown0451)
	out = binary.LittleEndian.AppendUint32(out, 0x443)
	out = append(out, c.Unknown0443)
	out = binary.LittleEndian.AppendUint32(out, 0x447)
	out = append(out, c.Unknown0447)
	out = binary.LittleEndian.AppendUint32(out, 0x43e)
	out = append(out, c.Unknown043E)
	out = binary.LittleEndian.AppendUint32(out, 0x44b)
	out = append(out, c.Unknown044B)
	out = binary.LittleEndian.AppendUint32(out, 0x450)
	out = append(out, c.Unknown0450)
	out = binary.LittleEndian.AppendUint32(out, 0x44d)
	out = append(out, c.Unknown044D)
	out = binary.LittleEndian.AppendUint32(out, 0x454)
	out = append(out, c.Unknown0454)
	out = binary.LittleEndian.AppendUint32(out, 0x448)
	out = append(out, c.Unknown0448)
	out = binary.LittleEndian.AppendUint32(out, 0x44c)
	out = append(out, c.Unknown044C)
	out = binary.LittleEndian.AppendUint32(out, 0x4e6)
	out = append(out, c.Unknown04E6)
	out = binary.LittleEndian.AppendUint32(out, 0x4e5)
	out = append(out, c.Unknown04E5)
	out = binary.LittleEndian.AppendUint32(out, 0x44a)
	out = binary.LittleEndian.AppendUint32(out, c.Unknown044A)
	out = binary.LittleEndian.AppendUint32(out, 0x442)
	out = append(out, c.Unknown0442)
	out = binary.LittleEndian.AppendUint32(out, 0x1a0)
	out = binary.LittleEndian.AppendUint64(out, c.Unknown01A0)
	return binary.LittleEndian.AppendUint32(out, 0)
}

func retailClientConfiguration() clientConfiguration {
	return clientConfiguration{
		UploadHost:     "dm-tiger.upload.deadorbit.net",
		PeerEndpoints:  [8]string{"205.234.118.91:3074", "205.234.119.91:3074", "205.209.17.91:3074", "205.209.18.91:3074"},
		Unknown0093:    0x1,
		Unknown0092:    0x1,
		Unknown0090:    0x3,
		Unknown0091:    0x1,
		Unknown008F:    0x2,
		Unknown4E997C:  0x1,
		Unknown0428:    0x3bc49ba6,
		Unknown0429:    0x400,
		Unknown0427:    0x3bc49ba6,
		ManifestGUID:   "02d60127-64c7-4bdb-92fd-f1178b961bfa",
		ManifestPath:   retailContentPath,
		ContentBaseURL: retailContentBaseURL,
		Unknown01A0:    0x7c388000000000,
	}
}

func retailContentConfig(opts Options) []byte {
	config := retailClientConfiguration()
	if opts.RetailManifestGUID != "" {
		config.ManifestGUID = opts.RetailManifestGUID
	}
	if value := strings.TrimSpace(opts.RetailContentBaseURL); value != "" {
		config.ContentBaseURL = value
	}
	if value := strings.TrimSpace(opts.RetailContentPath); value != "" {
		config.ManifestPath = value
	}
	return configurationEnvelope{
		RequestToken:  0x004c5486fb7e3c00,
		UnknownField2: 0,
		Configuration: config,
	}.Marshal()
}

// configurationEnvelope owns the protobuf wrapper around the tagged stream.
// RequestToken is copied to session +0x4460 and sent as the eight-byte client
// configuration request (BAP 0x12) by native 0x0053506c/0x00535290. Field 2
// is a uint32 at +0x4468, used when invalidating network-profile state; its
// full meaning remains unresolved. Neither field is established as a clock.
type configurationEnvelope struct {
	RequestToken  uint64
	UnknownField2 uint32
	Configuration clientConfiguration
}

func (e configurationEnvelope) Marshal() []byte {
	out := wire.NewEncoder()
	out.Varint(1, e.RequestToken)
	out.Varint(2, uint64(e.UnknownField2))
	out.Bytes(3, e.Configuration.Marshal())
	return out.BytesValue()
}
