package bap

import (
	"bytes"
	"context"
	"fmt"
)

// Retail June 9 frame508 C16 changes the final eight bytes of the peer
// identity; frame534 publishes that exact identity in membership slot2.
// Account and character identity remain bound to the admitted C03 request.
func (s *Session) updateTowerIdentity(ctx context.Context, a *towerInstance, identity []byte) error {
	if len(identity) != 40 {
		return fmt.Errorf("invalid Tower client identity length")
	}
	admitted, ok := s.admittedSelectedAccountIdentity()
	if !ok {
		return fmt.Errorf("tower identity update before admission")
	}
	live, err := ParseSelectedAccountJoinIdentity(identity)
	if err != nil {
		return err
	}
	// The connection nonce may rotate; account, character, and hardware
	// ownership stay bound to the admitted request.
	live.ConnectionIdentity = admitted.ConnectionIdentity
	if live != admitted {
		return fmt.Errorf("tower identity update does not match admitted player")
	}
	a.mu.Lock()
	slot, joined := a.streams[s]
	if !joined {
		slot = -1
		// A leave and final identity update can arrive together. Publish the
		// new nonce while its old reservation still belongs to this stream.
		if a.state.Counters[1] != nil {
			for i, g := range a.state.Slots {
				if *a.state.Counters[1]&(1<<i) != 0 && len(g.Identity) == 40 && bytes.Equal(g.Identity[:32], identity[:32]) {
					slot = i
					break
				}
			}
		}
		for _, occupied := range a.streams {
			if occupied == slot {
				slot = -1
				break
			}
		}
	}
	if slot < 0 || a.retired {
		a.mu.Unlock()
		return nil
	}
	old := a.state.Slots[slot].Identity
	if len(old) != 40 || !bytes.Equal(old[:32], identity[:32]) {
		a.mu.Unlock()
		return fmt.Errorf("tower identity reservation mismatch")
	}
	unchanged := bytes.Equal(old, identity)
	a.mu.Unlock()
	if unchanged {
		return nil
	}
	d := towerMembership{}
	d.Slots[slot].Identity = append([]byte(nil), identity...)
	return a.emitMembership(ctx, d)
}
