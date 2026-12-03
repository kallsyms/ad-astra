package bap

import (
	"crypto/sha256"
	"fmt"
	"maps"
)

// Normalization removes a native word from the legacy mission wire layout.
// Retain its original record occurrence separately, bound to this exact request.
type orbisSenseMetadata struct {
	token  [8]byte
	body   [32]byte
	update StorySenseUpdate
}

func normalizeOrbisSenseRequest(request SelectedAccountRequest) (SelectedAccountRequest, error) {
	body, native, err := orbisSenseForMissionWithSource(request.Body)
	if err != nil {
		return SelectedAccountRequest{}, err
	}
	for _, record := range native.Records {
		if record.PlayerState != nil && (record.PlayerState.OrbisUnknown28 < -128 || record.PlayerState.OrbisUnknown28 > 127) {
			return SelectedAccountRequest{}, fmt.Errorf("native player assignment exceeds its signed-byte producer")
		}
	}
	request.Body = body
	request.nativeSense = &orbisSenseMetadata{token: request.ServiceToken, body: sha256.Sum256(body), update: native}
	return request, nil
}

func restoreOrbisPlayerWords(request SelectedAccountRequest, update *StorySenseUpdate) error {
	native := request.nativeSense
	if native == nil {
		return nil
	}
	if native.token != request.ServiceToken || native.body != sha256.Sum256(request.Body) ||
		native.update.Prefix != update.Prefix || len(native.update.Records) != len(update.Records) {
		return fmt.Errorf("native player observation does not match normalized request")
	}
	for index, source := range native.update.Records {
		if source.PlayerState == nil {
			continue
		}
		record := &update.Records[index]
		if record.Sensor != source.Sensor || record.Sequence != source.Sequence || record.PlayerState == nil || source.orbisPlayerWordBit <= 0 {
			return fmt.Errorf("native player observation lost its original record occurrence")
		}
		record.PlayerState.OrbisUnknown28 = source.PlayerState.OrbisUnknown28
		record.orbisPlayerWordBit = source.orbisPlayerWordBit
	}
	return nil
}

// Called only after whole-batch ownership, load epoch and fresh sequence checks.
// A different native assignment needs another real reply even when Ready was
// already acknowledged. Neither this observation nor its echo fabricates Started.
func (core *selectedAccountCore) observeOrbisPlayerWord(wire *towerBubbleState, record StorySenseRecord) bool {
	if core.Role != SelectedAccountPrimaryStream || !core.Published || core.PeerWithdrawn || !core.ClientSceneInitialized ||
		record.Sensor != core.primaryPlayerSensorKey() || record.orbisPlayerWordBit <= 0 ||
		record.PlayerState == nil || !record.PlayerState.Core.Ready() || wire.current == nil ||
		wire.current.Index < 0 || wire.current.Ordinal < 0 || core.Load.Epoch != wire.sensorEpoch ||
		record.PlayerState.Core.ContentOrdinal != wire.current.Index>>3 || core.Join.Identity.CharacterKey == 0 {
		return false
	}
	character := core.Join.Identity.CharacterKey
	word := record.PlayerState.OrbisUnknown28
	if previous, ok := wire.orbisPlayerAssignments[character]; ok && previous == word {
		return false
	}
	retained := maps.Clone(wire.orbisPlayerAssignments)
	if retained == nil {
		retained = map[uint64]int32{}
	}
	retained[character] = word
	wire.orbisPlayerAssignments = retained
	return true
}
