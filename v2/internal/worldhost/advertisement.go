package worldhost

import (
	"fmt"
	"math"

	"github.com/kallsyms/ad-astra/internal/peerprofile"
)

// PublishAdvertisement publishes the state actually owned by this advertised
// host. Callers must not substitute the connected client's peer credentials or
// local players. Multiple worlds require distinct host identities; publishing
// does not create or merge a world instance.
func (h *Identity) PublishAdvertisement(value peerprofile.Advertisement) error {
	s := value.State
	if len(s.Players.Entries) > 20 || s.OccupiedPlayerSlots > 20 || s.AvailablePlayerSlots > 20 || int(s.AvailablePlayerSlots)+int(s.OccupiedPlayerSlots) > 20 || s.Unknown1A4 > 3 || s.Unknown1A8 > 3 || s.Unknown1BD > 127 || value.Compatibility.Protocol > 7 || value.Compatibility.Build04 > 65534 || value.Compatibility.Build08 > 65534 {
		return fmt.Errorf("host advertisement exceeds native bounds")
	}
	for _, counts := range [][20]uint8{s.PartySizeCounts, s.JoinCapacityByPartySize} {
		for _, count := range counts {
			if count > 20 {
				return fmt.Errorf("host advertisement party count exceeds native slots")
			}
		}
	}
	for _, value := range []int32{s.Players.Unknown00, s.Players.Unknown04, s.Players.Unknown08} {
		if value < -1000 || value > 1047 {
			return fmt.Errorf("host advertisement player scalar exceeds wire bounds")
		}
	}
	if s.Players.DifficultyDeltaCode >= 1<<19 {
		return fmt.Errorf("host advertisement difficulty exceeds wire bounds")
	}
	for _, entry := range s.Players.Entries {
		if entry.Unknown1C > 31 || entry.Unknown20 > 31 || entry.Unknown14 < -1 || entry.Unknown14 > 31 || entry.Unknown18 > 2047 {
			return fmt.Errorf("host advertisement player entry exceeds wire bounds")
		}
	}
	for _, v := range []float32{s.Unknown1AC, s.Unknown1B0, s.Unknown1B4} {
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
			return fmt.Errorf("host advertisement has non-finite matchmaking value")
		}
	}
	h.advertisementMu.Lock()
	defer h.advertisementMu.Unlock()
	h.advertisement = cloneAdvertisement(value)
	return nil
}

func (h *Identity) Advertisement() peerprofile.Advertisement {
	h.advertisementMu.RLock()
	defer h.advertisementMu.RUnlock()
	return cloneAdvertisement(h.advertisement)
}

func cloneAdvertisement(value peerprofile.Advertisement) peerprofile.Advertisement {
	value.State.Players.Entries = append(value.State.Players.Entries[:0:0], value.State.Players.Entries...)
	if value.State.Unknown0C != nil {
		v := *value.State.Unknown0C
		value.State.Unknown0C = &v
	}
	return value
}
