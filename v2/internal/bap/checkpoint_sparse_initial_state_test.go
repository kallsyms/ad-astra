package bap

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type sparseCheckpointPacket struct {
	Frame      int
	Kind       SelectedAccountKind
	BodyHex    string `json:"body_hex"`
	BodySHA256 string `json:"body_sha256"`
}

func sparseCheckpointPackets(t *testing.T) []sparseCheckpointPacket {
	t.Helper()
	data, err := os.ReadFile("../../../testdata/research/rpcs3/analysis/20261010-saber-mine-sparse-reset/native-reset.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct{ Requests []sparseCheckpointPacket }
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Requests) != 3 {
		t.Fatal("missing native reset requests")
	}
	return fixture.Requests
}

func (packet sparseCheckpointPacket) body(t *testing.T) []byte {
	t.Helper()
	body, err := hex.DecodeString(packet.BodyHex)
	if err != nil {
		t.Fatal(err)
	}

	return body
}

func sparseCheckpointAuthority(t *testing.T) worldAuthority {
	t.Helper()
	packet := sparseCheckpointPackets(t)[2]
	if packet.Frame != 543 || packet.Kind != SAClientAuthoritativeDataUpdate {
		t.Fatal("wrong native C15")
	}
	d, ok := decodeWorldAuthority(packet.body(t))
	if !ok {
		t.Fatal("native authority did not decode")
	}
	return d
}

func sparseCheckpointContext(t *testing.T) (sceneCheckpoint, checkpointLive) {
	t.Helper()
	d := sparseCheckpointAuthority(t)
	_, live := checkpointTestContext(t)
	live.Membership.Members[2].Index = 128
	live.WaitForPlayer = true
	c, err := armSceneCheckpoint(checkpointScenePolicy{Index: 128}, "strike.checkpoint.retry", "bunker", 3, 0, *d.Requested, "native-mine-death")
	if err != nil {
		t.Fatal(err)
	}
	p, err := c.begin(live, checkpointTestScene)
	if err != nil {
		t.Fatal(err)
	}
	applyCheckpointPlan(&live, p)
	return p.Next, live
}

func TestCheckpointNativeSparseInitialStateDeliveryRetry(t *testing.T) {
	t.Parallel()
	packets := sparseCheckpointPackets(t)
	d := sparseCheckpointAuthority(t)
	if d.Current != nil || d.State != nil || d.Flags == nil || *d.Flags != 3 || d.Requested == nil || d.Requested.Index != 128 || d.Requested.Ordinal != 128 || d.Requested.Hash != 0x811c9dc5 {
		t.Fatal("native sparse field presence changed")
	}
	extra, unknown, tick, err := decodeCheckpointExtraFields(d.ResetState)
	if err != nil || extra != 2 || unknown != 1 || tick != 0x800005be {
		t.Fatal("native Extra", extra, unknown, tick, err)
	}
	goal, err := decodeCheckpointTransition(d.SliceTransitionState, *d.Requested)
	if err != nil || goal.Phase != 2 || goal.Reference.Unknown00 != 1 || uint32(goal.StartTick)^0x80000000 != tick {
		t.Fatal("native Goal", goal, err)
	}

	checkpoint, activity, session, ctx := checkpointWipeSession(t)
	runtime, err := game.OpenDefinition(ctx, "sparse-mine-reset", "owner", game.Definition{Activity: "fallen-saber", Source: `(function(ctx) {
		ctx.on("seed", function() { ctx.state.scene="bunker"; ctx.state.sceneEpoch=3; ctx.state.phase="bunker_defense"; ctx.state.interrupted=true; });
	})`}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.Dispatch(ctx, game.Event{ID: "seed", Type: "seed"}); err != nil {
		t.Fatal(err)
	}
	activity.kind, activity.game = "fallen-saber", runtime
	definition, err := missionCheckpointDefinition("fallen-saber", "bunker", "bunker_defense")
	if err != nil {
		t.Fatal(err)
	}
	state, live := sparseCheckpointContext(t)
	checkpoint.definition, checkpoint.state = definition, &state
	checkpoint.verifySolo = func() bool { return true }
	checkpoint.countdownPublished, checkpoint.sourceOwner = true, 123
	core := session.selectedCore
	core.Catalog, core.Admission = "fallen-saber", &definition.Admission
	wire := session.restorationWire()
	wire.members, wire.sensorEpoch = live.Membership.Members, state.epoch
	wire.current = &d.Requested.bubbleReference
	wire.sensorOwners[16] = bubbleSensorOwner{owner: 123, enabled: true, generation: 1}
	request := func(packet sparseCheckpointPacket) (bool, error) {
		return session.handleGeneratedCheckpointControl(ctx, NewSelectedAccountRequest(session.serviceToken, packet.Kind, packet.body(t), 0))
	}
	for _, packet := range packets[:2] {
		if handled, err := request(packet); err != nil || !handled {
			t.Fatal("native release", packet.Frame, handled, err)
		}
	}
	if !checkpoint.state.released || !checkpoint.state.purged || checkpoint.state.step != 1 {
		t.Fatal("owned release did not stay pending")
	}
	before := *checkpoint.state
	conn := session.conn.(*storyPartialWriteConn)
	conn.fail = true
	done := make(chan error, 1)
	go func() { _, err := request(packets[2]); done <- err }()
	failed := nextStoryBatch(t, ctx, session)
	if err := finishStoryBatch(session, failed); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := waitStartupDelivery(t, ctx, done); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if checkpoint.pending == nil || !reflect.DeepEqual(*checkpoint.state, before) {
		t.Fatal("failed withdrawal committed sparse start")
	}
	for _, action := range checkpoint.pending.plan.Actions {
		if action.Kind == "acquire" || action.Kind == "retry" || action.Kind == "scene" {
			t.Fatal("sparse start bypassed publication fence", action.Kind)
		}
	}
	conn.fail = false
	go func() { _, err := request(packets[2]); done <- err }()
	retry := nextStoryBatch(t, ctx, session)
	if !reflect.DeepEqual(failed.messages, retry.messages) {
		t.Fatal("retry changed frozen withdrawal bytes")
	}
	if err := finishStoryBatch(session, retry); err != nil {
		t.Fatal(err)
	}
	if err := waitStartupDelivery(t, ctx, done); err != nil {
		t.Fatal(err)
	}
	if checkpoint.pending != nil || checkpoint.state.step != 2 || wire.sensorOwners[16].enabled {
		t.Fatal("delivered sparse start did not withdraw exactly once")
	}
	if handled, err := request(packets[2]); err != nil || !handled || len(session.outbound) != 0 {
		t.Fatal("duplicate sparse start reissued output", handled, err)
	}
}

func TestCheckpointSparseInitialStateBoundaries(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"no-release", "no-purge", "no-request", "no-flags", "explicit-state", "positive-current", "foreign-current", "foreign-request", "scene-epoch", "sensor-epoch", "future-extra", "future-goal"} {
		t.Run(name, func(t *testing.T) {
			c, live := sparseCheckpointContext(t)
			d := sparseCheckpointAuthority(t)
			report := checkpointReport{Authority: &d, Released: true, Purged: true}
			switch name {
			case "no-release":
				report.Released = false
			case "no-purge":
				report.Purged = false
			case "no-request":
				d.Requested = nil
			case "no-flags":
				d.Flags = nil
			case "explicit-state":
				value := int8(5)
				d.State = &value
			case "positive-current":
				value := c.current
				d.Current = &value
			case "foreign-current":
				value := c.current
				value.Hash++
				d.Current = &value
			case "foreign-request":
				d.Requested.Hash++
			case "scene-epoch":
				live.SceneEpoch++
			case "sensor-epoch":
				live.SensorEpoch++
			case "future-extra":
				d.ResetState = checkpointExtraFields(3, 1, 0x800005be)
			case "future-goal":
				d.SliceTransitionState = checkpointGoalFields(3, c.current, 1, 0x800005be)
			}
			before := c
			p, err := c.advance(live, report, checkpointTestScene)
			if err == nil || len(p.Actions) != 0 || !reflect.DeepEqual(c, before) {
				t.Fatal("unproven sparse start admitted", err)
			}
		})
	}
}

func TestCheckpointSparseStartStillRequiresCompleteAcquireTuple(t *testing.T) {
	t.Parallel()
	for _, order := range [][]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}} {
		c, live := sparseCheckpointContext(t)
		d := sparseCheckpointAuthority(t)
		p, err := c.advance(live, checkpointReport{Authority: &d, Released: true, Purged: true}, checkpointTestScene)
		if err != nil {
			t.Fatal(err)
		}
		applyCheckpointPlan(&live, p)
		c = p.Next
		empty := worldReference{bubbleReference: bubbleReference{Ordinal: -1, Index: -1, Hash: EmptyDefinitionHash}}
		state := int8(2)
		fields := []worldAuthority{{SliceTransitionState: checkpointGoalFields(3, c.current, 1, c.sliceTransitionStartTickWire)}, {State: &state}, {Current: &empty}}
		for i, index := range order {
			p, err = c.advance(live, checkpointReport{Authority: &fields[index]}, checkpointTestScene)
			if err != nil {
				t.Fatal(err)
			}
			if i < 2 {
				if p.Next.step != 2 {
					t.Fatal("partial tuple advanced", order, index)
				}
				for _, action := range p.Actions {
					// An ordinary sparse field can receive a membership echo;
					// it must not publish acquisition, scene or gameplay retry.
					if action.Kind != "membership" {
						t.Fatal("partial tuple published", order, index, action.Kind)
					}
				}
			}
			applyCheckpointPlan(&live, p)
			c = p.Next
		}
		if c.step != 3 || len(p.Actions) != 2 || p.Actions[0].Kind != "acquire" {
			t.Fatal("complete tuple did not acquire", order, c.step)
		}
		changed := worldAuthority{ResetState: checkpointExtraFields(2, 1, c.resetStartTickWire+1)}
		if p, err := c.advance(live, checkpointReport{Authority: &changed}, checkpointTestScene); err == nil || len(p.Actions) != 0 {
			t.Fatal("changed operation accepted")
		}
		generation := byte(4)
		changed = worldAuthority{Flags: &generation}
		p, err = c.advance(live, checkpointReport{Authority: &changed}, checkpointTestScene)
		if err != nil || len(p.Actions) != 1 || p.Actions[0].Kind != "membership" || p.Next.step != 3 || p.Next.playerReadyAck ||
			p.Actions[0].Membership.Members[2].Ready || p.Actions[0].Membership.Members[2].GroupStates[live.Group] != generation {
			t.Fatal("acquired request version failed isolated membership update", err)
		}
		// A native request restart advances a nonzero version; it does not
		// authorize a new acquisition, scene or retry. Zero is never issued.
		changed.Flags = resourcePointer(byte(0))
		if p, err := c.advance(live, checkpointReport{Authority: &changed}, checkpointTestScene); err == nil || len(p.Actions) != 0 {
			t.Fatal("zero request generation accepted")
		}
	}
}

func TestCheckpointNestInitialRequestBeforeSourceRelease(t *testing.T) {
	// Normal Orbis Nest, activity connection 001 frame 5864. This first C15
	// followed the second fall by four seconds. No C20 had arrived yet.
	body, err := hex.DecodeString("a98329b4a4c700000180a45176190001d84160260ca6d2931c00076100")
	if err != nil {
		t.Fatal(err)
	}
	report, ok := decodeWorldAuthority(body)
	if !ok || report.Requested == nil || report.Requested.Index != 192 || report.Requested.Hash != 0x94da5263 {
		t.Fatal("could not decode native Nest reload request")
	}
	_, live := checkpointTestContext(t)
	live.Membership.Members[2].Index = 192
	armed, err := armSceneCheckpoint(checkpointScenePolicy{Index: 192}, "roi.checkpoint.reloaded",
		"nest-boss", live.SceneEpoch, live.SensorEpoch, *report.Requested, "nest-fall")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := armed.begin(live, checkpointTestScene)
	if err != nil {
		t.Fatal(err)
	}
	applyCheckpointPlan(&live, plan)
	for range 2 {
		plan, err = plan.Next.advance(live, checkpointReport{Authority: &report}, checkpointTestScene)
		if err != nil || len(plan.Actions) != 0 || plan.Next.step != 1 {
			t.Fatalf("early request should wait for release: step=%d actions=%d err=%v", plan.Next.step, len(plan.Actions), err)
		}
	}
	plan, err = plan.Next.advance(live, checkpointReport{Released: true, Purged: true}, checkpointTestScene)
	if err != nil || plan.Next.step != 2 || len(plan.Actions) == 0 || plan.Actions[0].Kind != "withdraw" {
		t.Fatalf("actual later release did not advance the retained request: step=%d err=%v", plan.Next.step, err)
	}
}
