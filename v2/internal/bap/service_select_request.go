package bap

import (
	"encoding/binary"
	"fmt"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

// ServiceSelectRequest is the native 0048e5bc transport of
// request_activity_host (808009c5). Internal kind 8 is special-cased by
// 0048e7f0; it does not use the selected-account C08 envelope.
// Variant 1 prefixes a bounded service name; variant 3 omits that prefix.
// Unknown host-request fields after its descriptor remain bounded, uninterpreted
// schema data. They are not used to authorize a launch.
type ServiceSelectRequest struct {
	Variant         uint8
	ServiceName     []byte
	Selector        []byte
	HostRequest     ActivityHostRequestPrefix
	UnknownHostData []byte
	UnknownHostBits int
	UnknownE04      uint64
}

type ActivityHostRequestPrefix struct {
	Unknown00  int8
	Unknown04  uint32
	Unknown08  int8
	Descriptor ActivityDescriptor
}

func ParseServiceSelectRequest(body []byte) (ServiceSelectRequest, error) {
	return parseServiceSelectRequestForBuild(body, bapwire.ClientBuildPS3)
}

func parseServiceSelectRequestForBuild(body []byte, build bapwire.ClientBuild) (ServiceSelectRequest, error) {
	var out ServiceSelectRequest
	if len(body) != 0x100f {
		return out, fmt.Errorf("service select extent %d, want 4111", len(body))
	}
	out.Variant = body[0]
	offset := 1
	if out.Variant == 1 {
		n := int(binary.BigEndian.Uint16(body[1:3]))
		if n > 512 {
			return out, fmt.Errorf("service name exceeds capacity")
		}
		out.ServiceName = append([]byte(nil), body[3:3+n]...)
		offset = 0x203
	} else if out.Variant != 3 {
		return out, fmt.Errorf("unsupported service select variant %d", out.Variant)
	}
	block := body[offset : offset+0xe0c]
	n := int(binary.BigEndian.Uint16(block[:2]))
	if n > 512 {
		return out, fmt.Errorf("service selector exceeds capacity")
	}
	out.Selector = append([]byte(nil), block[2:2+n]...)
	n = int(binary.BigEndian.Uint16(block[0x202:0x204]))
	if n > 0xc00 {
		return out, fmt.Errorf("host request exceeds capacity")
	}
	r := newBubbleReader(block[0x204 : 0x204+n])
	out.HostRequest.Unknown00 = int8(r.u(4)) - 1
	out.HostRequest.Unknown04 = uint32(r.u(32))
	out.HostRequest.Unknown08 = int8(r.u(2)) - 1
	out.HostRequest.Descriptor = readActivityDescriptor(r, build)
	if r.err != nil {
		return out, fmt.Errorf("truncated activity host descriptor: %w", r.err)
	}
	out.UnknownHostBits = n*8 - r.Position
	out.UnknownHostData, _ = r.ReadBits(out.UnknownHostBits)
	out.UnknownE04 = binary.BigEndian.Uint64(block[0xe04:0xe0c])
	return out, nil
}
