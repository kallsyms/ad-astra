package bap

import (
	"bytes"
	"log/slog"
	"sync"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/internal/wire"
	"github.com/kallsyms/ad-astra/internal/worldwire"
)

const strikeMatchmakingWait = 60 * time.Second
const strikeFireteamSize = 3

// Strike discovery currently returns the searching client for a solo launch.
// Shared admission requires reliable peer application replication before peers
// can be offered. Search state remains separate for each account.
// Queue state belongs to this server registry and is discarded on disconnect.
type strikeMatchmaker struct {
	mu     sync.Mutex
	groups []*strikeSearchGroup
}
type strikeSearchGroup struct {
	selection DirectorSelection // activity hash includes difficulty
	deadline  time.Time
	members   []*strikeSearch
}
type strikeSearch struct {
	session    *Session
	account    string
	peer       []byte
	descriptor *worldwire.JoinDescriptor
	name       string
	launched   bool
}

func (m *strikeMatchmaker) removeLocked(s *Session) {
	kept := m.groups[:0]
	for _, g := range m.groups {
		peers := g.members[:0]
		for _, p := range g.members {
			if p.session != s && !p.session.closed.Load() {
				peers = append(peers, p)
			}
		}
		g.members = peers
		if len(peers) > 0 {
			kept = append(kept, g)
		}
	}
	m.groups = kept
}
func (m *strikeMatchmaker) remove(s *Session) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.removeLocked(s)
}
func (m *strikeMatchmaker) findLocked(s *Session) (*strikeSearchGroup, *strikeSearch) {
	for _, g := range m.groups {
		for _, p := range g.members {
			if p.session == s {
				return g, p
			}
		}
	}
	return nil, nil
}
func (m *strikeMatchmaker) enter(s *Session, raw []byte, now time.Time) {
	selection, err := ParseDirectorSelection(raw)
	if err != nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	// Repeated Director selection must not extend an existing search deadline.
	if g, p := m.findLocked(s); g != nil && !p.launched && g.selection == selection {
		return
	}
	m.removeLocked(s)
	account := s.authenticatedAccountID
	if account == "" {
		account = connectionHost(s.remote)
	} // explicitly insecure harness only
	for _, g := range m.groups {
		for _, p := range g.members {
			if p.account == account {
				return
			}
		}
	}
	group := &strikeSearchGroup{selection: selection, deadline: now.Add(strikeMatchmakingWait)}
	m.groups = append(m.groups, group)
	group.members = append(group.members, &strikeSearch{session: s, account: account})
	hash := selection.ActivityHash
	slog.Info("strike matchmaking queued", "session_id", s.id, "activity_hash", hash, "reserved_slots", len(group.members), "capacity", strikeFireteamSize, "deadline", group.deadline)
}
func (m *strikeMatchmaker) publish(s *Session, record []byte, name string) {
	m.publishDescriptor(s, record, nil, name)
}

func (m *strikeMatchmaker) publishDescriptor(s *Session, record []byte, descriptor *worldwire.JoinDescriptor, name string) {
	if len(record) != 60 || name == "" {
		return
	}
	if s.activityBuild() == bapwire.ClientBuildOrbis56578 && descriptor == nil {
		return
	}
	if descriptor != nil && !bytes.Equal(descriptor.Peer.Marshal(), record) {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, p := m.findLocked(s); p != nil {
		p.peer = append([]byte(nil), record...)
		p.descriptor = nil
		if descriptor != nil {
			retained := *descriptor
			p.descriptor = &retained
		}
		p.name = name
	}
}
func (m *strikeMatchmaker) launching(s *Session) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, p := m.findLocked(s); p != nil {
		p.launched = true
	}
}
func (m *strikeMatchmaker) candidate(s *Session) ([]byte, string) {
	peer, _, name := m.candidateWithDescriptor(s, nil)
	return peer, name
}

func (m *strikeMatchmaker) candidateWithDescriptor(s *Session, selection *DirectorSelection) ([]byte, *worldwire.JoinDescriptor, string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	g, p := m.findLocked(s)
	if g == nil || p.launched || selection != nil && g.selection != *selection {
		return nil, nil, ""
	}
	var descriptor *worldwire.JoinDescriptor
	if p.descriptor != nil {
		retained := *p.descriptor
		descriptor = &retained
	}
	return append([]byte(nil), p.peer...), descriptor, p.name
}

func directorActivityHash(raw []byte) (uint32, uint32, bool) {
	selection, err := ParseDirectorSelection(raw)
	return selection.ActivityHash, selection.ActivityType, err == nil
}

func (s *Session) matchmakingDirector(req DirectorActivityRequest) []byte {
	if s.role != "main" || s.server == nil || s.server.Registry == nil {
		return nil
	}
	m := &s.server.Registry.matchmaker
	// Public bubble discovery uses the same messages after insertion. It must
	// not overwrite the activity/fireteam peer advertised during matchmaking.
	for _, f := range req.Fields {
		if f.Number == 4 && f.Type == wire.TypeVarint && f.Value != 0 {
			return nil
		}
	}
	switch req.Subtype {
	case DirectorActivitySubtypeDirectorSelection:
		selection, err := ParseDirectorSelection(req.SelectionRaw)
		if err == nil && strikeMatchmakingAllowedForBuild(selection, s.activityBuild()) && s.activityPermission(selection) {
			m.enter(s, req.SelectionRaw, time.Now())
		} else {
			m.remove(s)
		}
	case DirectorActivitySubtypePeerSetup:
		name := req.PeerName
		if s.server.authenticated {
			name = s.localOnlineName
		}
		m.publishDescriptor(s, req.PeerRecord, req.PeerJoinDescriptor, name)
	case DirectorActivitySubtypePeerReservation:
		var requested *DirectorSelection
		if s.activityBuild() == bapwire.ClientBuildOrbis56578 {
			selection, err := ParseDirectorSelection(req.SelectionRaw)
			if err != nil || !strikeMatchmakingAllowedForBuild(selection, s.activityBuild()) {
				return nil
			}
			requested = &selection
			if !s.activityPermission(selection) {
				m.remove(s)
				return nil
			}
		}
		peer, descriptor, name := m.candidateWithDescriptor(s, requested)
		if len(peer) == 60 {
			return buildPeerDirectorStatusForBuild(req, peer, descriptor, name, 300, s.activityBuild())
		}
	}
	return nil
}

func (m *strikeMatchmaker) count(now time.Time) (int, int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	players, groups := 0, 0
	for _, g := range m.groups {
		if !now.Before(g.deadline) {
			continue
		}
		n := 0
		for _, p := range g.members {
			if !p.launched && !p.session.closed.Load() {
				n++
			}
		}
		players += n
		if n > 0 {
			groups++
		}
	}
	return players, groups
}

func (m *strikeMatchmaker) participants(s *Session) []*Session {
	m.mu.Lock()
	defer m.mu.Unlock()
	g, _ := m.findLocked(s)
	if g == nil {
		return nil
	}
	var out []*Session
	for _, member := range g.members {
		if !member.session.closed.Load() {
			out = append(out, member.session)
		}
	}
	return out
}
