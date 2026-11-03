package bap

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"strconv"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/internal/wire"
	"github.com/kallsyms/ad-astra/internal/worldwire"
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
)

var destinyPrefaceMagic = [7]byte{'D', 'E', 'S', 'T', 'I', 'N', 'Y'}

type Plaintext struct {
	ID      uint16
	Context uint32
	Payload []byte
}

// ResourceSubscriptionRequest is the shared C0c subscribe/C0e unsubscribe body.
// The parent kind is one byte here, unlike its uint32 resource-list encoding.
// June16/July28/July30 begin with kinds4/0/2 for one account, then repeat0/2
// for other keys. These carry resource identity; receiving two requests does
// not by itself establish an acknowledgement or recovered readiness condition.
type ResourceSubscriptionRequest struct {
	ParentKind uint8
	ParentKey  uint64
}

func ParseResourceSubscriptionRequest(payload []byte) (ResourceSubscriptionRequest, error) {
	if len(payload) != 9 {
		return ResourceSubscriptionRequest{}, fmt.Errorf("resource subscription body has %d bytes, want 9", len(payload))
	}
	return ResourceSubscriptionRequest{ParentKind: payload[0], ParentKey: binary.BigEndian.Uint64(payload[1:])}, nil
}

func (r ResourceSubscriptionRequest) Marshal() []byte {
	return binary.BigEndian.AppendUint64([]byte{r.ParentKind}, r.ParentKey)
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
	SAAllocateEntityIndices          SelectedAccountKind = 0x13
	SAFreeEntityIndices              SelectedAccountKind = 0x14
	SAClientAuthoritativeDataUpdate  SelectedAccountKind = 0x15
	SAClientIdentityUpdate           SelectedAccountKind = 0x16
	SAConnectivityFailure            SelectedAccountKind = 0x23
	SAMembershipAcknowledgement      SelectedAccountKind = 0x24
	SASendClientHeartbeat            SelectedAccountKind = 0x25
	SAReportLagSwitch                SelectedAccountKind = 0x2c
	SAConnectionQualityReport        SelectedAccountKind = 0x2d
	SAHighWater                      SelectedAccountKind = 0x2f
	SARefreshInspirations            SelectedAccountKind = 0x30
)

type SelectedAccountRequest = SelectedAccountEnvelope

type RetailPrefaceResponse struct {
	Status        uint16
	Magic         [7]byte
	Version       uint8
	RandomPadding [60]uint16
}

type RetailPrefaceRequest struct {
	Magic         [7]byte
	Version       uint8
	RandomPadding [60]uint16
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
	out.RandomPadding = parsePrefacePadding(material)
	return out
}

func ParseRetailPrefaceRequest(payload []byte) (RetailPrefaceRequest, error) {
	if len(payload) != 128 {
		return RetailPrefaceRequest{}, fmt.Errorf("retail preface request len = %d, want 128", len(payload))
	}
	var out RetailPrefaceRequest
	copy(out.Magic[:], payload[:7])
	out.Version = payload[7]
	out.RandomPadding = parsePrefacePadding(payload[8:])
	if out.Magic != destinyPrefaceMagic || out.Version != 1 {
		return RetailPrefaceRequest{}, fmt.Errorf("retail preface request marker = %x/%d", out.Magic, out.Version)
	}
	return out, nil
}

func (r RetailPrefaceRequest) Marshal() []byte {
	out := make([]byte, 128)
	copy(out[:7], r.Magic[:])
	out[7] = r.Version
	putPrefacePadding(out[8:], r.RandomPadding)
	return out
}

func NewRetailPrefaceResponse(material []byte) RetailPrefaceResponse {
	var out RetailPrefaceResponse
	out.Status = StatusOK
	out.Magic = destinyPrefaceMagic
	out.Version = 1
	out.RandomPadding = parsePrefacePadding(material)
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
	out.RandomPadding = parsePrefacePadding(payload[10:])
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
	putPrefacePadding(out[10:], r.RandomPadding)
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

// Membership origin distinguishes a peer snapshot from the source manager's
// ordered withdrawal/claim control. Both can already own projected sensor rows.
type missionMembershipOrigin uint8

const (
	missionMembershipOwn missionMembershipOrigin = iota
	missionMembershipPeerSnapshot
	missionMembershipOwnedControl
)

type SelectedAccountResponse struct {
	missionMembershipForwarded bool
	missionMembershipOrigin    missionMembershipOrigin
	missionPublication         *missionPublicationReceipt
	selectedPublication        *selectedAccountPublicationReceipt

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

type SelectedAccountSensorSenseUpdateBody struct {
	Word0      uint32
	OpaqueBody []byte
}

type SelectedAccountStatus05Body struct {
	SelectorOrStatus uint32
	OpaqueTail       []byte
}

func NewSelectedAccountRequest(token [8]byte, kind SelectedAccountKind, body []byte, header uint32) SelectedAccountRequest {
	return SelectedAccountRequest{ServiceToken: token, Variant: DefaultSelectedAccountVariant, Kind: kind, UnknownHeader: header, Body: append([]byte(nil), body...)}
}

func ParseSelectedAccountRequest(payload []byte) (SelectedAccountRequest, error) {
	return ParseSelectedAccountEnvelope(payload)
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

// The completion header consumes 36 bits, so the full character key starts
// in the low nibble of byte 8. Do not splice its low 32 bits after a padded
// standalone status; that loses the character's high identity bits.
type CreateCharacterResponse struct {
	Status       uint16
	Token        uint16
	Result       int8
	Sequence     int32
	CharacterKey uint64
}

func (r CreateCharacterResponse) Marshal() []byte {
	var w SchemaBitWriter
	w.WriteUint(uint64(r.Status), 16)
	w.WriteUint(uint64(r.Token), 16)
	w.WriteUint(uint64(r.Result+1), 4)
	w.WriteUint(uint64(int64(r.Sequence)+0x80000000), 32)
	w.WriteUint(r.CharacterKey, 64)
	return w.Bytes()
}

func NewCreateCharacterStatus(token uint16, sequence uint32, characterKey uint64) []byte {
	return (CreateCharacterResponse{
		Status: StatusOK, Token: token, Sequence: int32(sequence >> 4), CharacterKey: characterKey,
	}).Marshal()
}

type IdentityLookupStatus struct {
	Status     uint16
	Request    []byte
	ParentKeys []uint64
}

func NewIdentityLookupStatus(request []byte, parentKeys ...uint64) IdentityLookupStatus {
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

// Identity lookup requests carry a u16 entry count, two further bytes, then
// one 36-byte entry per queried peer beginning with its 16-byte online name.
// The status echoes the request and appends one parent key per entry.
const (
	identityLookupHeaderSize = 4
	identityLookupEntrySize  = 36
	identityLookupNameSize   = 16
	identityLookupMaxEntries = 7
)

// ParseIdentityLookupNames returns the queried online names in request order.
func ParseIdentityLookupNames(request []byte) ([]string, error) {
	if len(request) < identityLookupHeaderSize {
		return nil, fmt.Errorf("short identity lookup")
	}
	n := int(binary.BigEndian.Uint16(request[:2]))
	if n < 1 || n > identityLookupMaxEntries || len(request) != identityLookupHeaderSize+identityLookupEntrySize*n {
		return nil, fmt.Errorf("invalid identity lookup count")
	}
	names := make([]string, n)
	for i := range names {
		entry := request[identityLookupHeaderSize+identityLookupEntrySize*i:]
		names[i] = string(bytes.TrimRight(entry[:identityLookupNameSize], "\x00"))
	}
	return names, nil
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

type ActivityStateReport40 = bapwire.ActivityStateReport
type ActivityStateIPv4 = bapwire.ActivityStateIPv4

func ParseActivityStateReport40(payload []byte) (ActivityStateReport40, error) {
	return bapwire.ParseActivityStateReport(payload)
}
func ParseActivityStateIPv4(payload []byte) (ActivityStateIPv4, error) {
	return bapwire.ParseActivityStateIPv4(payload)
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
	DirectorActivitySubtypePeerSetupRelease  DirectorActivitySubtype = 3
	DirectorActivitySubtypeDirectorSelection DirectorActivitySubtype = 4
)

type DirectorActivityRequest struct {
	Subtype                DirectorActivitySubtype
	Token                  uint64
	SelectionRaw           []byte
	PeerSetupHandle        uint64
	PeerSetupHandlePresent bool
	// Retain these nested raw operands without asserting identity or phase
	// semantics. Legacy JSON keys remain stable for diagnostic consumers.
	PeerSetupUnknownField4        []byte `json:"PeerSetupIdentityState"`
	PeerSetupUnknownField5        uint64 `json:"PeerSetupPhase"`
	PeerSetupUnknownField5Present bool   `json:"PeerSetupPhasePresent"`
	PeerRecord                    []byte
	PeerName                      string
	Fields                        []wire.Field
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
				out.Token = field.Value
			}
		case 11:
			if field.Type == wire.TypeBytes {
				out.SelectionRaw = append([]byte(nil), field.Bytes...)
			}
		}
	}
	if out.Subtype == 0 {
		return DirectorActivityRequest{}, errors.New("director/activity request missing subtype")
	}
	if out.Subtype == DirectorActivitySubtypePeerSetup {
		out.PeerSetupHandle, out.PeerSetupHandlePresent = directorActivityPeerSetupHandle(fields)
		out.PeerSetupUnknownField4, out.PeerSetupUnknownField5, out.PeerSetupUnknownField5Present = directorActivityPeerSetupState(fields)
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
				var field4Raw []byte
				var field5 uint64
				var field5Present bool
				for _, stateField := range state {
					switch {
					case stateField.Number == 4 && stateField.Type == wire.TypeBytes:
						field4Raw = append([]byte(nil), stateField.Bytes...)
					case stateField.Number == 5 && stateField.Type == wire.TypeVarint:
						field5 = stateField.Value
						field5Present = true
					}
				}
				return field4Raw, field5, field5Present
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

// DirectorActivityStatus echoes the numeric transaction token. Protobuf accepts
// non-minimal varints on input; responses use the canonical encoding.
type DirectorActivityStatus struct {
	Subtype DirectorActivitySubtype
	Token   uint64
	Body    []byte // already encoded, typed subtype-specific fields
}

func (s DirectorActivityStatus) Marshal() []byte {
	enc := wire.NewEncoder()
	enc.Varint(1, uint64(s.Subtype))
	enc.Varint(2, s.Token)
	return append(statusProtobuf(StatusOK, enc.BytesValue()), s.Body...)
}

func statusProtobuf(status uint16, body []byte) []byte {
	return append(binary.BigEndian.AppendUint16(nil, status), body...)
}

func BuildDirectorActivityStatus(req DirectorActivityRequest, body []byte) []byte {
	return (DirectorActivityStatus{Subtype: req.Subtype, Token: req.Token, Body: body}).Marshal()
}

// DirectorPeerSetupStatus is the shared field5 status: subtype2 returns a
// peer-setup handle, while subtype3 acknowledges its release without one.
type DirectorPeerSetupStatus struct{ Handle *uint64 }

func (g DirectorPeerSetupStatus) Marshal() []byte {
	nested := wire.NewEncoder()
	if g.Handle != nil {
		nested.Varint(1, *g.Handle)
	}
	enc := wire.NewEncoder()
	enc.Bytes(5, nested.BytesValue())
	return enc.BytesValue()
}

func BuildNoPeerDirectorStatus(req DirectorActivityRequest) []byte {
	return buildDirectorReservationStatus(req, bapwire.DirectorReservation{UnknownField2: 400})
}

func BuildPeerSetupReleaseDirectorStatus(req DirectorActivityRequest) []byte {
	return BuildDirectorActivityStatus(req, (DirectorPeerSetupStatus{}).Marshal())
}

func BuildHandleDirectorStatus(req DirectorActivityRequest, handle uint64) []byte {
	return BuildDirectorActivityStatus(req, (DirectorPeerSetupStatus{Handle: &handle}).Marshal())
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

type DemonwareSockAddr = worldwire.SockAddr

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

type ClientConfigStatus struct {
	RequestToken *uint64
	Result       uint64
}

func (s ClientConfigStatus) Marshal() []byte {
	enc := wire.NewEncoder()
	if s.RequestToken != nil {
		enc.Varint(1, *s.RequestToken)
		enc.Varint(2, s.Result)
	}
	return statusProtobuf(StatusOK, enc.BytesValue())
}

func BuildClientConfigResponse13(requestPayload []byte) []byte {
	response := ClientConfigStatus{}
	if len(requestPayload) >= 8 {
		token := binary.BigEndian.Uint64(requestPayload[:8])
		response.RequestToken = &token
	}
	return response.Marshal()
}
