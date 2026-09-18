package bap

// June 16 connection 9/11: the Lunar Complex is private reference 64,
// carried by the primary activity stream. It does not open another host.
import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

type lunarTransition struct {
	mothyardsHandoff
	stage          int
	claimScheduled bool
	flags          *byte
}

// Private scenes share travel framing; only content reference and role bindings differ.
type privateTransitionSpec struct {
	Kind, Prefix                  string
	SourceRole, Index, SourceSlot int
	Hash                          uint32 // Entrance connection hash, not an intrinsic identity of Index.
	SkipLoaded                    bool   // Native admission goes directly from preload to state3.
}

func (s *Session) privateTransitionSpec() privateTransitionSpec {
	kind := ""
	if s.activity != nil {
		kind = s.activity.kind
	}
	switch kind {
	case "devils-lair":
		return privateTransitionSpec{Kind: kind, Prefix: "devils-refinery-", SourceRole: 2, Index: 152, SourceSlot: 20, Hash: 0x3b7ef6f6}
	case "dark-within":
		return privateTransitionSpec{Kind: kind, Prefix: "lunar-", SourceRole: 3, Index: 64, SourceSlot: 6, Hash: 0xf6b24ff4}
	case "warmind":
		return privateTransitionSpec{Kind: kind, Prefix: "warmind-terrestrial-", SourceRole: 4, Index: 72, SourceSlot: 11, Hash: 0xb60fcbec}
	case "restoration":
		return privateTransitionSpec{Kind: kind, Prefix: "restoration-dock-", SourceRole: 2, Index: 104, SourceSlot: 6, Hash: 0xd2fc7db9, SkipLoaded: true}
	}
	return privateTransitionSpec{}
}
func (p privateTransitionSpec) reference(r *worldReference) bool {
	return p.Kind != "" && r != nil && r.Ordinal == int32(p.Index) && r.Index == int32(p.Index) && r.Hash == p.Hash && r.Kind == 0
}
func (s *Session) privateSourceSlot() int {
	if r := s.lunarTransition.current; r != nil && r.Index >= 0 {
		return int(r.Index >> 3)
	}
	return s.privateTransitionSpec().SourceSlot
}

// The request generation changes when the player walks away and approaches
// again. Keep the native peer table, but acknowledge this live generation.
func rewritePrivateTransitionFlags(body []byte, flags *byte, spec privateTransitionSpec) []byte {
	if flags == nil {
		return body
	}
	r := newBubbleReader(body)
	// ReadUint accepts at most 64 bits. A single 67-bit skip poisoned the
	// reader and silently left the captured request generation unchanged.
	r.u(32)
	r.u(32)
	r.u(3)     // membership revision and single member prefix
	r.absent() // no identity in native preload
	if !r.bit() {
		return body
	}
	readWorldReference(r)
	requested := readWorldReference(r)
	if !spec.reference(requested) || !r.bit() || r.err != nil {
		return body
	}
	out := append([]byte(nil), body...)
	writeMSBUintBits(out, r.BitOffset(), 8, uint64(*flags))
	return out
}

func init() {
	for name, def := range map[string]selectedAccountBurstDef{
		"lunar-primary-preload": {conn: 9, frameOrder: 45900, context: 119, responseFrameOrder: 45901},
		"lunar-primary-loaded":  {conn: 9, frameOrder: 46137, context: 163, responseFrameOrder: 46143},
		"lunar-primary-ready":   {conn: 9, frameOrder: 46175, context: 168, responseFrameOrder: 46177},
		"lunar-source-preload":  {conn: 11, frameOrder: 45899, context: 206, responseFrameOrder: 45906},
		"lunar-source-loaded":   {conn: 11, frameOrder: 46138, context: 285, responseFrameOrder: 46141},
		"lunar-source-ready":    {conn: 11, frameOrder: 46174, context: 300, responseFrameOrder: 46183},
		"lunar-primary-scene":   {conn: 9, frameOrder: 46214, context: 175, responseFrameOrder: 46221},
		"lunar-source-scene":    {conn: 11, frameOrder: 46213, context: 313, responseFrameOrder: 46231},
	} {
		def.name, def.source = name, restorationFixtureSource
		selectedAccountFixtureDefs[name] = def
	}
}

func lunarReference(r *worldReference) bool {
	return r != nil && r.Ordinal == 64 && r.Index == 64 && r.Hash == 0xf6b24ff4 && r.Kind == 0
}

func (s *Session) lunarFixture(ctx context.Context, name string, scene bool) error {
	f, found, err := LoadSelectedAccountBurstFixture(name)
	if err != nil {
		return err
	}
	if !found {
		return fmt.Errorf("missing Lunar Complex phase %s", name)
	}
	// Both streams are already admitted. Rebase captured peer/setup fields
	// using their own original startup, not the boundary request's shape.
	var rows []SelectedAccountResponse
	if s.privateTransitionSpec().SourceRole == 4 {
		rows, err = s.rewriteShoreResponses(f.Responses)
	} else {
		rows, err = s.rewriteMothyardsPreparation("mothyards-lunar", f.Responses)
	}
	if err != nil {
		return err
	}
	rows = s.rewriteRestorationSharedState(rows)
	var out []SelectedAccountResponse
	for _, row := range rows {
		if row.RowKind == SAReplicateMembership {
			row.Body = rewritePrivateTransitionFlags(row.Body, s.lunarTransition.flags, s.privateTransitionSpec())
			row.Body = rewritePrivateTransitionMembers(row.Body, s.privateTransitionSpec(), s.lunarTransition)
		}
		if scene {
			if row.RowKind != SASensorAuthUpdate || len(row.Body) < 1000 {
				continue
			}
		} else if row.RowKind == SASensorAuthUpdate || row.RowKind == SAIncident {
			continue
		}
		if scene && name == "warmind-terrestrial-primary-scene" && s.server != nil && s.server.WarmindLocalInitialization != "" {
			var count int
			row.Body, count, err = generatedWarmindTerrestrialInitial(row.Body, s.server.WarmindLocalInitialization)
			if err != nil {
				return err
			}
			slog.Info("Warmind local initialization experiment", "mode", s.server.WarmindLocalInitialization, "local_sensors", count)
		}
		if scene && name == "restoration-dock-primary-scene" && s.server != nil && s.server.RestorationLocalInitialization != "" {
			var count int
			row.Body, count, err = generatedRestorationDockInitial(row.Body, s.server.RestorationLocalInitialization)
			if err != nil {
				return err
			}
			slog.Info("Restoration local initialization experiment", "mode", s.server.RestorationLocalInitialization, "local_sensors", count)
		}

		s.mu.Lock()
		b := s.restorationWire()
		if row.RowKind == SASensorAuthUpdate {
			preserveStoryActivationClock(b, row.Body)
			row = b.sensorResponse(s.serviceToken, row.Body)
		} else {
			row = b.response(s.serviceToken, row.RowKind, row.Body)
		}
		s.mu.Unlock()
		out = append(out, row)
	}
	if len(out) == 0 {
		return fmt.Errorf("empty Lunar Complex phase %s", name)
	}
	slog.Info("Lunar Complex phase", "session", s.id, "phase", name)
	return s.sendSelectedAccountResponsesAndWait(ctx, out)
}

// Called with the activity lock held. Ownership masks always come from the
// current client. Only the native membership/scene serializers are fixtures.
func (s *Session) handleLunarTransition(ctx context.Context, req SelectedAccountRequest) (bool, error) {
	spec := s.privateTransitionSpec()
	if spec.Kind == "" || (s.restorationSocket != 1 && s.restorationSocket != spec.SourceRole) {
		return false, nil
	}
	selector, data, ok := selectedAccountSchemaBody(req)
	if !ok || selector != 0 {
		return false, nil
	}
	h := &s.lunarTransition
	prefix := spec.Prefix + "primary-"
	if s.restorationSocket == s.privateTransitionSpec().SourceRole {
		prefix = spec.Prefix + "source-"
	}
	if req.Kind == SAClientAuthoritativeDataUpdate {
		d, valid := decodeWorldAuthority(data)
		if !valid {
			return false, nil
		}
		if d.Current != nil && !spec.reference(d.Current) {
			h.current = d.Current
		}
		if d.Requested != nil {
			if !h.crossed && !spec.reference(d.Current) && (h.requested == nil || h.requested.Index != d.Requested.Index || d.Flags != nil && h.flags != nil && *d.Flags != *h.flags) {
				h.stage = 0
			}
			h.requested = d.Requested
		}
		if d.Flags != nil {
			h.flags = d.Flags
		}
		if spec.reference(h.requested) && !spec.reference(d.Current) && !h.crossed {
			target := 1
			if d.State != nil && *d.State > 0 {
				target = min(int(*d.State), 3)
			}
			// A memory hop may replace the preloaded reference without an
			// intermediate state-1 packet. Still commit each admission stage.
			previousStage := h.stage
			for h.stage < target {
				if h.stage == 1 && spec.SkipLoaded {
					// Retail coalesces Dock loading into readiness, but RPCS3
					// can report state2 separately. Acknowledge that live state
					// without inventing a missing capture-backed loaded phase.
					if target == 2 {
						s.mu.Lock()
						b := s.restorationWire()
						row := b.response(s.serviceToken, SAReplicateMembership, b.worldMembership(worldAuthority{State: d.State}))
						s.mu.Unlock()
						if err := s.sendSelectedAccountResponsesAndWait(ctx, []SelectedAccountResponse{row}); err != nil {
							return true, err
						}
					}
					h.stage++
					continue
				}
				name := []string{"preload", "loaded", "ready"}[h.stage]
				if err := s.lunarFixture(ctx, prefix+name, false); err != nil {
					return true, err
				}
				h.stage++
			}
			// A reference-only update may precede the client's actual load
			// request. Acknowledge a repeated stage with its current state.
			if d.State != nil && target == previousStage {
				s.mu.Lock()
				b := s.restorationWire()
				row := b.response(s.serviceToken, SAReplicateMembership, b.worldMembership(worldAuthority{State: d.State}))
				s.mu.Unlock()
				if err := s.sendSelectedAccountResponsesAndWait(ctx, []SelectedAccountResponse{row}); err != nil {
					return true, err
				}
			}
			return true, nil
		}
		if spec.reference(d.Current) && h.stage > 0 && h.abdicated && !h.crossed {
			h.crossed = true
			h.destination = d
			h.destination.State = nil
			return true, s.lunarDestination(ctx)
		}
		return false, nil
	}
	if h.stage == 0 {
		return false, nil
	}
	switch req.Kind {
	case 0x20, 0x19:
		expected := entityMaskBytes + 1
		if req.Kind == 0x19 {
			expected++
		}
		if len(data) != expected || h.crossed || !spec.reference(h.requested) {
			return false, nil
		}
		for i := range h.release {
			h.release[i] |= data[i+1]
		}
		h.abdicated = true
		if s.restorationSocket == s.privateTransitionSpec().SourceRole && !h.claimScheduled {
			h.claimScheduled = true
			time.AfterFunc(100*time.Millisecond, func() {
				s.activity.mu.Lock()
				defer s.activity.mu.Unlock()
				if ctx.Err() != nil || s.closed.Load() || s.activity.retired {
					return
				}
				if err := s.lunarClaim(ctx); err != nil {
					slog.Warn("Lunar Complex claim", "error", err)
				}
			})
		}
		return true, nil
	case 0x1a:
		if s.restorationSocket != s.privateTransitionSpec().SourceRole || !h.claimed || h.purged || len(data) != entityMaskBytes+1 {
			return false, nil
		}
		r := newBubbleReader(data)
		kind := r.u(3)
		var w SchemaBitWriter
		s.mu.Lock()
		b := s.restorationWire()
		epoch := b.epoch + 1
		s.mu.Unlock()
		w.WriteUint(kind, 3)
		w.WriteUint(uint64(epoch), 8)
		for i := 0; i < entityMaskBytes; i++ {
			w.WriteUint(r.u(8), 8)
		}
		if !r.padding() {
			return false, nil
		}
		s.mu.Lock()
		b.epoch = epoch
		row := b.response(req.ServiceToken, 0x18, w.Bytes())
		s.mu.Unlock()
		if err := s.sendSelectedAccountResponsesAndWait(ctx, []SelectedAccountResponse{row}); err != nil {
			return true, err
		}
		h.purged = true
		if h.crossed {
			return true, s.lunarDestination(ctx)
		}
		return true, nil
	}
	return false, nil
}

func (s *Session) lunarClaim(ctx context.Context) error {
	h := &s.lunarTransition
	if h.claimed || !h.abdicated {
		return nil
	}
	s.mu.Lock()
	b := s.restorationWire()
	out := []SelectedAccountResponse{b.sensorMapResponse(s.serviceToken, s.privateSourceSlot(), false)}
	if h.current != nil {
		ref := *h.current
		ref.Ordinal = -1
		ref.Peer = nil
		out = append(out, b.response(s.serviceToken, SAReplicateMembership, b.worldMembership(worldAuthority{Current: &ref})))
	}
	b.epoch++
	body := append([]byte{b.epoch}, h.release[:]...)
	body = append(body, 0xa0)
	out = append(out, b.response(s.serviceToken, 0x17, body))
	s.mu.Unlock()
	h.claimed = true
	return s.sendSelectedAccountResponsesAndWait(ctx, out)
}

func (s *Session) lunarDestination(ctx context.Context) error {
	h := &s.lunarTransition
	if s.restorationSocket == s.privateTransitionSpec().SourceRole && !h.purged {
		return nil
	}
	s.mu.Lock()
	b := s.restorationWire()
	out := []SelectedAccountResponse{b.sensorMapResponse(s.serviceToken, s.privateSourceSlot(), true), b.response(s.serviceToken, SAReplicateMembership, b.worldMembership(h.destination))}
	s.mu.Unlock()
	if err := s.sendSelectedAccountResponsesAndWait(ctx, out); err != nil {
		return err
	}
	name := s.privateTransitionSpec().Prefix + "primary-scene"
	if s.restorationSocket == s.privateTransitionSpec().SourceRole {
		name = s.privateTransitionSpec().Prefix + "source-scene"
	}
	if err := s.lunarFixture(ctx, name, true); err != nil {
		return err
	}
	// A scene bootstrap must not replace this launch's accumulated counters.
	return s.activity.projectMissionStats(ctx)
}
