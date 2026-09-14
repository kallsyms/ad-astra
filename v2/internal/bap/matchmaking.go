package bap

import (
	"bytes"
	"log/slog"
	"sync"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/wire"
)

const strikeMatchmakingWait = 60 * time.Second
const strikeFireteamSize = 3

// The Director discovers peers; the clients negotiate their session over
// Demonware/P2P. A reservation is not proof of a joined fireteam. In particular,
// never publish a fabricated player count just because three searches matched.
// Queue state belongs to this server registry and is discarded on disconnect.
type strikeMatchmaker struct {
	mu     sync.Mutex
	groups []*strikeSearchGroup
}
type strikeSearchGroup struct {
	selection []byte // exact launch options: activity hash includes difficulty
	deadline  time.Time
	members   []*strikeSearch
}
type strikeSearch struct {
	session  *Session
	account  string
	peer     []byte
	name     string
	launched bool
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
func (m *strikeMatchmaker) enter(s *Session, selection []byte, now time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	// Repeated Director selection must not extend an existing search deadline.
	if g, p := m.findLocked(s); g != nil && !p.launched && bytes.Equal(g.selection, selection) {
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
	var group *strikeSearchGroup
	for _, g := range m.groups {
		if len(g.members) < strikeFireteamSize && now.Before(g.deadline) && bytes.Equal(g.selection, selection) && !g.members[0].launched {
			group = g
			break
		}
	}
	if group == nil {
		group = &strikeSearchGroup{selection: append([]byte(nil), selection...), deadline: now.Add(strikeMatchmakingWait)}
		m.groups = append(m.groups, group)
	}
	group.members = append(group.members, &strikeSearch{session: s, account: account})
	hash, _, _ := directorActivityHash(selection)
	slog.Info("strike matchmaking queued", "session_id", s.id, "activity_hash", hash, "reserved_slots", len(group.members), "capacity", strikeFireteamSize, "deadline", group.deadline)
}
func (m *strikeMatchmaker) publish(s *Session, record []byte, name string) {
	if len(record) != 60 || name == "" {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, p := m.findLocked(s); p != nil {
		p.peer = append([]byte(nil), record...)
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
func (m *strikeMatchmaker) candidate(s *Session, now time.Time, allowPeers bool) ([]byte, string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	g, p := m.findLocked(s)
	if g == nil || p.launched {
		return nil, ""
	}
	host := g.members[0]
	// A failed peer negotiation must not keep retrying that peer indefinitely.
	// Retail includes self in the search result, which permits the solo launch.
	if !allowPeers || !now.Before(g.deadline) || host.session.closed.Load() {
		host = p
	}
	return append([]byte(nil), host.peer...), host.name
}

func directorActivityHash(raw []byte) (uint32, uint32, bool) {
	fs, err := wire.Parse(raw)
	if err != nil {
		return 0, 0, false
	}
	var hash, kind uint32
	for _, f := range fs {
		if f.Type != wire.TypeVarint || f.Value > 0xffffffff {
			return 0, 0, false
		}
		switch f.Number {
		case 1:
			hash = uint32(f.Value)
		case 2:
			kind = uint32(f.Value)
		}
	}
	return hash, kind, hash != 0 && kind != 0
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
		_, kind, ok := directorActivityHash(req.SelectionRaw)
		if ok && kind == 4110605575 {
			m.enter(s, req.SelectionRaw, time.Now())
		} else {
			m.remove(s)
		}
	case DirectorActivitySubtypePeerSetup:
		name := req.PeerName
		if s.server.RequireAuthentication {
			name = s.localOnlineName
		}
		m.publish(s, req.PeerRecord, name)
	case DirectorActivitySubtypePeerReservation:
		peer, name := m.candidate(s, time.Now(), s.server.ExperimentalStrikePeers)
		if len(peer) == 60 {
			return buildPeerDirectorStatus(req, peer, name, 300)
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
