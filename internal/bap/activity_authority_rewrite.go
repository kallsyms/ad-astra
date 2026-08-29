package bap

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"log/slog"
)

const (
	// ReplayActivityAuthorityOverridePatrolNativeControl preserves captured
	// activity authority payloads while enabling the same replay-matcher
	// adaptations used by the experimental patrol destination projections. It
	// exists so projected runs have a payload-exact control.
	ReplayActivityAuthorityOverridePatrolNativeControl = "patrol-native-control"
	// ReplayActivityAuthorityOverridePatrolDeltasLocalAuthorityControl
	// keeps the locally authoritative Mars connection-20 choreography but
	// substitutes the exact captured patrol_deltas_com01 global/activity-state
	// pair. It is the shipped-target control for projections that need to prove
	// the carrier can load a coherent non-Mars target before changing it to
	// patrol_plains_com01/Oasis.
	ReplayActivityAuthorityOverridePatrolDeltasLocalAuthorityControl = "patrol-deltas-local-authority-control"
	// ReplayActivityAuthorityOverridePatrolDeltasPrimaryLocalAuthorityControl
	// substitutes the primary connection-10 patrol_deltas_com01 state family
	// (full 351-byte globals and 33942-byte activity state) while retaining the
	// locally authoritative connection-20 request choreography and response
	// order. The shorter DeltasLocalAuthorityControl above intentionally uses
	// the later connection-12 auxiliary/world-phase pair instead.
	ReplayActivityAuthorityOverridePatrolDeltasPrimaryLocalAuthorityControl = "patrol-deltas-primary-local-authority-control"
	// ReplayActivityAuthorityOverridePatrolDeltasPrimaryLocalStatusControl
	// keeps the same primary Deltas bootstrap/global/activity-state projection,
	// but preserves Mars connection 20's immediate post-0x30 status cadence.
	// This isolates the causal effect of replacing the native 6/29-byte status
	// pair with the remote-authority Deltas 22/22-byte pair.
	ReplayActivityAuthorityOverridePatrolDeltasPrimaryLocalStatusControl = "patrol-deltas-primary-local-status-control"
	// ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryLocalStatus
	// keeps the primary Deltas bootstrap/activity-state family and the Mars
	// connection-20 local status cadence, but replaces only the target-bearing
	// full global state with the reconstructed patrol_plains_com01/Oasis state.
	// This is the narrow comparator for the live-proven primary Deltas world-
	// transition carrier: response topology and large state stay fixed while
	// the scenario and its initial-slice worklist change.
	ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryLocalStatus = "patrol-plains-oasis-primary-local-status"
	// ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryEarlyStateLocalStatus
	// keeps the proven Plains/Oasis primary-local-status topology, but promotes
	// the full primary activity-state burst into the preceding bootstrap 0x25.
	// Native Mars has that state available roughly 100 ms before the main-BAP
	// preparation rows; this mode reconstructs that ordering without moving or
	// duplicating the main preparation batch.
	ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryEarlyStateLocalStatus = "patrol-plains-oasis-primary-early-state-local-status"
	// ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatus
	// is the early-state comparator with the global activity state's bootstrap
	// world-controller pair projected to the target pair observed at the later
	// patrol_plains_com01 transition: ordinal 0x48 and empty/default key
	// 0x811c9dc5. This isolates decoded native offsets +0x54/+0x58 without
	// changing the proven response topology or activity-state carriers.
	ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatus = "patrol-plains-oasis-primary-bootstrap-slice-local-status"
	// ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembership
	// retains the exact bootstrap-slice/local-status experiment and additionally
	// projects the native Mars secondary membership key to the Plains/Oasis
	// secondary ordinal. It changes only matching kind-0x0b wire keys; the member
	// payload and primary Mars key remain captured controls.
	ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembership = "patrol-plains-oasis-primary-bootstrap-slice-local-status-membership"
	// ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEvent
	// retains the membership projection and additionally changes only the
	// decoded replicate_membership root.3.2 load-event ordinal from native Mars
	// 0x91 to the target 0x48. The rewrite is guarded by the exact 53-bit source
	// tuple and the four known capture body-length/bit-offset carrier shapes.
	ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEvent = "patrol-plains-oasis-primary-bootstrap-slice-local-status-membership-event"
	// ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvance
	// retains the exact membership-event projection and additionally admits the
	// one observed post-event kind-0x24 request whose sequence trailer advances
	// from captured 7 to live 8. The matcher remains pinned to that exact capture
	// frame so the membership-event mode used by run 429 stays reproducible.
	ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvance = "patrol-plains-oasis-primary-bootstrap-slice-local-status-membership-event-sequence-advance"
	// ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdate
	// retains the exact sequence admission and additionally adapts the one
	// observed post-admission transaction where the target client splits the
	// captured combined kind-0x15 authority update into two requests. The
	// adaptation is staged and pinned to the exact connection-20 cluster so the
	// run-430 sequence-advance mode stays reproducible.
	ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdate = "patrol-plains-oasis-primary-bootstrap-slice-local-status-membership-event-sequence-advance-split-update"
	// ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasis
	// keeps the proven scenario-bootstrap and split-update route, but stops
	// replacing the constructed Plains global state's activity-local pair after
	// the exact split cluster completes. The released post-readiness kind-0x01
	// therefore carries Oasis insertion 46 and spawn 0x198b9b1f while retaining
	// the required Plains activity checksum; earlier globals still carry the
	// runtime bootstrap pair 0x48/0x811c9dc5.
	ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasis = "patrol-plains-oasis-primary-bootstrap-slice-local-status-membership-event-sequence-advance-split-update-oasis"
	// ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisEvent
	// keeps the working target-scenario bootstrap through the early membership
	// rows, then changes the exact post-membership global and final root.3.2
	// load-event together to the activity-local Oasis pair. This distinguishes a
	// semantic scheduling event from Run433's later global-only publication.
	ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisEvent = "patrol-plains-oasis-primary-bootstrap-slice-local-status-membership-event-sequence-advance-split-update-oasis-event"
	// ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisFinalEvent
	// preserves every working scenario-bootstrap global until the final
	// 1713-byte root.3.2 carrier has actually been rewritten to the local Oasis
	// pair. Only later globals switch to that same pair. This avoids Run434's
	// early post-membership global, which changed the branch before the final
	// typed carrier could be emitted.
	ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisFinalEvent = "patrol-plains-oasis-primary-bootstrap-slice-local-status-membership-event-sequence-advance-split-update-oasis-final-event"
	// ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisFinalEventCombinedMembership
	// retains the final-event gate and additionally recognizes the client's
	// observed 24-byte combined primary-host membership update as equivalent to
	// the split 12-byte/0x24/13-byte form. This releases the same 1704-byte
	// membership response without weakening the older modes.
	ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisFinalEventCombinedMembership = "patrol-plains-oasis-primary-bootstrap-slice-local-status-membership-event-sequence-advance-split-update-oasis-final-event-combined-membership"
	// ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisPreCopyEventCombinedMembership
	// retains the combined-membership adapter and final-event global gate, but
	// projects the preceding 1680-byte root.3.2 carrier to the local Oasis pair
	// as well. Runs 428/429/436 localize the one-shot native copy between this
	// carrier and the much later 1713-byte carrier; globals remain on the proven
	// scenario bootstrap until that final carrier is actually emitted.
	ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisPreCopyEventCombinedMembership = "patrol-plains-oasis-primary-bootstrap-slice-local-status-membership-event-sequence-advance-split-update-oasis-precopy-event-combined-membership"
	// ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisHostMembershipEventCombinedMembership
	// moves the local event one response earlier to the 1704-byte primary-host
	// membership carrier, while retaining it on the later 1680/1713 carriers.
	// The paired globals remain scenario bootstrap until actual final-event
	// emission, isolating the last candidate before Run437's scenario copy.
	ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisHostMembershipEventCombinedMembership = "patrol-plains-oasis-primary-bootstrap-slice-local-status-membership-event-sequence-advance-split-update-oasis-host-membership-event-combined-membership"
	// ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisAllLocalEventsCombinedMembership
	// projects the initial 7297-byte snapshot and every later known root.3.2
	// carrier to the local Oasis pair. Runs 436--438 exclude each later carrier
	// as sufficient; this is the remaining server-only event-source comparator.
	// Globals still remain scenario bootstrap until actual final-event emission.
	ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisAllLocalEventsCombinedMembership = "patrol-plains-oasis-primary-bootstrap-slice-local-status-membership-event-sequence-advance-split-update-oasis-all-local-events-combined-membership"
	// ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceReadyRepublish
	// retains the bootstrap-slice experiment and, after all five target globals
	// have installed the activity and six later status polls have elapsed,
	// republishes the same target global state on the next poll. This tests the
	// observed client timing boundary: the initial world-controller decision
	// runs while ordinal 0x48 is loading, but the ordinal becomes registered
	// before the later republish.
	ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceReadyRepublish = "patrol-plains-oasis-primary-bootstrap-slice-ready-republish"
	// ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryLocalStatusAfterFirstGlobal
	// admits the coherent primary Deltas global/bootstrap/large-state triplet,
	// then projects repeated full globals to Plains/Oasis. The primary capture
	// sends its first repeated global immediately after the large state, making
	// this the narrow server-driven late-target comparator.
	ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryLocalStatusAfterFirstGlobal = "patrol-plains-oasis-primary-local-status-after-first-global"
	// ReplayActivityAuthorityOverridePatrolDeltasPrimaryMarsBoundaryControl
	// keeps the primary Deltas state family but emits it at the native Mars
	// response boundary, without the delayed-state, status, membership, or
	// post-membership bridges. It reconstructs the historical run-230 shape so
	// current client lifecycle tracing can determine whether that boundary ever
	// schedules the initial activity slice.
	ReplayActivityAuthorityOverridePatrolDeltasPrimaryMarsBoundaryControl = "patrol-deltas-primary-mars-boundary-control"
	ReplayActivityAuthorityOverridePatrolPlainsOasis                      = "patrol-plains-oasis"
	ReplayActivityAuthorityOverridePatrolPlainsOasisCosmoAccess           = "patrol-plains-oasis-cosmo-access"
	ReplayActivityAuthorityOverridePatrolPlainsOasisCoherentIndex         = "patrol-plains-oasis-coherent-index"
	ReplayActivityAuthorityOverridePatrolPlainsOasisForcedDestination     = "patrol-plains-oasis-forced-destination"
	ReplayActivityAuthorityOverridePatrolPlainsOasisNamedIndex            = "patrol-plains-oasis-named-index"
	ReplayActivityAuthorityOverridePatrolPlainsOasisNamedIndexKeys        = "patrol-plains-oasis-named-index-keys"
	ReplayActivityAuthorityOverridePatrolPlainsOasisDescriptorBridge      = "patrol-plains-oasis-descriptor-bridge"
	ReplayActivityAuthorityOverridePatrolPlainsOasisDescriptorBridgeKeys  = "patrol-plains-oasis-descriptor-bridge-keys"
	ReplayActivityAuthorityOverridePatrolPlainsOasisDescriptorScenario    = "patrol-plains-oasis-descriptor-scenario"
	ReplayActivityAuthorityOverridePatrolPlainsOasisGeometryOnly          = "patrol-plains-oasis-geometry-only"
	ReplayActivityAuthorityOverridePatrolPlainsOasisIndexOnly             = "patrol-plains-oasis-index-only"
	ReplayActivityAuthorityOverridePatrolPlainsOasisLateSwitch            = "patrol-plains-oasis-late-switch"
	ReplayActivityAuthorityOverridePatrolPlainsOasisMarsAfterFirstGlobal  = "patrol-plains-oasis-mars-after-first-global"
	ReplayActivityAuthorityOverridePatrolPlainsOasisMarsSwitchRow2        = "patrol-plains-oasis-mars-switch-row-2"
	ReplayActivityAuthorityOverridePatrolPlainsOasisSwitchRow4            = "patrol-plains-oasis-switch-row-4"
	ReplayActivityAuthorityOverridePatrolPlainsOasisStagedRow4            = "patrol-plains-oasis-staged-row-4"
	ReplayActivityAuthorityOverridePatrolPlainsOasisMarsOrder             = "patrol-plains-oasis-mars-order"
	ReplayActivityAuthorityOverridePatrolPlainsOasisPreserveState         = "patrol-plains-oasis-preserve-state"
	ReplayActivityAuthorityOverridePatrolPlainsOasisScenarioOnly          = "patrol-plains-oasis-scenario-only"
	ReplayActivityAuthorityOverridePatrolPlainsOasisSliceOnly             = "patrol-plains-oasis-slice-only"
	ReplayActivityAuthorityOverridePatrolPlainsOasisSplitIndex            = "patrol-plains-oasis-split-index"

	patrolReplayGlobalActivityStateBodyLen                            = 195
	patrolReplayMarsExclusionGlobalActivityStateBodyLen               = 342
	patrolReplayGlobalActivityBubbleCountBit                          = 0x43
	patrolReplayGlobalActivityBubbleSelectorsBit                      = 0x63
	patrolReplayGlobalActivityInsertionPointBit                       = 0x263
	patrolReplayGlobalActivitySpawnHashBit                            = 0x26d
	patrolReplayGlobalActivityChecksumBit                             = 0x28d
	patrolReplayActivityVariableCountBit                              = 0x2ae
	patrolReplayActivityDescriptorResolvedIndexBit                    = 0x31e
	patrolReplayActivityDescriptorIdentifierBit                       = 0x336
	patrolReplayActivityDescriptorIdentifierHashBit                   = 0x476
	patrolReplayActiveActivityIndexBit                                = 0x496
	patrolReplayScenarioIdentifierBit                                 = 0x4d6
	patrolReplayMarsWorldserverTimeBit                                = 0x76f
	patrolReplayDeltasFullWorldserverTimeBit                          = 0x7b1
	patrolReplayPlainsOasisGlobalActivityStateBodyLen                 = 351
	patrolReplayPlainsOasisVariableCount                              = 15
	patrolReplayPlainsOasisActivityDescriptorControlBit               = 0x7f7
	patrolReplayPlainsOasisActivityDescriptorResolvedIndexBit         = 0x7fa
	patrolReplayPlainsOasisActivityDescriptorIdentifierBit            = 0x812
	patrolReplayPlainsOasisActivityDescriptorIdentifierHashBit        = 0x952
	patrolReplayPlainsOasisActiveActivityIndexBit                     = 0x972
	patrolReplayPlainsOasisScenarioIdentifierBit                      = 0x9b2
	patrolReplayPlainsOasisEndBit                                     = 0xaf2
	patrolReplayMarsActivityDescriptorResolvedIndexBit                = 0x7b8
	patrolReplayMarsActivityDescriptorIdentifierBit                   = 0x7d0
	patrolReplayMarsActivityDescriptorIdentifierHashBit               = 0x910
	patrolReplayMarsActiveActivityIndexBit                            = 0x930
	patrolReplayMarsScenarioIdentifierBit                             = 0x970
	patrolReplayPlainsBubbleCount                                     = 29
	patrolReplayPlainsOasisInsertionPoint                             = 46
	patrolReplayPlainsOasisSpawnHash                           uint32 = 0x198b9b1f
	patrolReplayPlainsOasisBootstrapSliceOrdinal                      = 0x48
	patrolReplayPlainsOasisBootstrapSliceKey                   uint32 = 0x811c9dc5
	patrolReplayMarsSecondaryMembershipKey                     uint32 = 0x80000091
	patrolReplayPlainsSecondaryMembershipKey                   uint32 = 0x80000048
	patrolReplayMembershipLoadEventBitCount                           = 53
	patrolReplayPlainsOasisSliceSetHash                        uint32 = 0x299009a8
	patrolReplayPlainsPrimaryActivityChecksum                  uint32 = 0x3997675b
	patrolReplayPlainsAuxiliaryActivityChecksum                uint32 = 0x325c4bed
	patrolReplayMarsReadyHeartbeatStateWord                    uint32 = 0x011c9dc5
	patrolReplayMarsPublicActivityHash                         uint32 = 0xd3ad8484
	patrolReplayMarsActivityKey                                uint32 = 0xc1799e02
	patrolReplayPlainsActivityKey                              uint32 = 0x07c2bdb2
	patrolReplayMarsActivityStateBodyLen                              = 8568
	patrolReplayMarsActivityKeyCount                                  = 26
	patrolReplayDeltasActivityStateBodyLen                            = 6176
	patrolReplayMarsBootstrapStateBodyLen                             = 339
	patrolReplayDeltasPrimaryBootstrapStateBodyLen                    = 285
	patrolReplayDeltasPrimaryActivityStateBodyLen                     = 33942
	patrolReplayDeltasActivityIndex                                   = int16(90)
	patrolReplayPlainsActivityIndex                                   = int16(92)
	patrolReplayMarsActivityIndex                                     = int16(193)

	replayPatrolDeltasAuthorityBodyHex = "c00000000000000010000002d01010101010101010101010101010101010101010100fefefefefefefefefefefefefefefefefefefefefefefefefefefefefefefefefefefefefefefefefefe18d493b571f1aa78f540811c9dc50000000035361e668060169fe02020202020202020202020202020202020202020202020202020202020202020202020202020202047277160169fffdffffffffc387d3cbbfb37f9397b3d387cf7f8fbfb6c2c6020202020202020202020202020202020202020200"
)

var (
	// MSB-packed 53-bit replicate_membership.root.3.2 tuples. The final three
	// bits of each byte slice are padding and are excluded by the explicit bit
	// count above.
	patrolReplayMarsMembershipLoadEventBits   = [...]byte{0x60, 0x24, 0x94, 0x08, 0xe4, 0xee, 0x28}
	patrolReplayPlainsMembershipLoadEventBits = [...]byte{0x60, 0x22, 0x4c, 0x08, 0xe4, 0xee, 0x28}
	patrolReplayOasisMembershipLoadEventBits  = [...]byte{0x60, 0x21, 0x78, 0xcc, 0x5c, 0xd8, 0xf8}
)

func IsKnownReplayActivityAuthorityOverride(value string) bool {
	switch value {
	case "", ReplayActivityAuthorityOverridePatrolNativeControl, ReplayActivityAuthorityOverridePatrolDeltasLocalAuthorityControl, ReplayActivityAuthorityOverridePatrolDeltasPrimaryLocalAuthorityControl, ReplayActivityAuthorityOverridePatrolDeltasPrimaryLocalStatusControl, ReplayActivityAuthorityOverridePatrolDeltasPrimaryMarsBoundaryControl, ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryLocalStatus, ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryEarlyStateLocalStatus, ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatus, ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembership, ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEvent, ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvance, ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdate, ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasis, ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisEvent, ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisFinalEvent, ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisFinalEventCombinedMembership, ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisPreCopyEventCombinedMembership, ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisHostMembershipEventCombinedMembership, ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisAllLocalEventsCombinedMembership, ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceReadyRepublish, ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryLocalStatusAfterFirstGlobal, ReplayActivityAuthorityOverridePatrolPlainsOasis, ReplayActivityAuthorityOverridePatrolPlainsOasisCosmoAccess, ReplayActivityAuthorityOverridePatrolPlainsOasisCoherentIndex, ReplayActivityAuthorityOverridePatrolPlainsOasisForcedDestination, ReplayActivityAuthorityOverridePatrolPlainsOasisNamedIndex, ReplayActivityAuthorityOverridePatrolPlainsOasisNamedIndexKeys, ReplayActivityAuthorityOverridePatrolPlainsOasisDescriptorBridge, ReplayActivityAuthorityOverridePatrolPlainsOasisDescriptorBridgeKeys, ReplayActivityAuthorityOverridePatrolPlainsOasisDescriptorScenario, ReplayActivityAuthorityOverridePatrolPlainsOasisGeometryOnly, ReplayActivityAuthorityOverridePatrolPlainsOasisIndexOnly, ReplayActivityAuthorityOverridePatrolPlainsOasisLateSwitch, ReplayActivityAuthorityOverridePatrolPlainsOasisMarsAfterFirstGlobal, ReplayActivityAuthorityOverridePatrolPlainsOasisMarsSwitchRow2, ReplayActivityAuthorityOverridePatrolPlainsOasisSwitchRow4, ReplayActivityAuthorityOverridePatrolPlainsOasisStagedRow4, ReplayActivityAuthorityOverridePatrolPlainsOasisMarsOrder, ReplayActivityAuthorityOverridePatrolPlainsOasisPreserveState, ReplayActivityAuthorityOverridePatrolPlainsOasisScenarioOnly, ReplayActivityAuthorityOverridePatrolPlainsOasisSliceOnly, ReplayActivityAuthorityOverridePatrolPlainsOasisSplitIndex:
		return true
	default:
		return false
	}
}

// replayActivityAuthorityProjectionTarget delays the full Plains/Oasis
// projection until a locally authoritative patrol carrier has established its
// initial membership state. Connection 10 emits four full global-activity rows
// before the first membership-acknowledgement exchange and a fifth row in the
// response that follows it. Keeping the first four rows native tests whether
// the admitted carrier may establish authority before the server changes the
// active activity and geometry on the fifth update.
func (s *captureReplaySession) replayActivityAuthorityProjectionTarget(payload []byte, target string) (string, bool) {
	switchRow := 0
	marsSwitchRow := 0
	marsAfterFirstGlobal := false
	switch target {
	case ReplayActivityAuthorityOverridePatrolNativeControl:
		return "", false
	case ReplayActivityAuthorityOverridePatrolPlainsOasisLateSwitch:
		switchRow = 5
	case ReplayActivityAuthorityOverridePatrolPlainsOasisMarsAfterFirstGlobal:
		marsAfterFirstGlobal = true
	case ReplayActivityAuthorityOverridePatrolPlainsOasisMarsSwitchRow2:
		marsSwitchRow = 2
	case ReplayActivityAuthorityOverridePatrolPlainsOasisSwitchRow4:
		switchRow = 4
	case ReplayActivityAuthorityOverridePatrolPlainsOasisStagedRow4:
		switchRow = 5
	default:
		return target, target != ""
	}
	body, ok := capturedSelectedAccountResponseBody(payload, 0x01)
	if marsAfterFirstGlobal {
		if ok && isCapturedReplayMarsExclusionGlobalActivityState(body) {
			s.patrolActivityAuthorityGlobalRows++
			if s.patrolActivityAuthorityGlobalRows == 1 {
				return "", false
			}
		}
		if s.patrolActivityAuthorityGlobalRows == 0 {
			return "", false
		}
		return ReplayActivityAuthorityOverridePatrolPlainsOasisMarsOrder, true
	}
	if marsSwitchRow > 0 {
		if ok && isCapturedReplayMarsExclusionGlobalActivityState(body) {
			s.patrolActivityAuthorityGlobalRows++
		}
		if s.patrolActivityAuthorityGlobalRows < marsSwitchRow {
			return "", false
		}
		return ReplayActivityAuthorityOverridePatrolPlainsOasisMarsOrder, true
	}
	if ok && isCapturedReplayPatrolDeltasFullGlobalActivityState(body) {
		s.patrolActivityAuthorityGlobalRows++
	}
	if s.patrolActivityAuthorityGlobalRows < switchRow {
		if target == ReplayActivityAuthorityOverridePatrolPlainsOasisStagedRow4 && s.patrolActivityAuthorityGlobalRows == 4 {
			return ReplayActivityAuthorityOverridePatrolPlainsOasisDescriptorScenario, true
		}
		return "", false
	}
	return ReplayActivityAuthorityOverridePatrolPlainsOasis, true
}

func replayActivityAuthorityNeedsPatrolStatePhaseBridge(value string) bool {
	switch value {
	case ReplayActivityAuthorityOverridePatrolDeltasLocalAuthorityControl,
		ReplayActivityAuthorityOverridePatrolPlainsOasis,
		ReplayActivityAuthorityOverridePatrolPlainsOasisCosmoAccess,
		ReplayActivityAuthorityOverridePatrolPlainsOasisPreserveState,
		ReplayActivityAuthorityOverridePatrolPlainsOasisSplitIndex:
		return true
	default:
		return false
	}
}

func replayActivityAuthorityDelaysPatrolPrimaryStatePhase(value string) bool {
	return value == ReplayActivityAuthorityOverridePatrolDeltasPrimaryLocalAuthorityControl ||
		value == ReplayActivityAuthorityOverridePatrolDeltasPrimaryLocalStatusControl ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryLocalStatus ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryEarlyStateLocalStatus ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatus ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEvent ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvance ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdate ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasis ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisEvent ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisFinalEvent ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisFinalEventCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisPreCopyEventCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisHostMembershipEventCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisAllLocalEventsCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceReadyRepublish ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryLocalStatusAfterFirstGlobal
}

func replayActivityAuthorityPromotesPatrolPrimaryStateAtBootstrap25(value string) bool {
	return value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryEarlyStateLocalStatus ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatus ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEvent ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvance ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdate ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasis ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisEvent ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisFinalEvent ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisFinalEventCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisPreCopyEventCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisHostMembershipEventCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisAllLocalEventsCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceReadyRepublish
}

func replayActivityAuthorityPreservesPatrolPrimaryLocalPost30Status(value string) bool {
	return value == ReplayActivityAuthorityOverridePatrolDeltasPrimaryLocalStatusControl ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryLocalStatus ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryEarlyStateLocalStatus ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatus ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEvent ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvance ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdate ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasis ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisEvent ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisFinalEvent ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisFinalEventCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisPreCopyEventCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisHostMembershipEventCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisAllLocalEventsCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceReadyRepublish ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryLocalStatusAfterFirstGlobal
}

func replayActivityAuthorityUsesPatrolPrimaryStateFamily(value string) bool {
	return value == ReplayActivityAuthorityOverridePatrolDeltasPrimaryLocalAuthorityControl ||
		value == ReplayActivityAuthorityOverridePatrolDeltasPrimaryLocalStatusControl ||
		value == ReplayActivityAuthorityOverridePatrolDeltasPrimaryMarsBoundaryControl ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryLocalStatus ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryEarlyStateLocalStatus ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatus ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEvent ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvance ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdate ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasis ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisEvent ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisFinalEvent ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisFinalEventCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisPreCopyEventCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisHostMembershipEventCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisAllLocalEventsCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceReadyRepublish ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryLocalStatusAfterFirstGlobal
}

func replayActivityAuthorityRepublishesPatrolPrimaryReadyState(value string) bool {
	return value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceReadyRepublish
}

func replayActivityAuthorityProjectsPatrolPlainsMembership(value string) bool {
	return value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEvent ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvance ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdate ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasis ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisEvent ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisFinalEvent ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisFinalEventCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisPreCopyEventCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisHostMembershipEventCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisAllLocalEventsCombinedMembership
}

func replayActivityAuthorityProjectsPatrolPlainsMembershipLoadEvent(value string) bool {
	return value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEvent ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvance ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdate ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasis ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisEvent ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisFinalEvent ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisFinalEventCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisPreCopyEventCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisHostMembershipEventCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisAllLocalEventsCombinedMembership

}

func replayActivityAuthorityAllowsPatrolMembershipEvent24SequenceAdvance(value string) bool {
	return value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvance ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdate ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasis ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisEvent ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisFinalEvent ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisFinalEventCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisPreCopyEventCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisHostMembershipEventCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisAllLocalEventsCombinedMembership
}

func replayActivityAuthorityAdaptsPatrolPostMembershipSplitUpdate(value string) bool {
	return value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdate ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasis ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisEvent ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisFinalEvent ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisFinalEventCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisPreCopyEventCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisHostMembershipEventCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisAllLocalEventsCombinedMembership
}

func replayActivityAuthorityProjectsPatrolOasisFinalLoadEvent(value string) bool {
	return value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisEvent ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisFinalEvent ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisFinalEventCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisPreCopyEventCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisHostMembershipEventCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisAllLocalEventsCombinedMembership
}

func replayActivityAuthorityAllowsPatrolCombinedLocalMembership(value string) bool {
	return value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisFinalEventCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisPreCopyEventCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisHostMembershipEventCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisAllLocalEventsCombinedMembership
}

func replayActivityAuthorityGatesPatrolOasisGlobalsOnFinalLoadEvent(value string) bool {
	return value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisFinalEvent ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisFinalEventCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisPreCopyEventCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisHostMembershipEventCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisAllLocalEventsCombinedMembership
}

func replayActivityAuthorityProjectsPatrolOasisPreCopyLoadEvent(value string) bool {
	return value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisPreCopyEventCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisHostMembershipEventCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisAllLocalEventsCombinedMembership
}

func replayActivityAuthorityProjectsPatrolOasisHostMembershipLoadEvent(value string) bool {
	return value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisHostMembershipEventCombinedMembership ||
		value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisAllLocalEventsCombinedMembership
}

func replayActivityAuthorityProjectsPatrolOasisInitialSnapshotLoadEvent(value string) bool {
	return value == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisAllLocalEventsCombinedMembership
}

// rewriteReplayPatrolPlainsMembership projects only the biased secondary
// activity key in a selected-account replicate_membership body. The exact
// native Mars rows carry 0x80000091 at non-byte-aligned keyed-array positions;
// the projected global state instead selects ordinal 0x48. Preserve every
// member field and the primary 0x80000090 key so the live run isolates whether
// the secondary keyed record is the missing cross-message coherence.
func rewriteReplayPatrolPlainsMembership(payload []byte, target string) ([]byte, int) {
	if !replayActivityAuthorityProjectsPatrolPlainsMembership(target) {
		return payload, 0
	}
	kind, bodyStart, bodyEnd, ok := capturedSelectedAccountResponseBodyRange(payload)
	if !ok || kind != 0x0b {
		return payload, 0
	}
	var source [4]byte
	var projected [4]byte
	binary.BigEndian.PutUint32(source[:], patrolReplayMarsSecondaryMembershipKey)
	binary.BigEndian.PutUint32(projected[:], patrolReplayPlainsSecondaryMembershipKey)
	out := append([]byte(nil), payload...)
	body := out[bodyStart:bodyEnd]
	rewritten := 0
	for bitOffset := 0; bitOffset+32 <= len(body)*8; {
		if bitRangeEqual(body, bitOffset, source[:], 32) {
			writeBits(body, bitOffset, projected[:], 32)
			rewritten++
			bitOffset += 32
			continue
		}
		bitOffset++
	}
	if rewritten == 0 {
		return payload, 0
	}
	return out, rewritten
}

func patrolReplayMembershipLoadEventBitOffset(bodyLen int) (int, bool) {
	switch bodyLen {
	case 7297:
		return 58189, true
	case 1704:
		return 13554, true
	case 1680:
		return 13381, true
	case 1713:
		return 13642, true
	default:
		return 0, false
	}
}

// rewriteReplayPatrolPlainsMembershipLoadEvent projects the decoded
// replicate_membership.root.3.2 load event from Mars ordinal 0x91 to target
// ordinal 0x48. State 2, flag 1, and empty key 0x811c9dc5 remain unchanged in
// the scenario-bootstrap modes. The Oasis-event derivative changes only the
// final 1713-byte carrier to activity-local pair 46/0x198b9b1f. The pre-copy
// comparator applies that same local pair to the preceding 1680-byte carrier
// while leaving the earlier 7297/1704-byte scenario-bootstrap events intact.
// The host-membership comparator additionally applies it to the 1704-byte
// carrier while leaving only the initial 7297-byte snapshot on the bootstrap.
// Require both the exact 53-bit tuple and its known body-specific bit offset;
// a second source match anywhere in the body rejects the payload rather than
// applying an ambiguous broad scan.
func rewriteReplayPatrolPlainsMembershipLoadEvent(payload []byte, target string) ([]byte, int, int) {
	if !replayActivityAuthorityProjectsPatrolPlainsMembershipLoadEvent(target) {
		return payload, 0, -1
	}
	kind, bodyStart, bodyEnd, ok := capturedSelectedAccountResponseBodyRange(payload)
	if !ok || kind != 0x0b {
		return payload, 0, -1
	}
	body := payload[bodyStart:bodyEnd]
	expectedOffset, ok := patrolReplayMembershipLoadEventBitOffset(len(body))
	if !ok || expectedOffset+patrolReplayMembershipLoadEventBitCount > len(body)*8 {
		return payload, 0, -1
	}
	matches := 0
	matchedOffset := -1
	for bitOffset := 0; bitOffset+patrolReplayMembershipLoadEventBitCount <= len(body)*8; bitOffset++ {
		if !bitRangeEqual(body, bitOffset, patrolReplayMarsMembershipLoadEventBits[:], patrolReplayMembershipLoadEventBitCount) {
			continue
		}
		matches++
		matchedOffset = bitOffset
	}
	if matches != 1 || matchedOffset != expectedOffset {
		return payload, 0, -1
	}
	projectedBits := patrolReplayPlainsMembershipLoadEventBits[:]
	if (replayActivityAuthorityProjectsPatrolOasisFinalLoadEvent(target) && len(body) == 1713) ||
		(replayActivityAuthorityProjectsPatrolOasisPreCopyLoadEvent(target) && len(body) == 1680) ||
		(replayActivityAuthorityProjectsPatrolOasisHostMembershipLoadEvent(target) && len(body) == 1704) ||
		(replayActivityAuthorityProjectsPatrolOasisInitialSnapshotLoadEvent(target) && len(body) == 7297) {
		projectedBits = patrolReplayOasisMembershipLoadEventBits[:]
	}
	out := append([]byte(nil), payload...)
	writeBits(
		out[bodyStart:bodyEnd],
		expectedOffset,
		projectedBits,
		patrolReplayMembershipLoadEventBitCount,
	)
	return out, 1, expectedOffset
}

// rewriteReplayActivityAuthorityPayload projects the requested internal Mars
// patrol into a captured global-activity row. For the known-good Mars
// connection-20 startup, it retains the replay session/header and builds a
// target-specific global state from the installed patrol_plains initializer:
// first_play, the target objective arrays, the shared progression booleans,
// the Plains bubble/spawn/insertion state, the role-specific activity checksum,
// and the target activity identity. Oasis selection is not encoded by the
// checksum field and remains a separate unresolved part of the destination.
// Compact captured patrol rows remain supported for later-state diagnostics.
func rewriteReplayActivityAuthorityPayload(payload []byte, target string) ([]byte, bool) {
	if target == "" {
		return payload, false
	}
	if target == ReplayActivityAuthorityOverridePatrolDeltasLocalAuthorityControl {
		body, ok := capturedSelectedAccountResponseBody(payload, 0x01)
		if !ok || (!isCapturedReplayMarsExclusionGlobalActivityState(body) && !isCapturedReplayPatrolDeltasFullGlobalActivityState(body)) {
			return payload, false
		}
		// Connection 20 repeats its Mars global row before and after the large
		// activity-state pair. Replacing only that pair leaves a mixed Mars/Deltas
		// authority stream, so normalize every exact target-bearing global row to
		// the captured variable-free Deltas form.
		return replaceReplaySelectedAccountResponseBody(payload, capturedReplayPatrolDeltasGlobalActivityState())
	}
	if target == ReplayActivityAuthorityOverridePatrolPlainsOasisDescriptorBridgeKeys || target == ReplayActivityAuthorityOverridePatrolPlainsOasisNamedIndexKeys {
		if projected, rewritten := rewriteReplayPatrolPlainsActivityKeys(payload); rewritten {
			return projected, true
		}
	}
	if target == ReplayActivityAuthorityOverridePatrolPlainsOasisCoherentIndex || target == ReplayActivityAuthorityOverridePatrolPlainsOasisForcedDestination || target == ReplayActivityAuthorityOverridePatrolPlainsOasisNamedIndex || target == ReplayActivityAuthorityOverridePatrolPlainsOasisNamedIndexKeys || target == ReplayActivityAuthorityOverridePatrolPlainsOasisDescriptorBridge || target == ReplayActivityAuthorityOverridePatrolPlainsOasisDescriptorBridgeKeys || target == ReplayActivityAuthorityOverridePatrolPlainsOasisDescriptorScenario || target == ReplayActivityAuthorityOverridePatrolPlainsOasisGeometryOnly || target == ReplayActivityAuthorityOverridePatrolPlainsOasisIndexOnly || target == ReplayActivityAuthorityOverridePatrolPlainsOasisPreserveState || target == ReplayActivityAuthorityOverridePatrolPlainsOasisScenarioOnly || target == ReplayActivityAuthorityOverridePatrolPlainsOasisSliceOnly {
		body, ok := capturedSelectedAccountResponseBody(payload, 0x01)
		fullState := ok && isCapturedReplayPatrolDeltasFullGlobalActivityState(body)
		compactState := ok && isCapturedReplayPatrolDeltasGlobalActivityState(body)
		marsState := ok && isCapturedReplayMarsExclusionGlobalActivityState(body)
		if !fullState && !compactState && !marsState {
			return payload, false
		}
		out := append([]byte(nil), payload...)
		projected, _ := capturedSelectedAccountResponseBody(out, 0x01)
		switch target {
		case ReplayActivityAuthorityOverridePatrolPlainsOasisCoherentIndex:
			projectReplayPatrolPlainsOasisGeometry(projected)
			index := encodeReplayBiasedI16(patrolReplayPlainsActivityIndex)
			if fullState {
				writeBits(projected, patrolReplayPlainsOasisActivityDescriptorResolvedIndexBit, index, 16)
				writeBits(projected, patrolReplayPlainsOasisActiveActivityIndexBit, index, 16)
				writeBits(projected, patrolReplayPlainsOasisScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_plains_com01", 40), 40*8)
			} else if marsState {
				writeBits(projected, patrolReplayMarsActivityDescriptorResolvedIndexBit, index, 16)
				writeBits(projected, patrolReplayMarsActiveActivityIndexBit, index, 16)
				writeBits(projected, patrolReplayMarsScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_plains_com01", 40), 40*8)
			} else {
				writeBits(projected, patrolReplayActivityDescriptorResolvedIndexBit, index, 16)
				writeBits(projected, patrolReplayActiveActivityIndexBit, index, 16)
				writeBits(projected, patrolReplayScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_plains_com01", 40), 40*8)
			}
		case ReplayActivityAuthorityOverridePatrolPlainsOasisForcedDestination:
			projectReplayPatrolPlainsOasisGeometry(projected)
			absentIndex := encodeReplayBiasedI16(-1)
			identifier := encodeReplayBiasedU8String("patrol_plains_com01", 40)
			var identifierHash [4]byte
			binary.BigEndian.PutUint32(identifierHash[:], patrolReplayPlainsActivityKey)
			if fullState {
				writeBits(projected, patrolReplayPlainsOasisActivityDescriptorResolvedIndexBit, absentIndex, 16)
				writeBits(projected, patrolReplayPlainsOasisActivityDescriptorIdentifierBit, identifier, 40*8)
				writeBits(projected, patrolReplayPlainsOasisActivityDescriptorIdentifierHashBit, identifierHash[:], 32)
				writeBits(projected, patrolReplayPlainsOasisActiveActivityIndexBit, absentIndex, 16)
				writeBits(projected, patrolReplayPlainsOasisScenarioIdentifierBit, identifier, 40*8)
			} else if marsState {
				writeBits(projected, patrolReplayMarsActivityDescriptorResolvedIndexBit, absentIndex, 16)
				writeBits(projected, patrolReplayMarsActivityDescriptorIdentifierBit, identifier, 40*8)
				writeBits(projected, patrolReplayMarsActivityDescriptorIdentifierHashBit, identifierHash[:], 32)
				writeBits(projected, patrolReplayMarsActiveActivityIndexBit, absentIndex, 16)
				writeBits(projected, patrolReplayMarsScenarioIdentifierBit, identifier, 40*8)
			} else {
				writeBits(projected, patrolReplayActivityDescriptorResolvedIndexBit, absentIndex, 16)
				writeBits(projected, patrolReplayActivityDescriptorIdentifierBit, identifier, 40*8)
				writeBits(projected, patrolReplayActivityDescriptorIdentifierHashBit, identifierHash[:], 32)
				writeBits(projected, patrolReplayActiveActivityIndexBit, absentIndex, 16)
				writeBits(projected, patrolReplayScenarioIdentifierBit, identifier, 40*8)
			}
		case ReplayActivityAuthorityOverridePatrolPlainsOasisNamedIndex, ReplayActivityAuthorityOverridePatrolPlainsOasisNamedIndexKeys:
			projectReplayPatrolPlainsOasisGeometry(projected)
			index := encodeReplayBiasedI16(patrolReplayPlainsActivityIndex)
			identifier := encodeReplayBiasedU8String("patrol_plains_com01", 40)
			var identifierHash [4]byte
			binary.BigEndian.PutUint32(identifierHash[:], patrolReplayPlainsActivityKey)
			if fullState {
				writeBits(projected, patrolReplayPlainsOasisActivityDescriptorResolvedIndexBit, index, 16)
				writeBits(projected, patrolReplayPlainsOasisActivityDescriptorIdentifierBit, identifier, 40*8)
				writeBits(projected, patrolReplayPlainsOasisActivityDescriptorIdentifierHashBit, identifierHash[:], 32)
				writeBits(projected, patrolReplayPlainsOasisActiveActivityIndexBit, index, 16)
				writeBits(projected, patrolReplayPlainsOasisScenarioIdentifierBit, identifier, 40*8)
			} else if marsState {
				writeBits(projected, patrolReplayMarsActivityDescriptorResolvedIndexBit, index, 16)
				writeBits(projected, patrolReplayMarsActivityDescriptorIdentifierBit, identifier, 40*8)
				writeBits(projected, patrolReplayMarsActivityDescriptorIdentifierHashBit, identifierHash[:], 32)
				writeBits(projected, patrolReplayMarsActiveActivityIndexBit, index, 16)
				writeBits(projected, patrolReplayMarsScenarioIdentifierBit, identifier, 40*8)
			} else {
				writeBits(projected, patrolReplayActivityDescriptorResolvedIndexBit, index, 16)
				writeBits(projected, patrolReplayActivityDescriptorIdentifierBit, identifier, 40*8)
				writeBits(projected, patrolReplayActivityDescriptorIdentifierHashBit, identifierHash[:], 32)
				writeBits(projected, patrolReplayActiveActivityIndexBit, index, 16)
				writeBits(projected, patrolReplayScenarioIdentifierBit, identifier, 40*8)
			}
		case ReplayActivityAuthorityOverridePatrolPlainsOasisDescriptorBridge, ReplayActivityAuthorityOverridePatrolPlainsOasisDescriptorBridgeKeys:
			projectReplayPatrolPlainsOasisGeometry(projected)
			fallthrough
		case ReplayActivityAuthorityOverridePatrolPlainsOasisDescriptorScenario:
			index := encodeReplayBiasedI16(patrolReplayPlainsActivityIndex)
			if fullState {
				writeBits(projected, patrolReplayPlainsOasisActivityDescriptorResolvedIndexBit, index, 16)
				writeBits(projected, patrolReplayPlainsOasisScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_plains_com01", 40), 40*8)
			} else if marsState {
				writeBits(projected, patrolReplayMarsActivityDescriptorResolvedIndexBit, index, 16)
				writeBits(projected, patrolReplayMarsScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_plains_com01", 40), 40*8)
			} else {
				writeBits(projected, patrolReplayActivityDescriptorResolvedIndexBit, index, 16)
				writeBits(projected, patrolReplayScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_plains_com01", 40), 40*8)
			}
		case ReplayActivityAuthorityOverridePatrolPlainsOasisGeometryOnly:
			projectReplayPatrolPlainsOasisGeometry(projected)
		case ReplayActivityAuthorityOverridePatrolPlainsOasisIndexOnly:
			projectReplayPatrolPlainsOasisGeometry(projected)
			index := encodeReplayBiasedI16(patrolReplayPlainsActivityIndex)
			if fullState {
				writeBits(projected, patrolReplayPlainsOasisActivityDescriptorResolvedIndexBit, index, 16)
				writeBits(projected, patrolReplayPlainsOasisActiveActivityIndexBit, index, 16)
			} else if marsState {
				writeBits(projected, patrolReplayMarsActivityDescriptorResolvedIndexBit, index, 16)
				writeBits(projected, patrolReplayMarsActiveActivityIndexBit, index, 16)
			} else {
				writeBits(projected, patrolReplayActivityDescriptorResolvedIndexBit, index, 16)
				writeBits(projected, patrolReplayActiveActivityIndexBit, index, 16)
			}
		case ReplayActivityAuthorityOverridePatrolPlainsOasisPreserveState:
			projectReplayPatrolPlainsOasisGeometry(projected)
			fallthrough
		case ReplayActivityAuthorityOverridePatrolPlainsOasisScenarioOnly:
			if fullState {
				writeBits(projected, patrolReplayPlainsOasisScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_plains_com01", 40), 40*8)
			} else if marsState {
				writeBits(projected, patrolReplayMarsScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_plains_com01", 40), 40*8)
			} else {
				writeBits(projected, patrolReplayScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_plains_com01", 40), 40*8)
			}
		case ReplayActivityAuthorityOverridePatrolPlainsOasisSliceOnly:
			writeReplayPatrolPlainsActivityChecksum(projected)
		}
		return out, true
	}

	activityIndex := patrolReplayPlainsActivityIndex
	if target == ReplayActivityAuthorityOverridePatrolPlainsOasisCosmoAccess || target == ReplayActivityAuthorityOverridePatrolPlainsOasisSplitIndex {
		activityIndex = patrolReplayDeltasActivityIndex
	} else if target != ReplayActivityAuthorityOverridePatrolPlainsOasis && target != ReplayActivityAuthorityOverridePatrolPlainsOasisMarsOrder {
		return payload, false
	}

	if projected, rewritten := rewriteReplayPatrolPlainsActivityKeys(payload); rewritten {
		return projected, true
	}

	body, ok := capturedSelectedAccountResponseBody(payload, 0x01)
	if !ok {
		return payload, false
	}

	if isCapturedReplayMarsExclusionGlobalActivityState(body) || isCapturedReplayPatrolDeltasFullGlobalActivityState(body) {
		projected, built := buildReplayPatrolPlainsOasisGlobalActivityState(body, activityIndex)
		if !built {
			return payload, false
		}
		if target == ReplayActivityAuthorityOverridePatrolPlainsOasisSplitIndex {
			writeBits(projected, patrolReplayPlainsOasisActivityDescriptorResolvedIndexBit, encodeReplayBiasedI16(patrolReplayPlainsActivityIndex), 16)
		}
		return replaceReplaySelectedAccountResponseBody(payload, projected)
	}

	out := append([]byte(nil), payload...)
	if !isCapturedReplayPatrolDeltasGlobalActivityState(body) {
		return payload, false
	}

	projected, _ := capturedSelectedAccountResponseBody(out, 0x01)
	projectReplayPatrolPlainsOasisCompactGlobalActivityState(projected, activityIndex)
	if target == ReplayActivityAuthorityOverridePatrolPlainsOasisSplitIndex {
		writeBits(projected, patrolReplayActivityDescriptorResolvedIndexBit, encodeReplayBiasedI16(patrolReplayPlainsActivityIndex), 16)
	}
	return out, true
}

func writeReplayPatrolPlainsActivityChecksum(body []byte) {
	checksum := patrolReplayPlainsPrimaryActivityChecksum
	if len(body) == patrolReplayGlobalActivityStateBodyLen {
		checksum = patrolReplayPlainsAuxiliaryActivityChecksum
	}
	writeMSBUintBits(body, patrolReplayGlobalActivityChecksumBit, 32, uint64(checksum))
}

// projectReplayPatrolPlainsOasisBootstrapSlice changes the two fixed-prefix
// fields decoded at GlobalActivityStateDecoded1624 +0x54/+0x58. Static and
// passive runtime tracing proves that the state-2 world-controller bootstrap
// passes this decoded pair directly to the secondary-slice setter. The target
// state machine later used this exact ordinal/key pair for patrol_plains_com01.
func projectReplayPatrolPlainsOasisBootstrapSlice(projected []byte) {
	writeMSBUintBits(projected, patrolReplayGlobalActivityInsertionPointBit, 10, patrolReplayPlainsOasisBootstrapSliceOrdinal+1)
	writeMSBUintBits(projected, patrolReplayGlobalActivitySpawnHashBit, 32, uint64(patrolReplayPlainsOasisBootstrapSliceKey))
}

// projectReplayPatrolPlainsOasisGeometry is a diagnostic projection that
// changes only the fixed spatial prefix of a coherent, captured Cosmodrome
// patrol global-state row. It deliberately preserves the captured variable
// map, activity descriptor, active Activity-node index, and scenario name so
// a live run can distinguish client admission failure from geometry/content
// selection failure.
func projectReplayPatrolPlainsOasisGeometry(projected []byte) {
	writeMSBUintBits(projected, patrolReplayGlobalActivityBubbleCountBit, 32, 0x80000000+patrolReplayPlainsBubbleCount)
	for i := 0; i < 64; i++ {
		selector := uint64(0x7f)
		if i < patrolReplayPlainsBubbleCount {
			selector = 0x80
		}
		writeMSBUintBits(projected, patrolReplayGlobalActivityBubbleSelectorsBit+i*8, 8, selector)
	}
	writeMSBUintBits(projected, patrolReplayGlobalActivityInsertionPointBit, 10, patrolReplayPlainsOasisInsertionPoint+1)
	writeMSBUintBits(projected, patrolReplayGlobalActivitySpawnHashBit, 32, uint64(patrolReplayPlainsOasisSpawnHash))
	writeReplayPatrolPlainsActivityChecksum(projected)
}

func projectReplayPatrolPlainsOasisCompactGlobalActivityState(projected []byte, activityIndex int16) {
	writeMSBUintBits(projected, patrolReplayGlobalActivityBubbleCountBit, 32, 0x80000000+patrolReplayPlainsBubbleCount)
	for i := 0; i < 64; i++ {
		selector := uint64(0x7f)
		if i < patrolReplayPlainsBubbleCount {
			selector = 0x80
		}
		writeMSBUintBits(projected, patrolReplayGlobalActivityBubbleSelectorsBit+i*8, 8, selector)
	}
	writeMSBUintBits(projected, patrolReplayGlobalActivityInsertionPointBit, 10, patrolReplayPlainsOasisInsertionPoint+1)
	writeMSBUintBits(projected, patrolReplayGlobalActivitySpawnHashBit, 32, uint64(patrolReplayPlainsOasisSpawnHash))
	writeMSBUintBits(projected, patrolReplayGlobalActivityChecksumBit, 32, uint64(patrolReplayPlainsAuxiliaryActivityChecksum))
	index := encodeReplayBiasedI16(activityIndex)
	writeBits(projected, patrolReplayActivityDescriptorResolvedIndexBit, index, 16)
	writeBits(projected, patrolReplayActiveActivityIndexBit, index, 16)
	writeBits(projected, patrolReplayScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_plains_com01", 40), 40*8)
}

// rewriteReplayPatrolPlainsActivityKeys projects the activity key repeated in
// the captured Mars mission's large kind-0x05 state row. The global-activity
// row alone is not coherent: this follow-up row repeats act_mars_m01_valley at
// 26 schema-defined, mostly unaligned bit offsets. Require the exact captured
// body length and occurrence count before replacing all of them with the
// patrol_plains_com01 key.
func rewriteReplayPatrolPlainsActivityKeys(payload []byte) ([]byte, bool) {
	body, ok := capturedSelectedAccountResponseBody(payload, 0x05)
	if !ok {
		return payload, false
	}

	offsets, ok := capturedReplayMarsActivityKeyOffsets(body)
	if !ok {
		return payload, false
	}

	var to [4]byte
	binary.BigEndian.PutUint32(to[:], patrolReplayPlainsActivityKey)
	out := append([]byte(nil), payload...)
	projected, _ := capturedSelectedAccountResponseBody(out, 0x05)
	for _, bit := range offsets {
		writeBits(projected, bit, to[:], 32)
	}
	return out, true
}

func capturedReplayMarsActivityKeyOffsets(body []byte) ([]int, bool) {
	if len(body) != patrolReplayMarsActivityStateBodyLen {
		return nil, false
	}
	var from [4]byte
	binary.BigEndian.PutUint32(from[:], patrolReplayMarsActivityKey)
	var offsets []int
	for bit := 0; bit+32 <= len(body)*8; bit++ {
		if !bitRangeEqual(body, bit, from[:], 32) {
			continue
		}
		offsets = append(offsets, bit)
		bit += 31
	}
	if len(offsets) != patrolReplayMarsActivityKeyCount {
		return nil, false
	}
	return offsets, true
}

func isCapturedReplayMarsExclusionGlobalActivityState(body []byte) bool {
	return len(body) == patrolReplayMarsExclusionGlobalActivityStateBodyLen &&
		readMSBUintBits(body, patrolReplayGlobalActivityBubbleCountBit, 32) == 0x8000001d &&
		bitRangeEqual(body, patrolReplayMarsActivityDescriptorResolvedIndexBit, encodeReplayBiasedI16(patrolReplayMarsActivityIndex), 16) &&
		bitRangeEqual(body, patrolReplayMarsActivityDescriptorIdentifierBit, encodeReplayBiasedU8String("", 40), 40*8) &&
		bitRangeEqual(body, patrolReplayMarsActivityDescriptorIdentifierHashBit, []byte{0x81, 0x1c, 0x9d, 0xc5}, 32) &&
		bitRangeEqual(body, patrolReplayMarsActiveActivityIndexBit, encodeReplayBiasedI16(patrolReplayMarsActivityIndex), 16) &&
		bitRangeEqual(body, patrolReplayMarsScenarioIdentifierBit, encodeReplayBiasedU8String("act_mars_m01_valley", 40), 40*8)
}

func buildReplayPatrolPlainsOasisGlobalActivityState(carrierBody []byte, activityIndex int16) ([]byte, bool) {
	worldserverTimeBit := 0
	switch {
	case isCapturedReplayMarsExclusionGlobalActivityState(carrierBody):
		worldserverTimeBit = patrolReplayMarsWorldserverTimeBit
	case isCapturedReplayPatrolDeltasFullGlobalActivityState(carrierBody):
		worldserverTimeBit = patrolReplayDeltasFullWorldserverTimeBit
	default:
		return nil, false
	}

	body := make([]byte, patrolReplayPlainsOasisGlobalActivityStateBodyLen)
	writeMSBUintBits(body, 0, 1, 1)
	writeMSBUintBits(body, 1, 1, 1)
	writeMSBUintBits(body, patrolReplayGlobalActivityBubbleCountBit, 32, 0x80000000+patrolReplayPlainsBubbleCount)
	for i := 0; i < 64; i++ {
		selector := uint64(0x7f)
		if i < patrolReplayPlainsBubbleCount {
			selector = 0x80
		}
		writeMSBUintBits(body, patrolReplayGlobalActivityBubbleSelectorsBit+i*8, 8, selector)
	}
	writeMSBUintBits(body, patrolReplayGlobalActivityInsertionPointBit, 10, patrolReplayPlainsOasisInsertionPoint+1)
	writeMSBUintBits(body, patrolReplayGlobalActivitySpawnHashBit, 32, uint64(patrolReplayPlainsOasisSpawnHash))
	writeMSBUintBits(body, patrolReplayGlobalActivityChecksumBit, 32, uint64(patrolReplayPlainsPrimaryActivityChecksum))
	writeMSBUintBits(body, 0x2ad, 1, 1)
	writeMSBUintBits(body, patrolReplayActivityVariableCountBit, 6, patrolReplayPlainsOasisVariableCount)

	bit := 0x2b4
	appendBool := func(key uint32, value bool) {
		writeMSBUintBits(body, bit, 32, uint64(key))
		bit += 32
		writeMSBUintBits(body, bit, 1, 1)
		bit++
		writeMSBUintBits(body, bit, 32, 0x80800004)
		bit += 32
		if value {
			writeMSBUintBits(body, bit, 1, 1)
		}
		bit++
	}
	appendU8Array16 := func(key uint32, values [16]byte) {
		writeMSBUintBits(body, bit, 32, uint64(key))
		bit += 32
		writeMSBUintBits(body, bit, 1, 1)
		bit++
		writeMSBUintBits(body, bit, 32, 0x80804376)
		bit += 32
		for _, value := range values {
			writeMSBUintBits(body, bit, 8, uint64(value)+0x80)
			bit += 8
		}
	}

	// ps3_investment_globals_012c_5 tag 0x80a585b8 declares these three
	// target-specific variables in this order.
	appendBool(0x06e8f892, true) // first_play
	appendU8Array16(0x66a8938f, [16]byte{4, 1, 1, 3, 3, 1, 5})
	appendU8Array16(0xf00beea0, [16]byte{1, 10, 15, 1, 1, 20, 30})

	sharedBools := []struct {
		key   uint32
		value bool
	}{
		{0x13bde3ae, false},
		{0x13bde3af, false},
		{0x13bde3ac, false},
		{0x78c87fdd, false},
		{0xcad58de0, false},
		{0xcad58de3, false},
		{0x4bf49688, false},
		{0xd97716a8, false},
		{0x42cf25b4, true},
		{0x039c3505, false},
		{0x8d2661a5, true},
		{0x3f6557c9, true},
	}
	for _, variable := range sharedBools {
		appendBool(variable.key, variable.value)
	}

	writeMSBUintBits(body, bit, 32, 0x811c9dc5)
	bit += 32
	bit++ // false validity/unknown bit
	writeMSBUintBits(body, bit, 64, readMSBUintBits(carrierBody, worldserverTimeBit, 64))
	bit += 64
	writeMSBUintBits(body, bit, 6, 0) // optional-index list count
	bit += 6
	// Captured shipping patrol and ordinary destination states use biased
	// descriptor control value 1. The residual Plains target needs value 2:
	// live A/B runs showed value 1 immediately enters peer-reservation churn,
	// while value 2 advances to the activity-authority state exchange. Keep
	// that non-shipping resolver state coherent with the target's durable name
	// and hash instead of pairing it with the shipping empty-name sentinel.
	writeMSBUintBits(body, bit, 3, 2)
	bit += 3
	if bit != patrolReplayPlainsOasisActivityDescriptorResolvedIndexBit {
		return nil, false
	}
	writeBits(body, bit, encodeReplayBiasedI16(activityIndex), 16)
	bit += 16
	writeMSBUintBits(body, bit, 8, 0x7f)
	bit += 8
	if bit != patrolReplayPlainsOasisActivityDescriptorIdentifierBit {
		return nil, false
	}
	writeBits(body, bit, encodeReplayBiasedU8String("patrol_plains_com01", 40), 40*8)
	bit += 40 * 8
	if bit != patrolReplayPlainsOasisActivityDescriptorIdentifierHashBit {
		return nil, false
	}
	writeMSBUintBits(body, bit, 32, uint64(patrolReplayPlainsActivityKey))
	bit += 32
	if bit != patrolReplayPlainsOasisActiveActivityIndexBit {
		return nil, false
	}
	writeBits(body, bit, encodeReplayBiasedI16(activityIndex), 16)
	bit += 16
	writeMSBUintBits(body, bit, 16, 0x7fff)
	bit += 16
	writeMSBUintBits(body, bit, 32, 0x7fffffff)
	bit += 32
	if bit != patrolReplayPlainsOasisScenarioIdentifierBit {
		return nil, false
	}
	writeBits(body, bit, encodeReplayBiasedU8String("patrol_plains_com01", 40), 40*8)
	bit += 40 * 8
	if bit != patrolReplayPlainsOasisEndBit {
		return nil, false
	}
	return body, true
}

func isCapturedReplayPatrolDeltasFullGlobalActivityState(body []byte) bool {
	return len(body) == patrolReplayPlainsOasisGlobalActivityStateBodyLen &&
		readMSBUintBits(body, patrolReplayGlobalActivityBubbleCountBit, 32) == 0x80000016 &&
		readMSBUintBits(body, patrolReplayGlobalActivityInsertionPointBit, 10) == 57 &&
		readMSBUintBits(body, patrolReplayGlobalActivitySpawnHashBit, 32) == 0x811c9dc5 &&
		readMSBUintBits(body, patrolReplayGlobalActivityChecksumBit, 32) == 0x6a556a7f &&
		readMSBUintBits(body, patrolReplayActivityVariableCountBit, 6) == patrolReplayPlainsOasisVariableCount &&
		bitRangeEqual(body, patrolReplayPlainsOasisActivityDescriptorResolvedIndexBit, encodeReplayBiasedI16(patrolReplayDeltasActivityIndex), 16) &&
		bitRangeEqual(body, patrolReplayPlainsOasisActiveActivityIndexBit, encodeReplayBiasedI16(patrolReplayDeltasActivityIndex), 16) &&
		bitRangeEqual(body, patrolReplayPlainsOasisScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_deltas_com01", 40), 40*8)
}

func capturedReplayPatrolDeltasGlobalActivityState() []byte {
	body, err := hex.DecodeString(replayPatrolDeltasAuthorityBodyHex)
	if err != nil || len(body) != patrolReplayGlobalActivityStateBodyLen {
		panic("invalid captured patrol_deltas_com01 global-activity fixture")
	}
	return body
}

func replaceReplaySelectedAccountResponseBody(payload, body []byte) ([]byte, bool) {
	return replaceReplaySelectedAccountResponseBodyKind(payload, 0x01, body)
}

func replaceReplaySelectedAccountResponseBodyKind(payload []byte, expectedKind uint32, body []byte) ([]byte, bool) {
	return replaceReplaySelectedAccountResponseKindAndBody(payload, expectedKind, expectedKind, body)
}

func replaceReplaySelectedAccountResponseKindAndBody(payload []byte, expectedKind, replacementKind uint32, body []byte) ([]byte, bool) {
	kind, bodyStart, bodyEnd, ok := capturedSelectedAccountResponseBodyRange(payload)
	if !ok || kind != expectedKind || bodyStart < 17 || bodyEnd < bodyStart {
		return payload, false
	}
	out := make([]byte, 0, len(payload)-(bodyEnd-bodyStart)+len(body))
	out = append(out, payload[:bodyStart]...)
	out = append(out, body...)
	out = append(out, payload[bodyEnd:]...)
	binary.BigEndian.PutUint32(out[9:13], replacementKind)
	binary.BigEndian.PutUint32(out[13:17], uint32(len(body)))
	return out, true
}

type replayPatrolActivityStateCarrier struct {
	body            []byte
	accountIdentity []byte
	connectionIndex int
}

type replayPatrolPrimaryActivityStateCarrier struct {
	globalBody      []byte
	bootstrapBody   []byte
	activityBody    []byte
	accountIdentity []byte
	connectionIndex int
}

type replayPatrolPrimaryPollStatusCarrier struct {
	request []byte
	frames  []capturedBAPFrame
}

type replayPatrolPrimaryMembershipCarrier struct {
	request []byte
	frames  []capturedBAPFrame
	end     int
}

// capturedReplayPatrolPrimaryLocalMembershipCarrier locates the first Mars
// local-host membership response. The local client announces one additional
// 12-byte host row before the 13-byte member row; native Deltas omits that host
// row because its capture is remote-authoritative. Preserve the Mars topology
// and response body, while the ordinary authority projection replaces only
// its following global-activity row with Deltas state.
func capturedReplayPatrolPrimaryLocalMembershipCarrier(conn *capturedBAPConnection) (replayPatrolPrimaryMembershipCarrier, bool) {
	var found replayPatrolPrimaryMembershipCarrier
	if conn == nil {
		return found, false
	}
	for i := 0; i < len(conn.events); i++ {
		frame := conn.events[i]
		if frame.direction != "client_to_server" || frame.id != 0x08 || capturedSelectedAccountRequestKind(frame.payload) != 0x15 {
			continue
		}
		bodyLen, bodyOK := capturedSelectedAccountRequestDeclaredBodyLen(frame.payload)
		if !bodyOK || bodyLen != 13 {
			continue
		}
		serverFrames, end := capturedImmediateServerFrames(conn, i+1)
		foundMembership := false
		foundGlobal := false
		foundMarker := false
		for _, response := range serverFrames {
			if body, ok := capturedSelectedAccountResponseBody(response.payload, 0x0b); ok && len(body) == 1704 {
				foundMembership = true
			}
			if body, ok := capturedSelectedAccountResponseBody(response.payload, 0x01); ok && isCapturedReplayMarsExclusionGlobalActivityState(body) {
				foundGlobal = true
			}
			if body, ok := capturedSelectedAccountResponseBody(response.payload, 0x02); ok && len(body) == 5 {
				foundMarker = true
			}
		}
		if !foundMembership || !foundGlobal || !foundMarker {
			continue
		}
		found.request = append([]byte(nil), frame.payload...)
		found.frames = append([]capturedBAPFrame(nil), serverFrames...)
		found.end = end
		return found, true
	}
	return found, false
}

// replayPatrolPrimaryLocalMembershipFrames releases the phase-equivalent Mars
// local-host membership burst as soon as the live projected client sends its
// 13-byte membership row. Without this bridge, request identity differences
// park the response until a later short-0x15 fallback, after the useful world
// transition window has already elapsed.
// Two independent live runs also emitted the same semantic update in one
// 24-byte row. Its two-byte activity-local fragment varies with the launch,
// while the surrounding bit-packed membership shape is stable. Accept that
// form only in the derivative mode and only at this already-guarded phase.
func livePatrolPrimaryCombinedLocalMembership(payload []byte) bool {
	if capturedSelectedAccountRequestKind(payload) != 0x15 {
		return false
	}
	body, trailer, ok := exactSelectedAccountRequestBodyAndTrailer(payload, 24)
	if !ok || trailer != 0 {
		return false
	}
	prefix := []byte{
		0x00, 0x00, 0x00, 0x00, 0xa8, 0x93, 0x02, 0x39, 0x3b,
		0x8b, 0x00, 0x00, 0x00, 0x90, 0xa4, 0x05, 0x6a, 0x01,
	}
	return bytes.Equal(body[:18], prefix) && bytes.Equal(body[20:], []byte{0x47, 0x27, 0x71, 0x60})
}

func (s *captureReplaySession) replayPatrolPrimaryLocalMembershipFrames(payload []byte) ([]capturedBAPFrame, bool) {
	if s == nil || s.conn == nil ||
		!s.selectedAccountDelayPatrolActivityStatePhaseTo25 ||
		!s.patrolPrimaryContinuationSent ||
		(!s.selectedAccountPreservePatrolPrimaryLocalPost30 && s.patrolPrimaryPost30PollStatusIndex < 2) ||
		s.patrolPrimaryMembershipSent ||
		capturedSelectedAccountRequestKind(payload) != 0x15 {
		return nil, false
	}
	bodyLen, bodyOK := capturedSelectedAccountRequestDeclaredBodyLen(payload)
	combined := s.selectedAccountAllowPatrolCombinedLocalMembership && livePatrolPrimaryCombinedLocalMembership(payload)
	if !bodyOK || (bodyLen != 13 && !combined) {
		return nil, false
	}
	carrier, ok := capturedReplayPatrolPrimaryLocalMembershipCarrier(s.conn)
	if !ok || carrier.end < s.eventIndex {
		return nil, false
	}
	s.eventIndex = carrier.end
	s.syncServerIndexToEventIndex(carrier.end)
	s.patrolPrimaryMembershipSent = true
	slog.Info("bap capture replay released primary local-host membership",
		"captured_request_kind", 0x15,
		"captured_request_body_len", 13,
		"live_request_body_len", bodyLen,
		"combined_live_membership", combined,
		"response_frame_count", len(carrier.frames),
	)
	return s.rewriteCapturedServerFramesForClient(carrier.frames, 0x08, carrier.request, payload), true
}

// capturedReplayPatrolPrimaryLocalPostMembershipCarrier locates the second
// Mars local-host membership burst. Native Mars emits it at the ordinal-5
// acknowledgement plus short member-row boundary, about 350 ms after the
// first membership burst.
func capturedReplayPatrolPrimaryLocalPostMembershipCarrier(conn *capturedBAPConnection) (replayPatrolPrimaryMembershipCarrier, bool) {
	var found replayPatrolPrimaryMembershipCarrier
	if conn == nil {
		return found, false
	}
	for i := 0; i < len(conn.events); i++ {
		frame := conn.events[i]
		if frame.direction != "client_to_server" || frame.id != 0x08 || capturedSelectedAccountRequestKind(frame.payload) != 0x15 {
			continue
		}
		bodyLen, bodyOK := capturedSelectedAccountRequestDeclaredBodyLen(frame.payload)
		if !bodyOK || bodyLen != 2 {
			continue
		}
		serverFrames, end := capturedImmediateServerFrames(conn, i+1)
		foundMembership := false
		foundGlobal := false
		foundMarker := false
		for _, response := range serverFrames {
			if body, ok := capturedSelectedAccountResponseBody(response.payload, 0x0b); ok && len(body) == 1680 {
				foundMembership = true
			}
			if body, ok := capturedSelectedAccountResponseBody(response.payload, 0x01); ok && isCapturedReplayMarsExclusionGlobalActivityState(body) {
				foundGlobal = true
			}
			if body, ok := capturedSelectedAccountResponseBody(response.payload, 0x02); ok && len(body) == 5 {
				foundMarker = true
			}
		}
		if !foundMembership || !foundGlobal || !foundMarker {
			continue
		}
		found.request = append([]byte(nil), frame.payload...)
		found.frames = append([]capturedBAPFrame(nil), serverFrames...)
		found.end = end
		return found, true
	}
	return found, false
}

// replayPatrolPrimaryLocalPostMembershipFrames keeps the successful Mars
// response cadence when the projected client acknowledges the first
// membership burst but delays its following short member row. The ordinal-5
// acknowledgement is phase-equivalent and uniquely identifies this boundary.
func (s *captureReplaySession) replayPatrolPrimaryLocalPostMembershipFrames(payload []byte) ([]capturedBAPFrame, bool) {
	if s == nil || s.conn == nil ||
		!s.selectedAccountDelayPatrolActivityStatePhaseTo25 ||
		!s.patrolPrimaryMembershipSent ||
		s.patrolPrimaryPostMembershipSent {
		return nil, false
	}
	carrier, ok := capturedReplayPatrolPrimaryLocalPostMembershipCarrier(s.conn)
	if !ok || carrier.end < s.eventIndex {
		return nil, false
	}
	liveKind := capturedSelectedAccountRequestKind(payload)
	if s.selectedAccountPreservePatrolPrimaryLocalPost30 {
		if liveKind != 0x15 || !selectedAccount15FuturePayloadsCompatible(carrier.request, payload) {
			return nil, false
		}
	} else {
		bodyLen, bodyOK := capturedSelectedAccountRequestDeclaredBodyLen(payload)
		bodyEnd := 17 + bodyLen
		if liveKind != 0x24 || !bodyOK || bodyLen != 4 || bodyEnd+4 != len(payload) || binary.BigEndian.Uint32(payload[bodyEnd:]) != 5 {
			return nil, false
		}
	}
	s.eventIndex = carrier.end
	s.syncServerIndexToEventIndex(carrier.end)
	s.patrolPrimaryPostMembershipSent = true
	slog.Info("bap capture replay released primary local-host post-membership",
		"live_request_kind", liveKind,
		"live_request_body_len", func() int {
			bodyLen, _ := capturedSelectedAccountRequestDeclaredBodyLen(payload)
			return bodyLen
		}(),
		"captured_request_kind", 0x15,
		"captured_request_body_len", 2,
		"response_frame_count", len(carrier.frames),
	)
	return s.rewriteCapturedServerFramesForClient(carrier.frames, 0x08, carrier.request, payload), true
}

// capturedReplayPatrolPrimaryPost30PollStatusCarriers returns the first two
// native Deltas poll exchanges after its no-response kind-0x30 transition.
// Both carry 22-byte kind-0x05 rows and directly determine whether the client
// advances after two polls or remains on the Mars-shaped retry cadence.
func capturedReplayPatrolPrimaryPost30PollStatusCarriers(replay *captureReplay) ([]replayPatrolPrimaryPollStatusCarrier, bool) {
	primary, ok := capturedReplayPatrolPrimaryActivityStateCarrier(replay)
	if !ok || primary.connectionIndex < 0 || primary.connectionIndex >= len(replay.connections) {
		return nil, false
	}
	conn := &replay.connections[primary.connectionIndex]
	seen30 := false
	var carriers []replayPatrolPrimaryPollStatusCarrier
	for i := 0; i < len(conn.events); i++ {
		frame := conn.events[i]
		if frame.direction != "client_to_server" || frame.id != 0x08 {
			continue
		}
		kind := capturedSelectedAccountRequestKind(frame.payload)
		if !seen30 {
			seen30 = kind == 0x30
			continue
		}
		if kind != 0x0f {
			continue
		}
		frames, end := capturedImmediateServerFrames(conn, i+1)
		foundStatus := false
		for _, response := range frames {
			body, bodyOK := capturedSelectedAccountResponseBody(response.payload, 0x05)
			if bodyOK && len(body) == 22 {
				foundStatus = true
				break
			}
		}
		if foundStatus {
			carriers = append(carriers, replayPatrolPrimaryPollStatusCarrier{
				request: append([]byte(nil), frame.payload...),
				frames:  append([]capturedBAPFrame(nil), frames...),
			})
			if len(carriers) == 2 {
				return carriers, true
			}
		}
		if end > i+1 {
			i = end - 1
		}
	}
	return nil, false
}

func (s *captureReplaySession) replayPatrolPrimaryPost30PollStatusFrames(payload []byte) ([]capturedBAPFrame, bool) {
	if s == nil || s.capture == nil || s.conn == nil ||
		!s.selectedAccountDelayPatrolActivityStatePhaseTo25 ||
		s.selectedAccountPreservePatrolPrimaryLocalPost30 ||
		!s.patrolPrimarySaw30 ||
		capturedSelectedAccountRequestKind(payload) != 0x0f {
		return nil, false
	}
	carriers, ok := capturedReplayPatrolPrimaryPost30PollStatusCarriers(s.capture)
	if !ok || s.patrolPrimaryPost30PollStatusIndex >= len(carriers) {
		return nil, false
	}

	// Consume a corresponding Mars poll when the cursor is already there,
	// without emitting its 6- or 29-byte status. After the delayed primary
	// burst the cursor can still be parked on the Mars continuation heartbeat;
	// the Deltas status is causal and must not wait for that cursor to advance.
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if frame.id != 0x08 || capturedSelectedAccountRequestKind(frame.payload) != 0x0f {
			break
		}
		_, end := capturedImmediateServerFrames(s.conn, i+1)
		s.eventIndex = end
		s.syncServerIndexToEventIndex(s.eventIndex)
		break
	}

	carrier := carriers[s.patrolPrimaryPost30PollStatusIndex]
	s.patrolPrimaryPost30PollStatusIndex++
	slog.Info("bap capture replay substituted Deltas post-0x30 poll status",
		"status_index", s.patrolPrimaryPost30PollStatusIndex,
		"response_frame_count", len(carrier.frames),
	)
	return s.rewriteCapturedServerFramesForClient(carrier.frames, 0x08, carrier.request, payload), true
}

func capturedReplayPatrolPrimaryContinuationBurst(frames []capturedBAPFrame) bool {
	found0B := false
	foundGlobal := false
	found12 := false
	for _, frame := range frames {
		if body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x0b); ok && len(body) == 26 {
			found0B = true
		}
		if body, bodyOK := capturedSelectedAccountResponseBody(frame.payload, 0x01); bodyOK &&
			(isCapturedReplayMarsExclusionGlobalActivityState(body) || isCapturedReplayPatrolDeltasFullGlobalActivityState(body)) {
			foundGlobal = true
		}
		if body, bodyOK := capturedSelectedAccountResponseBody(frame.payload, 0x12); bodyOK && len(body) == 62 {
			found12 = true
		}
	}
	return found0B && foundGlobal && found12
}

func (s *captureReplaySession) notePatrolPrimaryContinuationFrames(frames []capturedBAPFrame) {
	if s == nil || !s.selectedAccountDelayPatrolActivityStatePhaseTo25 || s.patrolPrimaryContinuationSent ||
		!capturedReplayPatrolPrimaryContinuationBurst(frames) {
		return
	}
	s.patrolPrimaryContinuationSent = true
	slog.Info("bap capture replay observed Deltas primary continuation from normal timeline",
		"response_frame_count", len(frames),
	)
}

// promotePatrolPrimaryStateAtBootstrap25 reproduces the native Mars ordering
// in which the full activity state is available shortly before the main-BAP
// preparation rows. The primary patrol bootstrap changes the client branch so
// that its equivalent state request normally arrives only after those rows.
// When the diagnostic mode is active, copy the future captured state exchange
// into this exact bootstrap response. Do not advance the capture cursor: other
// services have intervening traffic that still needs to replay in order. The
// ordinary compact 0x15 handling consumes the original burst when the cursor
// naturally reaches it, keeping the state one-shot.
func (s *captureReplaySession) promotePatrolPrimaryStateAtBootstrap25(livePayload []byte, bootstrapFrames []capturedBAPFrame) ([]capturedBAPFrame, bool) {
	if s == nil || s.conn == nil || !s.selectedAccountPromotePatrolPrimaryStateAt25 ||
		s.patrolPrimaryActivityStatePromotedAtBootstrap || s.selectedAccountRespondedLarge15 ||
		len(s.pendingPatrolActivityStateFrames) != 0 ||
		capturedSelectedAccountRequestKind(livePayload) != 0x25 ||
		!selectedAccountPatrolPrimaryBootstrapFrames(bootstrapFrames) {
		return nil, false
	}
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if frame.id != 0x08 || capturedSelectedAccountRequestKind(frame.payload) != 0x15 {
			continue
		}
		phaseFrames, _ := capturedImmediateServerFrames(s.conn, i+1)
		if !capturedPatrolActivityStatePhaseBurst(phaseFrames) {
			continue
		}
		s.noteSelectedAccount15Response(phaseFrames)
		s.rememberReusableResponsesFromFrames(phaseFrames)
		s.markPromotedServerFrames(phaseFrames)
		promoted := s.rewriteCapturedServerFramesForClient(phaseFrames, 0x08, frame.payload, livePayload)
		s.patrolPrimaryActivityStatePromotedAtBootstrap = true
		slog.Info("bap capture replay promoted patrol primary activity-state phase to bootstrap heartbeat",
			"captured_event_index", i,
			"event_index", s.eventIndex,
			"live_request_kind", capturedSelectedAccountRequestKind(livePayload),
			"response_frame_count", len(promoted),
		)
		return promoted, true
	}
	return nil, false
}

func selectedAccountPatrolPrimaryBootstrapFrames(frames []capturedBAPFrame) bool {
	foundGlobal := false
	foundBootstrap := false
	for _, frame := range frames {
		if body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x01); ok &&
			(len(body) == patrolReplayMarsExclusionGlobalActivityStateBodyLen ||
				len(body) == patrolReplayPlainsOasisGlobalActivityStateBodyLen) {
			foundGlobal = true
		}
		// The promotion helper runs before server-side activity-state
		// projection in the normal replay path, but tests and alternate paths
		// can present the already-projected carriers. Accept both shapes.
		if body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x05); ok &&
			(len(body) == patrolReplayMarsBootstrapStateBodyLen ||
				len(body) == patrolReplayDeltasPrimaryBootstrapStateBodyLen) {
			foundBootstrap = true
		}
	}
	return foundGlobal && foundBootstrap
}

// replayPatrolPrimaryStateAtEarlyHeartbeat handles the alternate local-client
// ordering where the second heartbeat arrives before the compact authority
// announcement. The cursor is still parked on Mars's authoritative state
// exchange, so return that state now and leave the following continuation
// heartbeat available for the client's later no-response kind-0x30.
func (s *captureReplaySession) replayPatrolPrimaryStateAtEarlyHeartbeat(payload []byte) ([]capturedBAPFrame, bool) {
	if s == nil || s.conn == nil || !s.selectedAccountDelayPatrolActivityStatePhaseTo25 ||
		s.selectedAccountRespondedLarge15 || len(s.pendingPatrolActivityStateFrames) != 0 ||
		capturedSelectedAccountRequestKind(payload) != 0x25 {
		return nil, false
	}
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if frame.id != 0x08 || capturedSelectedAccountRequestKind(frame.payload) != 0x15 {
			return nil, false
		}
		frames, end := capturedImmediateServerFrames(s.conn, i+1)
		if !capturedPatrolActivityStatePhaseBurst(frames) {
			return nil, false
		}
		s.eventIndex = end
		s.syncServerIndexToEventIndex(end)
		s.noteSelectedAccount15Response(frames)
		slog.Info("bap capture replay released Deltas primary state at early heartbeat",
			"captured_event_index", i,
			"event_index", end,
			"response_frame_count", len(frames),
		)
		return s.rewriteCapturedServerFramesForClient(frames, 0x08, frame.payload, payload), true
	}
	return nil, false
}

// consumePatrolPrimaryPreContinuation15 keeps compact authority and short
// notifier rows from consuming the continuation after an early heartbeat has
// already received the full state. The next live kind-0x30 is the equivalent
// captured continuation boundary.
func (s *captureReplaySession) consumePatrolPrimaryPreContinuation15(payload []byte) bool {
	if s == nil || !s.selectedAccountDelayPatrolActivityStatePhaseTo25 ||
		!s.selectedAccountRespondedLarge15 || s.patrolPrimaryContinuationSent ||
		len(s.pendingPatrolActivityStateFrames) != 0 || capturedSelectedAccountRequestKind(payload) != 0x15 {
		return false
	}
	bodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(payload)
	if !ok || (bodyLen != 163 && bodyLen > 16) {
		return false
	}
	slog.Info("bap capture replay consumed pre-continuation Deltas primary authority row",
		"live_body_len", bodyLen,
	)
	return true
}

// replayPatrolPrimaryContinuationFrames releases the Mars continuation burst
// at Deltas's causal boundary. Mars records it behind a heartbeat; Deltas asks
// for it with a second authoritative-data request, and this client sometimes
// folds that request directly into the following no-response kind-0x30.
func (s *captureReplaySession) replayPatrolPrimaryContinuationFrames(payload []byte) ([]capturedBAPFrame, bool) {
	if s == nil || s.conn == nil ||
		!s.selectedAccountDelayPatrolActivityStatePhaseTo25 ||
		s.patrolPrimaryContinuationSent ||
		len(s.pendingPatrolActivityStateFrames) != 0 {
		return nil, false
	}
	liveKind := capturedSelectedAccountRequestKind(payload)
	if liveKind != 0x15 && liveKind != 0x30 {
		return nil, false
	}
	for i := s.eventIndex; i < len(s.conn.events); i++ {
		frame := s.conn.events[i]
		if frame.direction != "client_to_server" {
			continue
		}
		if frame.id != 0x08 || capturedSelectedAccountRequestKind(frame.payload) != 0x25 {
			return nil, false
		}
		frames, end := capturedImmediateServerFrames(s.conn, i+1)
		if !capturedReplayPatrolPrimaryContinuationBurst(frames) {
			return nil, false
		}
		s.eventIndex = end
		s.syncServerIndexToEventIndex(end)
		s.patrolPrimaryContinuationSent = true
		if liveKind == 0x30 {
			s.selectedAccountPromoted30 = true
			s.patrolPrimarySaw30 = true
			for j := end; j < len(s.conn.events); j++ {
				next := s.conn.events[j]
				if next.direction != "client_to_server" {
					continue
				}
				if next.id == 0x08 && capturedSelectedAccountRequestKind(next.payload) == 0x30 {
					serverFrames, nextEnd := capturedImmediateServerFrames(s.conn, j+1)
					if len(serverFrames) == 0 {
						s.eventIndex = nextEnd
						s.syncServerIndexToEventIndex(nextEnd)
					}
				}
				break
			}
		}
		slog.Info("bap capture replay released Deltas primary continuation",
			"live_request_kind", liveKind,
			"captured_request_kind", 0x25,
			"response_frame_count", len(frames),
		)
		return s.rewriteCapturedServerFramesForClient(frames, 0x08, frame.payload, payload), true
	}
	return nil, false
}

// capturedReplayPatrolPrimaryActivityStateCarrier locates the primary
// patrol_deltas_com01 connection family. Unlike the compact 195/6176 pair on
// auxiliary connection 12, primary connection 10 sends a full 351-byte global
// row and a 33942-byte activity state in the same order as the Mars carrier.
func capturedReplayPatrolPrimaryActivityStateCarrier(replay *captureReplay) (replayPatrolPrimaryActivityStateCarrier, bool) {
	var found replayPatrolPrimaryActivityStateCarrier
	foundOne := false
	if replay == nil {
		return found, false
	}
	for i := range replay.connections {
		conn := &replay.connections[i]
		var globalBody, bootstrapBody, activityBody []byte
		for _, frame := range conn.serverFrames {
			if len(globalBody) == 0 {
				if body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x01); ok && isCapturedReplayPatrolDeltasFullGlobalActivityState(body) {
					globalBody = body
				}
			}
			if len(activityBody) == 0 {
				if body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x05); ok && len(body) == patrolReplayDeltasPrimaryActivityStateBodyLen {
					activityBody = body
				}
			}
			if len(bootstrapBody) == 0 {
				if body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x05); ok && len(body) == patrolReplayDeltasPrimaryBootstrapStateBodyLen {
					bootstrapBody = body
				}
			}
		}
		if len(globalBody) == 0 || len(bootstrapBody) == 0 || len(activityBody) == 0 {
			continue
		}
		if foundOne {
			return replayPatrolPrimaryActivityStateCarrier{}, false
		}
		identity, _ := capturedAccountIdentityFromConnection(conn)
		found = replayPatrolPrimaryActivityStateCarrier{
			globalBody:      append([]byte(nil), globalBody...),
			bootstrapBody:   append([]byte(nil), bootstrapBody...),
			activityBody:    append([]byte(nil), activityBody...),
			accountIdentity: append([]byte(nil), identity...),
			connectionIndex: conn.index,
		}
		foundOne = true
	}
	return found, foundOne
}

// cachedReplayPatrolPrimaryActivityStateCarrier keeps the primary global,
// bootstrap, and activity rows available as one atomic response family. These
// rows come from a large multi-connection capture; rescanning it between the
// global and bootstrap rewrites can insert enough latency for the client to
// issue intervening probes and change the launch phase.
func (s *captureReplaySession) cachedReplayPatrolPrimaryActivityStateCarrier() (replayPatrolPrimaryActivityStateCarrier, bool) {
	if s == nil {
		return replayPatrolPrimaryActivityStateCarrier{}, false
	}
	if s.patrolPrimaryActivityStateCarrierCached {
		return s.patrolPrimaryActivityStateCarrier, s.patrolPrimaryActivityStateCarrierOK
	}
	s.patrolPrimaryActivityStateCarrierCached = true
	carrier, ok := capturedReplayPatrolPrimaryActivityStateCarrier(s.capture)
	if ok {
		s.patrolPrimaryActivityStateCarrier = carrier
	}
	s.patrolPrimaryActivityStateCarrierOK = ok
	return carrier, ok
}

// capturedReplayPatrolActivityStateCarrier locates the complete kind-0x05
// state row from the same locally authoritative patrol_deltas_com01 activity
// connection that supplied the compact global-state row. Requiring both
// shapes on one connection avoids selecting an unrelated 6176-byte row.
func capturedReplayPatrolActivityStateCarrier(replay *captureReplay) (replayPatrolActivityStateCarrier, bool) {
	var found replayPatrolActivityStateCarrier
	foundOne := false
	if replay == nil {
		return found, false
	}
	for i := range replay.connections {
		conn := &replay.connections[i]
		patrolAuthority := false
		for _, frame := range conn.serverFrames {
			body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x01)
			if ok && isCapturedReplayPatrolDeltasGlobalActivityState(body) {
				patrolAuthority = true
				break
			}
		}
		if !patrolAuthority {
			continue
		}
		identity, _ := capturedAccountIdentityFromConnection(conn)
		for _, frame := range conn.serverFrames {
			body, ok := capturedSelectedAccountResponseBody(frame.payload, 0x05)
			if !ok || len(body) != patrolReplayDeltasActivityStateBodyLen {
				continue
			}
			if foundOne {
				return replayPatrolActivityStateCarrier{}, false
			}
			found = replayPatrolActivityStateCarrier{
				body:            append([]byte(nil), body...),
				accountIdentity: append([]byte(nil), identity...),
				connectionIndex: conn.index,
			}
			foundOne = true
		}
	}
	return found, foundOne
}

// rewriteReplayPatrolActivityStateCarrier keeps the request choreography from
// the working Mars activity replay but projects the authority burst into the
// order and shapes used by the locally authoritative patrol capture. Mars
// sends kind-0x05 state and then kind-0x01 global authority; patrol sends the
// compact global authority first and its complete kind-0x05 state second. The
// source patrol identity is normalized to the selected replay connection's
// captured identity so the normal downstream captured-to-live rewrite can
// still project it into the current RPCS3 run.
func (s *captureReplaySession) rewriteReplayPatrolActivityStateCarrier(payload []byte, target string) ([]byte, bool) {
	if s == nil || s.capture == nil ||
		(target != ReplayActivityAuthorityOverridePatrolDeltasLocalAuthorityControl && !replayActivityAuthorityUsesPatrolPrimaryStateFamily(target) && target != ReplayActivityAuthorityOverridePatrolPlainsOasis && target != ReplayActivityAuthorityOverridePatrolPlainsOasisCosmoAccess && target != ReplayActivityAuthorityOverridePatrolPlainsOasisPreserveState && target != ReplayActivityAuthorityOverridePatrolPlainsOasisSplitIndex) {
		return payload, false
	}
	kind, _, _, ok := capturedSelectedAccountResponseBodyRange(payload)
	if !ok {
		return payload, false
	}
	switch kind {
	case 0x05:
		missionBody, bodyOK := capturedSelectedAccountResponseBody(payload, 0x05)
		if !bodyOK {
			return payload, false
		}
		if replayActivityAuthorityUsesPatrolPrimaryStateFamily(target) {
			carrier, carrierOK := s.cachedReplayPatrolPrimaryActivityStateCarrier()
			if !carrierOK {
				return payload, false
			}
			_, exactMarsActivityState := capturedReplayMarsActivityKeyOffsets(missionBody)
			var projected []byte
			switch {
			case len(missionBody) == patrolReplayMarsBootstrapStateBodyLen:
				// The first small kind-0x05 row precedes the client's choice of
				// Deltas's intervening authoritative-data request. Keeping Mars's
				// 339-byte bootstrap here leaves the later primary pair coherent
				// only on the server side and produces a Mars-shaped client flow.
				projected = append([]byte(nil), carrier.bootstrapBody...)
			case exactMarsActivityState:
				projected = append([]byte(nil), carrier.activityBody...)
			default:
				return payload, false
			}
			if capturedIdentity, identityOK := s.accountIdentity(); identityOK &&
				len(carrier.accountIdentity) == len(capturedIdentity) &&
				!bytes.Equal(carrier.accountIdentity, capturedIdentity) {
				replaceAllEqualLengthBits(projected, carrier.accountIdentity, capturedIdentity)
			}
			return replaceReplaySelectedAccountResponseBodyKind(payload, 0x05, projected)
		}
		if _, bodyOK = capturedReplayMarsActivityKeyOffsets(missionBody); !bodyOK {
			return payload, false
		}
		projected := capturedReplayPatrolDeltasGlobalActivityState()
		if target != ReplayActivityAuthorityOverridePatrolDeltasLocalAuthorityControl {
			activityIndex := patrolReplayPlainsActivityIndex
			if target == ReplayActivityAuthorityOverridePatrolPlainsOasisCosmoAccess || target == ReplayActivityAuthorityOverridePatrolPlainsOasisPreserveState || target == ReplayActivityAuthorityOverridePatrolPlainsOasisSplitIndex {
				activityIndex = patrolReplayDeltasActivityIndex
			}
			projectReplayPatrolPlainsOasisCompactGlobalActivityState(projected, activityIndex)
			if target == ReplayActivityAuthorityOverridePatrolPlainsOasisSplitIndex {
				writeBits(projected, patrolReplayActivityDescriptorResolvedIndexBit, encodeReplayBiasedI16(patrolReplayPlainsActivityIndex), 16)
			}
		}
		out, rewritten := replaceReplaySelectedAccountResponseKindAndBody(payload, 0x05, 0x01, projected)
		if rewritten {
			s.patrolActivityStateGlobalSwapPending = true
		}
		return out, rewritten
	case 0x01:
		if replayActivityAuthorityUsesPatrolPrimaryStateFamily(target) {
			marsGlobal, bodyOK := capturedSelectedAccountResponseBody(payload, 0x01)
			if !bodyOK || !isCapturedReplayMarsExclusionGlobalActivityState(marsGlobal) {
				return payload, false
			}
			carrier, carrierOK := s.cachedReplayPatrolPrimaryActivityStateCarrier()
			if !carrierOK {
				return payload, false
			}
			projected := append([]byte(nil), carrier.globalBody...)
			projectPlainsOasis := target == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryLocalStatus ||
				target == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryEarlyStateLocalStatus ||
				target == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatus ||
				target == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembership ||
				target == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEvent ||
				target == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvance ||
				target == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdate ||
				target == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasis ||
				target == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisEvent ||
				target == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisFinalEvent ||
				target == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisFinalEventCombinedMembership ||
				target == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisPreCopyEventCombinedMembership ||
				target == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisHostMembershipEventCombinedMembership ||
				target == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisAllLocalEventsCombinedMembership ||
				target == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceReadyRepublish
			if target == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryLocalStatusAfterFirstGlobal {
				s.patrolActivityAuthorityGlobalRows++
				projectPlainsOasis = s.patrolActivityAuthorityGlobalRows > 1
			}
			if projectPlainsOasis {
				var projectedOK bool
				projected, projectedOK = buildReplayPatrolPlainsOasisGlobalActivityState(projected, patrolReplayPlainsActivityIndex)
				if !projectedOK {
					return payload, false
				}
				if target == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatus ||
					target == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembership ||
					target == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEvent ||
					target == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvance ||
					target == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdate ||
					(target == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasis &&
						s.patrolPostMembershipSplitStage != patrolPostMembershipSplitComplete) ||
					(target == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisEvent &&
						!s.patrolPrimaryPostMembershipSent) ||
					(target == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisFinalEvent &&
						!s.patrolOasisLocalEventSent) ||
					(target == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisFinalEventCombinedMembership &&
						!s.patrolOasisLocalEventSent) ||
					(target == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisPreCopyEventCombinedMembership &&
						!s.patrolOasisLocalEventSent) ||
					(target == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisHostMembershipEventCombinedMembership &&
						!s.patrolOasisLocalEventSent) ||
					(target == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceLocalStatusMembershipEventSequenceAdvanceSplitUpdateOasisAllLocalEventsCombinedMembership &&
						!s.patrolOasisLocalEventSent) ||
					target == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceReadyRepublish {
					projectReplayPatrolPlainsOasisBootstrapSlice(projected)
				}
			}
			if capturedIdentity, identityOK := s.accountIdentity(); identityOK &&
				len(carrier.accountIdentity) == len(capturedIdentity) &&
				!bytes.Equal(carrier.accountIdentity, capturedIdentity) {
				replaceAllEqualLengthBits(projected, carrier.accountIdentity, capturedIdentity)
			}
			out, rewritten := replaceReplaySelectedAccountResponseBody(payload, projected)
			if rewritten && target == ReplayActivityAuthorityOverridePatrolPlainsOasisPrimaryBootstrapSliceReadyRepublish {
				s.patrolActivityAuthorityGlobalRows++
			}
			return out, rewritten
		}
		if !s.patrolActivityStateGlobalSwapPending {
			return payload, false
		}
		marsGlobal, bodyOK := capturedSelectedAccountResponseBody(payload, 0x01)
		if !bodyOK || !isCapturedReplayMarsExclusionGlobalActivityState(marsGlobal) {
			return payload, false
		}
		carrier, carrierOK := capturedReplayPatrolActivityStateCarrier(s.capture)
		if !carrierOK {
			return payload, false
		}
		projected := append([]byte(nil), carrier.body...)
		if capturedIdentity, identityOK := s.accountIdentity(); identityOK &&
			len(carrier.accountIdentity) == len(capturedIdentity) &&
			!bytes.Equal(carrier.accountIdentity, capturedIdentity) {
			replaceAllEqualLengthBits(projected, carrier.accountIdentity, capturedIdentity)
		}
		out, rewritten := replaceReplaySelectedAccountResponseKindAndBody(payload, 0x01, 0x05, projected)
		if rewritten {
			s.patrolActivityStateGlobalSwapPending = false
		}
		return out, rewritten
	default:
		return payload, false
	}
}

func isCapturedReplayPatrolDeltasGlobalActivityState(body []byte) bool {
	if len(body) != patrolReplayGlobalActivityStateBodyLen ||
		readMSBUintBits(body, patrolReplayGlobalActivityBubbleCountBit, 32) != 0x80000016 ||
		readMSBUintBits(body, patrolReplayGlobalActivityInsertionPointBit, 10) != 49 ||
		readMSBUintBits(body, patrolReplayGlobalActivitySpawnHashBit, 32) != 0xa9276ae3 ||
		readMSBUintBits(body, patrolReplayGlobalActivityChecksumBit, 32) != 0xe354f1ea ||
		readMSBUintBits(body, patrolReplayActivityVariableCountBit, 6) != 0 ||
		!bitRangeEqual(body, patrolReplayActivityDescriptorResolvedIndexBit, encodeReplayBiasedI16(patrolReplayDeltasActivityIndex), 16) ||
		!bitRangeEqual(body, patrolReplayActivityDescriptorIdentifierBit, encodeReplayBiasedU8String("", 40), 40*8) ||
		!bitRangeEqual(body, patrolReplayActivityDescriptorIdentifierHashBit, []byte{0x81, 0x1c, 0x9d, 0xc5}, 32) ||
		!bitRangeEqual(body, patrolReplayActiveActivityIndexBit, encodeReplayBiasedI16(patrolReplayDeltasActivityIndex), 16) ||
		!bitRangeEqual(body, patrolReplayScenarioIdentifierBit, encodeReplayBiasedU8String("patrol_deltas_com01", 40), 40*8) {
		return false
	}
	for i := 0; i < 64; i++ {
		want := uint64(0x7f)
		if i < 22 {
			want = 0x80
		}
		if readMSBUintBits(body, patrolReplayGlobalActivityBubbleSelectorsBit+i*8, 8) != want {
			return false
		}
	}
	return true
}

func encodeReplayBiasedI16(value int16) []byte {
	out := make([]byte, 2)
	binary.BigEndian.PutUint16(out, uint16(value)+0x8000)
	return out
}

func encodeReplayBiasedU8String(value string, width int) []byte {
	out := make([]byte, width)
	for i := range out {
		out[i] = 0x80
	}
	for i := 0; i < len(value) && i < width; i++ {
		out[i] = value[i] + 0x80
	}
	return out
}
