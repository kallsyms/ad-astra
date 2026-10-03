# September 29: bounded sensed-feedback publication correction

Guardian native trial B exposed dense C06-correlated full scene publications:
440 of the 442 full Breach roster rows through frame1806 immediately followed
C06; the other two followed C15 and C11. Those refreshes used reset=false,
so this is not evidence that every controller was restarted. The first observed
Dock group9 transition was active at3469, population0 at3577, clear at3579;
desired counts/generation/seed had not changed in the decoded authority prefix.
Neither darkness nor premature encounter clearing is yet causally attributed
to the refreshes. Trial B and teardown remain documented in
`progress_logs/2026-09-29-native-mission-matrix.md` and
`captures/rpcs3/analysis/20260929-native-guardian-b/proof.json`.

Old69fe05b Guardian C06 dispatch had explicit dropship/player/Ghost/object
responses and paced empty statuses, with no unconditional full-scene reply.
The generated replacement was publishing a full scene for any newer observed
sensor. This checkpoint removes that unconditional publication, preserving the
independent successful-write idle scheduler and explicit mission handlers.

## Bounded implementation

- Validated observations still update retained sensed state. Ordinary C06 does
  not itself demand a scene refresh.
- An owned ambient squad's observed positive-to-zero population transition
  publishes that controller's current authority only. Missing fields, initial
  zero, repeated zero and positive counts do not publish unchanged authority.
- A real destination startup transition retains the previous full snapshot.
  Startup companions and application-stage reconstruction are explicitly open
  below; the provisional lifetime-only startup output was withdrawn.
- Changed keys/startup demand defer behind owned mission publication. Keys are
  checked against the current bound scene, exact owner and registered resource
  scope before emission. Demand maps are copied across frozen/replacement
  boundaries. Actual generated records, not initial/scene request flags, decide
  which changed keys are already covered.
- Deferred snapshot ownership now lasts through its real whole-write receipt.
  New demands arriving while that batch is blocked remain separate and drain
  from the latest state afterward. Failed or canceled batches remain frozen;
  completion clears only that snapshot's demand. No lock is held while waiting.
- Startup and City full lifetime serializers use the already established shared
  full-authority reset policy. No lifetime scalar/default semantics changed.

The actual-C06 behavioral tests retain all76 records from the independent
native Breach fixture while emitting zero immediate rows; this is handler
behavior, not a complete timed retail window. Other tests cover startup
companions, unchanged readiness silence, actual squad feedback and emitted
zero demand, departed scene rejection, blocked writer/second C06 ordering,
failed writer, independent newer keys, map isolation and replacement baseline
receipt before pending feedback. The replacement test enters the shared
role-delivery boundary with an explicitly retained mission seed, as the role
binder supplies; it does not claim to test that binder. Initial replacement
fixture failure was the exact-seed guard doing its job, not a production defect.

## Independent startup comparison and remaining gap

July28 connection2, source SHA256
`0c2043242759c2a7b76ed61ed23ee0013dbfc7dcc67283743051068f61ec8f12`, is
`captures/ps3/traffic/20260728-122404/decrypted/decrypted_bap.jsonl`.
The opt-in audit reads preceding lifetime plus actual C06, generates output,
and only then reads the expected target. It deliberately does not restore an
entire public roster, every prior mission controller, dispatch or crypto state.

| Declared earlier lifetime | Actual C06 | Comparison target | Exact target record subset |
| --- | --- | --- | --- |
| 14001, Initial | 14019 | 14024, Ready | lifetime1/2 |
| 14024, Ready | 14076 | 14081, Playing | lifetime1/19 |

These are two complete341-bit lifetime matches, **not** full startup-window
parity. The retained full-snapshot path generates70 records in one row in each
case; retail has one row, then two rows respectively. Ready retail includes the
local player. Playing retail publishes lifetime plus the configured16 players
as authority-only reset records, followed by objective Phase2 and a sparse
scoreboard. Waypoint Phase3 comes at14121 after C15/global transitions. Current
startup jumps directly to Phase3 with waypoints. The exact stage trigger,
companions, prior roster/scoreboard, output grouping/context and clocks remain
a mandatory dedicated causal window. Do not infer that the full snapshot is a
final solution, or remove companions just to reduce its count.

## Exact checked source and evidence

1228-file `source-sparse-feedback-checkpoint-manifest.json` SHA256
`4e458565b2da12d6d8d1c24480e52fc3568ba055072d8c04d5175294d84bccb7`.
Source archive, checked manifest and five check logs are retained under
`a3950x:/home/nickgregory/d1-generated-acceptance-20260926`.
Compact hashes and scopes:
`captures/ps3/analysis/peer-parity-20260929/sparse-feedback-proof.json`.

- Full BAP passed17.803s; affected race passed14.428s.
- Staticcheckv0.8.1 passed for normal and offlineaudit BAP.
- Prior-state audit passed1.533s: preserved3/3 complete selected results windows,
  preserved2/2 passenger command records (passenger full windows remain0/2),
  and the bounded startup lifetime subset above. No captured cipher/TCP claim.
- Current BAP Go formatting and `git diff --check` passed.

No native relaunch belongs to this checkpoint. Next: statically diagnose the
first Guardian premature-clear boundary, family40 lighting state and0068 ship
resource/automatic City handoff; then the required historical native matrix.
Remaining converted companion/dependency, retained-scene, main resource/wire
and startup-stage windows are not dropped by this bounded correction.
