package demonware

import (
	"bytes"
	"encoding/binary"
)

// ClientTicket is the 0x91-byte local auth ticket layout. The magic is little
// endian; all remaining integers are big endian. Unknown fields retain the
// existing local-server defaults; their names do not assert retail semantics.
type ClientTicket struct {
	Magic      uint32
	Version    uint8
	Unknown05  uint32
	IssuedAt   uint32
	ExpiresAt  uint32
	Unknown11  uint64
	UserID     uint64
	Username   [64]byte
	SessionKey [24]byte
	Unknown79  [7]byte
	Unknown80  uint32
	Unknown84  uint32
	Unknown88  [3]byte
	Service    [6]byte
}

func NewClientTicket(username string, userID uint64, key [24]byte, now uint32) ClientTicket {
	ticket := ClientTicket{
		Magic: 0xefbdadde, Unknown05: 1, IssuedAt: now, ExpiresAt: now + 30000,
		UserID: userID, SessionKey: key, Unknown79: [7]byte{1, 0, 0, 0, 1, 0, 0},
		Unknown80: 1, Unknown84: 1, Unknown88: [3]byte{1, 1, 1},
		Service: [6]byte{'D', '1', 'P', 'S', '3', 0},
	}
	copy(ticket.Username[:], username)
	return ticket
}

func (t ClientTicket) Marshal() []byte {
	var out bytes.Buffer
	_ = binary.Write(&out, binary.BigEndian, t)
	data := out.Bytes()
	binary.LittleEndian.PutUint32(data[:4], t.Magic)
	return data
}

// ServerTicket is the local 0x80-byte ticket, not a decoded retail sealed ticket.
type ServerTicket struct {
	Label      [32]byte
	SessionKey [24]byte
	Unknown38  [64]byte
	IVSeed     uint64
}

func NewServerTicket(key [24]byte, seed uint64) ServerTicket {
	ticket := ServerTicket{SessionKey: key, IVSeed: seed}
	copy(ticket.Label[:], "d1-local-server-ticket")
	return ticket
}
func (t ServerTicket) Marshal() []byte {
	var out bytes.Buffer
	_ = binary.Write(&out, binary.BigEndian, t)
	return out.Bytes()
}

func TokenUsername(token []byte) string {
	if len(token) > 64 {
		if end := bytes.IndexByte(token[64:], 0); end > 0 {
			return string(token[64 : 64+end])
		}
	}
	return "d1-local"
}

func (r AuthRequest) ClientTicket(now uint32) ClientTicket {
	username := TokenUsername(r.DecodedToken)
	if r.Username != "" {
		username = r.Username
	}
	return NewClientTicket(username, r.UserID, r.SessionKey, now)
}
