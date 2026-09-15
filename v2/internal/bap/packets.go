package bap

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"strconv"

	"github.com/kallsyms/ad-astra/v2/internal/wire"
)

const (
	FrameKindEncrypted = 0x01
	FrameKindClear     = 0x02

	MsgServiceSelectRequest  uint16 = 0x06
	MsgServiceSelectStatus   uint16 = 0x07
	MsgSelectedAccountReq    uint16 = 0x08
	MsgSelectedAccountResp   uint16 = 0x09
	MsgGeneratedRequest      uint16 = 0x0a
	MsgGeneratedResponse     uint16 = 0x0b
	MsgActivityHandoffReq    uint16 = 0x10
	MsgActivityHandoffStatus uint16 = 0x11
	MsgIdentityCapabilityReq uint16 = 0x15
	MsgIdentityCapability    uint16 = 0x16
	MsgIdentityLookupReq     uint16 = 0x17
	MsgIdentityLookupStatus  uint16 = 0x18
	MsgSessionLoginReq       uint16 = 0x19
	MsgSessionLoginResp      uint16 = 0x1a
	MsgApplicationChallenge  uint16 = 0x1c
	MsgApplicationResponse   uint16 = 0x1d
	MsgRetailPrefaceReq      uint16 = 0x1e
	MsgRetailPrefaceResp     uint16 = 0x1f
	MsgDirectorActivityReq   uint16 = 0x2a
	MsgDirectorActivityResp  uint16 = 0x2b
	MsgResourceList          uint16 = 0x7b
	MsgKeepaliveReq          uint16 = 0xfa
	MsgKeepaliveStatus       uint16 = 0xfb
	MsgActivityStateReport   uint16 = 0x12c
	MsgActivityState         uint16 = 0x12d
	MsgNATReport             uint16 = 0x12e
	MsgNATReportStatus       uint16 = 0x12f
)

const (
	DefaultSelectedAccountVariant = 1
	StatusOK                      = 200
)

const (
	SelectedAccountSetup03BodyLen = 238

	selectedAccountRequestBodyOffset = 17

	selectedAccountSetup03Body04Offset      = 0x04
	selectedAccountSetup03Body0BOffset      = 0x0b
	selectedAccountSetup03AccountID10Offset = 0x10
	selectedAccountSetup03Body18Offset      = 0x18
	selectedAccountSetup03Body30Offset      = 0x30
	selectedAccountSetup03BodyD1Offset      = 0xd1
	selectedAccountSetup03BodyE0Offset      = 0xe0
	selectedAccountSetup03AccountIDMatchLen = 6
)

var selectedAccountHeartbeatDynamicSpans = [][2]int{
	{8, 16},
	{526, 535},
	{562, 576},
	{981, 990},
	{1279, 1292},
}

var destinyPrefaceMagic = [7]byte{'D', 'E', 'S', 'T', 'I', 'N', 'Y'}

type Plaintext struct {
	ID      uint16
	Context uint32
	Payload []byte
}

type SelectedAccountKind uint32

const (
	SAGlobalActivityState            SelectedAccountKind = 0x01
	SAJoinRequest                    SelectedAccountKind = 0x03
	SASensorAuthUpdate               SelectedAccountKind = 0x05
	SAKind06                         SelectedAccountKind = 0x06
	SAReplicateMembership            SelectedAccountKind = 0x0b
	SARequestPeerReservation         SelectedAccountKind = 0x0c
	SAReleasePeerReservation         SelectedAccountKind = 0x0d
	SAPeerLeaveRequest               SelectedAccountKind = 0x0e
	SAActivityClientKeepaliveRequest SelectedAccountKind = 0x0f
	SAActivityClientRequestRefresh   SelectedAccountKind = 0x11
	SAIncident                       SelectedAccountKind = 0x12
	SAClientAuthoritativeDataUpdate  SelectedAccountKind = 0x15
	SAClientIdentityUpdate           SelectedAccountKind = 0x16
	SAMembershipAcknowledgement      SelectedAccountKind = 0x24
	SASendClientHeartbeat            SelectedAccountKind = 0x25
	SAHighWater                      SelectedAccountKind = 0x2f
	SARefreshInspirations            SelectedAccountKind = 0x30
)

type SelectedAccountRequest struct {
	ServiceToken [8]byte
	Variant      uint8
	Kind         SelectedAccountKind
	Body         []byte
	Trailer      [4]byte
}

type RetailPrefaceResponse struct {
	Status               uint16
	Magic                [7]byte
	Version              uint8
	OpaqueServerMaterial [120]byte
}

type RetailPrefaceRequest struct {
	Magic                [7]byte
	Version              uint8
	OpaqueClientMaterial [120]byte
}

type ApplicationChallenge struct {
	Body []byte
}

type ApplicationChallengeResponse struct {
	Body []byte
}

func NewRetailPrefaceRequest(material []byte) RetailPrefaceRequest {
	var out RetailPrefaceRequest
	out.Magic = destinyPrefaceMagic
	out.Version = 1
	copy(out.OpaqueClientMaterial[:], material)
	return out
}

func ParseRetailPrefaceRequest(payload []byte) (RetailPrefaceRequest, error) {
	if len(payload) != 128 {
		return RetailPrefaceRequest{}, fmt.Errorf("retail preface request len = %d, want 128", len(payload))
	}
	var out RetailPrefaceRequest
	copy(out.Magic[:], payload[:7])
	out.Version = payload[7]
	copy(out.OpaqueClientMaterial[:], payload[8:])
	if out.Magic != destinyPrefaceMagic || out.Version != 1 {
		return RetailPrefaceRequest{}, fmt.Errorf("retail preface request marker = %x/%d", out.Magic, out.Version)
	}
	return out, nil
}

func (r RetailPrefaceRequest) Marshal() []byte {
	out := make([]byte, 128)
	copy(out[:7], r.Magic[:])
	out[7] = r.Version
	copy(out[8:], r.OpaqueClientMaterial[:])
	return out
}

func NewRetailPrefaceResponse(material []byte) RetailPrefaceResponse {
	var out RetailPrefaceResponse
	out.Status = StatusOK
	out.Magic = destinyPrefaceMagic
	out.Version = 1
	copy(out.OpaqueServerMaterial[:], material)
	return out
}

func ParseRetailPrefaceResponse(payload []byte) (RetailPrefaceResponse, error) {
	if len(payload) != 130 {
		return RetailPrefaceResponse{}, fmt.Errorf("retail preface response len = %d, want 130", len(payload))
	}
	var out RetailPrefaceResponse
	out.Status = binary.BigEndian.Uint16(payload[:2])
	copy(out.Magic[:], payload[2:9])
	out.Version = payload[9]
	copy(out.OpaqueServerMaterial[:], payload[10:])
	if out.Status != StatusOK || out.Magic != destinyPrefaceMagic || out.Version != 1 {
		return RetailPrefaceResponse{}, fmt.Errorf("retail preface response marker = %d/%x/%d", out.Status, out.Magic, out.Version)
	}
	return out, nil
}

func (r RetailPrefaceResponse) Marshal() []byte {
	out := make([]byte, 130)
	binary.BigEndian.PutUint16(out[0:2], r.Status)
	copy(out[2:9], r.Magic[:])
	out[9] = r.Version
	copy(out[10:], r.OpaqueServerMaterial[:])
	return out
}

func NewApplicationChallenge(body []byte) ApplicationChallenge {
	return ApplicationChallenge{Body: append([]byte(nil), body...)}
}

func ParseApplicationChallenge(payload []byte) (ApplicationChallenge, error) {
	body, err := parseLengthPrefixedOpaqueBody(payload, "application challenge")
	if err != nil {
		return ApplicationChallenge{}, err
	}
	return ApplicationChallenge{Body: body}, nil
}

func (c ApplicationChallenge) Marshal() []byte {
	return marshalLengthPrefixedOpaqueBody(c.Body)
}

func NewApplicationChallengeResponse(body []byte) ApplicationChallengeResponse {
	return ApplicationChallengeResponse{Body: append([]byte(nil), body...)}
}

func ParseApplicationChallengeResponse(payload []byte) (ApplicationChallengeResponse, error) {
	body, err := parseLengthPrefixedOpaqueBody(payload, "application challenge response")
	if err != nil {
		return ApplicationChallengeResponse{}, err
	}
	return ApplicationChallengeResponse{Body: body}, nil
}

func (r ApplicationChallengeResponse) Marshal() []byte {
	return marshalLengthPrefixedOpaqueBody(r.Body)
}

func parseLengthPrefixedOpaqueBody(payload []byte, label string) ([]byte, error) {
	if len(payload) < 4 {
		return nil, fmt.Errorf("%s too short: %d", label, len(payload))
	}
	bodyLen := int(binary.BigEndian.Uint32(payload[:4]))
	if len(payload) != 4+bodyLen {
		return nil, fmt.Errorf("%s length %d, declared body %d", label, len(payload), bodyLen)
	}
	return append([]byte(nil), payload[4:]...), nil
}

func marshalLengthPrefixedOpaqueBody(body []byte) []byte {
	out := make([]byte, 4+len(body))
	binary.BigEndian.PutUint32(out[:4], uint32(len(body)))
	copy(out[4:], body)
	return out
}

type SelectedAccountResponse struct {
	Context      uint32
	Variant      uint8
	ServiceToken [8]byte
	RowKind      SelectedAccountKind
	Body         []byte
}

type SelectedAccountUint32Body struct {
	Value uint32
}

type SelectedAccountByteBody struct {
	Value byte
}

type SelectedAccountUint64Body struct {
	Value uint64
}

type SelectedAccountUint32PairBody struct {
	Word0 uint32
	Word1 uint32
}

type SelectedAccountSetup03Body struct {
	OpaqueBody          []byte
	UnkBody04           [4]byte
	UnkBody0B           [5]byte
	AccountIdentityAt10 [8]byte
	UnkBody18           [8]byte
	UnkBody30           [8]byte
	UnkBodyD1           [9]byte
	UnkBodyE0           [8]byte
}

type SelectedAccountPeerLeaveBody struct {
	Word0    uint32
	Word1    uint32
	Selector uint32
	TailKey  [8]byte
}

type SelectedAccountClientAuthoritativeDataUpdateBody struct {
	HasSelector bool
	Selector    uint32
	OpaqueTail  []byte
}

type SelectedAccountClientIdentityUpdateBody struct {
	Word0           uint32
	SelectedKey     [8]byte
	AccountMaterial [16]byte
	CharacterKey    [8]byte
	TailWord        uint32
}

type SelectedAccountHeartbeatBody struct {
	Word0      uint32
	Word1      uint32
	OpaqueBody []byte
}

type SelectedAccountSensorSenseUpdateBody struct {
	Word0      uint32
	OpaqueBody []byte
}

type SelectedAccountStatus05Body struct {
	SelectorOrStatus uint32
	OpaqueTail       []byte
}

func NewSelectedAccountRequest(token [8]byte, kind SelectedAccountKind, body []byte, trailer [4]byte) SelectedAccountRequest {
	return SelectedAccountRequest{
		ServiceToken: token,
		Variant:      DefaultSelectedAccountVariant,
		Kind:         kind,
		Body:         append([]byte(nil), body...),
		Trailer:      trailer,
	}
}

func ParseSelectedAccountRequest(payload []byte) (SelectedAccountRequest, error) {
	if len(payload) < 21 {
		return SelectedAccountRequest{}, fmt.Errorf("selected-account request too short: %d", len(payload))
	}
	bodyLen := int(binary.BigEndian.Uint32(payload[13:17]))
	if len(payload) != 17+bodyLen+4 {
		return SelectedAccountRequest{}, fmt.Errorf("selected-account request length %d, declared body %d", len(payload), bodyLen)
	}
	var out SelectedAccountRequest
	copy(out.ServiceToken[:], payload[:8])
	out.Variant = payload[8]
	out.Kind = SelectedAccountKind(binary.BigEndian.Uint32(payload[9:13]))
	out.Body = append([]byte(nil), payload[17:17+bodyLen]...)
	copy(out.Trailer[:], payload[17+bodyLen:])
	return out, nil
}

func (r SelectedAccountRequest) Marshal() []byte {
	variant := r.Variant
	if variant == 0 {
		variant = DefaultSelectedAccountVariant
	}
	out := make([]byte, 17+len(r.Body)+4)
	copy(out[0:8], r.ServiceToken[:])
	out[8] = variant
	binary.BigEndian.PutUint32(out[9:13], uint32(r.Kind))
	binary.BigEndian.PutUint32(out[13:17], uint32(len(r.Body)))
	copy(out[17:], r.Body)
	copy(out[17+len(r.Body):], r.Trailer[:])
	return out
}

func NewSelectedAccountResponse(token [8]byte, kind SelectedAccountKind, body []byte) SelectedAccountResponse {
	return SelectedAccountResponse{
		Variant:      DefaultSelectedAccountVariant,
		ServiceToken: token,
		RowKind:      kind,
		Body:         append([]byte(nil), body...),
	}
}

func (r SelectedAccountResponse) Marshal() []byte {
	var token [8]byte
	copy(token[:], r.ServiceToken[:])
	variant := r.Variant
	if variant == 0 {
		variant = DefaultSelectedAccountVariant
	}
	out := make([]byte, 17+len(r.Body))
	out[0] = variant
	copy(out[1:9], token[:])
	binary.BigEndian.PutUint32(out[9:13], uint32(r.RowKind))
	binary.BigEndian.PutUint32(out[13:17], uint32(len(r.Body)))
	copy(out[17:], r.Body)
	return out
}

func ParseSelectedAccountResponse(payload []byte) (SelectedAccountResponse, error) {
	if len(payload) < 17 {
		return SelectedAccountResponse{}, fmt.Errorf("selected-account response too short: %d", len(payload))
	}
	bodyLen := int(binary.BigEndian.Uint32(payload[13:17]))
	if len(payload) != 17+bodyLen {
		return SelectedAccountResponse{}, fmt.Errorf("selected-account response length %d, declared body %d", len(payload), bodyLen)
	}
	var out SelectedAccountResponse
	out.Variant = payload[0]
	copy(out.ServiceToken[:], payload[1:9])
	out.RowKind = SelectedAccountKind(binary.BigEndian.Uint32(payload[9:13]))
	out.Body = append([]byte(nil), payload[17:]...)
	return out, nil
}

func ParseSelectedAccountUint32Body(body []byte) (SelectedAccountUint32Body, error) {
	if len(body) != 4 {
		return SelectedAccountUint32Body{}, fmt.Errorf("selected-account u32 body len = %d, want 4", len(body))
	}
	return SelectedAccountUint32Body{Value: binary.BigEndian.Uint32(body)}, nil
}

func (b SelectedAccountUint32Body) Marshal() []byte {
	out := make([]byte, 4)
	binary.BigEndian.PutUint32(out, b.Value)
	return out
}

func ParseSelectedAccountByteBody(body []byte) (SelectedAccountByteBody, error) {
	if len(body) != 1 {
		return SelectedAccountByteBody{}, fmt.Errorf("selected-account byte body len = %d, want 1", len(body))
	}
	return SelectedAccountByteBody{Value: body[0]}, nil
}

func (b SelectedAccountByteBody) Marshal() []byte {
	return []byte{b.Value}
}

func ParseSelectedAccountUint64Body(body []byte) (SelectedAccountUint64Body, error) {
	if len(body) != 8 {
		return SelectedAccountUint64Body{}, fmt.Errorf("selected-account u64 body len = %d, want 8", len(body))
	}
	return SelectedAccountUint64Body{Value: binary.BigEndian.Uint64(body)}, nil
}

func (b SelectedAccountUint64Body) Marshal() []byte {
	out := make([]byte, 8)
	binary.BigEndian.PutUint64(out, b.Value)
	return out
}

func ParseSelectedAccountUint32PairBody(body []byte) (SelectedAccountUint32PairBody, error) {
	if len(body) != 8 {
		return SelectedAccountUint32PairBody{}, fmt.Errorf("selected-account u32-pair body len = %d, want 8", len(body))
	}
	return SelectedAccountUint32PairBody{
		Word0: binary.BigEndian.Uint32(body[0:4]),
		Word1: binary.BigEndian.Uint32(body[4:8]),
	}, nil
}

func (b SelectedAccountUint32PairBody) Marshal() []byte {
	out := make([]byte, 8)
	binary.BigEndian.PutUint32(out[0:4], b.Word0)
	binary.BigEndian.PutUint32(out[4:8], b.Word1)
	return out
}

func ParseSelectedAccountSetup03Request(payload []byte) (SelectedAccountRequest, SelectedAccountSetup03Body, error) {
	request, err := ParseSelectedAccountRequest(payload)
	if err != nil {
		return SelectedAccountRequest{}, SelectedAccountSetup03Body{}, err
	}
	if request.Kind != SAJoinRequest {
		return SelectedAccountRequest{}, SelectedAccountSetup03Body{}, fmt.Errorf("selected-account setup request kind = %#x, want %#x", request.Kind, SAJoinRequest)
	}
	body, err := ParseSelectedAccountSetup03Body(request.Body)
	if err != nil {
		return SelectedAccountRequest{}, SelectedAccountSetup03Body{}, err
	}
	return request, body, nil
}

func ParseSelectedAccountSetup03Body(body []byte) (SelectedAccountSetup03Body, error) {
	if len(body) != SelectedAccountSetup03BodyLen {
		return SelectedAccountSetup03Body{}, fmt.Errorf("selected-account setup 0x03 body len = %d, want %d", len(body), SelectedAccountSetup03BodyLen)
	}
	var out SelectedAccountSetup03Body
	out.OpaqueBody = append([]byte(nil), body...)
	copy(out.UnkBody04[:], body[selectedAccountSetup03Body04Offset:selectedAccountSetup03Body04Offset+len(out.UnkBody04)])
	copy(out.UnkBody0B[:], body[selectedAccountSetup03Body0BOffset:selectedAccountSetup03Body0BOffset+len(out.UnkBody0B)])
	copy(out.AccountIdentityAt10[:], body[selectedAccountSetup03AccountID10Offset:selectedAccountSetup03AccountID10Offset+len(out.AccountIdentityAt10)])
	copy(out.UnkBody18[:], body[selectedAccountSetup03Body18Offset:selectedAccountSetup03Body18Offset+len(out.UnkBody18)])
	copy(out.UnkBody30[:], body[selectedAccountSetup03Body30Offset:selectedAccountSetup03Body30Offset+len(out.UnkBody30)])
	copy(out.UnkBodyD1[:], body[selectedAccountSetup03BodyD1Offset:selectedAccountSetup03BodyD1Offset+len(out.UnkBodyD1)])
	copy(out.UnkBodyE0[:], body[selectedAccountSetup03BodyE0Offset:selectedAccountSetup03BodyE0Offset+len(out.UnkBodyE0)])
	return out, nil
}

func (b SelectedAccountSetup03Body) Marshal() []byte {
	out := make([]byte, SelectedAccountSetup03BodyLen)
	copy(out, b.OpaqueBody)
	copy(out[selectedAccountSetup03Body04Offset:], b.UnkBody04[:])
	copy(out[selectedAccountSetup03Body0BOffset:], b.UnkBody0B[:])
	copy(out[selectedAccountSetup03AccountID10Offset:], b.AccountIdentityAt10[:])
	copy(out[selectedAccountSetup03Body18Offset:], b.UnkBody18[:])
	copy(out[selectedAccountSetup03Body30Offset:], b.UnkBody30[:])
	copy(out[selectedAccountSetup03BodyD1Offset:], b.UnkBodyD1[:])
	copy(out[selectedAccountSetup03BodyE0Offset:], b.UnkBodyE0[:])
	return out
}

func (b SelectedAccountSetup03Body) AccountIdentityMatchBytes() []byte {
	return append([]byte(nil), b.AccountIdentityAt10[:selectedAccountSetup03AccountIDMatchLen]...)
}

func ParseSelectedAccountPeerLeaveBody(body []byte) (SelectedAccountPeerLeaveBody, error) {
	if len(body) != 20 {
		return SelectedAccountPeerLeaveBody{}, fmt.Errorf("selected-account peer-leave body len = %d, want 20", len(body))
	}
	var out SelectedAccountPeerLeaveBody
	out.Word0 = binary.BigEndian.Uint32(body[0:4])
	out.Word1 = binary.BigEndian.Uint32(body[4:8])
	out.Selector = binary.BigEndian.Uint32(body[8:12])
	copy(out.TailKey[:], body[12:20])
	return out, nil
}

func (b SelectedAccountPeerLeaveBody) Marshal() []byte {
	out := make([]byte, 20)
	binary.BigEndian.PutUint32(out[0:4], b.Word0)
	binary.BigEndian.PutUint32(out[4:8], b.Word1)
	binary.BigEndian.PutUint32(out[8:12], b.Selector)
	copy(out[12:20], b.TailKey[:])
	return out
}

func ParseSelectedAccountClientAuthoritativeDataUpdateBody(body []byte) (SelectedAccountClientAuthoritativeDataUpdateBody, error) {
	if len(body) < 4 {
		return SelectedAccountClientAuthoritativeDataUpdateBody{
			OpaqueTail: append([]byte(nil), body...),
		}, nil
	}
	return SelectedAccountClientAuthoritativeDataUpdateBody{
		HasSelector: true,
		Selector:    binary.BigEndian.Uint32(body[0:4]),
		OpaqueTail:  append([]byte(nil), body[4:]...),
	}, nil
}

func (b SelectedAccountClientAuthoritativeDataUpdateBody) Marshal() []byte {
	if !b.HasSelector {
		return append([]byte(nil), b.OpaqueTail...)
	}
	out := make([]byte, 4+len(b.OpaqueTail))
	binary.BigEndian.PutUint32(out[0:4], b.Selector)
	copy(out[4:], b.OpaqueTail)
	return out
}

func ParseSelectedAccountClientIdentityUpdateBody(body []byte) (SelectedAccountClientIdentityUpdateBody, error) {
	if len(body) != 40 {
		return SelectedAccountClientIdentityUpdateBody{}, fmt.Errorf("selected-account client-identity update body len = %d, want 40", len(body))
	}
	var out SelectedAccountClientIdentityUpdateBody
	out.Word0 = binary.BigEndian.Uint32(body[0:4])
	copy(out.SelectedKey[:], body[4:12])
	copy(out.AccountMaterial[:], body[12:28])
	copy(out.CharacterKey[:], body[28:36])
	out.TailWord = binary.BigEndian.Uint32(body[36:40])
	return out, nil
}

func (b SelectedAccountClientIdentityUpdateBody) Marshal() []byte {
	out := make([]byte, 40)
	binary.BigEndian.PutUint32(out[0:4], b.Word0)
	copy(out[4:12], b.SelectedKey[:])
	copy(out[12:28], b.AccountMaterial[:])
	copy(out[28:36], b.CharacterKey[:])
	binary.BigEndian.PutUint32(out[36:40], b.TailWord)
	return out
}

func ParseSelectedAccountHeartbeatBody(body []byte) (SelectedAccountHeartbeatBody, error) {
	if len(body) < 16 {
		return SelectedAccountHeartbeatBody{}, fmt.Errorf("selected-account heartbeat body len = %d, want >= 16", len(body))
	}
	return SelectedAccountHeartbeatBody{
		Word0:      binary.BigEndian.Uint32(body[0:4]),
		Word1:      binary.BigEndian.Uint32(body[4:8]),
		OpaqueBody: append([]byte(nil), body...),
	}, nil
}

func (b SelectedAccountHeartbeatBody) Marshal() []byte {
	out := append([]byte(nil), b.OpaqueBody...)
	if len(out) >= 8 {
		binary.BigEndian.PutUint32(out[0:4], b.Word0)
		binary.BigEndian.PutUint32(out[4:8], b.Word1)
	}
	return out
}

func (b SelectedAccountHeartbeatBody) NormalizedBody() []byte {
	out := b.Marshal()
	for _, span := range selectedAccountHeartbeatDynamicSpans {
		start, end := span[0], span[1]
		if start >= len(out) {
			continue
		}
		if end > len(out) {
			end = len(out)
		}
		clear(out[start:end])
	}
	return out
}

func (b SelectedAccountHeartbeatBody) StableEqual(other SelectedAccountHeartbeatBody) bool {
	return bytes.Equal(b.NormalizedBody(), other.NormalizedBody())
}

func ParseSelectedAccountSensorSenseUpdateRequest(payload []byte) (SelectedAccountRequest, SelectedAccountSensorSenseUpdateBody, error) {
	request, err := ParseSelectedAccountRequest(payload)
	if err != nil {
		return SelectedAccountRequest{}, SelectedAccountSensorSenseUpdateBody{}, err
	}
	if request.Kind != SAKind06 {
		return SelectedAccountRequest{}, SelectedAccountSensorSenseUpdateBody{}, fmt.Errorf("selected-account sensor/sense request kind = %#x, want %#x", request.Kind, SAKind06)
	}
	body, err := ParseSelectedAccountSensorSenseUpdateBody(request.Body)
	if err != nil {
		return SelectedAccountRequest{}, SelectedAccountSensorSenseUpdateBody{}, err
	}
	return request, body, nil
}

func ParseSelectedAccountSensorSenseUpdateBody(body []byte) (SelectedAccountSensorSenseUpdateBody, error) {
	if len(body) < 4 {
		return SelectedAccountSensorSenseUpdateBody{}, fmt.Errorf("selected-account sensor/sense body len = %d, want >= 4", len(body))
	}
	return SelectedAccountSensorSenseUpdateBody{
		Word0:      binary.BigEndian.Uint32(body[0:4]),
		OpaqueBody: append([]byte(nil), body...),
	}, nil
}

func (b SelectedAccountSensorSenseUpdateBody) Marshal() []byte {
	out := append([]byte(nil), b.OpaqueBody...)
	if len(out) >= 4 {
		binary.BigEndian.PutUint32(out[0:4], b.Word0)
	}
	return out
}

func (b SelectedAccountSensorSenseUpdateBody) BodyLen() int {
	return len(b.OpaqueBody)
}

func (b SelectedAccountSensorSenseUpdateBody) HasPrefix(prefix []byte) bool {
	return bytes.HasPrefix(b.OpaqueBody, prefix)
}

func (b SelectedAccountSensorSenseUpdateBody) Prefix(length int) ([]byte, bool) {
	if length < 0 || length > len(b.OpaqueBody) {
		return nil, false
	}
	return append([]byte(nil), b.OpaqueBody[:length]...), true
}

func (b SelectedAccountSensorSenseUpdateBody) TailAfter(prefixLen int) ([]byte, bool) {
	if prefixLen < 0 || prefixLen > len(b.OpaqueBody) {
		return nil, false
	}
	return append([]byte(nil), b.OpaqueBody[prefixLen:]...), true
}

func ParseSelectedAccountStatus05Body(body []byte) (SelectedAccountStatus05Body, error) {
	if len(body) < 4 {
		return SelectedAccountStatus05Body{}, fmt.Errorf("selected-account status 0x05 body too short: %d", len(body))
	}
	return SelectedAccountStatus05Body{
		SelectorOrStatus: binary.BigEndian.Uint32(body[0:4]),
		OpaqueTail:       append([]byte(nil), body[4:]...),
	}, nil
}

func (b SelectedAccountStatus05Body) Marshal() []byte {
	out := make([]byte, 4+len(b.OpaqueTail))
	binary.BigEndian.PutUint32(out[0:4], b.SelectorOrStatus)
	copy(out[4:], b.OpaqueTail)
	return out
}

type GeneratedStatus struct {
	Status         uint16
	Token          uint16
	SequenceTag    byte
	ServerSequence uint32
}

func NewGeneratedStatus(token uint16, sequence uint32) GeneratedStatus {
	return GeneratedStatus{Status: StatusOK, Token: token, SequenceTag: 0x18, ServerSequence: sequence}
}

func (s GeneratedStatus) Marshal() []byte {
	out := make([]byte, 9)
	binary.BigEndian.PutUint16(out[0:2], s.Status)
	binary.BigEndian.PutUint16(out[2:4], s.Token)
	out[4] = s.SequenceTag
	binary.BigEndian.PutUint32(out[5:9], s.ServerSequence)
	return out
}

func NewCreateCharacterStatus(token uint16, sequence uint32, characterKey uint64) []byte {
	out := make([]byte, 17)
	copy(out, NewGeneratedStatus(token, sequence).Marshal())
	binary.BigEndian.PutUint64(out[9:17], (characterKey&0xffffffff)<<4)
	return out
}

type IdentityLookupStatus struct {
	Status     uint16
	Request    []byte
	ParentKeys []uint64
}

func NewIdentityLookupStatus(request []byte, parentKeys ...uint64) IdentityLookupStatus {
	if len(parentKeys) == 0 {
		parentKeys = []uint64{defaultAccountParentKey}
	}
	return IdentityLookupStatus{
		Status:     StatusOK,
		Request:    append([]byte(nil), request...),
		ParentKeys: append([]uint64(nil), parentKeys...),
	}
}

func (s IdentityLookupStatus) Marshal() []byte {
	out := make([]byte, 2+len(s.Request)+8*len(s.ParentKeys))
	binary.BigEndian.PutUint16(out[0:2], s.Status)
	copy(out[2:], s.Request)
	offset := 2 + len(s.Request)
	for _, key := range s.ParentKeys {
		binary.BigEndian.PutUint64(out[offset:offset+8], key)
		offset += 8
	}
	return out
}

func IsKnownIdentityLookupRequestLen(length int) bool {
	switch length {
	case 40, 76, 112, 148, 256:
		return true
	default:
		return false
	}
}

type ServiceSelectStatus struct {
	Status       uint16
	LocatorKind  byte
	ServiceToken [8]byte
	Locator      [128]byte
}

func NewServiceSelectStatus(token [8]byte, locator string) ServiceSelectStatus {
	var out ServiceSelectStatus
	out.Status = StatusOK
	out.LocatorKind = 2
	out.ServiceToken = token
	copy(out.Locator[:], []byte(locator))
	return out
}

func (s ServiceSelectStatus) Marshal() []byte {
	out := make([]byte, 2+1+8+128)
	binary.BigEndian.PutUint16(out[0:2], s.Status)
	out[2] = s.LocatorKind
	copy(out[3:11], s.ServiceToken[:])
	copy(out[11:], s.Locator[:])
	return out
}

type ActivityHandoffRequest struct {
	Token uint64
}

type ActivityHandoffStatus struct {
	Status       uint16
	RequestToken uint64
	EndpointIP   [4]byte
	EndpointPort uint32
}

func ParseActivityHandoffRequest(payload []byte) (ActivityHandoffRequest, error) {
	if len(payload) != 8 {
		return ActivityHandoffRequest{}, fmt.Errorf("activity handoff request len = %d, want 8", len(payload))
	}
	return ActivityHandoffRequest{Token: binary.BigEndian.Uint64(payload)}, nil
}

func NewActivityHandoffStatus(req ActivityHandoffRequest, endpoint string) (ActivityHandoffStatus, error) {
	host, portText, err := net.SplitHostPort(endpoint)
	if err != nil {
		return ActivityHandoffStatus{}, err
	}
	ip := net.ParseIP(host).To4()
	if ip == nil {
		return ActivityHandoffStatus{}, fmt.Errorf("activity endpoint host %q is not IPv4", host)
	}
	port, err := strconv.ParseUint(portText, 10, 16)
	if err != nil {
		return ActivityHandoffStatus{}, err
	}
	var out ActivityHandoffStatus
	out.Status = StatusOK
	out.RequestToken = req.Token
	copy(out.EndpointIP[:], ip)
	out.EndpointPort = uint32(port)
	return out, nil
}

func (s ActivityHandoffStatus) Marshal() []byte {
	out := make([]byte, 18)
	binary.BigEndian.PutUint16(out[0:2], s.Status)
	binary.BigEndian.PutUint64(out[2:10], s.RequestToken)
	copy(out[10:14], s.EndpointIP[:])
	binary.BigEndian.PutUint32(out[14:18], s.EndpointPort)
	return out
}

type ActivityStateReport40 struct {
	Marker          uint16
	PrivateEndpoint DemonwareSockAddr
	EndpointMask    [12]byte
	PublicEndpoint  DemonwareSockAddr
	OpaqueTail      [14]byte
}

func ParseActivityStateReport40(payload []byte) (ActivityStateReport40, error) {
	if len(payload) != 40 {
		return ActivityStateReport40{}, fmt.Errorf("activity-state report len = %d, want 40", len(payload))
	}
	var out ActivityStateReport40
	out.Marker = binary.BigEndian.Uint16(payload[0:2])
	copy(out.PrivateEndpoint.IP[:], payload[2:6])
	out.PrivateEndpoint.PortLE = binary.LittleEndian.Uint16(payload[6:8])
	copy(out.EndpointMask[:], payload[8:20])
	copy(out.PublicEndpoint.IP[:], payload[20:24])
	out.PublicEndpoint.PortLE = binary.LittleEndian.Uint16(payload[24:26])
	copy(out.OpaqueTail[:], payload[26:40])
	return out, nil
}

func (r ActivityStateReport40) Marshal() []byte {
	out := make([]byte, 40)
	binary.BigEndian.PutUint16(out[0:2], r.Marker)
	copy(out[2:6], r.PrivateEndpoint.IP[:])
	binary.LittleEndian.PutUint16(out[6:8], r.PrivateEndpoint.PortLE)
	copy(out[8:20], r.EndpointMask[:])
	copy(out[20:24], r.PublicEndpoint.IP[:])
	binary.LittleEndian.PutUint16(out[24:26], r.PublicEndpoint.PortLE)
	copy(out[26:40], r.OpaqueTail[:])
	return out
}

// Mode 4 carries an IPv4 endpoint; mode 16 carries eight 16-bit values.
const (
	ActivityStateModeDirect = 4
	ActivityStateModeRelay  = 16
)

type CapturedActivityState116 struct {
	OpaquePrefix [0x18]byte
	Report       ActivityStateReport40
	OpaqueMiddle [0x28]byte
	TailMarker   uint32
	WorldIP      [4]byte
	WorldToken   uint32
}

func ParseCapturedActivityState116(payload []byte) (CapturedActivityState116, error) {
	if len(payload) != 0x74 {
		return CapturedActivityState116{}, fmt.Errorf("captured activity-state len = %#x, want 0x74", len(payload))
	}
	var out CapturedActivityState116
	copy(out.OpaquePrefix[:], payload[:0x18])
	report, err := ParseActivityStateReport40(payload[0x18:0x40])
	if err != nil {
		return CapturedActivityState116{}, err
	}
	out.Report = report
	copy(out.OpaqueMiddle[:], payload[0x40:0x68])
	out.TailMarker = binary.BigEndian.Uint32(payload[0x68:0x6c])
	copy(out.WorldIP[:], payload[0x6c:0x70])
	out.WorldToken = binary.BigEndian.Uint32(payload[0x70:0x74])
	return out, nil
}

func (s CapturedActivityState116) Marshal() []byte {
	out := make([]byte, 0x74)
	copy(out[:0x18], s.OpaquePrefix[:])
	copy(out[0x18:0x40], s.Report.Marshal())
	copy(out[0x40:0x68], s.OpaqueMiddle[:])
	binary.BigEndian.PutUint32(out[0x68:0x6c], s.TailMarker)
	copy(out[0x6c:0x70], s.WorldIP[:])
	binary.BigEndian.PutUint32(out[0x70:0x74], s.WorldToken)
	return out
}

func (s *CapturedActivityState116) RewriteWorldEndpoint(endpoint DemonwareSockAddr) {
	s.Report.PrivateEndpoint = endpoint
	s.Report.PublicEndpoint = endpoint
	copy(s.WorldIP[:], endpoint.IP[:])
}

func BuildActivityStateMode4() []byte {
	payload := make([]byte, 0x74)
	binary.BigEndian.PutUint16(payload[0x18:0x1a], 0x24)
	binary.BigEndian.PutUint16(payload[0x6a:0x6c], 4)
	return payload
}

func BuildActivityStateMode16() []byte {
	payload := make([]byte, 0x80)
	copy(payload[0:0x10], []byte("d1-local-12d-key"))
	binary.BigEndian.PutUint64(payload[0x10:0x18], 1)
	binary.BigEndian.PutUint16(payload[0x18:0x1a], 0x24)
	copy(payload[0x1a:0x3e], []byte("d1-local-selected-activity-key-0001"))
	binary.BigEndian.PutUint64(payload[0x50:0x58], 1)
	binary.BigEndian.PutUint64(payload[0x58:0x60], 1)
	binary.BigEndian.PutUint16(payload[0x68:0x6a], 0)
	binary.BigEndian.PutUint16(payload[0x6a:0x6c], 0x10)
	binary.BigEndian.PutUint16(payload[0x6c:0x6e], 1)
	binary.BigEndian.PutUint16(payload[0x6e:0x70], 0)
	binary.BigEndian.PutUint32(payload[0x78:0x7c], 1)
	binary.BigEndian.PutUint32(payload[0x7c:0x80], 1)
	return payload
}

type ApplicationWrapper struct {
	Variant    uint8
	AppID      uint32
	Sequence   uint32
	AppPayload []byte
}

func (w ApplicationWrapper) Marshal() []byte {
	variant := w.Variant
	if variant == 0 {
		variant = 1
	}
	out := make([]byte, 13+len(w.AppPayload))
	out[0] = variant
	binary.BigEndian.PutUint32(out[1:5], w.AppID)
	binary.BigEndian.PutUint32(out[5:9], uint32(len(w.AppPayload)))
	binary.BigEndian.PutUint32(out[9:13], w.Sequence)
	copy(out[13:], w.AppPayload)
	return out
}

type DirectorActivitySubtype uint64

const (
	DirectorActivitySubtypePeerReservation   DirectorActivitySubtype = 1
	DirectorActivitySubtypePeerSetup         DirectorActivitySubtype = 2
	DirectorActivitySubtypeLaunchGate        DirectorActivitySubtype = 3
	DirectorActivitySubtypeDirectorSelection DirectorActivitySubtype = 4
)

type DirectorActivityRequest struct {
	Subtype                DirectorActivitySubtype
	TokenRaw               []byte
	SelectionRaw           []byte
	PeerSetupHandle        uint64
	PeerSetupHandlePresent bool
	PeerSetupIdentityState []byte
	PeerSetupPhase         uint64
	PeerSetupPhasePresent  bool
	PeerRecord             []byte
	PeerName               string
	Fields                 []wire.Field
}

func ParseDirectorActivityRequest(payload []byte) (DirectorActivityRequest, error) {
	fields, err := wire.Parse(payload)
	if err != nil {
		return DirectorActivityRequest{}, err
	}
	var out DirectorActivityRequest
	out.Fields = fields
	for _, field := range fields {
		switch field.Number {
		case 2:
			if field.Type == wire.TypeVarint {
				out.Subtype = DirectorActivitySubtype(field.Value)
			}
		case 3:
			if field.Type == wire.TypeVarint {
				out.TokenRaw = encodeProtoVarint(field.Value)
			}
		case 11:
			if field.Type == wire.TypeBytes {
				out.SelectionRaw = append([]byte(nil), field.Bytes...)
			}
		}
	}
	if tokenRaw, ok := protoRawVarintField(payload, 0, 0x18); ok {
		out.TokenRaw = tokenRaw
	}
	if out.Subtype == 0 {
		return DirectorActivityRequest{}, errors.New("director/activity request missing subtype")
	}
	if out.Subtype == DirectorActivitySubtypePeerSetup {
		out.PeerSetupHandle, out.PeerSetupHandlePresent = directorActivityPeerSetupHandle(fields)
		out.PeerSetupIdentityState, out.PeerSetupPhase, out.PeerSetupPhasePresent = directorActivityPeerSetupState(fields)
		out.PeerRecord, out.PeerName = directorActivityPeerIdentity(fields)
	}
	return out, nil
}

func directorActivityPeerSetupState(fields []wire.Field) ([]byte, uint64, bool) {
	for _, field := range fields {
		if field.Number != 8 || field.Type != wire.TypeBytes {
			continue
		}
		envelope, err := wire.Parse(field.Bytes)
		if err != nil {
			continue
		}
		for _, envelopeField := range envelope {
			if envelopeField.Number != 2 || envelopeField.Type != wire.TypeBytes {
				continue
			}
			peer, err := wire.Parse(envelopeField.Bytes)
			if err != nil {
				continue
			}
			for _, peerField := range peer {
				if peerField.Number != 1 || peerField.Type != wire.TypeBytes {
					continue
				}
				state, err := wire.Parse(peerField.Bytes)
				if err != nil {
					continue
				}
				var identity []byte
				var phase uint64
				var phasePresent bool
				for _, stateField := range state {
					switch {
					case stateField.Number == 4 && stateField.Type == wire.TypeBytes:
						identity = append([]byte(nil), stateField.Bytes...)
					case stateField.Number == 5 && stateField.Type == wire.TypeVarint:
						phase = stateField.Value
						phasePresent = true
					}
				}
				return identity, phase, phasePresent
			}
		}
	}
	return nil, 0, false
}

func directorActivityPeerSetupHandle(fields []wire.Field) (uint64, bool) {
	for _, field := range fields {
		if field.Number != 8 || field.Type != wire.TypeBytes {
			continue
		}
		envelope, err := wire.Parse(field.Bytes)
		if err != nil {
			continue
		}
		for _, envelopeField := range envelope {
			if envelopeField.Number == 1 && envelopeField.Type == wire.TypeVarint {
				return envelopeField.Value, true
			}
		}
	}
	return 0, false
}

func directorActivityPeerIdentity(fields []wire.Field) ([]byte, string) {
	for _, field := range fields {
		if field.Number != 8 || field.Type != wire.TypeBytes {
			continue
		}
		envelope, err := wire.Parse(field.Bytes)
		if err != nil {
			continue
		}
		for _, envelopeField := range envelope {
			if envelopeField.Number != 2 || envelopeField.Type != wire.TypeBytes {
				continue
			}
			peer, err := wire.Parse(envelopeField.Bytes)
			if err != nil {
				continue
			}
			var record []byte
			var name string
			for _, peerField := range peer {
				switch {
				case peerField.Number == 2 && peerField.Type == wire.TypeBytes:
					recordEnvelope, err := wire.Parse(peerField.Bytes)
					if err != nil {
						continue
					}
					for _, recordField := range recordEnvelope {
						if recordField.Number == 1 && recordField.Type == wire.TypeBytes && len(recordField.Bytes) == selectedAccountPeerRecordLen {
							record = append([]byte(nil), recordField.Bytes...)
							break
						}
					}
				case peerField.Number == 3 && peerField.Type == wire.TypeBytes:
					name = string(peerField.Bytes)
				}
			}
			if len(record) == selectedAccountPeerRecordLen && name != "" {
				return record, name
			}
		}
	}
	return nil, ""
}

func BuildDirectorActivityStatus(req DirectorActivityRequest, body []byte) []byte {
	out := make([]byte, 0, 2+8+len(req.TokenRaw)+len(body))
	out = append(out, 0x00, 0xc8, 0x08)
	out = append(out, encodeProtoVarint(uint64(req.Subtype))...)
	out = append(out, 0x10)
	out = append(out, req.TokenRaw...)
	out = append(out, body...)
	return out
}

func BuildNoPeerDirectorStatus(req DirectorActivityRequest) []byte {
	return BuildDirectorActivityStatus(req, []byte{0x1a, 0x03, 0x10, 0x90, 0x03})
}

func BuildLaunchGateDirectorStatus(req DirectorActivityRequest) []byte {
	return BuildDirectorActivityStatus(req, []byte{0x2a, 0x00})
}

func BuildHandleDirectorStatus(req DirectorActivityRequest, handle uint64) []byte {
	enc := wire.NewEncoder()
	enc.Varint(1, handle)
	nested := enc.BytesValue()
	body := make([]byte, 0, 2+len(nested))
	body = append(body, 0x2a)
	body = append(body, encodeProtoVarint(uint64(len(nested)))...)
	body = append(body, nested...)
	return BuildDirectorActivityStatus(req, body)
}

func DirectorActivityStatusSubtype(payload []byte) (DirectorActivitySubtype, bool) {
	if len(payload) < 2 || binary.BigEndian.Uint16(payload[:2]) != StatusOK {
		return 0, false
	}
	fields, err := wire.Parse(payload[2:])
	if err != nil {
		return 0, false
	}
	for _, field := range fields {
		if field.Number == 1 && field.Type == wire.TypeVarint {
			return DirectorActivitySubtype(field.Value), true
		}
	}
	return 0, false
}

func RewriteDirectorActivityStatusToken(payload []byte, tokenRaw []byte) ([]byte, bool) {
	if len(tokenRaw) == 0 || len(payload) < 2 || binary.BigEndian.Uint16(payload[:2]) != StatusOK {
		return nil, false
	}
	return replaceProtoRawVarintField(payload, 2, 0x10, tokenRaw)
}

func rewriteDirectorActivityStatusPeerTransport(payload, liveRecord []byte, endpoint DemonwareSockAddr) ([]byte, int) {
	if len(payload) < 2 || binary.BigEndian.Uint16(payload[:2]) != StatusOK {
		return payload, 0
	}
	if liveRecord != nil && len(liveRecord) != selectedAccountPeerRecordLen {
		return payload, 0
	}
	out := append([]byte(nil), payload...)
	rewritten := 0
	for searchStart := 0; searchStart < len(out); {
		rel := bytes.Index(out[searchStart:], selectedAccountPeerNATMask)
		if rel < 0 {
			break
		}
		maskStart := searchStart + rel
		recordStart := maskStart - 14
		recordEnd := recordStart + selectedAccountPeerRecordLen
		if recordStart >= 0 && recordEnd <= len(out) {
			if liveRecord != nil {
				// Match selected-account membership projection: the session id,
				// endpoints, and security key identify the live transport, while
				// bytes 32:44 remain the server-owned account/membership span.
				copy(out[recordStart:recordStart+32], liveRecord[:32])
				copy(out[recordStart+44:recordEnd], liveRecord[44:])
			}
			wireEndpoint := endpoint.Marshal()
			copy(out[recordStart+8:recordStart+14], wireEndpoint)
			copy(out[recordStart+26:recordStart+32], wireEndpoint)
			rewritten++
			searchStart = recordEnd
			continue
		}
		searchStart = maskStart + len(selectedAccountPeerNATMask)
	}
	if rewritten == 0 {
		return payload, 0
	}
	return out, rewritten
}

// RewriteDirectorActivityStatusPeerEndpoints replaces both socket addresses in
// every byte-aligned 60-byte Demonware peer record carried by a Director
// status. It leaves all other captured peer fields unchanged.
func RewriteDirectorActivityStatusPeerEndpoints(payload []byte, endpoint DemonwareSockAddr) ([]byte, int) {
	return rewriteDirectorActivityStatusPeerTransport(payload, nil, endpoint)
}

// RewriteDirectorActivityStatusPeerTransport projects the live client's
// transport/session id and security key into each Director peer record and
// routes both advertised endpoints to the local world listener.
func RewriteDirectorActivityStatusPeerTransport(payload, liveRecord []byte, endpoint DemonwareSockAddr) ([]byte, int) {
	return rewriteDirectorActivityStatusPeerTransport(payload, liveRecord, endpoint)
}

// RewriteDirectorActivityStatusPeerIdentity rebuilds a peer-reservation
// status with the complete live peer record and name. Rebuilding the nested
// protobuf fields is required because a live peer name need not have the same
// byte length as the captured fixture name.
func RewriteDirectorActivityStatusPeerIdentity(payload, liveRecord []byte, endpoint DemonwareSockAddr, peerName string) ([]byte, int) {
	if len(payload) < 2 || binary.BigEndian.Uint16(payload[:2]) != StatusOK ||
		len(liveRecord) != selectedAccountPeerRecordLen || peerName == "" {
		return payload, 0
	}
	statusFields, err := wire.Parse(payload[2:])
	if err != nil {
		return payload, 0
	}
	rewritten := 0
	for statusIndex := range statusFields {
		statusField := &statusFields[statusIndex]
		if statusField.Number != 3 || statusField.Type != wire.TypeBytes {
			continue
		}
		reservationFields, err := wire.Parse(statusField.Bytes)
		if err != nil {
			continue
		}
		for reservationIndex := range reservationFields {
			reservationField := &reservationFields[reservationIndex]
			if reservationField.Number != 1 || reservationField.Type != wire.TypeBytes {
				continue
			}
			peerFields, err := wire.Parse(reservationField.Bytes)
			if err != nil {
				continue
			}
			peerRewritten := false
			for peerIndex := range peerFields {
				peerField := &peerFields[peerIndex]
				switch {
				case peerField.Number == 1 && peerField.Type == wire.TypeBytes:
					recordFields, err := wire.Parse(peerField.Bytes)
					if err != nil {
						continue
					}
					for recordIndex := range recordFields {
						recordField := &recordFields[recordIndex]
						if recordField.Number != 1 || recordField.Type != wire.TypeBytes || len(recordField.Bytes) != selectedAccountPeerRecordLen {
							continue
						}
						record := append([]byte(nil), liveRecord...)
						wireEndpoint := endpoint.Marshal()
						copy(record[8:14], wireEndpoint)
						copy(record[26:32], wireEndpoint)
						recordField.Bytes = record
						peerField.Bytes = marshalWireFields(recordFields)
						peerRewritten = true
						break
					}
				case peerField.Number == 2 && peerField.Type == wire.TypeBytes:
					peerField.Bytes = []byte(peerName)
				}
			}
			if !peerRewritten {
				continue
			}
			reservationField.Bytes = marshalWireFields(peerFields)
			rewritten++
		}
		statusField.Bytes = marshalWireFields(reservationFields)
	}
	if rewritten == 0 {
		return payload, 0
	}
	out := append([]byte{0x00, 0xc8}, marshalWireFields(statusFields)...)
	return out, rewritten
}

func marshalWireFields(fields []wire.Field) []byte {
	enc := wire.NewEncoder()
	for _, field := range fields {
		switch field.Type {
		case wire.TypeVarint:
			enc.Varint(field.Number, field.Value)
		case wire.TypeFixed64:
			if len(field.Bytes) == 8 {
				enc.Fixed64(field.Number, binary.LittleEndian.Uint64(field.Bytes))
			}
		case wire.TypeBytes:
			enc.Bytes(field.Number, field.Bytes)
		case wire.TypeFixed32:
			if len(field.Bytes) == 4 {
				enc.Fixed32(field.Number, binary.LittleEndian.Uint32(field.Bytes))
			}
		}
	}
	return enc.BytesValue()
}

func BuildTokenStatus13(requestPayload []byte) []byte {
	out := make([]byte, 0, 16)
	out = append(out, 0x00, 0xc8)
	if len(requestPayload) >= 8 {
		out = append(out, 0x08)
		out = append(out, encodeProtoVarint(binary.BigEndian.Uint64(requestPayload[:8]))...)
		out = append(out, 0x10, 0x00)
	}
	return out
}

type DemonwareSockAddr struct {
	IP     [4]byte
	PortLE uint16
}

func SockAddrForEndpoint(endpoint string) (DemonwareSockAddr, error) {
	host, portText, err := net.SplitHostPort(endpoint)
	if err != nil {
		return DemonwareSockAddr{}, err
	}
	ip := net.ParseIP(host).To4()
	if ip == nil {
		return DemonwareSockAddr{}, fmt.Errorf("endpoint host %q is not IPv4", host)
	}
	port, err := strconv.ParseUint(portText, 10, 16)
	if err != nil {
		return DemonwareSockAddr{}, err
	}
	var out DemonwareSockAddr
	copy(out.IP[:], ip)
	out.PortLE = uint16(port)
	return out, nil
}

func (a DemonwareSockAddr) Marshal() []byte {
	out := make([]byte, 6)
	copy(out[:4], a.IP[:])
	binary.LittleEndian.PutUint16(out[4:6], a.PortLE)
	return out
}

func encodeProtoVarint(value uint64) []byte {
	var out []byte
	for value >= 0x80 {
		out = append(out, byte(value)|0x80)
		value >>= 7
	}
	out = append(out, byte(value))
	return out
}

func protoRawVarintField(payload []byte, offset int, wantTag byte) ([]byte, bool) {
	start, end, ok := protoRawVarintFieldBounds(payload, offset, wantTag)
	if !ok {
		return nil, false
	}
	return append([]byte(nil), payload[start:end]...), true
}

func replaceProtoRawVarintField(payload []byte, offset int, wantTag byte, raw []byte) ([]byte, bool) {
	start, end, ok := protoRawVarintFieldBounds(payload, offset, wantTag)
	if !ok {
		return nil, false
	}
	out := make([]byte, 0, len(payload)-(end-start)+len(raw))
	out = append(out, payload[:start]...)
	out = append(out, raw...)
	out = append(out, payload[end:]...)
	return out, true
}

func protoRawVarintFieldBounds(payload []byte, offset int, wantTag byte) (int, int, bool) {
	for i := offset; i < len(payload); {
		tag := payload[i]
		i++
		wireType := tag & 0x07
		valueStart := i
		switch wireType {
		case wire.TypeVarint:
			for i < len(payload) {
				b := payload[i]
				i++
				if b&0x80 == 0 {
					if tag == wantTag {
						return valueStart, i, true
					}
					break
				}
			}
			if i > len(payload) {
				return 0, 0, false
			}
		case wire.TypeFixed64:
			i += 8
		case wire.TypeBytes:
			length, next, ok := protoReadVarint(payload, i)
			if !ok {
				return 0, 0, false
			}
			i = next + int(length)
		case wire.TypeFixed32:
			i += 4
		default:
			return 0, 0, false
		}
		if i > len(payload) {
			return 0, 0, false
		}
	}
	return 0, 0, false
}

func protoReadVarint(payload []byte, offset int) (uint64, int, bool) {
	var value uint64
	for shift, i := uint(0), offset; i < len(payload) && shift < 64; shift, i = shift+7, i+1 {
		b := payload[i]
		value |= uint64(b&0x7f) << shift
		if b&0x80 == 0 {
			return value, i + 1, true
		}
	}
	return 0, offset, false
}
