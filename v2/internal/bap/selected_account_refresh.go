package bap

import (
	"encoding/binary"
	"fmt"
)

// ActivityClientRefresh reports the client's membership revision and loaded
// resource-map index. Native00274620 reads the revision from membership+0;
// 0014dcf4/00158dbc converts the current packed slice to (slice>>3)&63,
// preserving -1 for unloaded. Neither field is a sensor replication epoch.
type ActivityClientRefresh struct {
	MembershipRevision uint32
	MapBubbleIndex     int32
}

func ParseActivityClientRefresh(body []byte) (ActivityClientRefresh, error) {
	if len(body) != 8 {
		return ActivityClientRefresh{}, fmt.Errorf("invalid activity client refresh extent")
	}
	request := ActivityClientRefresh{
		MembershipRevision: binary.BigEndian.Uint32(body),
		MapBubbleIndex:     int32(binary.BigEndian.Uint32(body[4:]) ^ 0x80000000),
	}
	if request.MapBubbleIndex < -1 || request.MapBubbleIndex >= 64 {
		return ActivityClientRefresh{}, fmt.Errorf("invalid activity client refresh map index %d", request.MapBubbleIndex)
	}
	return request, nil
}
