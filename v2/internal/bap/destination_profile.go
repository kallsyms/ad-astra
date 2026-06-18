package bap

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"strings"

	"github.com/kallsyms/d1-server/v2/internal/wire"
)

const (
	destinationProfileTower      = "tower"
	destinationProfileCosmodrome = "cosmodrome"
)

var (
	directorSelectionTowerKey      = mustHexBytes("08fbf5a0f90d10c8cb80f605")
	directorSelectionCosmodromeKey = mustHexBytes("0889ddb6f00610f4b3a6a406")
)

func mustHexBytes(s string) []byte {
	out, err := hex.DecodeString(s)
	if err != nil {
		panic(err)
	}
	return out
}

func normalizeDestinationProfile(profile string) string {
	switch strings.ToLower(strings.TrimSpace(profile)) {
	case "", "default", "tower", "tower-solo", "tower_solo", "tower-solo-gold":
		return destinationProfileTower
	case "cosmodrome", "earth", "old-russia", "old_russia", "edz":
		return destinationProfileCosmodrome
	default:
		return destinationProfileTower
	}
}

func destinationProfileForDirectorRequest(req DirectorActivityRequest) string {
	key := directorSelectionKey(req)
	switch {
	case bytes.Equal(key, directorSelectionCosmodromeKey):
		return destinationProfileCosmodrome
	case bytes.Equal(key, directorSelectionTowerKey):
		return destinationProfileTower
	default:
		return ""
	}
}

func directorSelectionKey(req DirectorActivityRequest) []byte {
	for _, field := range req.Fields {
		if field.Number == 11 && field.Type == wire.TypeBytes {
			return append([]byte(nil), field.Bytes...)
		}
	}
	return nil
}

func directorSelectionFixtureForProfile(profile string) string {
	if normalizeDestinationProfile(profile) == destinationProfileCosmodrome {
		return DirectorFixtureCosmodromeInitialSubtype4
	}
	return DirectorFixtureTowerSoloSubtype4
}

func bootstrapResourceFixtureForProfile(profile string) string {
	if normalizeDestinationProfile(profile) == destinationProfileCosmodrome {
		return ResourceFixtureCosmodromeBootstrap
	}
	return BootstrapResourceFixtureName
}

func directorPeerSetupHandleForProfile(profile string) uint64 {
	switch normalizeDestinationProfile(profile) {
	case destinationProfileCosmodrome, destinationProfileTower:
		return 0x01f11b18
	default:
		return 1
	}
}

func selectedAccountFixtureNamesForProfile(profile string, req SelectedAccountRequest, ordinal int, payload []byte) []string {
	if normalizeDestinationProfile(profile) != destinationProfileCosmodrome {
		return selectedAccountFixtureNamesForRequest(req, ordinal, payload)
	}
	switch {
	case req.Kind == SAJoinRequest && ordinal == 1:
		return []string{SAFixtureCosmodromeSetup}
	case req.Kind == SASendClientHeartbeat && ordinal == 1:
		return []string{SAFixtureCosmodromeHeartbeatOne}
	case req.Kind == SASendClientHeartbeat && ordinal == 2:
		return []string{SAFixtureCosmodromeHeartbeatTwo}
	case req.Kind == SAClientAuthoritativeDataUpdate && ordinal == 3 && len(req.Body) == 13:
		return []string{SAFixtureCosmodromeAuthUpdate3}
	case req.Kind == SAClientAuthoritativeDataUpdate && ordinal == 4 && len(req.Body) == 2:
		return []string{SAFixtureCosmodromeAuthUpdate4}
	case req.Kind == SelectedAccountKind(0x20) && ordinal == 1:
		return []string{SAFixtureCosmodromeKind20One}
	case req.Kind == SAClientAuthoritativeDataUpdate && ordinal == 7:
		return []string{SAFixtureCosmodromeAuthUpdate7}
	case req.Kind == SAClientAuthoritativeDataUpdate && ordinal == 9:
		return []string{SAFixtureCosmodromeAuthUpdate9}
	case req.Kind == SAActivityClientKeepaliveRequest && ordinal == 1:
		return []string{SAFixtureCosmodromeKeepaliveOne}
	default:
		return nil
	}
}

func selectedAccountShouldSuppressResponseForProfile(profile string, req SelectedAccountRequest, ordinal int, fixtureName string) bool {
	if normalizeDestinationProfile(profile) != destinationProfileCosmodrome {
		return selectedAccountShouldSuppressResponseForResolvedFixture(req, ordinal, fixtureName)
	}
	if fixtureName != "" {
		return false
	}
	switch req.Kind {
	case SARequestPeerReservation, SAReleasePeerReservation, SAMembershipAcknowledgement, SAHighWater:
		return true
	case SAActivityClientRequestRefresh, SAClientAuthoritativeDataUpdate, SASendClientHeartbeat, SAPeerLeaveRequest, SARefreshInspirations:
		return true
	case SAActivityClientKeepaliveRequest:
		return ordinal > 1
	case SAIncident:
		return true
	case SAKind06:
		return true
	default:
		return false
	}
}

func postDirectorResourceBatchesForProfile(profile string) [][]string {
	if normalizeDestinationProfile(profile) == destinationProfileCosmodrome {
		return [][]string{
			{
				ResourceFixtureCosmodromePostDirectorImmediate,
				ResourceFixtureCosmodromePostDirectorAckGateOne,
				ResourceFixtureCosmodromePostDirectorAckGateTwo,
			},
			{
				ResourceFixtureCosmodromePostDirectorSecondOne,
				ResourceFixtureCosmodromePostDirectorSecondTwo,
			},
			{
				ResourceFixtureCosmodromePostHandoffOne,
			},
			{
				ResourceFixtureCosmodromePostHandoffTwo,
				ResourceFixtureCosmodromePostHandoffThree,
			},
		}
	}
	return [][]string{
		{
			ResourceFixtureTowerSoloPostDirectorOne,
			ResourceFixtureTowerSoloPostDirectorTwo,
		},
	}
}

func activityPrepResourceFixturesForProfile(profile string) []string {
	if normalizeDestinationProfile(profile) == destinationProfileCosmodrome {
		return []string{
			ResourceFixtureCosmodromeActivityPrepOne,
			ResourceFixtureCosmodromeActivityPrepTwo,
			ResourceFixtureCosmodromeActivityPrepThree,
			ResourceFixtureCosmodromeActivityPrepFour,
		}
	}
	return []string{
		ResourceFixtureTowerSoloActivityPrepOne,
		ResourceFixtureTowerSoloActivityPrepTwo,
		ResourceFixtureTowerSoloActivityPrepThree,
		ResourceFixtureTowerSoloActivityPrepFour,
	}
}

func generatedCompletionPayloadForResourceSequence(token uint16, sequence uint32) []byte {
	payload := NewGeneratedStatus(token, sequence<<4).Marshal()
	if len(payload) == 9 {
		return payload
	}
	out := make([]byte, 9)
	binary.BigEndian.PutUint16(out[0:2], StatusOK)
	binary.BigEndian.PutUint16(out[2:4], token)
	out[4] = 0x18
	binary.BigEndian.PutUint32(out[5:9], sequence<<4)
	return out
}
