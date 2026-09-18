# Bounded Shore to Mothyards reverse-admission design

Read-only design after the C15 construction finding. No runtime changes or
live controls. This is a proposed next implementation boundary, not a proved
reverse crossing protocol.

J's old Mothyards stream (connection3/role3) explicitly sends C0e at frame2346,
timestamp1789710766.3691306. It has no subsequent client frames in the saved
trace. Primary1 and Shore4 clear their Requested reference at2347/2348,
1789710766.604. Reverse target48/hash86308fe4 arrives on Shore4 at3115,
1789711065.365, and primary1 at3117,1789711065.495: almost299 seconds after
that leave. A socket-level EOF was not recovered, but the application leave
alone rules out treating the old client as an active retained host session.
No new host stream appears before J's Orbit return. Connection2/Steppes had
already sent its own C0e at1434,1789710516.455. Preserve the public world's
state separately from whether this client's transport remains joined.

Concrete implementation boundaries in current code:

- `mothyardsPhase` and `mothyardsContinuation` only recognize48/a9276ae3,
  source role2, and initial preparation prerequisites. The reverse leg is
  primary1 plus source Shore4 with target48/86308fe4. Model destination and
  connection hash separately, scoped to the allowed named edge.
- `shorePhase` and `handleShoreHandoff` implement first48→88 only; their
  sent/crossed/claimed flags never start a new generation. Use a transition
  instance keyed by the owned source, destination, connection symbol and
  observed generation. Keep a pending target independent from a later
  Current/Requested swap, so packet order cannot overwrite it before release.
- `attachStoryInstance` has four non-reusable socket bindings and explicitly
  rejects additional/resume admission. Reverse support needs an explicitly
  prepared destination-host admission, matched to the owned account/mission
  and fresh peer identity, before replacing an old role3 transport. Do not
  choose a vacant/closed socket merely by arrival order. The existing guest
  reservation matcher in `strike_world.go` is a precedent for explicit
  binding, not a ready-made solo reverse implementation.
- Reuse mask union, epoch advancement, claim and purge serializers from the
  existing handoff code. Read source masks from the actual source4 C20/C19,
  preserving normal source claim/purge ordering. Role constants2/3 in the
  first-entry handlers must become scoped source/destination bindings.
- Do not use old setup tokens or initial native sensor snapshots as revisit's
  current state. Rebase fresh joins with live peer/setup identity, preserve
  world epochs and owner generations, and republish retained scene state
  from that owned world's lifetime. Current `mothyardsScene`/`shoreScene`
  are capture-backed first-entry serializers and do not establish this.

A bounded first step is one explicit reverse edge88→48 via86308fe4 with
fresh-host readmission, retaining the existing forward behavior. Meaningful
checks must cover old role3 leave, fresh matching host admission, rejected
unrelated host, new generation after an earlier crossing, both C15/C20 orders,
late stale reports, live mask/epoch preservation, and retained local state.
The exact reverse preparation/peer messages remain to be observed; the native
builder evidence does not justify echoing a request as a generic success ACK.

Related static evidence:
`progress_logs/mission-input-20260917-evidence/world-reference-construction.json`.
Parent owns the wider22-capture search and outgoing J membership chronology;
this note does not repeat those searches or infer absence beyond parsed data.
