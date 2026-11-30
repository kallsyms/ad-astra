package bap

import "fmt"

// Lock Hierarchy (4-Tier Acyclic Order)
//
// All tracked locks in package bap follow a strict four-tier acyclic order.
// A goroutine holding a lock at rank R must never acquire a lock at rank <= R
// (except for same-rank multi-instance locks acquired via LockOrdered in
// strictly increasing deterministic key order).
//
//	Tier 1 (lockTierRegistry): Global and cross-session broadcast coordinators.
//	  100  Registry.missionMu        Authenticated fireteam reservations and cold facade adoption.
//	  110  Session.fireteamEvents    Subject-side cross-session fireteam/details broadcasts.
//
//	Tier 2 (lockTierActivity): Activity, room, and publication coordinators.
//	  200  towerInstance.events      Serialized Tower room event publication.
//	  205  missionGroup.crossings    Mission-group crossings and ownership reconciles (held across I/O).
//	  210  Session.bubbleMu          Activity-stream bubble and entity-authority transitions.
//	  220  Session.resourcePublishMu Selected-account investment/activity lease serialization.
//	  230  activityInstance.mu       Serialized gameplay/event execution (bound to missionGroup.events).
//	  240  Session.questSyncMu       Quest and inventory DB reconciliation serialization.
//	  250  Session.peerSendMu        Serialized outbound peer pages (resource1/2/6/7).
//	  260  Session.projectionMu      Outbound DB projection and queue insertion ordering.
//	  270  Registry.towerMu          Shared Tower room list and session Tower bindings (never held across I/O).
//	  280  towerInstance.mu          Tower room membership, streams, and state.
//	       missionGroup.mu           Mission group membership, replication rooms, slots.
//
//	Tier 3 (lockTierSession): Per-session mutable state.
//	  300  Session.mu                Mutable per-session state (crypto, core, bubble, caches).
//	                                 Multi-session acquisitions use LockOrdered (main before activity, or by id).
//
//	Tier 4 (lockTierLeaf): Strict leaf locks; never acquire any other lock while held.
//	  400  activityInstance.metaMu   Immutable/atomic activity metadata (id, group, retired).
//	  410  publicWorldState.mu       Shared public-world scene claims and owners.
//	  420  Registry.mu               Session registration, account clocks, peer publications (see metrics.go).
//	  430  Session.outboundMu        Outbound batch channel close/send synchronization.
//
// In default builds (!lockorder), tieredMutex and tieredRWMutex compile to bare
// sync.Mutex / sync.RWMutex wrappers with zero overhead. Building or testing
// with -tags=lockorder enables a per-goroutine lock-stack tracker that panics
// with the full held-lock stack on any ordering inversion.
type lockTier uint8

const (
	lockTierRegistry lockTier = 1
	lockTierActivity lockTier = 2
	lockTierSession  lockTier = 3
	lockTierLeaf     lockTier = 4
)

func (t lockTier) String() string {
	switch t {
	case lockTierRegistry:
		return "Tier1(Registry)"
	case lockTierActivity:
		return "Tier2(Activity)"
	case lockTierSession:
		return "Tier3(Session)"
	case lockTierLeaf:
		return "Tier4(Leaf)"
	default:
		return fmt.Sprintf("Tier%d", t)
	}
}

type lockMeta struct {
	tier lockTier
	rank uint16
	name string
}

type lockRankSpec interface {
	lockMeta() lockMeta
}

// Tier 1: Global / cross-session coordinators
type rankRegistryMissionMu struct{}
type rankSessionFireteamEvents struct{}

func (rankRegistryMissionMu) lockMeta() lockMeta {
	return lockMeta{tier: lockTierRegistry, rank: 100, name: "Registry.missionMu"}
}
func (rankSessionFireteamEvents) lockMeta() lockMeta {
	return lockMeta{tier: lockTierRegistry, rank: 110, name: "Session.fireteamEvents"}
}

// Tier 2: Activity, room, and publication coordinators
type rankTowerEvents struct{}
type rankMissionGroupCrossing struct{}
type rankSessionBubbleMu struct{}
type rankSessionResourcePublishMu struct{}
type rankActivityEvents struct{}
type rankSessionQuestSyncMu struct{}
type rankSessionPeerSendMu struct{}
type rankSessionProjectionMu struct{}
type rankRegistryTowerMu struct{}
type rankTowerMu struct{}
type rankMissionGroupMu struct{}

func (rankTowerEvents) lockMeta() lockMeta {
	return lockMeta{tier: lockTierActivity, rank: 200, name: "towerInstance.events"}
}
func (rankMissionGroupCrossing) lockMeta() lockMeta {
	return lockMeta{tier: lockTierActivity, rank: 205, name: "missionGroup.crossings"}
}
func (rankSessionBubbleMu) lockMeta() lockMeta {
	return lockMeta{tier: lockTierActivity, rank: 210, name: "Session.bubbleMu"}
}
func (rankSessionResourcePublishMu) lockMeta() lockMeta {
	return lockMeta{tier: lockTierActivity, rank: 220, name: "Session.resourcePublishMu"}
}
func (rankActivityEvents) lockMeta() lockMeta {
	return lockMeta{tier: lockTierActivity, rank: 230, name: "activityInstance.mu/missionGroup.events"}
}
func (rankSessionQuestSyncMu) lockMeta() lockMeta {
	return lockMeta{tier: lockTierActivity, rank: 240, name: "Session.questSyncMu"}
}
func (rankSessionPeerSendMu) lockMeta() lockMeta {
	return lockMeta{tier: lockTierActivity, rank: 250, name: "Session.peerSendMu"}
}
func (rankSessionProjectionMu) lockMeta() lockMeta {
	return lockMeta{tier: lockTierActivity, rank: 260, name: "Session.projectionMu"}
}
func (rankRegistryTowerMu) lockMeta() lockMeta {
	return lockMeta{tier: lockTierActivity, rank: 270, name: "Registry.towerMu"}
}
func (rankTowerMu) lockMeta() lockMeta {
	return lockMeta{tier: lockTierActivity, rank: 280, name: "towerInstance.mu"}
}
func (rankMissionGroupMu) lockMeta() lockMeta {
	return lockMeta{tier: lockTierActivity, rank: 280, name: "missionGroup.mu"}
}

// Tier 3: Per-session mutable state
type rankSessionMu struct{}

func (rankSessionMu) lockMeta() lockMeta {
	return lockMeta{tier: lockTierSession, rank: 300, name: "Session.mu"}
}

// Tier 4: Strict leaf locks (never acquire any other lock while held)
type rankActivityMetaMu struct{}
type rankPublicWorldMu struct{}
type rankRegistryMu struct{}
type rankSessionOutboundMu struct{}

func (rankActivityMetaMu) lockMeta() lockMeta {
	return lockMeta{tier: lockTierLeaf, rank: 400, name: "activityInstance.metaMu"}
}
func (rankPublicWorldMu) lockMeta() lockMeta {
	return lockMeta{tier: lockTierLeaf, rank: 410, name: "publicWorldState.mu"}
}
func (rankRegistryMu) lockMeta() lockMeta {
	return lockMeta{tier: lockTierLeaf, rank: 420, name: "Registry.mu"}
}
func (rankSessionOutboundMu) lockMeta() lockMeta {
	return lockMeta{tier: lockTierLeaf, rank: 430, name: "Session.outboundMu"}
}

// sessionLockOrderKey produces a deterministic, non-empty key for acquiring
// multiple same-rank session locks without AB-BA cycles. Main sessions always
// sort before activity sessions; the pointer suffix breaks ties for unnamed
// test fixtures.
func sessionLockOrderKey(s *Session) string {
	role := "1"
	if s.role == "main" {
		role = "0"
	}
	return fmt.Sprintf("%s:%s#%p", role, s.id, s)
}

// lockSessionPair acquires two distinct sessions' Session.mu in
// sessionLockOrderKey order and returns the matching unlock.
func lockSessionPair(a, b *Session) (unlock func()) {
	first, second := a, b
	if sessionLockOrderKey(second) < sessionLockOrderKey(first) {
		first, second = second, first
	}
	first.mu.LockOrdered(sessionLockOrderKey(first))
	second.mu.LockOrdered(sessionLockOrderKey(second))
	return func() {
		second.mu.Unlock()
		first.mu.Unlock()
	}
}
