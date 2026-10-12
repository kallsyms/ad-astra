package bap

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
)

// The native leave timer can close an auxiliary transport while its primary
// checkpoint continues. This receipt retains operation identity, not the old
// manager's authentication, codec, reservations, clock or scene authority.
// Evidence: peer-leave-transport-expiry.json and peer-leave-slot-recreation.json.
// activityInstance.mu protects the receipt and its replacement binding.
type checkpointAuxiliaryExpiry struct {
	activity        *activityInstance
	main            *Session
	primary         *Session
	primaryCore     *selectedAccountCore
	primaryJoin     SelectedAccountJoinIdentity
	primaryToken    uint64
	sessionID       string
	serial          uint64
	generation      uint64
	selection       DirectorSelection
	socket          int
	join            SelectedAccountJoinIdentity
	oldToken        uint64
	player          uint64
	catalog         string
	current         bubbleReference
	publicScene     *bubbleReference
	scene           string
	sceneEpoch      uint64
	checkpointEpoch byte
}

// Called before marking the closing session closed or canceling its context.
// A declared-body truncation, writer failure or shutdown cannot qualify.
func (s *Session) captureCheckpointAuxiliaryExpiry(ctx context.Context, readErr error) *checkpointAuxiliaryExpiry {
	if readErr != io.EOF || ctx.Err() != nil {
		return nil
	}
	a, main := s.missionInstance(), s.associatedMain()
	if a == nil || main == nil {
		return nil
	}
	main.resourcePublishMu.Lock()
	defer main.resourcePublishMu.Unlock()
	a.mu.Lock()
	defer a.mu.Unlock()
	c := &a.checkpoint
	proof, exists := c.auxiliaryReloads[s]
	if !exists || proof.expiry != nil || proof.withdrawal == nil || !proof.live(ctx, c, s) {
		return nil
	}
	s.mu.Lock()
	if !proof.withdrawal.written || s.selectedCore != proof.core || !proof.core.PeerWithdrawn {
		s.mu.Unlock()
		return nil
	}
	expiry := &checkpointAuxiliaryExpiry{
		activity: a, main: main, primary: proof.primary, primaryCore: proof.primaryCore,
		primaryJoin: proof.primaryJoin, primaryToken: proof.primaryToken,
		sessionID: s.id, serial: proof.serial, generation: proof.generation, selection: proof.selection,
		socket: proof.socket, join: proof.join, oldToken: proof.token,
		player: proof.core.PlayerCharacterKey, catalog: proof.core.Catalog,
		current: proof.current, publicScene: proof.publicScene, scene: proof.scene, sceneEpoch: proof.sceneEpoch, checkpointEpoch: proof.checkpointEpoch,
	}
	s.mu.Unlock()
	if !expiry.primaryLive(ctx, c) {
		return nil
	}
	if c.expiredAuxiliaries == nil {
		c.expiredAuxiliaries = make(map[int]*checkpointAuxiliaryExpiry)
	}
	c.expiredAuxiliaries[expiry.socket] = expiry
	delete(c.auxiliaryReloads, s)
	return expiry
}

// The old auxiliary is intentionally absent from this validation. Its lease
// and core must retire normally; only the live primary owns continuation.
func (p *checkpointAuxiliaryExpiry) primaryLive(ctx context.Context, c *checkpointSession) bool {
	a := p.activity
	if ctx.Err() != nil || a == nil || c != &a.checkpoint || c.state == nil || c.serial != p.serial ||
		c.state.step < 1 || c.state.scene != p.scene || c.state.sceneEpoch != p.sceneEpoch || c.state.oldEpoch != p.checkpointEpoch ||
		c.state.current.bubbleReference != p.current || a.selection != p.selection || p.main.closed.Load() ||
		p.primary == nil || p.primary.associatedMain() != p.main || p.primary.lifetime != nil && p.primary.lifetime.Err() != nil {
		return false
	}
	p.main.mu.Lock()
	activity := p.main.resourceActivity
	lease, exists := p.main.activityServiceLeases[p.primary.id]
	bound := p.main.activity == a && activity.Selection == p.selection && activity.Generation == p.generation &&
		exists && lease.Session == p.primary && lease.Role == SelectedAccountPrimaryStream && lease.Generation == p.generation &&
		binary.BigEndian.Uint64(lease.Token[:]) == p.primaryToken
	p.main.mu.Unlock()
	if !bound || !c.alive(ctx, a, p.primary) {
		return false
	}
	p.primary.mu.Lock()
	defer p.primary.mu.Unlock()
	return p.primary.selectedCore == p.primaryCore && p.primaryCore != nil && p.primaryCore.Role == SelectedAccountPrimaryStream &&
		p.primaryCore.Selection == p.selection && p.primaryCore.Join.Identity == p.primaryJoin && p.primaryCore.Join.ServiceToken == p.primaryToken &&
		p.primary.resourceJoinGeneration == p.generation
}

// Called by bindStoryWorld with the account publication and activity locks.
// Ordinary reconnect retains its existing behavior; only this proved expiry
// admits a fresh manager without importing the departed peer's state.
func (s *Session) bindExpiredCheckpointAuxiliary(a *activityInstance, previous *Session, core *selectedAccountCore, role int, reference worldReference, authority worldAuthority) (bool, error) {
	c := &a.checkpoint
	expiry := c.expiredAuxiliaries[role]
	if expiry == nil || c.state == nil || c.state.step >= 7 {
		return false, nil
	}
	ctx := s.lifetime
	if ctx == nil {
		ctx = context.Background()
	}
	var publicScene *bubbleReference
	if expiry.publicScene != nil && reference.bubbleReference == *expiry.publicScene {
		target := core.initialPublicAuxiliaryTarget(authority)
		if target != nil && target.bubbleReference == *expiry.publicScene &&
			core.privateCheckpointContext(expiry.current, authority.Current, expiry.primaryToken) {
			publicScene = resourcePointer(*expiry.publicScene)
		}
	}
	// A scoped public manager's private group context cannot authenticate a
	// replacement simulation source. Its fresh admission still needs public
	// target intent; only unscoped source managers use legacy Current rebuilds.
	if expiry.publicScene != nil && publicScene == nil {
		return true, fmt.Errorf("checkpoint public replacement lacks its admitted target context")
	}
	if previous == nil || previous.id != expiry.sessionID || !previous.closed.Load() || !expiry.primaryLive(ctx, c) ||
		reference.bubbleReference != expiry.current && publicScene == nil || reference.Peer != nil && reference.Peer.Owner != 0 && reference.Peer.Owner != core.Join.ServiceToken {
		return true, fmt.Errorf("checkpoint replacement lost its expired role or primary operation")
	}
	expiry.main.mu.Lock()
	lease, exists := expiry.main.activityServiceLeases[s.id]
	leaseValid := exists && lease.Session == s && lease.Role == SelectedAccountCurrentWorldStream && lease.Generation == expiry.generation &&
		binary.BigEndian.Uint64(lease.Token[:]) == core.Join.ServiceToken
	expiry.main.mu.Unlock()
	s.mu.Lock()
	join := s.resourceJoin
	owned := leaseValid && s.selectedCore == core && !s.closed.Load() && s.resourceServiceOwned && s.resourceJoinRole == SelectedAccountCurrentWorldStream &&
		s.resourceJoinGeneration == expiry.generation && join != nil && join.Identity == core.Join.Identity && join.ServiceToken == core.Join.ServiceToken &&
		core.Role == SelectedAccountCurrentWorldStream && core.Catalog == expiry.catalog && core.Selection == expiry.selection &&
		core.Story != nil && core.Story.Kind == a.kind && core.PlayerCharacterKey == expiry.player &&
		core.Join.ServiceToken != expiry.oldToken && core.Join.Identity.AccountKey == expiry.join.AccountKey &&
		core.Join.Identity.CharacterKey == expiry.join.CharacterKey && core.Join.Identity.HardwareID == expiry.join.HardwareID
	s.mu.Unlock()
	if !owned {
		return true, fmt.Errorf("checkpoint replacement lacks matching fresh authentication")
	}
	expiry.primary.mu.Lock()
	wire := expiry.primary.restorationWire()
	slot := int(expiry.current.Index >> 3)
	acquired := c.state.step >= 3 && c.pending == nil && c.release.Seen20 && wire.sensorEpoch == c.state.epoch &&
		wire.sensorOwners[slot].enabled && wire.sensorOwners[slot].owner == c.sourceOwner
	expiry.primary.mu.Unlock()
	if !acquired {
		return true, errStoryStreamPending
	}
	s.mu.Lock()
	core.PeerWithdrawn = true
	if publicScene != nil {
		core.AuxiliaryTarget = resourcePointer(*publicScene)
		core.AuxiliaryScene = cloneWorldReference(&reference)
	}
	s.mu.Unlock()
	if c.auxiliaryReloads == nil {
		c.auxiliaryReloads = make(map[*Session]checkpointAuxiliaryReload)
	}
	c.auxiliaryReloads[s] = checkpointAuxiliaryReload{
		activity: a, main: expiry.main, primary: expiry.primary, primaryCore: expiry.primaryCore,
		primaryJoin: expiry.primaryJoin, primaryToken: expiry.primaryToken, core: core,
		serial: expiry.serial, generation: expiry.generation, selection: expiry.selection, socket: role,
		join: core.Join.Identity, token: core.Join.ServiceToken, current: expiry.current, publicScene: publicScene,
		scene: expiry.scene, sceneEpoch: expiry.sceneEpoch, checkpointEpoch: expiry.checkpointEpoch, expiry: expiry,
	}
	return true, nil
}

// Completion ends unbound auxiliary reconstruction, not the primary's late
// release fence. The manager already retired on orderly EOF. Clear only its
// exact closed role so the ordinary authenticated resolver can admit a public
// target, regardless of whether that target uses this former role.
// Caller holds activityInstance.mu, after the primary frozen delivery commits
// or after an independently validated old expiry is marked closed.
func (c *checkpointSession) retireCompletedAuxiliaryExpiries(ctx context.Context, a *activityInstance) {
	if c.state == nil || c.state.step != 7 || c.pending != nil {
		return
	}
	for role, expiry := range c.expiredAuxiliaries {
		if role < 2 || role > len(a.sockets) || expiry.socket != role || !expiry.primaryLive(ctx, c) {
			continue
		}
		bound := false
		for _, proof := range c.auxiliaryReloads {
			bound = bound || proof.expiry == expiry
		}
		if bound {
			continue // A delayed bound peer still owes its own delivered Current.
		}
		old := a.sockets[role-1]
		if old == nil || old.id != expiry.sessionID || !old.closed.Load() {
			continue
		}
		old.mu.Lock()
		retired := old.activity == a && old.restorationSocket == role && old.resourceJoinGeneration == expiry.generation &&
			old.selectedCore == nil && old.resourceJoin == nil
		old.mu.Unlock()
		if !retired {
			continue
		}
		a.sockets[role-1] = nil
		delete(c.expiredAuxiliaries, role)
	}
}
