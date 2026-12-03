package bap

import (
	"bytes"
	"context"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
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
// credentials. The participation final byte is separate; the activity edge is
// published by the completed mission (May 28 and June 16 captures).
type activityResourceState struct {
	// RequestedActivity is the primary lease's client intent for this generation.
	// Retaining it does not itself authorize or load a saved checkpoint.
	RequestedActivity        *ActivityDescriptor
	Selection                DirectorSelection
	Generation               uint64
	CharacterDeselected      bool // Change-character tombstone; permits only receipted departure cleanup.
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
	definition, ok := activityDefinitions[selection]
	if !ok {
		return activity, fmt.Errorf("activity resource identity unavailable for hash %d/category %d", selection.ActivityHash, selection.ActivityType)
	}
	activity.ActivityIndex = definition.Global.ActivityIndex
	activity.MissionLevel = int32(definition.MissionLevel)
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
	s.CharacterDeselected = false
	s.RequestedActivity = nil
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

func (s *Session) currentResourceActivity() (bapwire.ActivitySelection, uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.resourceActivity.Generation == 0 {
		return bapwire.ActivitySelection{ActivityIndex: -1, Unknown02: -1}, 0
	}
	return s.resourceActivity.Activity, s.resourceActivity.Generation
}

// resourceClockDelta publishes our source policy into unresolved wire fields:
// +08 gets server elapsed at 8 Hz, +0c gets character-selection elapsed at 4 Hz,
// and +10 gets uint32 Unix seconds widened to uint64. Native units are unqualified.
func (s *Session) resourceClockDelta(now time.Time) bapwire.SelectedActivityDelta {
	ticks := sessionResourceClocks{Unix: uint32(now.Unix())}
	if s.server != nil && s.server.Registry != nil {
		ticks = s.server.Registry.sessionResourceClocks(now, s.registryAccountID())
	}
	return bapwire.SelectedActivityDelta{
		Times:    &bapwire.ActivityTimes{Unknown08: resourcePointer(int32(ticks.GlobalTicks)), Unknown0C: resourcePointer(int32(ticks.SelectedTicks)), Unknown10: resourcePointer(uint64(ticks.Unix))},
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
		body, err := state.MarshalForBuild(s.server.clientBuild)
		if err != nil {
			return nil, err
		}
		list.Parents = append(list.Parents, ResourceParent{Type: ResourceParentCompactActivity, Key: accountKey, Children: []ResourceChild{{Token: compactActivityChecksum(s.server.clientBuild), Key: characterKey, Body: body}}})
	}
	// The session delta uses fields 6, 7, 9 and 14 of 80801714.
	// Both builds have the same layouts for the members written by this encoder.
	token := uint32(BAP7BTokenSelectedActivity)
	if s.server.clientBuild == bapwire.ClientBuildOrbis56578 {
		token = orbisProfileChecksum
	}
	list.Parents = append(list.Parents, ResourceParent{Type: ResourceParentInvestment, Key: accountKey, Children: []ResourceChild{{Token: token, Key: characterKey, Body: body}}})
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
	if err := s.publishPrivateMultiplayerExpiry(ctx); err != nil {
		return err
	}
	messages, err := s.selectedSessionResourceMessages(ctx, s.resourceClockDelta(time.Now()), false)
	if err != nil {
		return err
	}
	return s.enqueueBatch(ctx, messages)
}

// The Director selection and authorization use the public identity. The
// activity host request and the two generated state records use the installed
// Director table index for that client's build.
func (s *Session) clientActivityIndex(selection DirectorSelection, ps3 int16) (int16, error) {
	if selection == (DirectorSelection{}) {
		return ps3, nil
	}
	if _, err := activityDefinitionForBuild(selection, s.activityBuild()); err != nil {
		return 0, err
	}
	if s.activityBuild() != bapwire.ClientBuildOrbis56578 {
		return ps3, nil
	}
	index, ok := investment.OrbisActivityIndex(selection.ActivityHash)
	if !ok {
		return 0, fmt.Errorf("missing native activity %d", selection.ActivityHash)
	}
	return index, nil
}

func (s *Session) publishResourceSelection(ctx context.Context, selection DirectorSelection) error {
	if selection != (DirectorSelection{}) {
		if _, err := activityDefinitionForBuild(selection, s.activityBuild()); err != nil {
			return err
		}
	}
	s.resourcePublishMu.Lock()
	defer s.resourcePublishMu.Unlock()
	s.mu.Lock()
	proposed := s.resourceActivity
	changed, err := proposed.selectActivity(selection)
	s.mu.Unlock()
	if err != nil || !changed {
		return err
	}
	proposed.Activity.ActivityIndex, err = s.clientActivityIndex(selection, proposed.Activity.ActivityIndex)
	if err != nil {
		return err
	}
	delta := s.resourceClockDelta(time.Now())
	delta.Activity = &proposed.Activity
	messages, err := s.selectedSessionResourceMessages(ctx, delta, true)
	if err != nil {
		return err
	}
	if err := s.enqueueBatch(ctx, messages); err != nil {
		return err
	}
	s.mu.Lock()
	s.resourceActivity = proposed
	s.participationRoster.Unknown3D9 = nil
	s.mu.Unlock()
	if s.server != nil {
		s.server.Registry.retirePeerPublication(s.registryAccountID())
	}
	return nil
}

func (s *Session) handleParticipationResources(ctx context.Context, responseContext uint32) error {
	// Initial participation acknowledges the selected character's live session.
	// Resource subscription acknowledgements, not a second report's ordinal,
	// release the public world/compact snapshots.
	if err := s.publishParticipationResources(ctx); err != nil {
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
	main.resourcePublishMu.Lock()
	if err := s.reclaimActivityServiceLease(main, join); err != nil {
		main.resourcePublishMu.Unlock()
		return err
	}
	if err := s.claimReservedMissionServiceLease(main, join); err != nil {
		main.resourcePublishMu.Unlock()
		return err
	}
	role := s.selectedAccountStreamRole()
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
		main.participationRoster.Unknown3D9 = nil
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
	parents := ResourceList{Parents: []ResourceParent{{Type: ResourceParentInvestment, Key: accountKey, Children: []ResourceChild{{Token: accountInvestmentChecksum(s.server.clientBuild), Key: accountKey, Body: services.MarshalForBuild(s.server.clientBuild)}}}}}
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
	world, err := worldCharacterForBuild(ctx, s.server.Store, character.ID, s.server.clientBuild)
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

func (s *Session) sendOwnedCharacterRefresh(ctx context.Context, completion *activityCompletionReceipt) error {
	_, character, err := s.accountProjectionState(ctx)
	if err != nil {
		return err
	}
	_, list, err := BuildQuestProgressionResourcesForBuild(ctx, s.server.Store, character.ID, 0, true, s.activityBuild())
	if err != nil {
		return err
	}
	messages, err := s.ownedResourceMessages(ctx, list)
	if err != nil {
		return err
	}
	// City completes its activity at phase1 load-ready, before its final movie:
	// hardware3686 and successful native P4509 publish this successor edge with
	// history41. Persisted history alone does not ask the client to enter Tower.
	activity, generation := s.currentResourceActivity()
	if completion == nil || generation != completion.generation {
		return fmt.Errorf("%w: character completion admission changed", errStoryStreamPending)
	}
	activity.Activated = true
	status, err := s.selectedSessionResourceMessages(ctx, bapwire.SelectedActivityDelta{Activity: &activity}, false)
	if err != nil {
		return err
	}
	messages = append(messages, status...)
	for i := range messages {
		messages[i].activityCompletion = completion
	}
	return s.enqueueBatchAndWait(ctx, messages)
}

type sessionResourceClocks struct {
	Unix          uint32
	GlobalTicks   uint32
	SelectedTicks uint32
}
