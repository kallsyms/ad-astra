package bap

import (
	"context"
	"encoding/hex"
	"fmt"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestDevilsCheckpointSessionNativeFlowAndDeliveryRetry(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	g, err := game.OpenDefinition(ctx, "checkpoint", "owner", game.Definition{Activity: "devils-lair", Source: `(function(ctx){ctx.on("seed",function(){ctx.state.scene="blast";ctx.state.sceneEpoch=3;ctx.state.phase="walker";ctx.state.interrupted=true;ctx.state.retries=0;});ctx.on("strike.checkpoint.retry",function(e){ctx.state.sceneEpoch=e.epoch;ctx.state.interrupted=false;ctx.state.retries++;});})`}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = g.Dispatch(ctx, game.Event{ID: "seed", Type: "seed"}); err != nil {
		t.Fatal(err)
	}
	a := &activityInstance{kind: "devils-lair", game: g}
	s := &Session{server: &Server{}, activity: a, restorationSocket: 1, outbound: make(chan outboundBatch, 4)}
	a.sockets[0] = s
	_, live := checkpointTestContext(t)
	wire := s.restorationWire()
	wire.members = live.Membership.Members
	wire.revision = 50
	wire.current = &bubbleReference{Ordinal: 16, Index: 16, Hash: 0xf70c9918}
	wire.sensorOwner = 12345
	wire.sensorOwners[2] = bubbleSensorOwner{owner: 12345, enabled: true, generation: 1}
	wire.sensorSequence = 14842
	wire.epoch = 2
	var fail atomic.Bool
	var mu sync.Mutex
	var batches [][]outboundMessage
	go func() {
		for {
			select {
			case b := <-s.outbound:
				mu.Lock()
				batches = append(batches, append([]outboundMessage(nil), b.messages...))
				mu.Unlock()
				var e error
				if fail.Swap(false) {
					e = fmt.Errorf("injected write failure")
				}
				if b.done != nil {
					b.done <- e
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	solo := true
	var c devilsCheckpointSession
	a.mu.Lock()
	defer a.mu.Unlock()
	defer c.cancel()
	if err = c.arm(ctx, a, s, "death/one", func() bool { return false }, checkpointTestScene); err == nil {
		t.Fatal("party death admitted")
	}
	if err = c.arm(ctx, a, s, "death/one", func() bool { return solo }, checkpointTestScene); err != nil {
		t.Fatal(err)
	}
	firstTimer := c.timer
	if err = c.arm(ctx, a, s, "death/one", func() bool { return solo }, checkpointTestScene); err != nil || c.timer != firstTimer {
		t.Fatal("duplicate death rescheduled")
	}
	c.timer.Stop()
	c.timer = nil // Run the countdown callback explicitly without a real four-second wait.
	solo = false
	if err = c.beginNow(ctx, a, s); err == nil || c.pending != nil || c.state.step != 0 {
		t.Fatal("lost solo proof began reload")
	}
	solo = true
	fail.Store(true)
	if err = c.beginNow(ctx, a, s); err == nil || c.pending == nil || c.state.step != 0 {
		t.Fatal("failed delivery advanced state")
	}
	if err = c.beginNow(ctx, a, s); err != nil || c.pending != nil || c.state.step != 1 {
		t.Fatal("delivery retry failed", err)
	}
	mu.Lock()
	same := reflect.DeepEqual(batches[1], batches[2])
	mu.Unlock()
	if !same {
		t.Fatal("failed prefix rebuilt with new contexts/clocks")
	}
	request := func(kind SelectedAccountKind, raw []byte) {
		t.Helper()
		envelope := append(make([]byte, 4), raw...)
		var trailer [4]byte
		copy(trailer[:], envelope[len(envelope)-4:])
		req := NewSelectedAccountRequest(s.serviceToken, kind, envelope[:len(envelope)-4], trailer)
		handled, e := c.handle(ctx, a, s, req)
		if e != nil || !handled {
			t.Fatalf("kind%x handled%v: %v", kind, handled, e)
		}
	}
	x := checkpointFixture(t)
	for _, r := range x.Authority {
		raw, _ := hex.DecodeString(r.Hex)
		request(SAClientAuthoritativeDataUpdate, raw)
		d, _ := decodeWorldAuthority(raw)
		if r.Frame == 9818 && len(d.GoalState) > 0 {
			for _, v := range x.Release {
				if v.Kind == 0x18 {
					continue
				}
				body := make([]byte, entityMaskBytes+1)
				body[0] = v.Source
				for i, b := range v.Nonzero {
					body[i+1] = b
				}
				if v.Tail != nil {
					body = append(body, *v.Tail)
				}
				request(v.Kind, body)
			}
		}
	}
	if c.state.step != 7 {
		t.Fatal(c.state.step)
	}
	state := g.Snapshot().State
	if state["retries"] != float64(1) || state["sceneEpoch"] != float64(4) {
		t.Fatal(state)
	}
	s.mu.Lock()
	generation, owner, epoch := wire.sensorOwners[2].generation, wire.sensorOwners[2].owner, wire.sensorEpoch
	s.mu.Unlock()
	if generation != 2 || owner != 12345 || epoch != 1 {
		t.Fatalf("generation%d owner%d epoch%d", generation, owner, epoch)
	}
	solo = false
	if handled, err := c.handle(ctx, a, s, SelectedAccountRequest{}); err != nil || handled || c.state != nil {
		t.Fatal("lost solo proof continued checkpoint", err)
	}
}

func TestDevilsCheckpointSessionCancellationAndScope(t *testing.T) {
	c, live := checkpointTestContext(t)
	for _, scene := range []string{"refinery", "lair", ""} {
		if _, err := armDevilsLairCheckpoint(scene, 3, 0, c.current, "death"); err == nil {
			t.Fatal("uncaptured scene admitted")
		}
	}
	for _, v := range []struct {
		epoch  uint64
		sensor byte
	}{{0, 0}, {1 << 53, 0}, {3, 255}} {
		if _, err := armDevilsLairCheckpoint("blast", v.epoch, v.sensor, c.current, "death"); err == nil {
			t.Fatal("invalid/wrapped lifetime admitted")
		}
	}
	future := worldAuthority{ExtraState: devilsCheckpointExtra(3, 99)}
	p, err := c.begin(live, checkpointTestScene)
	if err != nil {
		t.Fatal(err)
	}
	applyCheckpointPlan(&live, p)
	if _, err = p.Next.advance(live, devilsCheckpointReport{Authority: &future}, checkpointTestScene); err == nil {
		t.Fatal("future ready admitted")
	}
	for _, family := range []int{12, 15, 17} {
		body, _ := buildMissionRecordBody(StorySensorKey{0x4786c0e0, family, 5}, []byte{0xc0}, 2)
		if _, err = checkpointOwnedScene(body); err == nil {
			t.Fatal("foreign player state admitted")
		}
	}
	loading := devilsCheckpointSession{state: &p.Next}
	if consumed, err := loading.respawn(context.Background(), nil, nil); err != nil || !consumed {
		t.Fatal("same-epoch respawn bypassed reload readiness", err)
	}
	loading.cancel()
	if consumed, err := loading.respawn(context.Background(), nil, nil); err != nil || consumed {
		t.Fatal("ordinary respawn consumed without checkpoint", err)
	}
	controller := devilsCheckpointSession{state: &c, timer: time.NewTimer(time.Hour)}
	serial := controller.serial
	controller.cancel()
	if controller.state != nil || controller.timer != nil || controller.serial == serial {
		t.Fatal("cancel retained timer/state")
	}
}
