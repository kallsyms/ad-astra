package bap

import (
	"bytes"
	"context"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

// SelectedAccountStreamRole is established by the activity connection owner.
// Auxiliary current/target-world streams carry valid joins, but do not replace
// the primary activity binding published to the investment connection.
type SelectedAccountStreamRole uint8

const (
	SelectedAccountPrimaryStream SelectedAccountStreamRole = iota
	SelectedAccountCurrentWorldStream
	SelectedAccountTargetWorldStream
)

func (s *Session) selectedAccountStreamRole() SelectedAccountStreamRole {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.resourceJoin != nil || s.resourceServiceOwned || s.resourceJoinRole != SelectedAccountPrimaryStream {
		return s.resourceJoinRole
	}
	// In-process mission adapters bind an explicit, validated mission socket.
	if s.restorationSocket >= 3 {
		return SelectedAccountTargetWorldStream
	}
	if s.restorationSocket == 2 {
		return SelectedAccountCurrentWorldStream
	}
	return SelectedAccountPrimaryStream
}

// activityResourceState tracks a selected activity, not a history of requests.
// Selection retires the preceding admission. Preparation attaches live service
// credentials; a later ready participation report activates that same choice.
type activityResourceState struct {
	Selection                DirectorSelection
	Generation               uint64
	Activity                 bapwire.ActivitySelection
	Prepared                 bool
	AdmissionToken           uint64
	AdmissionConnection      uint64
	ParticipationBody        []byte
	ParticipationInitialized bool
}

func activityResourceDefinition(selection DirectorSelection) (bapwire.ActivitySelection, error) {
	activity := bapwire.ActivitySelection{ActivityIndex: -1, Unknown02: -1}
	if selection == (DirectorSelection{}) {
		return activity, nil
	}
	// Authored activity short IDs and levels, independent of capture order.
	// They identify the content node selected by the Director hash/category pair.
	switch selection {
	case towerActivity:
		activity.ActivityIndex, activity.MissionLevel = 1, 0
	case guardianActivity:
		activity.ActivityIndex, activity.MissionLevel = 161, 1
	case cityArrivalActivity:
		activity.ActivityIndex, activity.MissionLevel = 162, 1
	case restorationActivity:
		activity.ActivityIndex, activity.MissionLevel = 163, 2
	case darkWithinActivity:
		activity.ActivityIndex, activity.MissionLevel = 165, 3
	case warmindActivity:
		activity.ActivityIndex, activity.MissionLevel = 167, 4
	case moonDarkBeyondActivity:
		activity.ActivityIndex, activity.MissionLevel = 171, 7
	case venusIshtarActivity:
		activity.ActivityIndex, activity.MissionLevel = 184, 11
	case marsExclusionZoneActivity:
		activity.ActivityIndex, activity.MissionLevel = 193, 15
	case cosmodromePatrolActivity:
		activity.ActivityIndex, activity.MissionLevel = 90, 4
	case devilsLairActivity:
		activity.ActivityIndex, activity.MissionLevel = 299, 8
	default:
		return activity, fmt.Errorf("activity resource identity unavailable for hash %d/category %d", selection.ActivityHash, selection.ActivityType)
	}
	activity.Unknown04 = -1
	return activity, nil
}

func (s *activityResourceState) selectActivity(selection DirectorSelection) (bool, error) {
	activity, err := activityResourceDefinition(selection)
	if err != nil {
		return false, err
	}
	if s.Selection == selection {
		return false, nil
	}
	s.Selection, s.Activity = selection, activity
	s.Generation++
	s.Prepared = false
	s.AdmissionToken, s.AdmissionConnection = 0, 0
	return true, nil
}

func (s *activityResourceState) admit(generation, token, connection uint64) bool {
	if s.Generation != generation || s.Selection == (DirectorSelection{}) || token == 0 {
		return false
	}
	if s.AdmissionToken != token || s.AdmissionConnection != connection {
		s.AdmissionToken, s.AdmissionConnection = token, connection
		s.Prepared = false
		return true
	}
	return false
}

func (s *activityResourceState) prepare(generation uint64, token uint64) bool {
	if s.Generation != generation || s.Selection == (DirectorSelection{}) || token == 0 {
		return false
	}
	if s.Prepared && s.Activity.ServiceToken == token {
		return false
	}
	s.Prepared = true
	s.Activity.ServiceToken = token
	s.Activity.Activated = false
	return true
}

func (s *activityResourceState) activate(generation uint64, ready bool) bool {
	if s.Generation != generation || !s.Prepared || !ready || s.Activity.Activated {
		return false
	}
	s.Activity.Activated = true
	return true
}

func (s *Session) currentResourceActivity() (bapwire.ActivitySelection, uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.resourceActivity.Generation == 0 {
		return bapwire.ActivitySelection{ActivityIndex: -1, Unknown02: -1}, 0
	}
	return s.resourceActivity.Activity, s.resourceActivity.Generation
}

func (s *Session) resourceClockDelta(now time.Time) bapwire.SelectedActivityDelta {
	ticks := sessionResourceClocks{Unix: uint32(now.Unix())}
	if s.server != nil && s.server.Registry != nil {
		ticks = s.server.Registry.sessionResourceClocks(now, s.registryAccountID())
	}
	return bapwire.SelectedActivityDelta{
		Times:    &bapwire.ActivityTimes{GlobalTicks: resourcePointer(int32(ticks.GlobalTicks)), SelectedTicks: resourcePointer(int32(ticks.SelectedTicks)), UnixTime: resourcePointer(uint64(ticks.Unix))},
		WallTime: resourcePointer(uint64(ticks.Unix)),
	}
}

func (s *Session) selectedSessionResourceMessages(ctx context.Context, delta bapwire.SelectedActivityDelta, compact bool) ([]outboundMessage, error) {
	if s.server == nil || s.server.Store == nil {
		return nil, nil
	}
	account, character, err := s.server.selectedAccount(ctx)
	if err != nil {
		return nil, err
	}
	accountKey, err := parseHexUint64(account.ParentKeyHex)
	if err != nil {
		return nil, err
	}
	characterKey, err := parseHexUint64(character.RuntimeKeyHex)
	if err != nil {
		return nil, err
	}
	body, err := delta.Marshal()
	if err != nil {
		return nil, err
	}
	list := ResourceList{}
	if compact {
		state := bapwire.CompactCharacterActivity{Join: delta.Join}
		if delta.Activity != nil {
			state.ActivityIndex = &delta.Activity.ActivityIndex
		}
		body, err := state.Marshal()
		if err != nil {
			return nil, err
		}
		list.Parents = append(list.Parents, ResourceParent{Type: ResourceParentCompactActivity, Key: accountKey, Children: []ResourceChild{{Token: BAP7BTokenCompactActivity, Key: characterKey, Body: body}}})
	}
	list.Parents = append(list.Parents, ResourceParent{Type: ResourceParentInvestment, Key: accountKey, Children: []ResourceChild{{Token: BAP7BTokenSelectedActivity, Key: characterKey, Body: body}}})
	return s.ownedResourceMessages(ctx, list)
}

func (s *Session) participationResourceDelta(ctx context.Context) (bapwire.SelectedActivityDelta, error) {
	roster, err := s.ownedParticipationRoster(ctx)
	if err != nil {
		return bapwire.SelectedActivityDelta{}, err
	}
	s.mu.Lock()
	public := append([]byte(nil), s.publicJoinState...)
	target := s.fireteamTarget
	s.mu.Unlock()
	delta := bapwire.SelectedActivityDelta{Roster: &roster}
	if len(public) > 0 {
		join, err := bapwire.ParsePublicJoinState(public)
		if err != nil {
			return bapwire.SelectedActivityDelta{}, err
		}
		delta.Join = &join
	}
	delta.Target = &bapwire.ParticipationTarget{Descriptor: target.Descriptor, Clear: target.Descriptor == nil, Stamp: &target.Stamp}
	return delta, nil
}

func (s *Session) sendResourceClock(ctx context.Context) error {
	messages, err := s.selectedSessionResourceMessages(ctx, s.resourceClockDelta(time.Now()), false)
	if err != nil {
		return err
	}
	return s.enqueueBatch(ctx, messages)
}

func (s *Session) publishResourceSelection(ctx context.Context, selection DirectorSelection) error {
	s.resourcePublishMu.Lock()
	defer s.resourcePublishMu.Unlock()
	s.mu.Lock()
	proposed := s.resourceActivity
	changed, err := proposed.selectActivity(selection)
	if err == nil && s.server != nil && selection != (DirectorSelection{}) && (isPatrolPlainsOasisAuthorityOverride(s.server.ActivityAuthorityOverride) || isPatrolPlainsOasisMarsPrepOverride(s.server.ActivityAuthorityOverride)) {
		proposed.Activity.ActivityIndex = patrolPlainsActivityIndex
		proposed.Activity.MissionLevel = 8
	}
	activity := proposed.Activity
	s.mu.Unlock()
	if err != nil || !changed {
		return err
	}
	delta := s.resourceClockDelta(time.Now())
	delta.Activity = &activity
	messages, err := s.selectedSessionResourceMessages(ctx, delta, true)
	if err != nil {
		return err
	}
	if err := s.enqueueBatch(ctx, messages); err != nil {
		return err
	}
	s.mu.Lock()
	s.resourceActivity = proposed
	s.participationRoster.Ready = nil
	s.mu.Unlock()
	if s.server != nil {
		s.server.Registry.retirePeerPublication(s.registryAccountID())
	}
	return nil
}

// A caller may supply only the current admission generation. A delayed callback
// from a retired service cannot activate a new destination or resurrect orbit.
func (s *Session) activateResourceActivity(ctx context.Context, generation uint64, ready bool) error {
	s.resourcePublishMu.Lock()
	defer s.resourcePublishMu.Unlock()
	s.mu.Lock()
	proposed := s.resourceActivity
	changed := proposed.activate(generation, ready)
	activity := proposed.Activity
	s.mu.Unlock()
	if !changed {
		return nil
	}
	delta := s.resourceClockDelta(time.Now())
	delta.Activity = &activity
	messages, err := s.selectedSessionResourceMessages(ctx, delta, true)
	if err != nil {
		return err
	}
	if err := s.enqueueBatch(ctx, messages); err != nil {
		return err
	}
	s.mu.Lock()
	s.resourceActivity = proposed
	s.mu.Unlock()
	return nil
}

func (s *Session) handleParticipationResources(ctx context.Context, responseContext uint32) error {
	// Initial participation acknowledges the selected character's live session.
	// Resource subscription acknowledgements, not a second report's ordinal,
	// release the public world/compact snapshots.
	if err := s.publishParticipationResources(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	ready := s.participationRoster.Ready != nil && *s.participationRoster.Ready == 1
	generation := s.resourceActivity.Generation
	s.mu.Unlock()
	if err := s.activateResourceActivity(ctx, generation, ready); err != nil {
		return err
	}
	return s.sendGeneratedCompletion(ctx, GeneratedTokenActivityParticipation, responseContext)
}

// Publish changed participation state once. Failed publication leaves it retryable.
func (s *Session) publishParticipationResources(ctx context.Context) error {
	s.resourcePublishMu.Lock()
	defer s.resourcePublishMu.Unlock()
	delta, err := s.participationResourceDelta(ctx)
	if err != nil {
		return err
	}
	body, err := delta.Marshal()
	if err != nil {
		return err
	}
	s.mu.Lock()
	first := !s.resourceActivity.ParticipationInitialized
	same := bytes.Equal(body, s.resourceActivity.ParticipationBody)
	s.mu.Unlock()
	if !first && same {
		return nil
	}
	messages, err := s.selectedSessionResourceMessages(ctx, delta, delta.Join != nil)
	if err != nil {
		return err
	}
	if err := s.enqueueBatch(ctx, messages); err != nil {
		return err
	}
	s.mu.Lock()
	s.resourceActivity.ParticipationInitialized = true
	s.resourceActivity.ParticipationBody = body
	s.mu.Unlock()
	if first {
		s.markAckGateResourcesPending()
	}
	return nil
}

// observeResourceJoin records only the current client's structurally decoded
// C03 identity. The activity admission generation is captured here so later
// heartbeat/preparation callbacks cannot attach a retired service to a new launch.
func (s *Session) observeResourceJoin(ctx context.Context, payload []byte) error {
	if s.server == nil || s.server.Store == nil {
		return nil
	}
	_, join, err := ParseSelectedAccountJoinRequest(payload)
	if err != nil {
		return err
	}
	if err := s.validateActivityServiceLease(join); err != nil {
		return err
	}
	account, character, err := s.server.selectedAccount(ctx)
	if err != nil {
		return err
	}
	accountKey, err := parseHexUint64(account.ParentKeyHex)
	if err != nil {
		return err
	}
	characterKey, err := parseHexUint64(character.RuntimeKeyHex)
	if err != nil {
		return err
	}
	if join.Identity.AccountKey != accountKey || join.Identity.CharacterKey != characterKey {
		return fmt.Errorf("join identity does not belong to selected account and character")
	}
	main := s.associatedMain()
	if main == nil {
		return fmt.Errorf("join has no associated investment session")
	}
	// The new-character intro is an automatic server selection before Director.
	main.mu.Lock()
	unselected := main.resourceActivity.Selection == (DirectorSelection{})
	main.mu.Unlock()
	if unselected && s.guardianIntro(ctx) {
		if err := main.publishResourceSelection(ctx, guardianActivity); err != nil {
			return err
		}
	}
	role := s.selectedAccountStreamRole()
	main.resourcePublishMu.Lock()
	// Selection can change while ownership is read from persistence. Recheck
	// the lease under the same lock that serializes selection and admission.
	if err := s.validateActivityServiceLease(join); err != nil {
		main.resourcePublishMu.Unlock()
		return err
	}
	_, generation := main.currentResourceActivity()
	main.mu.Lock()
	newAdmission := role == SelectedAccountPrimaryStream && main.resourceActivity.admit(generation, join.ServiceToken, join.Identity.ConnectionIdentity)
	if newAdmission {
		main.participationRoster.Ready = nil
	}
	main.mu.Unlock()
	if newAdmission {
		main.refreshPeerAdmission(ctx)
	}
	main.resourcePublishMu.Unlock()
	s.mu.Lock()
	s.resourceJoin = &join
	s.resourceJoinGeneration = generation
	s.resourceJoinRole = role
	s.mu.Unlock()
	return nil
}

func (s *Session) publishResourcePreparation(ctx context.Context, join SelectedAccountJoin, generation uint64, external bool) error {
	s.resourcePublishMu.Lock()
	defer s.resourcePublishMu.Unlock()
	s.mu.Lock()
	proposed := s.resourceActivity
	if external {
		proposed.admit(generation, join.ServiceToken, join.Identity.ConnectionIdentity)
	}
	eligible := proposed.AdmissionToken == join.ServiceToken && proposed.AdmissionConnection == join.Identity.ConnectionIdentity
	changed := eligible && proposed.prepare(generation, join.ServiceToken)
	s.mu.Unlock()
	if !changed {
		return nil
	}
	messages, err := s.prepareResourceServiceMessages(ctx, join, proposed.Activity)
	if err != nil {
		return err
	}
	if err := s.enqueueBatchAndWait(ctx, messages); err != nil {
		return err
	}
	s.mu.Lock()
	s.resourceActivity = proposed
	s.mu.Unlock()
	return nil
}

func (s *Session) prepareResourceServiceMessages(ctx context.Context, join SelectedAccountJoin, activity bapwire.ActivitySelection) ([]outboundMessage, error) {
	account, character, err := s.server.selectedAccount(ctx)
	if err != nil {
		return nil, err
	}
	accountKey, err := parseHexUint64(account.ParentKeyHex)
	if err != nil {
		return nil, err
	}
	characterKey, err := parseHexUint64(character.RuntimeKeyHex)
	if err != nil {
		return nil, err
	}
	if join.Identity.AccountKey != accountKey || join.Identity.CharacterKey != characterKey {
		return nil, fmt.Errorf("service binding identity does not belong to current character")
	}
	delta := s.resourceClockDelta(time.Now())
	delta.Activity = &activity
	messages, err := s.selectedSessionResourceMessages(ctx, delta, true)
	if err != nil {
		return nil, err
	}
	var bindings [32]bapwire.AccountServiceBinding
	bindings[0] = bapwire.AccountServiceBinding{Service: resourcePointer(bapwire.ServiceConnection), Token: &join.Identity.ConnectionIdentity}
	bindings[1] = bapwire.AccountServiceBinding{Service: resourcePointer(bapwire.ServiceActivity), Token: &join.ServiceToken}
	services := bapwire.AccountServices{Bindings: &bindings}
	parents := ResourceList{Parents: []ResourceParent{{Type: ResourceParentInvestment, Key: accountKey, Children: []ResourceChild{{Token: BAP7BTokenAccountContainer, Key: accountKey, Body: services.Marshal()}}}}}
	bindingMessages, err := s.ownedResourceMessages(ctx, parents)
	if err != nil {
		return nil, err
	}
	return append(messages, bindingMessages...), nil
}

// publishActivityPreparation is shared by every admitted activity. Sparse
// unresolved account metadata is left untouched rather than importing another
// connection's fields 24/25 values. Duplicate preparation is a no-op.
func (s *Session) publishActivityPreparation(ctx context.Context) error {
	s.mu.Lock()
	join := s.resourceJoin
	generation := s.resourceJoinGeneration
	role := s.resourceJoinRole
	s.mu.Unlock()
	if join == nil {
		return fmt.Errorf("activity preparation requires a live join")
	}
	if role != SelectedAccountPrimaryStream {
		return nil
	}
	main := s.associatedMain()
	if main == nil {
		return fmt.Errorf("activity preparation has no investment session")
	}
	return main.publishResourcePreparation(ctx, *join, generation, false)
}

func (s *Session) sendOwnedWorldCharacter(ctx context.Context) error {
	account, character, err := s.accountProjectionState(ctx)
	if err != nil {
		return err
	}
	key, err := parseHexUint64(account.ParentKeyHex)
	if err != nil {
		return err
	}
	world, err := BuildWorldCharacterResource(ctx, s.server.Store, character.ID)
	if err != nil {
		return err
	}
	list := ResourceList{Parents: []ResourceParent{{Type: ResourceParentWorld, Key: key, Children: []ResourceChild{world}}}}
	messages, err := s.ownedResourceMessages(ctx, list)
	if err != nil {
		return err
	}
	return s.enqueueBatch(ctx, messages)
}

func (s *Session) sendOwnedCharacterRefresh(ctx context.Context) error {
	_, character, err := s.accountProjectionState(ctx)
	if err != nil {
		return err
	}
	_, list, err := BuildQuestProgressionResources(ctx, s.server.Store, character.ID, 0, true)
	if err != nil {
		return err
	}
	messages, err := s.ownedResourceMessages(ctx, list)
	if err != nil {
		return err
	}
	return s.enqueueBatch(ctx, messages)
}

type sessionResourceClocks struct {
	Unix          uint32
	GlobalTicks   uint32
	SelectedTicks uint32
}
