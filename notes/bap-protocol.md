# BAP Protocol Notes

These notes consolidate the stable BAP findings from the chronological progress
log. Addresses are Ghidra virtual addresses from the PS3 `EBOOT.elf`.

## Current Model

The missing account/profile/character data is not delivered by the early HTTPS
SignOn response, bdAuth, `/m`, Demonware 210 type-4 lobby ready, or Demonware
210 type-2 outer lobby pushes.

The likely path is:

```text
BAP socket/server message
  -> decoded BAP header/payload
  -> 0x0051bdf4 network push handler
  -> 0x00824d18 queues simulation event type 0x12
  -> 0x00824f60 applies event
  -> BAP state/parser handlers
  -> raw message queue
  -> 0x00262a80 registered raw-message dispatcher
```

The later boot stages need raw registered messages `0x1d` and `0x1e`, plus
selected character/activity data, before the character-list path can become
valid. A direct app-wrapper probe that sent BAP `0x11` pushes for app ids
`0x1d` and `0x1e` did not reach the `0x003050dc` activity-state marker, so the
current raw-message hypothesis still needs the app-wrapper/raw-dispatch boundary
mapped before adding more payload guesses.

Current BAP readiness/push boundary:

- `FUN_00414540(0)` returns state `3` during the live stage-0x0f readiness
  loop; BAP readiness itself is good.
- A single counted direct `0x1b` profile push reaches `0x00305510`, copies
  `parsed+1` into `account_mgr+0x640`, calls `0x00313c70`, and returns through
  the `0x1b` handler without terminal cleanup.
- Leaving the client's encrypted `0x0a` request unanswered closes BAP/lobby
  about ten seconds later without hitting the stage-18 cleanup selector.
- The status-c8 generated id `0x0b`
  `id0b-statusc8-token1f7-msg0-handle1-term` response is not a clean baseline.
  A focused trace of `0x0028d4c0` shows it sets the first BAP parser error with
  `r4=2`, `lr=0x0041bf64`, and `r28=0xc8`. The table dump carries the status
  prefix `0x000000c8` plus token `0x80801941`, so the error source is the
  generated status envelope, not the bootstrap push sequence.
- Adding a type-5/key-0 `0x7b` parent snapshot and switching to the counted
  profile bootstrap both leave the same first-error setter hit in place. Do not
  chase raw `0x2b`/`0x7b` bootstrap variants for this setter until the
  generated `0x0b` response path is correct.
- A raw no-status `id0b-token1f7-msg0-handle1-term` generated `0x0b` response
  avoids the first-error setter and reaches the wire parser as message `0x0b`,
  but it leaves the top-level response status slot occupied by `0x01f7` and
  stays cold at decoded dispatch (`0x007c3bac`, `0x00419d90`, `0x004181cc`,
  and `0x00824750` all zero in the filtered run).
- The current status0 decoded-ingress diagnostic is
  `id0b-status0-token1f7-msg0-handle1-term`: top-level BAP response status
  `0x0000`, followed by the padded direction-1 `0x01f7` body. It avoids the
  first-error setter and, when sent after `0xfb` but before the bootstrap push
  burst, reaches wire-final `0x0b`, decoded dispatch, the BAP generic dispatch
  entry, the BAP response parser entry, and a simulation-event direct inbound
  entry without wire failure counters:
  `004181cc=1`, `00419d90=1`, `007c3bac=1`, `00824750=1`,
  `007c39e8=0`, `007c3a0c=0`.
- Ordering is now part of the baseline. Sending status0 before the `0xfb`
  keepalive status does not parse cleanly; sending status0 after a push burst
  can miss the `0x0b` parser window or reset during close. The harness default
  is therefore `after-status`: send `0xfb`, then generated `0x0b`, then the
  bootstrap pushes.
- 2026-05-17 correction: status0 should not be treated as a clean
  generated-promotion baseline. A no-push watchpoint on the active BAP
  `entry+0x10f0` caught the final public-readiness `3 -> 5` transition as raw
  state `7 -> 8` at `0x007c60c8`, inside vmethod `0x007c6094`. That vmethod
  stores error `0x1f` at `entry+0x17dc` and transitions the entry to state `8`.
  The caller path is `0x00418eac -> 0x00418ef0`: the prior vslot `+0x28` call
  on object `0x0190ad84` returns `0`, then the error vmethod is invoked with
  `r3=entry`, `r4=1`, `r5=0`, `r6=2`. Static table dumps resolve that vslot to
  OPD `0x0172cbf0 -> 0x0007de30`, an empty stub returning `0`. A full current
  status0 run sends the generated `0x0b` and push burst, but
  `00bb8a40/00295794` promotion probes stay zero.
- The current statusC8 comparison still reaches
  `0x00bb8a40 -> 0x00295794` and avoids the nonzero inner-message-status branch
  (`0x00295804=0`). It continues through candidate/update/source-ready points
  and takes `0x002958d8=1`, now understood as an identity compare/update gate,
  not a confirmed mismatch exit. Keep statusC8 as the promotion-path
  discriminator, not as evidence of a clean bootflow.
- The corrected statusC8 promotion snapshot at `0x002957e0` shows the decoded
  message object consumed by the helper:
  `00000000 80000000 00000001 00000000 ... 00000000 ffffffff ...`. This is a
  success/status-zero message with field1/handle effectively `1`, message
  selector `0`, and optional/time fields zero/default. Populating the known
  optional scalar-looking fields of nested schema `0x80801941` does not change
  route-slot behavior.
- Current task13 tracing shows the statusC8 envelope also creates a concrete
  stage-19 async/result error. The decimal stage-19 object advances local
  `state+0x30` to `7`, sets `state+0x34` to `2`, then hits
  `0x0032d020` once. At that branch `0x0028d4b4(r29)` reads byte `+1` from the
  result object as `2`; `0x00325a30(2)` maps it to reason `0xa2`, and
  `FUN_00320bd0(0x18, 0xa2)` commits the task-18 handoff. Copying the live
  request identity fields into `id0b-statusc8-token1f7-request-id-term` keeps
  the same branch.
- No-status and zero-status generated wrappers split cleanly from that statusC8
  error. `id0b-token1f7-msg0-handle1-term` and
  `id0b-status0-token1f7-request-id-term` both reach the same stage-19
  `state+0x34 == 2` area but keep `0x0032d020` cold; they still close BAP/lobby
  shortly after generated `0x0b`, including with `--bap-push-mode off`. Treat
  them as diagnostics for the missing generated dispatch semantics, not as
  fixed bootflow baselines.
- A paired `generated-response-routing` trace makes the discriminator split
  exact. `id0b-statusc8-token1f7-msg0-handle1-term` with pushes disabled hits
  parser entry/return, queue apply, queue insert, type-`0x11` replay router,
  generated completion, field-2 dispatch, promotion callback, investment helper,
  first-error setter, and task13 async-status transition:
  `004181cc=1`, `00418270=1`, `004182b4=1`, `00417740=1`,
  `00419dcc=1`, `004182c8=1`, `0051b9d8=1`, `00bb8a40=1`,
  `00295794=1`, `0028d4c0=1`, `0032d020=1`. The zero-status/request-id
  comparison reaches only the row retire/identity-copy side and keeps replay,
  promotion, and async error cold:
  `004181cc=1`, `00418270=1`, `004182b4=1`, `00417740=1`,
  `0051b97c=1`, `00bb89a8=1`, but `00419dcc=0`, `004182c8=0`,
  `0051b9d8=0`, `00bb8a40=0`, `0028d4c0=0`, `0032d020=0`.
  The server boundary is now narrow: keep the `00c8` replay/promotion
  discriminator, but satisfy or avoid the type-5/key-0 descriptor lookup that
  currently calls `0x0028d4c0(..., 2)` and poisons task13 with async byte `2`.
- Static decompilation of the `0x0041bf60` caller shows the error is not a
  generic parse failure: `0x0041bed4` scans for a type-5 descriptor whose key is
  `*param_2`; if none matches, it calls `0x0028d4c0(..., 2)`. In the old
  statusC8 first-error dump that key buffer was zero while the only type-5
  descriptor was keyed by `0x7fffffffffffffff`. A bounded sentinel-key variant
  (`00c8 7fffffffffffffff 01f7 ...`) keeps parser/queue and type-`0x11` replay
  hot while clearing the first-error setter and task13 async transition
  (`0028d4c0=0`, `0032d020=0`), but it loses field-2 promotion
  (`0051b9d8=0`, `00bb8a40=0`, `00295794=0`). The named diagnostic server mode
  is `id0b-statusc8-sentinel-token1f7-msg0-handle1-term`.
- The sentinel-key loss is due to body alignment, not a later promotion gate.
  At `0x00418384`, plain statusC8 returns `r3=1` and reaches
  `0x004183b8`; the replay object tail contains the proven `01f7...` body.
  The prepended sentinel variant returns `r3=0`, skips `0x004183b8`, and the
  replay object tail is `7fffffffffffffff 01f7...`. Appending the sentinel
  after the proven body preserves promotion but still trips the type-5 error.
  A direct `0x0041bed4` lookup trace shows the type-5 key is a separate decoded
  buffer at `0x401307a8`, whose first qword is still zero for plain statusC8
  and for the optional-scalar mode.
- The current best generated `0x0b` response is
  `id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-term`:
  `00c8 01f7 10000000000000001000000000000000081ffffffbfffffffffffffff80000000000`.
  It preserves the generated schema/handler and promotion path while clearing
  the type-5 descriptor miss and task13 async transition:
  `004183b8=1`, `0051b9d8=1`, `00bb8a40=1`, `00295794=1`,
  `0041bed4=1`, `0041bf58=0`, `0028d4c0=0`, `0032d020=0`.
  Two nearby diagnostics explain the bit placement: the mask sentinel writes
  `fffffffff8000000` into the key buffer and still misses the descriptor,
  while shifting the sentinel directly to the read position avoids the error
  only by failing the generated handler (`004183b8=0`). The `0x03ffffff`
  header bits preserve the handler path and align the sentinel with the
  type-5 lookup read.
- The current best response now gets the stage-19 row past the old promotion
  blocker. A row-memory trace at `0x0032d0b8` showed the selected row already
  at status byte `3`, with `row+0x10 = 0x0000000100000000` and `row+0x18 = 0`.
  Static follow-up on `0x002935c4` and the `0x00294100` worker shows the
  remaining condition: status `3` rows with a nonzero `row+0x10` call
  `0x00293108(row+0x10)`, and the returned byte is stored into `row+0x18`.
  That helper reaches `0x0041c0e0(manager, 4, type, &row+0x10)`.
- The exact task13 ready-byte lookup is the `0x0041c14c` scan returning through
  `0x00293150`. With the best generated response and no extra pushes, it scans
  one category-4/type-0 resource row at `0x700ded50`; that row's key qword is
  zero while the target key is `0x0000000100000000`, so `row+0x18` stays zero
  and task13 times out at `0x0032d06c`.
- Adding the existing
  `direct-bootstrap-valid-14bind-7b4-childschema-full-delta` push burst does
  not satisfy this exact lookup. It does populate a separate table scanned by
  other `0x0041c14c` callers (`0x00293d70`, etc.) with key
  `0x7fffffffffffffff`, but the `0x00293150` ready-byte lookup still sees the
  zeroed `0x700ded50` category-4/type-0 row against target key
  `0x0000000100000000`.
- Resource-insert traces narrow the table split. The only generated descriptor
  insert from the current best response is the type-5/sentinel path: descriptor
  entry `0x700c95f0`, key `0x7fffffffffffffff`, category-5/type-3 table
  `0x700f16f8`. The category-4/type-0 table used by task13 stays at
  `0x700ded50` with a zero first-row key.
- Type-4 `0x7b` parent traces corrected the key model. The descriptor key for
  the relevant type-4 parent is `0x0000000100000000`; the older full-apply
  mode used the low key value and exhausted the descriptor scan before
  `0x0041b7e0`. The key-high mode
  `direct-bootstrap-valid-14bind-7b4-keyhi-childschema-full-apply` reaches the
  state-2 promotion path on the first parent and the state-3 child-apply
  callsite (`0x0041b874`) on the second parent.
- The first key-high child mode still targets type-4/class-2, which maps to
  category-4/type-2. Task13's exact ready-byte helper needs category-4/type-0.
  Runtime descriptor metadata shows parent4/class0 has handle `0x80801803`,
  token `0x88190fe1`, base `0x700ded50`, count `1`, stride `0x1ff8`. A minimal
  class0 child body with key `0x0000000100000000` populates that row through
  `direct-bootstrap-valid-14bind-7b4-keyhi-childclass0-min-apply`.
- With the class0 minimal mode, the task13 ready lookup now returns the row at
  `0x700ded50` instead of zero: the row key is
  `0x0000000100000000`, `0032d06c=0`, `0032d0d4=1`, and the stage-19 success
  path requests task `0x14` at `0x0032d10c`.
- The older class0-min mode used BAP `0x14` payload
  `compactNinePayload(0, 0)`, which enabled the account/activity gate with an
  immediate timestamp. Stage-task switch case `0x10` then returned `2`, mapping
  to cleanup reason `0x40`. The current clean class0-min variants are
  `direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-apply` and
  `direct-bootstrap-valid-14inf-7b4-keyhi-childclass0-min-apply`. Both reach
  decimal stage `20` tick (`0x0032e6a4`) without the stale gate cleanup.
- The remaining unpatched-client blocker is not a BAP `0x7b` resource miss.
  Stage20 sends local actions `0x16`, `0x15`, and `0x17`, then waits for
  completion events `0x23`, `0x22`, and `0x24` to advance its local
  `state+0x34` substate. With `post-generated-ack` push timing, the registered
  subobject handler at `0x0032e880` receives events `0x23` and `0x22`, but the
  later `0x24` completion is only published through `FUN_00325b18`; the progress
  bridge is not called again, `0x0032e8e8` stays cold, and stage20 never reaches
  `0x0032e754` or the stage21 transition at `0x0032e800`.
- Follow-up immediate/prearmed tracing corrected the exact dispatch boundary:
  the registered-subobject event handler is vtable slot `+0x18` at
  `0x0032e880` (`+0x1c` is the alternate handler `0x0032e940`; `+0x20` is not
  the handler). Earlier first-keepalive timing left the bridge cold entirely.
  Post-ack timing invokes it twice for `0x23` and `0x22`, but not for the later
  `0x24` value.
- Later stage20 event-pump traces narrowed this further: the local broadcaster
  itself is hot (`006a4904=3186`) and it does hit a matched listener callsite
  (`006a493c=2`), but the matched listener captured from `0x006a8308` is
  `r3=0x43758b40` with vptr `0x012be140`, `r4=0x1f`, `lr=0x006a4944`. That
  generic listener/controller object does not call the registered stage20
  dispatcher, and the hit is not proof that the stage20 `0x23` completion event
  reached the right listener.
- An earlier bridge-count trace shows the progress dispatch bridge class/factory static
  registration does run (`006d13b8=1`, `006d1438=1`), but the bridge constructor
  stays cold (`006d1570=0`) and its event method stays cold (`006d1450=0`). For
  that first-keepalive timing, the boundary was the activity/world-controller or related state
  that should instantiate and attach that bridge to the local broadcaster path,
  not another class0 `0x7b` payload or BAP `0x14` gate value.
- Bridge-source tracing confirms the activity/world layer is partially alive:
  `0030b098=1`, `00812bc4=1`, `0081a124=1`, and `0066c23c=1`. The route-enable
  lifecycle remains cold (`00818794=0`, `0066c31c=0`, `002d4848=0`,
  `002d4880=0`), and the bridge/owner constructors remain cold
  (`006d1570=0`, `006d18dc=0`). In those earlier runs this was a lifecycle transition problem,
  not a basic direct BAP activity-state parser failure.
- Diagnostic mode
  `direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-apply-12d16`
  appends the existing mode-16 `0x12d` body after the working class0 resource
  sequence. It is delivered, but does not change the lifecycle counts:
  `00818794=0`, `0066c31c=0`, `002d4848=0`, `002d4880=0`,
  `006d1570=0`. Keep it as a narrow negative probe, not a new baseline.
- A focused dispatcher-count rerun of the clean six-push baseline confirms the
  route-enable callback is not merely skipped inside the phase loop. The phase
  dispatcher and invoke sites are cold too:
  `0068b638=0`, `0068b678=0`, `0068b968=0`, `0068c4b0=0`,
  `0068c4d4=0`, `0068c4e4=0`, and `00818794=0` in
  `.d1/runlogs/rsp-20260517-191645-header3ffffff-7b4-keyhi-class0-min-14clear-stage20-lifecycle-dispatcher.log`.
  The missing transition is therefore upstream of entering the 31-entry
  lifecycle table at `0x01764664`.
- Diagnostic mode
  `id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key1-term` changes the
  aligned type-5 key field to `0x0000000100000000`, but the rebuilt runtime
  disconnects immediately after the generated response and before the first
  keepalive. Keep it as a narrow negative probe, not a baseline candidate.
- The latest post-ack stage20 traces move the active boundary past the broad
  listener dispatch. `0x24` reaches `0x006b5758` and the scalar row
  construction/copy call at `0x006b5bec` 86 times, while the vector output path
  stays cold. Static disassembly corrected `0x006b5bec`: its callee
  `0x008921d4` is a memcpy-style byte copy helper, not a work-submit call. The
  rows built for `0x24` never reach the generic local-event vcall layer
  (`0x0076fe20` has `0x12/0x13/0x1a/0x20/0x22/0x23` only). Successful `0x22`
  and `0x23` select the progress bridge target `0x006d1450` there. The active
  blocker is therefore admission from the `0x006b5758` output rows into the
  later local-event consumer, not another immediate BAP payload permutation.
- StatusC8 avoids the status0 stage-task cleanup path
  (`00327df4=0`, `00327e34=0`, `00327e40=0`) but still does not advance the
  producer to stage `0x10` (`00327464=0`). A fine-grained stage-`0x0f` trace
  shows why: `FUN_003016a8(3)` returns true on every captured callback
  (`0x00327444 r3=1`), but `FUN_00414540(0)` returns readiness state `3` on
  every captured callback (`0x00327454 r3=3`), so the accepted transition at
  `0x0032745c` never fires. It also still trips the BAP parser first-error
  setter once (`0028d4c0=1`).
- Static aggregator context: `0x00327d90` only reaches
  `0x00327e34 -> 0x00327e40` and requests task `0x18` when per-stage switch
  `0x00326fe4` returns nonzero. Status0 takes that path because stage `0x0f`
  sees BAP readiness no longer equal to `3`; current statusC8 keeps the
  stage-`0x0f` callback returning zero, so the aggregator exits without entering
  stage `0x10`. The missing stimulus is still a legitimate post-BAP
  readiness/lifecycle transition, not a failure inside stage `0x10` itself.
- The raw state-7 tick handler (`0x007c5318`) gates that transition on the BAP
  entry queue at `entry+0x50`: `queue+0x14` is the current index,
  `queue+0x18` is the row count, `row+0x1c` is the selector read by
  `0x007c69dc`, `row+0x30` is the status read by `0x007c6a14`, and
  `row+0x28` is the consumed byte written by the queue dispatch helper
  `0x007c6aa4`. Use the `bap-state7-queue` probe to distinguish "no queued
  row" from "wrong selector/status" before changing response payloads again.
- The current statusC8 queue trace shows only the client keepalive row reaches
  the accepted status window: selector `2`, message id `0xfa`, status `1 -> 2`,
  then the state-7 clear path at `0x007c5468` fires once. The selector-`3`
  flag store at `0x007c5464`, stage-`0x0f` accepted transition
  (`0x0032745c`), and stage `0x10` (`0x00327464`) all stay cold. So state `7`
  can clear the normal keepalive row, but current generated-response/push
  semantics do not produce the later row or state change that would move public
  readiness out of `3`. Re-running the same probe with `--bap-0a-delay 0s`
  preserves that shape (`0032745c=0`, `00327464=0`, `007c543c=2`,
  `007c5464=0`, `007c5468=1`), so the harness's default response delay is not
  the cause. Running with `--bap-push-mode off` also preserves the same shape
  while sending only `0xfb -> 0x0b` after the keepalive (`push_count=0`), so
  the bootstrap push burst is not what prevents the missing selector-`3` row
  from appearing.
- Current statusC8 route-slot tracing materializes only fallback slots `0x03`
  and `0x00`; id `0x0a`, id `0x0b`, the indirect route scheduler, and the
  route-source builder remain cold:
  `003018c0=1`, `00301b58=1`, `00301cb4=2`, `00301d10=1`,
  `00301b08=0`, `00302444=0`, `00302f14=0`, `003030c4=0`,
  `003030fc=0`.
- The current zero-delay route-bootstrap-chain trace refines that model. The
  indirect scheduler wrapper is hot, but its id0b materializer branch is
  disabled by the static threshold table:
  `00302400=162`, `00302410=162`, `00302418=162`, `00302420=162`,
  `00302424=0`, `00302f14=0`, `00303108=0`, `0068c4b0=0`,
  `00818794=0`. A focused dump at `0x00302418` shows the scheduler argument
  incrementing in `r3` while `DAT_0175ea28` loads as `0xffffffff` in `r4`, so
  the branch at `0x00302420` skips the `0x00301af0` id `0x0b` materializer.
  This should be treated as a legitimate row/selector problem, not a threshold
  to force.
- Current statusC8 owner-maintenance tracing reaches the hot `0x1e`
  scheduler/state-machine loop and the `0x1d` owner-gate byte load, but the
  `0x1e` state-`>=8` gate (`00308e14`), the `0x1d` account-state parent call
  (`0031ffc4`), and all owner maintenance scanner/update/stage-emitter markers
  remain cold. The unresolved upstream stimulus is still owner/profile
  lifecycle state feeding raw `0x1d/0x1e` readiness and route-source
  materialization.
- Re-trying `0x11/app=0x1d` and `0x11/app=0x1e` pushes under the current
  statusC8 no-cleanup baseline did not change those owner-maintenance gates:
  `00308e14=0`, `0031bfe0=0`, `0031ffc4=0`, and all scanner/update/stage
  emitters stayed zero. Keep direct app-wrapper `0x1d/0x1e` as rejected unless
  a new parser/dispatcher trace proves a different payload shape.
- The counted-profile plus direct `0x1c` type-5 bootstrap candidate was retested
  with the reliable harness and statusC8 generated response after the push
  burst. It still materializes only fallback route slots:
  `003018c0=1`, `00301b58=0`, `00301cb4=2`, `00301d10=1`, while id `0x0a`,
  id `0x0b`, and the indirect route scheduler remain cold
  (`00302f14=0`, `00301b08=0`, `00302444=0`). Treat this `0x1c` candidate as a
  negative for route materialization.
- Adding an inner `0x00c8` status before the direction-1 `0x01f7` body is not
  a fix. The literal
  `id0b-hex:000000c801f71000000000000000100000000000000000000000000000`
  avoids the first-error setter and reaches the same decoded ingress boundary,
  but the type-`0x11` router decision points remain cold. Keep it diagnostic,
  not a baseline.
- A current status0 route-slot trace still materializes only fallback slots
  `0x03` and `0x00`; id `0x0a`, id `0x0b`, the indirect route scheduler, and
  the route-enabled source builder remain cold:
  `003018c0=1`, `00301b58=1`, `00301cb4=2`, `00301d10=1`,
  `00301b08=0`, `00302444=0`, `00302f14=0`, `003030c4=0`,
  `003030fc=0`.
- A fresh owner-stage case-map under the same status0 baseline confirms the
  stage producer still tops out before post-BAP/owner readiness:
  `00326fe4=12568`, `0032743c=281`, while `00327464`, `00327574`,
  `003276a8`, `00327758`, and `00327784` are all zero.
- The hot post-BAP task is task slot `0x13`, registered from the object at
  `base+0x758`. Its constructor calls `0x0032cc40`, which writes
  `r4=0x0f` through the mask-enable helper `0x004b5114`; the live context
  `0x018eae78` therefore has active mask `0x000000000000ffff`. A cold
  `0x00327464` sub-stage `0x10` is expected for this task, not evidence that
  BAP readiness failed. Static work confirms stage `0x10` is backed by BAP
  `0x14` state (`0x323c10`/`0x323c48`, setter `0x323c80`), but the current
  statusC8 task mask does not enable that stage.
- The current one-shot cleanup is now mapped more precisely. The stage-18 BAP
  setup path succeeds (`00414af8=1`, `0041481c=1`, `00414664=1`,
  `0032abe8=1`, `0032ac08=1`) and neither old direct `0xa0` cleanup branch is
  active (`0032abf4=0`, `0032ac00=0`, `0032acb4=0`). The cleanup instead comes
  from the generic stage-task aggregator after stage index `0x0f` returns
  nonzero once: `0x00327e40 -> 0x003204a8(r3=0x18, r4=0xa0)`.
- Static context for stage index `0x0f` is:
  `FUN_003016a8(3) != 0 && FUN_00414540(0) != 3 -> return 2`. Current runtime
  shows most `0x0032743c` callers see `FUN_00414540(0)` return state `3`, but
  the final caller sees state `5`, which maps to cleanup `0xa0`. Disabling the
  bootstrap push burst still leaves the same one-shot cleanup immediately after
  generated `0x0b`, so the drop to readiness state `5` is tied to the generated
  response path or BAP state-machine semantics, not the direct push burst.
- The same corrected baseline is not stuck inside task slot `0x13`. The task
  transition helper `0x003204a8` commits:
  `0x02 -> 0x03 -> 0x04 -> 0x05 -> 0x06 -> 0x07 -> 0x08 -> 0x0c -> 0x11 -> 0x12 -> 0x13 -> 0x18`.
  The final request enters as `r3=0x18, r4=0xa2`, then stores
  `manager+0x128=0x18` and `manager+0x12c=0xa2` at `0x00320860`.
  Slot `0x18` is the object at `base+0x910`, constructed by `0x0032f9f0`.
- Task slot `0x18` runs its composite callback set. Earlier broad callback
  traces hit callbacks `0x003323c0`, `0x003323e4`, `0x00332464`,
  `0x003328ac`, `0x003328d8`, `0x00332944`, `0x00332974`, `0x003329c8`,
  `0x00332b1c`, and `0x00332b84`. Static decompilation of constructor
  `0x0032f9f0` maps callback `0x003329ec` to row `0x1c`; it would call
  `0x002935c4` and, if a source is present, emit raw message `0x2b` through
  `0x00262bc4(0x2b, *DAT_017ba7dc, source)`. A current focused row-`0x1c`
  probe shows that path is cold (`003329ec=0`, `00332a34=0`, `00332a64=0`).
  A newer conditioned dispatcher trace narrows this further: the row `0x1c`
  entry is valid, but the target mask lacks `1 << 0x1c`, so the generic row
  dispatcher skips the row before dependency checks or callback entry.
- A current task-0x18 dispatch dump shows every captured dispatch hit targets
  `ctr=0x00331cc0`, the row `0x1e` callback. A focused row-`0x1e` trace hits
  entry/poll points continuously (`00331cc0=961`, `00331d34=960`,
  `00331d40=959`) and the transition-helper call/return exactly once
  (`00331d64=1`, `00331d68=1`). At the post-call gate, row `0x1e` expects
  the transition-helper result equivalent to selector result `0x19`, but the
  current server flow still lands on the effective `0x04`/pending path. Older
  row-`0x1e` polling captured the `0xa0`/`0x04` selector-state flavor; the
  latest source7/row0008/link21/root-source target-builder trace captures the
  state `0x40` branch at `0x00330368` and reaches the same kind of pending
  outcome. The row therefore keeps polling with `+0x48a` pending bits `0xc000`.
  A newer conditioned row-`0x1c` dispatcher trace plus the target-builder trace
  show that row `0x1c` is skipped because the target mask builder selects
  `0x00330368`, not `0x00330484`, `0x003304a0`, or `0x003304ac`; the blocker is
  the legitimate upstream state writer or message stimulus, not the row callback
  body. Static disassembly now maps the target-mask branch source more cleanly:
  `0x00330310` reads `task18+0x494`, uses that state to choose the branch, and
  the observed `0x00330368` branch keeps the pending result flavor
  `task18+0x498 = 0x04`. The row-`0x1c`-relevant branches
  `0x00330484`/`0x003304ac` converge toward `task18+0x498 = 0x19`.
  The selector-candidate tick at `0x0033084c` can commit `+0x4a8` into
  `+0x494`, but the focused
  `20260524-192006-20260525-task18-selector-candidates-source7-row0008-link21-root-source`
  run hit none of that selector path after RSP attach. Treat `0x0033084c` as a
  possible writer, not as the proven source of the current `0x40` state.
- The live `task18+0x494 = 0x40` writer is now identified. The
  `task18-state-writer-flow` run
  `20260524-193308-20260525-task18-state-writer-flow-source7-row0008-link21-root-source`
  hit task18 setter `0x0032ffa8` once with `r3=0x018eb030`, `r4=0x14`,
  `r5=0x40`, `lr=0x0032121c`; the setter stored `0x40` at `0x00330028`, and
  the target-mask builder immediately took the `0x00330368` branch. The paired
  `task-transition` run
  `20260524-193742-20260525-task-transition-source7-row0008-link21-root-source`
  shows the source transition was the stage aggregator cleanup
  `0x00327e40 -> FUN_003204a8(0x18, 0x40, detail)`. This maps the current
  blocker back to stage index `0x10` and the BAP `0x14` gate timing out during
  the longer source7/row0008/link21/root-source plan, rather than to selector
  candidate choice. The server now has a narrow diagnostic mode that preserves
  the full plan but makes the bootstrap gate inactive/infinite:
  `direct-bootstrap-valid-14inf-7b4-keyhi-childclass0-min-plus-routebits4c4e-route-branch-keys-field3-route-row2d-keys-min-source7-keys-field3-active-row0008-key-field3-active-link21-key-field3-root-source-key-field3-then-14bind`.
- Follow-up gate variants split the cleanup cleanly. Keeping both bootstrap and
  post-stage20-generated gate pushes inactive/infinite with
  `direct-bootstrap-valid-14inf-7b4-keyhi-childclass0-min-plus-routebits4c4e-route-branch-keys-field3-route-row2d-keys-min-source7-keys-field3-active-row0008-key-field3-active-link21-key-field3-root-source-key-field3-then-14inf`
  still reaches `payload_len=1080`, but the final cleanup changes to the older
  stage-`0x0f` flavor: `0x00327e40 -> FUN_003204a8(0x18, 0xa0, detail)`.
  The clean current mode is instead
  `direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-plus-routebits4c4e-route-branch-keys-field3-route-row2d-keys-min-source7-keys-field3-active-row0008-key-field3-active-link21-key-field3-root-source-key-field3-then-14clear`.
  It sends `14clear` (`010000000000000000`) as both the bootstrap gate and the
  post-stage20-generated follow-up, reaches `payload_len=1080`, and keeps the
  stage aggregator cleanup cold (`00327e40=0`, transition helper count drops to
  the ordinary 12-task sequence ending at task `0x14`).
  Repeatable trigger support for `post-stage20-generated-from-N` is available as
  a diagnostic, but the runtime run
  `20260524-201045-20260525-task-transition-then14clear-repeat-source7-row0008-link21-root-source`
  confirmed that sending the same `14clear` follow-up after both stage20
  generated request indexes `1` and `2` regresses to `00327e40=1`. The clean
  baseline remains the one-shot follow-up; the next unresolved surface is the
  second large stage20 `0x0a` request/readiness state, not repeated gate clears.
  Readiness tracing of the one-shot baseline shows that it is only temporarily
  clean: after the second large stage20 request, BAP state 7 eventually returns
  through the reader/parser failure path (`0x007c53dc r3=0 r4=0x0b`), stores
  state 8 at `0x007c5410`, public readiness changes from `3` to `5`, and stage
  `0x0f` selects cleanup reason `0xa0`. Channel-poll and timeout state-8
  writers stay cold. This keeps the active blocker aligned with the stage20
  `0x02bd`/row-`0x36` semantic path, not with gate timing alone.
- The route+package-row source7/root-source variant is also negative as a
  semantic fix. Runtime run
  `20260524-205024-20260525-stage20-action-plumbing-route-package-source7-row0008-link21-root-source-then14clear-screenbounds`
  sent the broader `splitStage20RouteAndPackageRowKeys` union under the same
  one-shot `then-14clear` timing with the full screen-bounds input schedule. It
  still requested actions `0x16`, `0x15`, and `0x17`, reached the alternate
  local-progress vslot path (`006d14c0=2 -> 0032e940=2`), left normal event
  `0x24` completion cold (`0032e878=0`, `0032e8e8=0`), and never transitioned
  to stage `0x15` (`0032e800=0`). The missing state is therefore not simply the
  accepting package-row key union being absent from the current full plan.
- The route+package0e source7/root-source variant is more clearly regressive.
  Runtime run
  `20260524-212730-20260525-stage20-action-plumbing-route-package0e-source7-row0008-link21-root-source-then14clear-screenbounds`
  added the `8082200e` package-row keys to the same full one-shot
  `then-14clear` plan. It sent 108 early pushes, delayed the first large
  stage20 request to context `13` after seven keepalives, emitted the `14clear`
  follow-up, then produced no second large stage20 request and no post-attach
  action-plumbing hits before timeout/disconnect. This argues against simply
  broadening the package-row union during early bootstrap.
- The narrower source7 row-`000b` key hypothesis is also negative. Runtime run
  `20260524-213817-20260525-source7-row000b-selector-divergence-screenbounds`
  used the delayed
  `routebits4c4e-route-row2d-keys-min-source7-keys-field3` plan and reached two
  large stage20 requests, but the selector-divergence trace still showed active
  `80822009/002d0000` at `flags=00040406`, `count=3`, `current=ffffffff`, with
  `auto_store_hits=0`, `selected_child_hits=0`, `current_child_hits=0`, and
  `copy_path_hits=0`. The child remained `80822009/002e0000` with
  `child_flags=00002406`. The missing state is therefore not just the seven
  row-`000b` source keys being absent as flat follow-up pushes.
  Follow-up provider-target run
  `20260524-215152-20260525-source7-row000b-provider-targets-screenbounds`
  confirms the provider itself stayed the active three-entry index provider:
  `owner_flags=00040406`, `owner_counts=00000003`, `owner_currents=ffffffff`,
  with returned provider records `index=0/1/2` all paired to aux value `5`.
  Therefore the source7 follow-up is not reaching the upstream
  `owner+0x178` provider/source-family choice.
- A follow-up non-stopping row-object installer trace keeps the blocker on
  selector/provider state rather than row installation. Runtime run
  `20260524-222927-20260525-selector-install-tracecond-80822009-screenbounds`
  filtered `0x00739308` to active event `80822009` and matched 166 row-object
  install hits, including rows `003b`, `003c` (`key=cc635276`), and `003d`
  (`key=efcc9d19`). Active `80822009` is therefore installing the accepting
  sibling rows; they are not becoming the selected/current child under active
  `002d` because the active selector still uses the three-entry provider and
  leaves `current=ffffffff`.
- Corrected after-push current-handoff tracing keeps the same boundary. The
  prearmed mapper run
  `20260524-225012-20260525-current-handoff-source7-row0008-link21-root-source-then14clear-screenbounds`
  prevented the generated completion ack and sent no push plan, so treat it as
  a tooling artifact. The corrected run
  `20260524-225712-20260525-current-handoff-afterpush-source7-row0008-link21-root-source-then14clear-screenbounds`
  waited for the generated completion ack and full bootstrap push completion
  before attaching `stage20-current-handoff-focused`. It shows active
  `80822009/0032` entering route admission with row head
  `0000000d,00000000,00000000,000000ff` and falling back
  (`dep=0,direct=0`), then active `80822009/0013` entering the installer with
  the same row-`0x0d` head (`dep=1,direct=0`). The installer stores row-`0x0d`
  current objects, and later generic dispatch-current uses those objects for
  active `001c/001d/001e`. No accepting `002d`, `002e`, `003b`, `003c`, or
  `003d` current handoff appears in the corrected trace, so the missing state is
  still upstream of this `0032/0013` route-admission boundary.
  A follow-up mapper-lite rerun,
  `20260524-231454-20260525-current-handoff-mapperlite-afterpush-source7-row0008-link21-root-source-then14clear-screenbounds`,
  used the same generated-ack plus `seq=72` wait gates but did not reach the
  large Stage20 request after RSP attach. All mapper/current-handoff tracepoint
  counts were zero, and the server log ends after the 72-push burst and client
  disconnect. Treat that run as a trace-placement/tooling negative only; it
  does not supersede the valid focused after-push trace above.
- A corrected selector-divergence trace with `0x0074a810` and `0x0074a818`
  armed confirms active `80822009/002d` reaches the owner auto-current flag
  gate. It has `flags=00040406`, `count=3`, and `current=ffffffff`; at
  `0x0074a818`, the tested `0x20000` value is zero, so the auto-current store
  at `0x0074a83c` stays cold for the active owner. The child
  `80822009/002e` has selectable bit `0x04` but not selected bit `0x10`. The
  next unresolved producer is therefore the earlier lifecycle/route/hit-test
  state that gives sibling `80822007/002d` its auto-current/selected-child
  setup, not the provider enumeration itself.
- A combined route/source-binding producer trace did not reveal a new active
  `0035/003b/003f` binding path. The valid
  `20260525-002601-20260525-route-source-binding-producer-row2d-screenbounds`
  run hit the descriptor callback selector PCs, `0x00739308`, and row-object
  binding PCs under the route+package row2d baseline. Decoded install/binding
  summaries showed only rows `0002..0024`, with the retained internal chain
  `001f -> 0023 -> 0024`; key row objects were `001f desc=017a7468`,
  `0023 desc=017a6398`, and `0024 desc=017a75c8`. No decoded install/binding
  evidence for `0035`, `003b`, or `003f` appeared in that run. A follow-up
  filtered `0x00739308` dump reached Stage20 but timed out during
  `Qd1TraceDump`, so treat it as a tooling/data-extraction failure. The missing
  runtime detail, if needed, is a descriptor-callback-only filtered dump with a
  small per-PC limit or a chunked/streamed RSP trace-dump path, not another
  broad combined trace.
- The minimal parser-valid Stage20 `02bd` response is also negative as a clean
  timing fix. Sending `00c802bd000000000000` to the first large Stage20 request
  under the route+package source7/root-source plan reached the request and
  `14clear` follow-up, then idled until disconnect. Using `stage20-seq` to
  suppress the first large response and send the same minimal response to the
  second request preserved keepalives until `stage20_0a_index=2`, then the
  client disconnected immediately after the response. A matching delayed
  `status0` echo to the second large request also disconnected immediately.
  This keeps the active blocker on missing Stage20 route/selector/lifecycle
  semantics rather than simple late `0x02bd` parser satisfaction.
- A diagnostic `msg1` variant
  `id0b-statusc8-token1f7-msg1-handle1-term` is accepted at the same BAP
  boundary, but it does not enter id0b handler-table slot 1
  (`0x00303150`), the route bootstrap (`0x0068bde0`), or the lifecycle
  dispatcher (`0x0068c4b0`).
- The old `generated-parser-gate` group is not yet proof of the server's
  generated `0x0b` path. A detailed stop at `0x00b4e850` for the new baseline
  was the client's own generated `0x0a` request schema: `r25` pointed at the
  live request identity `RPCS3_7KCJ0UIUcU`, and `0x0041a00c` remained cold.

Therefore the immediate blocker is no longer just "after clean status0
decoded-ingress." The status0 path is now concretely wrong after ingress: it
routes the pending stage-19 row to class/index `1`, hits the empty secondary
vslot `+0x28`, and triggers BAP error `0x1f` / raw state `8`, which appears as
public readiness `5` and stage-`0x0f` `0xa0` cleanup. The server still has not
supplied response semantics that either keep BAP readiness at state `3` long
enough to advance the owner/client stage producer to `0x10+`, or select and
complete the real generated-promotion/route path. StatusC8 gets farther than
status0 at the promotion and cleanup boundaries, but it still sets the parser
first-error bit once, materializes only fallback route slots, and never warms
the owner/profile lifecycle emitters. Previously rejected same-id `0x0a`,
paired `0x0a/0x0b`, status-c8/double-status envelopes, and top-level BAP
`0x11` app-wrapper shapes remain rejected unless new static evidence changes
the target.

The current static parser gate for that target is:

```text
0x00418380 bctrl -> 0x0041a00c
0x00418384 r3 == 0 skips vslot +0x2c completion handler

0x0041a00c -> 0x00b4e444(..., direction=1)
0x00b4e550 token lookup
0x00b4e5c0 direction 1 selects descriptor +0x10
0x00b4e830 0x001c9fe8 decodes the selected schema
0x00b4e840 0x00b0ddd0 checks bitstream state
0x00b4e84c sets the accepted flag
```

Use those callsites carefully as discriminators: the latest
`generated-parser-gate` trace only saw the lower direction-1 parser path
(`00b4e830..00b4e8b8`) for the client's own generated request/schema; the
wrapper/queued-completion consumer (`0041a00c`, `004182c8`, `00418380`,
`004183b8`) stayed cold for the server's generated `0x0b`. New work should
target the BAP state-machine transition to readiness state `5` after generated
`0x0b`, then the route-enable/profile-bind writers and the task `0x18` row
selection that should activate callback `0x003329ec` or an equivalent
raw/source producer. Current task-0x18 evidence narrows that to the row-`0x1e`
transition/poll gate around `task18+0x494 = 0xa0` and `task18+0x498 = 0x04`,
not the row-`0x1c` raw `0x2b` producer itself.

## Route/Profile Handler Registry

The route/source-object builder family uses an 18-slot registry returned by
`FUN_0011f690()` (`DAT_018a4328`). Setup at `0x00302100` repeatedly calls
`FUN_0011f80c(registry, id, opd, formatter, r7, r8)`.

Important entries:

```text
id 0x03 -> OPD 0x01724b90 -> 0x00302728
id 0x0a -> OPD 0x01724bb8 -> 0x00302f14
id 0x0b -> OPD 0x01724bc0 -> 0x00303108
```

`0x00302f14` is the route-enabled source builder. It is registered, but the
current runtime does not reach it before centipede. The dispatcher
`FUN_0011faf0` scans slots, runs only entries with a nonzero OPD pointer and
state `2`, transitions them through state `3`, and calls the target with
`slot_data + 0x15c`. The next runtime discriminator is whether id `0x0a` is
never materialized, never ready, or ready but skipped/blocked elsewhere.

A direct branch scan of callers into the materializer `0x0011f91c` found static
slot requests for `0x00`, `0x01`, `0x02`, `0x03`, `0x09`, `0x0b`, `0x0c`,
`0x0d`, and `0x11`, but no direct callsite that requests `0x0a`. This makes the
current route-source blocker more likely to be a scheduling/selector problem
than a malformed `0x00302f14` route-source payload. Use
`tools/rpcs3_rsp_probe.py route-slot-materializers` to trace known
materializers and compact slot state before trying more generated-`0x0b`
payload shapes.

The `route-slot-materializers` runtime confirms the scheduler/materializer
blocker. In the current generated-`0x0b` flow, registry materialization and
dispatch both ran five times, but only slot `0x03` and slot `0x00`
materializers fired:

```text
slot 0x03: 0x003018c0 = 1, 0x00301b58 = 1
slot 0x00: 0x00301cb4 = 2, 0x00301d10 = 1
slot 0x0a: 0x00302f14/0x003030c4/0x003030fc = 0
slot 0x0b: 0x00301b08 = 0
```

Static inspection of the fired callsites shows they are fallback/default route
constructors. The `0x003018c0` and `0x00301b58` paths check id `0x0b`
readiness and materialize slot `0x03` when it is not ready. The `0x00301cb4`
and `0x00301d10` paths materialize slot `0x00` with small stack source objects.
No id `0x0a` builder path or indirect scheduler wrapper was observed. The next
target is the stage/event path that sets the route source ready/enabled
predicates and chooses slot `0x0a`.

2026-05-16 update after the generated direction-1 status fix: this remains true
with the corrected status-prefixed id0b response. A trace under the current
baseline saw registry dispatch/readiness activity (`0x0011f92c=5`,
`0x0011fa88=101`, `0x0011fb8c=5`, `0x0011fba0=5`) and the same fallback
materializers (`0x003018c0=1`, `0x00301b58=1`, `0x00301cb4=2`,
`0x00301d10=1`). The route-enabled builder stayed cold:

```text
0x00301b08 = 0  id0b materializer schedules slot 0x0b
0x00302f14 = 0  route-enabled/id0a builder
0x003030c4 = 0  route-enabled source flag setup
0x003030fc = 0  route-enabled builder calls source builder
```

A delayed-response retry installed a conditional breakpoint on the readiness
check for slot `0x0a` (`0x0011fa88`, `r4 == 0x0a`) after the keepalive
milestone and before the generated response. It timed out without a stop. So
the current clean server path does not merely fail inside `0x00302f14`; it
never schedules or checks route registry slot `0x0a` in the
post-bootstrap/generated-replay window.

Adding a direct BAP `0x64` selected-account-extended push between the accepted
`0x09` and `0x7b` bootstrap pushes is parser-safe, but it does not change route
selection. The runtime still materializes only slots `0x03` and `0x00`; id
`0x0a`, id `0x0b`, and the route-enabled builder remain cold. Keep `0x64` out
of the default bootstrap sequence unless a later static gate specifically
requires it.

A focused trace of the candidate world/object route writer also stayed cold in
the corrected-status baseline. None of `0x00492100`, the child-index/zero-route
gate at `0x0049281c/0x00492824`, the route-word stores
`0x00492830/0x00492840`, or the finalizer `0x00493820` ran before disconnect.
The only hits were the known source-ready/copy path
`0x0066c23c -> 0x0066b730 -> 0x0066b784`, with route-enable setter
`0x0066c31c` and lifecycle callback `0x00818794` still cold. So the clean flow
does not reach this world/object producer; the blocker remains the upstream
selector/lifecycle state that chooses id `0x0a` or sets source `+0x0a51`.

Static owner/raw selector mapping keeps that target upstream. The `0x1d`
producer parents at `0x00332dec` and `0x0031ec8c` both read the selected
account row state through `0x00303c68(...)+0x8a0` and only call the raw wrapper
`0x00303c30` from their `-1` fallback paths. The `(1,1)` parent also routes
selectors `0x20` and `0x1e` into `0x00303e18`. The readiness byte that lets the
outer `0x1d` parent run is owner `+0x88`; it is written by `0x0031b84c(arg)` at
`0x0031b8f0`, with the activation callsite `0x0032828c` passing `arg=1`.
Existing owner-stage traces show the accepted bootstrap never reaches the
stage `0x1a/0x1b` owner-readiness blocks or this activator, so direct raw
`0x1d/0x1e` injection remains a bypass attempt, not a clean server fix.

A corrected generated-`0x0b` baseline trace confirmed the same owner/stage
blocker at runtime (`status0-owner-stage-switch`,
`.d1/runlogs/rsp-20260516-235144-status0-owner-stage-switch.log`). The server
sent the accepted bootstrap sequence and the status-wrapped generated response
with payload head `00c801f7100000000000000010000000`. The stage switch entry
was hot (`0x00326fe4=12644`), as were the upstream `0x1d` and `0x1e` gates
(`0x0031ff98=221`, `0x0030dec8=2558`, `0x00308cc8=7674`), but the
profile-readiness and owner activation paths stayed cold:

```text
0x00327758 = 0  stage switch profile busy/readiness case
0x00327784 = 0  stage switch profile ready predicate returned
0x0032828c = 0  activating owner +0x88 toggle caller
0x0031b84c = 0  owner +0x88 toggle entry
0x0031b8f0 = 0  owner +0x88 store
```

So the next useful discriminator is the early branch selection out of
`0x00326fe4` that keeps the client before `0x00327758`, not another direct raw
payload or route-writer experiment.

A focused scheduler snapshot with the `msg1` diagnostic response saw
`0x00302410` run 222 times while `DAT_0175ea28` remained `0xffffffff` on every
captured read. Since the `0x00302424 -> 0x00301af0` materializer call requires
that threshold to be nonnegative and less than or equal to the scheduler
argument, the id0b materializer remains cold. Directly forcing this threshold
has already been rejected as a bypass; the clean target is still the upstream
route lifecycle/profile state that creates a nonzero route source or schedules
the registered id `0x0a` builder normally.

Two timing variants did not change that result. With
`after-next-keepalive`, the server withheld generated `0x0b` after the
bootstrap burst, but the client closed before sending another BAP keepalive.
With `after-pushes` plus a two-second `-bap-0a-delay`, the client closed
immediately after the delayed generated `0x0b`. Both runs had identical
materializer counts: only slots `0x03` and `0x00` fired, while id `0x0a`,
id `0x0b`, and the indirect scheduler wrapper stayed cold. This rules out a
simple "send generated completion later" fix; the missing route state must be
created by an earlier lifecycle/profile/account stimulus.

Related progress-interface state is now better separated from the route-slot
materializer question. The table rooted at `0x012b7908` has hot wrappers for
the route-enabled predicate and progress-active/polling helpers, but its setter
and lifecycle slots remain cold:

```text
0x002d2858 -> 0x0066c2d4 route-enabled predicate wrapper
0x002d2878 -> 0x0029be80 progress-active predicate wrapper
0x002d2898 -> 0x0029bf34 progress-count setter wrapper
0x002d4880 -> 0x0068b968 route lifecycle wrapper
```

`0x0029bf34` writes `DAT_018daa30 + 0x0c`, and `0x0029c5ec` can advance that
same field as the normal tick/progress counter before the scheduler wrapper
reads it. Static xrefs for `DAT_018daa30`/`DAT_018daa34` currently stay inside
the local `0x0029be80..0x0029c750` helper family; they do not reveal who
installs the progress globals or chooses the cold `0x002d2898` setter callback.
The next static target is therefore the owner/constructor/event path for this
interface table, not another generated-completion payload shape.

Static follow-up on the id `0x0b` registration table found a narrow selector
candidate worth keeping separate from the accepted baseline. The table at
`0x01724bc0` begins:

```text
slot 0 -> 0x00303108
slot 1 -> 0x00303150 -> 0x0068bde0 route bootstrap/selector
```

The route bootstrap can recurse into `0x0068b9ac`, which is the transition
builder that eventually calls the 31-entry lifecycle dispatcher
`0x0068c4b0`. The server therefore exposes a diagnostic
`id0b-statusc8-token1f7-msg1-handle1-term` mode that keeps the accepted
`00c8 01f7` success wrapper and changes only the direction-1 `0x80801825`
field-2 scalar from `0` to `1`:

```text
00c8 01f7 0000000000000001 00000001 00000000 00
```

This is not promoted to the default. It is a bounded runtime probe for whether
field 2 is the id `0x0b` handler-table selector and should be judged by hits at
`0x00303150`, `0x0068bde0`, and `0x0068c4b0`. The runtime result was negative:
the client accepted the response, but all three targets stayed cold, so this
mode should remain diagnostic-only.

The first-person component owner path is now explicit. `0x002d4b7c`
initializes the globals object at `0x018e6764..0x018e678c`, stores vtable
`0x012b7908` into `0x018e678c`, and the startup wrapper
`0x002d27b0 -> 0x00123af8` publishes that object through `DAT_0175cb1c`.
`0x002d2830 -> 0x00123b04` clears the same global on shutdown. The public
`DAT_0175cb1c` dispatch wrappers expose nearby slots like `+0x224`, `+0x228`,
`+0x23c`, `+0x240`, and `+0x274`, but there is no corresponding wrapper for
`+0x234` or `+0x238`; those route-lifecycle slots are phase-internal table
methods.

The generic source constructor path explains why the hot slot-`0x03` fallback
cannot build a route. `0x00d24a4c` stores constructor argument `r6` into
source `+0x0a51`; the current fallback caller at `0x00301890` passes
`r6 = 0`, then materializes slot `0x03`. The clean id-`0x0a` builder
`0x00302f14` instead writes stack source `+0x0a51 = 1` before
`0x00302728`, but that builder remains unscheduled. A clean runtime candidate
now exists for the static `0x1c -> 0xb6e608` content-package handler:
`direct-bootstrap-valid-14bind-7b0c1-field2-field3f3f5f6f7f8f9f10f11f12-field4-7b4-childschema-full-delta-12d16-counted1b-1c5`.
It keeps the accepted counted-profile bootstrap before appending the direct
type-5 `0x1c` payload.

The first two attempts to test that mode are inconclusive, not negative
evidence. One attached the route-slot trace before SignOn/BAP and saw only
zero counters; the gated retry reached SignOn but did not reach Demonware
auth/lobby/BAP before timeout. Retest only with a reliable bootflow harness
that waits for the generated BAP request before attaching route-slot probes.
The reliable harness retest
`20260524-223844-20260525-contentpkg1c-route-source-selector` is negative for
this shape: it saw `generated-completion-request`, sent the 9-push plan
including direct type-5 `0x1c`, then the client disconnected before
`payload_len=1080`. It does not reach the current Stage20 route/selector
boundary and should not be promoted as a clean route-source fix.

Direct ELF scanning of `EBOOT.d1pushdispatch8443.elf` also confirms the raw
registered-message boundary: raw `0x1d` callback `0x00828938` and raw `0x1e`
callback `0x00828974` are referenced from data/table slots
`0x01743c68/0x01743c78`, while the actual bodies are reached through the raw
selector and queue machinery:

```text
0x00303ef8 raw 0x1d body <- 0x00828960
0x003052cc raw 0x1e wrapper <- 0x008289a0
0x003050dc profile bind body <- 0x00305300
0x00262a80 raw selector dispatch <- 0x001e30f0
```

So outer Demonware lobby pushes for event ids `0x1d/0x1e` should not be treated
as equivalent to raw registered messages unless a producer path is observed
feeding the raw queue/selector.

The corrected route-dispatch marker runtime (`EBOOT.d1routedispatch3.elf`)
shows that, in the current server flow, the dispatcher repeatedly runs id `3`:

```text
id 3 -> OPD 0x01724b90 -> 0x00302728
post-call count = 5
```

No id `0x0a` dispatch or `0x00302f14` route-source marker was observed before
centipede. This narrows the missing state to whatever chooses/materializes
registry slot `0x0a` instead of the default/generic slot `3`.

## Character-List Lobby Tasks

The black-spinner character-list path also uses Demonware lobby service `0x8a`,
but current evidence says those tasks are downstream checks of local profile
state, not the primary source of character data.

Task `0x8a/1` starts from:

```text
FUN_00bb8e68 -> FUN_00a26de4(..., slot+0x5a0, slot+0x868)
             -> FUN_00a35d0c(task, slot+0x868, 1)
```

Its response output object is the small 0x0c-byte object at `slot+0x868`, which
deserializes one 8-byte blob. In a Demonware type-5 completion payload, the
first typed UInt32 is a result count. A zero result count makes the client skip
output-object deserialization.

Task `0x8a/9` is emitted by the character-list UI/status helper after local
entry data exists. `_opd_FUN_003292f4` copies six qwords from the render-list
entry, but the task object serializer sends only:

```text
FUN_00a21964(buffer, object+0x08)  # UInt64 handle, copied from the sixth qword
FUN_00a21a24(buffer, object+0x10)  # timestamp/int from FUN_0088a70c()
```

Task `0x8a/9` has no known output deserializer attached in this path, so the
server currently returns an empty-result completion. Changing the task-9 handle
from zero to one proves the local entry writer affects the request, but does not
by itself make the character list visible.

With the stage-35 final handoff restored after UI/render registration, the same
task `0x8a/9` request is reissued continuously with handle `6`. This suggests
the task is part of a downstream character-list/status loop after local record
creation, while the remaining blocker is probably the stage-35 handoff consumer
or the richer profile/activity state that should stop the loop.

## BAP Push Handler

`0x0051bdf4` is the live network push handler. ABI:

```text
r4 = pointer to 0x84-byte decoded BAP header/message metadata
r5 = pointer to { u32 payload_len, u32 payload_ptr }
```

It reads `lhz header+0` as the BAP message id, validates the parser/state
tables, caps payloads at `0x20000`, and queues simulation event type `0x12`.

Known BAP state IDs in the push table:

```text
6, 8, 9, 0x14, 0x1b, 0x1c, 0x64, 0x7b, 0x7c, 0xa0, 0xa1, 0x12d
```

Runtime table `0x017601f8` points at the concrete state objects. The lookup
helper `0x0051c174(id)` walks this 12-entry table and calls each object's
slot-0 id method:

```text
id 0x7b  state handler 0x0051ca08
id 0x7c  state handler 0x0051ca30
id 9     state handler 0x0051c2e0
id 0x1b  state handler 0x0051c554
id 0xa0  no-op success handler
id 0xa1  state handler 0x0051c3b8
id 0x64  state handler 0x0051c5a4
id 6     no-op success handler
id 8     state handler 0x0051c31c
id 0x12d state handler 0x0051ca78
id 0x14  state handler 0x0051cbe0
id 0x1c  state handler 0x003d7e94
```

Direct BAP id `0x1d` is not the raw registered-message `0x1d` below. The parser
table has an entry for BAP `0x1d`, but the BAP push state table does not include
that id.

Diagnostic `--patch-bap-push-dispatch-markers` records the live boundary before
more app-wrapper guesses. It writes tag `0x0dc0` at the `0x0051bdf4` push-handler
entry after the id is loaded, including the BAP id, payload descriptor,
payload first words, and BAP `0x11` first words. It writes tag `0x0dc1` after
`0x0051c174(id)` returns, including the state-object pointer and a BAP
`0x11`-specific state slot. It also writes tag `0x0dc2` after the parser vslot
`+0x0c` call and tag `0x0dc3` after the state-handler vslot `+0x0c` call,
including the parser return, raw `r1+0x70` stack word, parsed object
pointer/first words, and handler return. The `r1+0x70` word is not currently
verified as a consumed length. If `0x11` records a null state pointer here, then
server pushes using BAP id `0x11` are rejected before any raw app payload can
reach the registered raw-message dispatcher; if a direct id records a parser
failure, isolate the marker hook before treating it as payload-shape proof.
Do not use the discarded readiness-marker variants around `0x0051BE60`,
`0x0051BE64`, `0x0051BEDC`, or `0x0051BEE0`: both the wrapped-call and
pre-call forms perturbed control flow and crashed/null-PC before producing
reliable protocol evidence.

Diagnostic `--patch-bap-1b-parser-markers` adds a narrower direct-profile
probe. It records fixed `0x1b` parser entry at `0x00416288`, then records the
`0x0051c554` state handler from inside the handler body at `0x0051c560` and
after the `0x00305510` helper returns at `0x0051c568`. Avoid wrapping the
queued virtual-call sites at `0x0051bbd4` or `0x0051bc2c`: that changes the
callee's observed LR and produced misleading "entered but did not return"
results.

Direct `0x1b` now has two server payload modes:

```text
direct-1b-profile          0x100 bytes with "d1-local-profile" at byte 0
direct-1b-counted-profile  0x100 bytes with length byte 0x10, string at byte 1
```

The counted form matches the fixed parser output better: runtime markers show
the counted payload reaches parser entry, state-handler entry, and the helper
return with parsed first byte `0x10`. The current blocker is downstream of the
`0x1b` parser/handler return, not the `0x1b` state lookup or parser entry.
Internal markers in `0x00305510` also show the counted push reaches both the
account-copy path and the profile-notification path (`copy_count=1`,
`notify_count=1`).

Corrected marker layout removed an overlap between the helper-entry chunk and
the account-lookup chunk. With that fixed, the counted payload is applied
directly: the helper keeps `r31=0x40130300`, copies from `parsed+1`, and calls
`0x00313c70(target=0x40739460, parsed=0x40130300)`. The notify body copies
length `0x10` and the bytes begin `64 31 2d 6c 6f` (`d1-lo`). Older notes that
show `parsed=0x0190ae18`, length `1`, or copied byte `0x2b` were marker-overlap
artifacts.

Direct `0x09` / `0x64` use parser `0x00416064`. The parser-valid empty-blob
selected-account shape is 17 bytes, not 13:

```text
u8    variant = 1
u64be account/key
u32be type_or_record
s32be blob_len = 0
```

The parser reads the signed blob length at payload offset `0x0d` and, if
nonnegative, copies `blob_len` bytes from offset `0x11`. The old 13-byte
payload only worked when bytes after the payload happened to read as zero; in a
burst it could read into the next queued push and fail before the state handler.
With the 17-byte shape, a counted `0x1b -> 0x09 -> 0x7b -> 0x12d -> 0x14`
burst reaches the `0x09` state handler reliably. The remaining boundary is that
`0x00305484` returns zero because its account/profile slot lookup does not find
a matching live slot; changing the parsed u32 from `1` to `4` did not unblock
that handler.

For ad hoc app-wrapper probes, the Go server accepts:

```text
-bap-push-mode hex -bap-push-hex app:<app-id>:<payload-hex>
```

That emits an encrypted BAP `0x11` wrapper with the supplied app id, payload
length, push sequence, and payload bytes.

Hex mode also accepts comma-separated entries and `mode:<built-in>` expansion,
which lets a trial combine a known bootstrap push sequence with one direct or
app-wrapper probe:

```text
-bap-push-mode hex -bap-push-hex mode:direct-bootstrap-valid,app:0x24:0xaabb
```

Interesting handlers:

```text
id 9    -> 0x0051c2e0 -> 0x00305484
          uses parsed byte 0, u64 at +1, u32 at +9, then updates selected
          account record state through 0x0042a498.

id 0x1b -> 0x0051c554 -> 0x00305510
          copies a string/buffer into account manager +0x640 and notifies the
          profile subsystem through 0x00313c70.

id 0x64 -> 0x0051c5a4
          checks BAP connection state through 0x00414540 and can send a local
          update through 0x00414da4 when state is 3.

id 0x7b -> 0x0051ca08 -> 0x0051c7ec
          parses a list of activity/investment-style records and calls
          0x0041b75c / 0x0041b8c0.

id 0x12d -> 0x0051ca78
           consumes a 0x80-byte parsed structure and calls character/activity
           selection helpers including 0x0028c838, 0x00314d88, and 0x00318780.
```

## Generated `0x0b` Class-1 Handler

The pending stage-19 request that expects generated response id `0x0b` uses
class/table index `1`. Runtime vtable dump for class object `0x0190ad84`:

```text
slot +0x08 -> 0x000eaef8  id/source helper, returns 0x0a
slot +0x10 -> 0x0051b908  decoded-result validator
slot +0x14 -> 0x0051b97c  field-1 dispatch through 0x0051cd48
slot +0x18 -> 0x000614a0  generated response/route id helper, returns 0x0b
slot +0x1c -> 0x000a62a0  commit gate helper, returns 1
slot +0x28 -> 0x0007de30  secondary callback, returns 0
```

`0x0051b908` validates the decoded-result object, not the raw generated
server body:

```text
r4 = decoded result object
r5 = consumed length
field_id = lhz(result+0)
lookup = 0x00411048(field_id)
if lookup == -1: valid
descriptor = 0x0041109c(field_id)
valid = 0x0051cc98(descriptor, field_id, *(result+4))
```

The current decoded-result object begins with `0x00300000`, so the observed
validator field id is `0x30`; the field lookup returned `0x80803485`. A bad
validator-marker runtime did not reach the generated-`0x0b` path because the
client never sent encrypted `0x0a`; use only logs that show `0x0a` context `3`
followed by generated encrypted id `0x0b` for this handler.

## Parser Table Notes

`0x0041501c(id)` indexes the parser table at `0x0175fba8`. Runtime table reads
show that `0x12d` has its own parser object and vtable entry:

```text
id 0x12d parser 0x01906844 vt 0x012b98d0
  slot0 -> 0x00416b24 returns id 0x12d
  slot1 -> 0x000c7be0 returns 4
  slot2 -> 0x0007de30 returns 0
  slot3 -> 0x00416b2c payload parser/decoder
```

By contrast, candidate wrapper id `0x11` has a fixed 16-byte parser:

```text
id 0x11 parser 0x0190685c vt 0x012b9970
  slot0 -> 0x00416e7c returns id 0x11
  slot1 -> 0x00025e98 returns 2
  slot2 -> 0x00416e84 copies 16 bytes
  slot3 -> 0x00416f14
```

The first runtime `0x0011/0x12d` wrapper trials both failed the BAP connection
with state/result `8` and error `0x12`. That makes direct encrypted BAP pushes
using ids such as `0x12d`, `0x1b`, `9`, and `0x7b` the stronger next hypothesis
than wrapping those ids inside `0x0011`.

`0x7b` is a structured list, not a plain count-only payload. A four-byte zero
count fails because the parser requires at least one record. The next valid
minimal shape is:

```text
u32be record_count = 1
record:
  u32be record_id
  u64be record_key
  s32be record_index
  u8    flags
  u32be child_count    # unaligned; starts immediately after flags
```

Current experimental payloads:

```text
direct-7b-one-zero:
00000001000000000000000000000000000000000000000000

direct-7b-one-account:
00000001000000010000000000000001000000000000000000
```

For type4/class2 children, the child header token is `0x264e4bef`. The
descriptor handle/checksum `0x80801732` is used to resolve the schema object,
but sending it as the child header makes `0x0041b928` return `-1`. The current
minimal accepted child row is:

```text
parent record:
  record_id    = 4
  record_key   = 1
  sequence     = 1 for the child delta trial
  flags        = 0 for delta, 1 for snapshot/promotion
  child_count  = 1

child record:
  child_type   = 0x264e4bef
  child_key    = 1
  child_len    = 9
  child_body   = 80 00 00 00 00 00 00 00 80
```

Runtime markers showed this reaches the schema decoder and writes row0 key `1`
at the corrected type4/class2 row base:

```text
table = *(u32*)0x019068c4
desc  = table + 0x2a4e0
rows  = table + 0x2298 + *(u32*)(desc + 0x00)
```

The decoded type4/class2 schema root is a five-field row with stride `0x78`:

```text
schema root 0x00f89c68, token 0x80801732

field 0: off 0x00, type 6/u64, present, bits 64, bias 0
field 1: off 0x08, type 1/nested 0x80801920, present
field 2: off 0x18, type 1/nested 0x80801711, present
field 3: off 0x24, type 4/s16-ish, present, bits 16, bias 0x8000
field 4: off 0x28, type 1/nested 0x80801846, present
```

The bitstream is sequential. For each present-gated field, emit a one-bit
presence flag; if set, emit that field's scalar bits or recursively emit the
nested schema. The field descriptor bit offsets are for the client's internal
presence mask, not absolute wire positions.

Static review of `0x0041b75c` gives the descriptor snapshot/apply ordering
rules. The handler looks up a descriptor table row by incoming type and key
(`entry+0x40` byte type, `entry+0x58` qword key, 0x9d rows, stride 0x38). Rows
with lifecycle state below `2` are rejected. State `2` rows require incoming
flags bit 0 set, then transition to state `3` and store the incoming sequence
at `entry+0x74`. State `3` rows with flags bit 0 set take the child/apply path
through `0x0041b574` and store the incoming sequence. State `3` rows without
flags bit 0 require `incoming_sequence == entry+0x74 + 1`; otherwise the client
calls `FUN_0028d4c0(..., 6)`. This is why the current parent snapshot plus
child snapshot carrier uses the apply flag: it avoids the strict non-apply
sequence gate on already-live descriptors while still updating the keyed row.

Nested schemas used by the current trial:

```text
0x80801920 @ 0x01061a34, stride 0x10
  field 0: off 0x00, type 6/u64, no presence, bits 64, bias 0
  field 1: off 0x08, type 3/u8-ish, no presence, bits 2, bias 1

0x80801711 @ 0x00fdf980, stride 0x0c
  field 0: off 0x00, type 5/u32, present, bits 32, bias 0x80000000
  field 1: off 0x04, type 5/u32, present, bits 32, bias 0x80000000
  field 2: off 0x08, type 4/s16-ish, present, bits 16, bias 0x8000

0x80801846 @ 0x01034680, stride 0x50
  field 0: off 0x00, type 1/nested 0x8080176b, present
  field 1: off 0x10, type 1/nested 0x80804629, present
  field 2: off 0x20, type 4/s16-ish, present, bits 16, bias 0x8000
  field 3: off 0x22, type 1/nested 0x808043c6, present
  field 4: off 0x46, type 1/nested 0x8080405e, present
  field 5: off 0x4e, type 7/u8-ish, present, bits 8, bias 0
```

Server mode `direct-bootstrap-valid-14bind-7b4-childschema-full-delta` encodes
all known scalar-friendly fields with value `1` and omits the still-unknown
nested leaves under `0x80801846`. Runtime accepted the row and produced:

```text
row0:
00000000 00000001 00000000 00000001
01000000 00000000 00000001 00000001
00010000 00010000 00000000 00000000
...
```

This is progress over the minimal key row, but it still leaves the game in the
black-screen stage loop rather than character select.

Later stage-35 diagnostics showed the scalar type4/class2 row is not enough to
populate the character-list render object. The render helper expects profile
slot 1's `profile+0x10` object to have selected/list fields and a list bitmask:

```text
profile+0x18 != -1
profile+0x20 != -1
profile+0x5d14 == profile+0x20
profile+0x10+0x1cf4 has at least one bit set
profile+0x10+0x1cf8 + index*0xe0 contains the rendered entry
```

`--patch-stage35-render-seed-list` can synthesize these fields and make the
stage-35 render helper return `1`, but the real server-side fix likely needs a
BAP/profile-list payload that reaches the client helpers around `0x00802650`
and `0x00805288`, which populate slot/list records from structured profile
data. Later trials with the forced mode-7 frontend attach gates present showed
`DAT_01a04c8b` set, mode `7`, and `FUN_00819534()` returning true while the
screen still stayed on the black spinner. Treat frontend attach as necessary
but not sufficient; stage 35 still does not hand off to a visible character
list after render/task completion.

`0x12d` is a compact/parser-specific mode payload. The current parser-valid
mode-4 trial payload is 0x74 bytes, all zero except:

```text
raw payload +0x18 u16be = 0x0024
raw payload +0x6a u16be = 0x0004
```

Clean stage-19 focused trials are now using a stricter milestone than the older
stage-35/bootstrap experiments. With no stage skips and pushes delayed until
the first BAP keepalive, both `direct-7b-type4-snapshot` and
`direct-7b-type4-childschema-full` are accepted far enough to change the first
`DAT_018da7cc+4` investment entry from status `0` to status `2`. Neither push
writes entry `+0x10` or promotes the row to status `3`, so stage 19 times out
through cleanup `0xa1`.

The next clean target is therefore not a wider stage skip. BAP `0x7b` appears
to create or prepare an investment row, and the missing server message should
hit the promotion/update path at `0x00bb8a40 -> 0x00295794`. That helper
promotes an existing status-`2` row to status `3` only when it receives a
message with first byte `0`, validates the incoming handle, and stores the
message qword at `message+0x08` into entry `+0x10`.

## BAP `0x0a` Request/Response

The client sends encrypted BAP id `0x0a` with context `3` during the clean
stage-18/19 flow. The same-id parser route exists, but it is the direct idx-0
field-1 path. The clean stage-19 request is sent through local table idx `1`;
that entry's response-id slot returns BAP id `0x0b`, and its queued completion
path reaches the field-2 promotion callback. The earlier status-style `0x0b`
probe still remains invalid because it was not encoded as the generated idx-1
payload.

Static parser mapping:

```text
parser registration loop: 0x00414fb4..0x00415010
parser list:              0x0175faf4
id 0x0a object:           0x01906790
id 0x0a vtable:           0x012b9a18
slot0 id method:          OPD 0x01728650 -> 0x000eaef8 returns 0x0a
slot2 request encoder:    OPD 0x01728660 -> 0x00419f20 -> 0x00b4e208(..., variant 0)
slot3 response decoder:   OPD 0x01728668 -> 0x00419f54 -> 0x00b4e444(..., variant 0)
```

There are at least two `0x0a` builder paths. `0x00429df8` explicitly looks up
parser id `0x0a` and builds a generated object through internal token `0x517`,
but the observed investment sign-in request is produced by the row state machine
at `0x00294100 -> 0x00412044`, which loads literal generated token `0x1f7`:

```text
0x0029420c calls 0x00412044
0x00412090 li r5,0x1f7
```

The live encrypted BAP `0x0a` payload begins with wire bytes `01 f7`, matching
the `0x00412044` path. Treat `0x00429df8` as a separate `0x0a` family path
until runtime proves it participates in the stage-19 investment flow.

The generic response path around `0x004181cc..0x00418270` parses received
payloads through the local table entry associated with the in-flight request.
For the queued idx-1 `0x0a` request, the response-id vslot `+0x18` returns
`0x0b`, and the queued consumer `0x004182c8` parses that id before calling the
field-2 completion handler. This corrects the earlier same-id assumption: a
plain/generated same-context BAP `0x0a` reply exercises the immediate field-1
route, while the queued field-2 completion route expects BAP id `0x0b`.

The Go server now implements `-bap-0a-response`:

```text
off              do not respond
echo             same id/context, response payload equals the client request payload
zero16           same id/context, 16 zero bytes
token1f7-zero8   same id/context, schema token 0x01f7 plus eight zero bytes
token1f8-zero8   same id/context, schema token 0x01f8 plus eight zero bytes
token1f8-zero8-term same id/context, 0x01f8 plus eight zero bytes and one terminal bit byte
token1f7-msg0-handle1-raw8-term same id/context, 0x01f7 plus a candidate message-type/handle body
token1f7-msg0-handle1-raw9-term same id/context, 0x01f7 plus a shifted candidate message-type/handle body
hex:<payload>    same id/context, literal response payload bytes for bounded parser trials
id0b-token1f7-msg0-handle1-term same context, BAP id 0x0b, direction-1 0x1f7 parser probe
id0b-hex:<payload> same context, BAP id 0x0b, literal response payload bytes
```

The default is `off`, because both same-id trial payloads tested so far are
invalid:

```text
echo             immediate BAP/lobby disconnect, stage-24 cleanup +0x494 = 0xa0
zero16           immediate BAP/lobby disconnect, stage-24 cleanup +0x494 = 0xa0
token1f7-zero8   immediate BAP/lobby disconnect before first keepalive; visible centipede
token1f8-zero8   immediate BAP/lobby disconnect before first keepalive; visible centipede
token1f8-zero8-term immediate BAP/lobby disconnect before first keepalive; visible centipede
```

Same-id `0x0a` is still useful as a direct parser/field-1 diagnostic, but it is
not the queued stage-19 completion id. The live request payload captured on
2026-05-10 was:

```text
01 f7 52 50 43 53 33 5f 37 4b 43 4a 30 55 49 55 63 55
00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00
c3 84 73 a5 3c 17 a7 9e 00
```

Interpreting the first two bytes as schema/token `0x01f7`, the next 16 bytes
are the local label string `RPCS3_7KCJ0UIUcU`, followed by zeroed fields and a
trailing packed/nonzero region. A temporary length-prefix diagnostic was tried
and removed; this should be treated as a structured request object, not as a
length-prefixed blob.

The client-side generator for this request is `0x00412044`. It looks up
generated token `0x1f7`, prepares a local object through `0x00b5f70c`, then
enqueues it through `0x00414da4`. `0x00b5f70c` uses schema global
`*(0x017aa7b4)` and copies a 0x30-byte local object into the encoded outgoing
object. The adjacent generated path at `0x004121a0` uses token `0x1f8`.

The `0x0a` response parser goes through `0x00419f54 -> 0x00b4e444`. It reads a
16-bit generated token from the wire, resolves the generated schema object, and
writes a compact decoded result object. The 16-byte decoded result is not the
wire body. If the parse succeeds, the decoded result can flow through
`0x0051b97c -> 0x0051cd48 -> 0x0086c154`, which is the same generated callback
dispatch machinery that can invoke the investment callbacks. The remaining task
is to encode a valid generated response object selecting entry 18, not to append
zero padding after `0x01f7` or `0x01f8`.

The token-registry direction is now bounded more tightly. The outbound
`0x00412044` request builder calls token-manager vslot `+0x130`
(`0x001bbe58`) with internal token `0x1f7`; that function scans the table
returned by vslot `+0xe4` and returns the local 16-bit entry whose entry token
matches. The inbound `0x00b4e444` response decoder reads a 16-bit wire token,
calls `0x00b602fc` to scan the same registry through vslot `+0x1f0`, and maps
the wire token back to a local entry index before decoding. The same-id `0x0a`
parser wrapper `0x00419f54` passes decode direction `0`, so the resolved
descriptor's `+0x0c` schema slot is used. The first two response bytes choose a
registry descriptor, but the useful dispatch row is still selected by the
decoded object contents, not by the raw token value alone.

A corrected stage-19 runtime dump shows the exact descriptor selected by the
live `0x1f7` request. The token-manager object is still
`*(0x0175cbcc) = 0x43f10d00`, but the descriptor table is reached by resolving
the manager's encrypted inner pointer at `tm+8` and then the encrypted
`inner+0x20c` table pointer:

```text
tm+8 -> inner 0x80076f40
inner+0x20c -> descriptor base 0x80206ee0
table = 0x80206eec
count = 0x42
row_offset = 0x10
row(i) = table + row_offset + i*0x24
desc(i) = row(i) + 0x14
```

Local descriptor `0x30` is the live same-id `0x0a` response descriptor:

```text
idx 0x30 desc=802075d0:
  word0 0x0c662090
  word1 0x00000000
  word2 0x01f70000  # wire hword 0x01f7
  word3 0x80801726  # decode-direction-0 schema
  word4 0x80801825

idx 0x31 desc=802075f4:
  word2 0x01f80000
  word3 0x808017ce
  word4 0x80801845
```

For same-id `0x00419f54 -> 0x00b4e444`, decode direction is `0`, so a direct
field-1 diagnostic body after `01 f7` must encode schema `0x80801726`. The
previous raw
`01 f7 ... message bytes ...` trials selected the correct descriptor but did
not encode that schema, which explains the immediate BAP/lobby disconnects.
For queued BAP id `0x0b`, the parser wrapper is `0x0041a00c`, which passes
decode direction `1`; descriptor word4 (`0x80801825`) is the schema slot for
the `0x01f7` response payload.

First-level inspection of `0x80801825` currently maps the generated-completion
payload as:

```text
field 0: object+0x00, status enum, 4 bits at runtime
field 1: object+0x08, type 0x06, 64-bit scalar
field 2: object+0x10, type 0x09, 32-bit scalar
field 3: object+0x14, type 0x09, 32-bit scalar
field 4: object+0x18, nested 0x80801941, no presence flag
```

The `0x80801796` descriptor instances inspected around this table were
misleading: one local view appears to have zero fields, but runtime traces prove
the leading field consumes a 4-bit status enum. Encoded value `1` decodes to
success status byte `0`, encoded `0` leaves the decoded message status at
`0xff`, and encoded `5` decodes to status `4`. The built-in
`id0b-token1f7-msg0-handle1-term` diagnostic therefore emits:

```text
01 f7
10 00 00 00 00 00 00 00 10 00 00 00 00 00 00 00
00 00 00 00 00 00 00      # status=success, field1=1, field2=0, field3=0,
                          # absent 0x80801941 bits + parser-overrun pad
```

This remains a parser-boundary probe, not protocol proof. The unresolved part
is whether the selected `0x80801941` nested descriptor is the zero-field view or
the six-field optional view seen elsewhere in the binary.

Historical result: the older short `id0b-token1f7-msg0-handle1-term` probe,
which omitted the 4-bit success status and parser-overrun pad, disconnected
immediately after the generated BAP id `0x0b` response was sent. The corrected
status/padded version now parses and runs through the promotion helper update
path, but still closes later at the route-enabled gate. A follow-up `id0b-echo`
diagnostic, which reused the exact client request payload under response id
`0x0b`, also disconnected immediately, so the generated completion body is not
a simple echo of the request object.

A narrower `id0b-token1f7-request-id-term` diagnostic copied only the three
identity-looking fields from the live request under schema `0x80801825`:

```text
01 f7
15 25 04 35 33 35 f3 74 b4 34 a3 05 54 95 56 35
50 00 00 00 00 00 00       # status=success, request identity fields bit-packed,
                           # absent 0x80801941 bits + parser-overrun pad
```

Historical runtime result: the old unstatused/unpadded identity-only variant
was invalid. `.d1/logs/server-id0b-request-id-20260510-192707.log` reached the
same clean bootflow point, queued the 19-byte payload, sent BAP id `0x0b`
context `3` after the first `0xfa` keepalive, then BAP/lobby closed
immediately at `2026-05-10T19:28:11.960-07:00`. A later unstatused request-id
probe decoded status `4`, which explains that early exit. The corrected
status-encoded request-id variant has not replaced the `msg0-handle1` baseline;
the current blocker after the corrected baseline is route-enabled mode.

A repeat run sampled the investment manager flags after centipede:
`.d1/logs/server-id0b-request-id-flags-20260510-193539.log`,
`.d1/screenshots/rpcs3-20260510-193711.png`. The client sent and received the
same generated BAP id `0x0b` payload, then BAP/lobby closed at
`2026-05-10T19:36:43.117-07:00`. PINE reads after the failure showed
`manager+0x12c == 0` and `manager+0x12d == 0`. That means the payload likely
fails before `0x00295794` executes its message-type error branches; it is not
merely reaching the promotion helper with the wrong `message[0]`.

Static schema inspection currently maps the first level of `0x80801726` as a
single nested field:

```text
0x80801726 root at 0x00fc426c:
  count 1, stride 0x30
  field 0: object+0x00, nested 0x80800b1a, no presence flag
```

The referenced `0x80800b1a` schema appears in multiple roots. The instance
adjacent to `0x80801726` expands to a nested `0x8080148a` object at object
offset `0x00`, then scalar-like data around offsets `0x18`, `0x20`, and
`0x24`. A separate `0x80800b1a` root at `0x010060f4` has a clearer two-field
shape:

```text
0x80800b1a root at 0x010060f4:
  count 2, stride 0x30
  field 0: object+0x00, nested 0x808043c6, no presence flag
  field 1: object+0x28, type 0x0a, 64-bit scalar, no presence flag
```

`0x808043c6` is a 0x24-byte identity-like schema made of byte-width scalar
fields. This explains why the live request body after `01 f7` looks like a
36-byte local identity/string object followed by an 8-byte nonzero field and a
terminal bit byte. The adjacent `0x8080148a` at `0x00fc42b8` is the next
generated descriptor header after the `0x80801726` field block, not the nested
root for this path.

The structurally valid body template is therefore:

```text
01 f7
<36 identity/body bytes>
<8 scalar bytes>
00  # no-extension flag bit, byte-aligned in this schema
```

It does not mean the response can echo the request. A delayed echo trial after
the `0x7b` status-2 row-prep push was rejected with an immediate BAP/lobby close
and visible `centipede`. The response needs different semantic selector/span
contents; another concrete payload trial is guessing unless the values are tied
to the generated entry-18 dispatch path and the status-2 investment row
identity.

Do not confuse this token-registry descriptor table with the generated
dispatch row table rooted at `0x80076d90`/`0x80133884`. They both have 66 local
entries in this flow, but the registry table maps wire hwords to schema
handles, while the generated dispatch table maps local rows to runtime types
and callbacks. In the generated dispatch table, local row `0x30` is the row
whose runtime type is `0x8080345b` and whose callbacks include the entry-18
investment promotion path.

The generated dispatch table descriptor at `0x0125d310` points at
`0x01781f18` with 21 entries. Each entry is 12 bytes:
`{runtime_type_ptr, field_rows, row_count}`. The investment-relevant row is
entry 18:

```text
entry 18 runtime type 0x8080345b, fields 0x0125d278, count 3
  0x0174fc78 -> 0x000a62a0
  0x0174fc80 -> 0x00bb89a8
  0x0174fc88 -> 0x00bb8a40

entry 19 runtime type 0x80803418, fields 0x0125d2a8, count 3
  0x0174fc98 -> 0x000a62a0
  0x0174fca0 -> 0x00bb8b24
  0x0174fca8 -> 0x00ed5d54
```

Entry 18 uses the identity/body callbacks needed for investment sign-in.
`0x00bb89a8` copies the six-qword identity into `*(0x017ba76c)`, while
`0x00bb8a40` decodes the message-body schema `*(0x017aa7b8)` and calls
`0x00295794`, the status-2 to status-3 investment row promotion helper.

Entry selection is not driven directly by the BAP id `0x0a`, token `0x01f7`,
or the three callback spans passed to `0x0086c154`. A live initialized-memory
read showed:

```text
0x0176c1f0 -> 0x01abc8c0  # generated dispatch hash/table base
0x01879628 -> 0x00000006  # registered descriptor count
0x0187962c list:
  0x01238440
  0x0123dda0
  0x012407f0
  0x01252430
  0x0125d310  # descriptor containing entry 18/19
  0x011d7070
```

`0x00885ff8` fills `0x01781f18` from runtime schema globals and registers
`0x0125d310` by calling `0x0010df8c`. The callback resolver
`0x0086c154` then selects a function pointer from the decoded generated
object's selector fields:

```text
r3 = generated dispatch object + 0x20
r4 = span A
r5 = span B
r6 = span C

selector key  = *(u32 *)(object + 0x08)
selector bias = *(u32 *)(object + 0x0c)
tag/off pair  = result of 0x00188aa8(object)
table base    = *(0x0176c1f0)
```

The three spans are callback arguments. They do not choose entry 18. The
unresolved server-side problem is the response wire object whose decoded
selector fields resolve to runtime type `0x8080345b` and field row
`0x0125d278`.

Runtime schema reads on 2026-05-10 showed:

```text
*(0x017aa7b4) = 0x01a22068  # 0x1f7 helper path
*(0x017aa7b8) = 0x01a22078  # 0x00bb8a40 message-body schema global
*(0x017aa7bc) = 0x01a22088  # adjacent 0x1f8 helper path
*(0x017ba71c) = 0x01a3e9d8  # middle span schema
*(0x017ba76c) = 0x01a3ed58  # identity/selection object
```

The schema roots use a relative field-list pointer at `root+0x54`. Parsing the
initialized roots showed:

```text
0x1f7 root 0x00fc420c: one nested field at object offset 0x0; object stride 0x30
0x1f8 root 0x00fdb2c4: one scalar field at object offset 0x0; width 64 bits; object stride 0x08
message-body root 0x00f764dc: five fields at offsets 0x0, 0x8, 0x10, 0x14, 0x18
```

The `0x00b4e208` encoder writes the generated token, calls the schema encoder,
then writes a final extension/no-extra-data flag bit. That means the rejected
ten-byte `token1f8-zero8` payload may have ended before this terminal bit. This
does not make `0x1f8` a known-good response schema; it only gives a narrow
parser-boundary test.

The server can also delay a configured same-id `0x0a` reply until after the
first encrypted `0xfa` keepalive with:

```text
-bap-0a-trigger first-keepalive
```

This is a diagnostic only. The immediate zero-body `0x0a` responses disconnected
before the first keepalive, so they could not be combined with the known
status-2-producing `0x7b` investment row push. Delaying the response lets the
server send the first `0x7b` row-preparation push before testing a candidate
`0x0a` response payload. If a delayed payload works, the next step is to prove
whether real servers also send the response at that point or whether this is
only masking an ordering dependency in the local trial setup.

The two `token1f7-msg0-handle1-*` modes are bounded parser trials derived from
the current stage-19 promotion model, not protocol facts. They try to provide a
message type `0` plus a nonzero handle-like qword for the
`0x00bb8a40 -> 0x00295794` path after a `0x7b` push has prepared the investment
row:

```text
token1f7-msg0-handle1-raw8-term: 01 f7 00 00 00 00 00 00 00 01 00
token1f7-msg0-handle1-raw9-term: 01 f7 00 00 00 00 00 00 00 00 01 00
```

Do not broaden these into a large brute-force matrix. If both fail, return to
mapping the generated token/dispatch object that reaches entry 18.

Runtime result for both `token1f7-msg0-handle1-*` modes: rejected. With RPCS3
`Bind address` restored to `0.0.0.0`, the client reached the clean flow and
sent encrypted BAP `0x0a`:

```text
000a0000000301f752504353335f374b434a305549556355...
```

The server queued the same-id response, replied to the first `0xfa` keepalive,
sent `direct-7b-type4-snapshot`, then sent the queued `0x0a` payload. The two
tested payloads were:

```text
raw8: 01 f7 00 00 00 00 00 00 00 01 00
raw9: 01 f7 00 00 00 00 00 00 00 00 01 00
```

In both cases, the client immediately closed BAP/lobby and entered cleanup with
`stage24+0x494 = 0xa0`. A transient investment table read before cleanup showed
the `0x7b` push had begun affecting the investment table, but the invalid
`0x0a` response caused cleanup before any promotion could complete. This rules
out both handle-position candidates and reinforces that the response must be a
real generated object selected through the token/dispatch registry, not a raw
message-body fragment after `0x01f7`.

The adjacent `0x1f8` generator at `0x004121a0` uses `0x00b5f828`, whose helper
copies only 8 bytes from the local object. The server has one narrow diagnostic
mode based on that static shape:

```text
-bap-0a-response token1f8-zero8
payload: 01 f8 00 00 00 00 00 00 00 00
```

This is not the final protocol contract; it is a bounded test candidate for
whether the same-id `0x0a` parser accepts the adjacent generated response token.
The follow-up terminal-bit variant is:

```text
-bap-0a-response token1f8-zero8-term
payload: 01 f8 00 00 00 00 00 00 00 00 00
```

Runtime result: rejected. In
`.d1/logs/server-token1f8term-20260510-141312.log`, the client reached the same
flow (`/SignOn`, Demonware `/auth/`, `/m`, BAP login, `0x79`, `0x12e`) and then
closed BAP/lobby immediately after receiving the same-id encrypted `0x0a`
response with this 11-byte payload. The screenshot
`.d1/screenshots/token1f8term-20260510-141312-after.png` shows `centipede`. No
`0xfa` keepalive occurred after the `0x0a` response. This rules out the missing
terminal-bit-byte theory for raw `0x1f8` zero-body responses.

Runtime result: rejected. In
`.d1/logs/server-token1f8-20260510-135527.log`, the client accepted sign-on,
Demonware auth, `/m`, BAP login, `0x79`, and `0x12e`, then disconnected
immediately after the same-id encrypted `0x0a` response using this payload. The
screenshot `.d1/screenshots/token1f8-20260510-135527-after.png` shows
`centipede`. No `0xfa` keepalive occurred after the `0x0a` response, so no
`0x7b` push was sent. Do not keep iterating on raw `0x01f8` plus zero padding
as the stage-19 answer.

## Raw Investment Messages

Static tracing of the raw registered-message table ties two raw IDs directly to
the investment managers:

```text
0x00295a74 constructor near strings:
  0x011dd7ec "investment_user_manager"
  0x011dd804 "investment_presence_manager"

0x00295b60 register raw id 0x24 with object 0x018da7d8
0x00295b70 register raw id 0x2b with object 0x018da7dc
```

The raw `0x24` wrapper uses schema pointer `*(0x017ba7d8)` and the raw `0x2b`
wrapper uses `*(0x017ba7dc)`. The corresponding schema object tokens are:

```text
raw 0x24 schema object 0x01a3f9a8 -> token 0x99038e11
raw 0x2b schema object 0x01a3f9b8 -> token 0xdd7caa75
```

The generated investment callbacks receive already-decoded span/pointer pairs.
`0x00bb89a8` decodes an identity-like object and a `*(0x017ba76c)` object, then
copies six qwords from the first decoded object into the second object's
`+0x08..+0x30` identity fields. `0x00bb8a40` then decodes its message-body
object through `*(0x017aa7b8)` and another `*(0x017ba76c)` object, uses the
small accessor at `0x0001290c` to recover each span's data pointer, and calls
`0x00295794` when the investment manager is live:

```text
0x017aa7b8 -> object 0x01a22078
0x017ba76c -> object 0x01a3ed58 -> token 0xae1df3a3
```

`0x00295794` is the stage-19 promotion path:

```text
message[0] == 4:
  manager+0x12d = 1, which makes stage 19 clean up with param 0xa7

message[0] != 0 && message[0] != 4:
  manager+0x12c = 1

message[0] == 0:
  find an existing investment row with status 2
  compare the incoming six-qword identity with the selected identity
  set replacement row status to 3
  copy qword message+0x08 into row+0x10
  publish the updated row through 0x00295588
```

This makes raw `0x24`/`0x2b` the current high-signal area for a clean stage-19
fix. The unresolved piece is the upstream BAP/Demonware carrier that causes the
client to dispatch the decoded payload into `0x00bb8a40`.

The generic event queue consumer at `0x001e3054` first gives a registered
external handler at `DAT_018bed70` a chance to consume an event. If that handler
does not consume it, the consumer switches on event byte `event[0]` with jump
table base `0x011cb478`:

```text
0x001e30bc read event[0]
0x001e30d4 table base 0x011cb478
0x001e30ec call 0x00262a80(raw-event dispatcher)
0x001e30f4 mark event consumed without raw dispatch
```

The earlier `0x011db478` address was a `+0x10000` mistake. The real table shows
that raw/event IDs `0x24` and `0x2b` land at `0x001e30ec`, so they are allowed
to reach `0x00262a80` and the investment registered-message objects. BAP
network pushes are different: `0x0051bdf4` queues simulation event `0x12`,
which is consumed by the BAP/event handler path and applied at
`0x00824f60 -> 0x00417270`, rather than falling through the raw dispatcher.

A live PINE scan of the BAP `0x7b` parent/child descriptor table
`*(0x019068c4)` did not find `0xae1df3a3` or `0x99038e11` in the parent
child-class descriptors for parent IDs `0..15`. The previous scan also looked
for `0x72a170b6`, but that target came from the now-corrected
`0x017ba7b8`/`0x017aa7b8` address mistake. The known
type4/class2 token `0x264e4bef` appears at parent `1` class `2` and parent `4`
class `2`, matching the earlier working type4/class2 child trials. This argues
that the stage-19 promotion callback is probably not a plain BAP `0x7b` child
under the currently known parent classes.

The promotion callback itself is referenced through a generated schema/dispatch
table, not as a direct BAP state handler:

```text
0x0174fc88 OPD -> 0x00bb8a40
0x01781f18 variant table includes entry 18 -> fields at 0x0125d278, count 3
```

Entry 18's three fields are:

```text
0x0125d278 token 0xb114e44c, flags 0x01000001 -> OPD 0x0174fc78 -> 0x000a62a0
0x0125d288 token 0xcd5140f9, flags 0x03000001 -> OPD 0x0174fc80 -> 0x00bb89a8
0x0125d298 token 0xcd5140f9, flags 0x03000001 -> OPD 0x0174fc88 -> 0x00bb8a40
```

This is the strongest current hint that the missing stage-19 message is a
data-driven profile/investment notification carried by some BAP/app layer, not
a hard-coded BAP id like `0x7b` by itself.

Because BAP id `0xa1` is a state-table handler with a variable-blob parser and
it calls into the BAP app/update path (`0x0051c3b8 -> 0x00414da4`), the server
has a narrow diagnostic mode for the next runtime check:

```text
-bap-push-mode direct-7b-type4-snapshot-a1-emptyblob
```

It sends the known status-2-producing `0x7b` type-4 snapshot, followed by a
parser-valid empty kind-2 `0xa1` blob:

```text
02 00 00 00 00 00 00 00 00
```

This is only a carrier probe. It should either be replaced with a real
notification payload once the table walker is mapped, or removed if runtime
shows it disconnects or has no useful effect.

Runtime result: the empty `0xa1` blob had no useful effect. Sent after the
known status-2-producing `0x7b` snapshot on the first `0xfa` keepalive, it did
not immediately hard-fail the parser, but the client still closed BAP/lobby a
few seconds later with visible error `chicken`. PINE showed manager cleanup
`0xa1`, stage 19 still at local `7` with `+0x34 == 2`, and stage 24
`+0x494 == 0xa1`. Treat this as evidence that a real `0xa1` body, if `0xa1` is
involved at all, must carry a structured app/update notification rather than an
empty variable blob.

## Raw Event Queue / Registered Message Probe

The raw registered-message dispatcher is downstream of decoded simulation-event
queues, not the same layer as bdLobby type-2 outer pushes or direct BAP push
ids. Current static landmarks:

```text
0x001e3200  generic event enqueue/allocation helper
0x001e3510  generic event submit helper
0x001e3054  processes one queued raw message and switches on msg[0]
0x001e30ec  accepted switch cases call 0x00262a80(msg)
0x00262a80  registered raw-message table lookup and handler call
```

`tools/patch_eboot.py --patch-raw-event-queue-markers` records these boundaries
under marker tags `0x0dd0` through `0x0dd4`. Combine it with
`--patch-bap-push-dispatch-markers` when testing whether a candidate server push
both enters the live BAP push handler and later materializes as a queued raw
`0x1d`/`0x1e` registered message.

## BAP Parser/State Dispatch Lead

The BAP parser/state path has two related registration tables:

```text
0x0051c1e0 initializes state-handler object pointers at 0x0190ae0c...
0x0051b460 initializes a larger parser/object pointer table at 0x0190ad84...
0x0051b448 indexes a pointer table at 0x01760194
```

Runtime mapping previously identified the smaller state-handler table order:

```text
0x017601f8[0]  -> id 0x7b
0x017601f8[1]  -> id 0x7c
0x017601f8[2]  -> id 9
0x017601f8[3]  -> id 0x1b
0x017601f8[4]  -> id 0xa0
0x017601f8[5]  -> id 0xa1
0x017601f8[6]  -> id 0x64
0x017601f8[7]  -> id 6
0x017601f8[8]  -> id 8
0x017601f8[9]  -> id 0x12d
0x017601f8[10] -> id 0x14
0x017601f8[11] -> id 0x1c
```

The larger table beginning at `0x01760194` is also indexed through
`0x0051b448`. The high-signal entries are now mapped enough to identify the
generic `0x0a` family:

```text
idx 00: objptr 0x0190ad88, vtable 0x012bc9a0
  id slot returns 0x0a
  sibling id slot returns 0x0b
  generic helpers 0x0051b908 / 0x0051b97c / 0x0051b9d8

idx 01: objptr 0x0190ad84, vtable 0x012bc968
  id slot returns 0x0a
  sibling id slot returns 0x0b
  generic helpers 0x0051b908 / 0x0051b97c / 0x0051b9d8
```

Other nearby rows from the same pass:

```text
idx 02 id 0x06/0x07       idx 03 id 0x07
idx 04 id 0xa1/0xa2       idx 05 id 0xa2
idx 08 id 0x6e/0x70       idx 15 id 0x12/0x13
idx 20 id 0x28/0x12e/0x12f
```

The `0x0a` family vtables feed these generic dispatch helpers:

```text
0x0051b908 -> validates parser slot through 0x00411048/0x0041109c,
              then calls 0x0051cc98.
0x0051b97c -> validates parser slot through 0x00411048/0x0041109c,
              then calls 0x0051cd48.
0x0051b9d8 -> validates parser slot through 0x00411048/0x0041109c,
              then calls 0x0051ce6c.
```

These are the strongest current candidates for the path that takes a decoded
BAP payload and turns it into data-driven callbacks. One confirmed downstream
edge is:

```text
0x0051cd48
  -> extracts up to three decoded spans via 0x00410fa0, 0x00411048,
     and 0x00412178(schema *(0x017ba71c))
  -> calls 0x0086c154(object+0x20, span_a, span_b, span_c)
```

`0x0086c154` and sibling helper `0x00886190` dynamically call a generated
callback selected through `*(0x0176c1f0)`. The promotion callback
`0x00bb8a40` is present in the generated descriptor table initialized by
`0x00885ff8`:

```text
0x00885ff8 fills table 0x01781f18
0x0125d310: table=0x01781f18, count=0x15
0x0088617c passes descriptor 0x0125d310 to 0x0010df8c
```

The current model for `0x0086c154` is:

```text
0x0051cd48 calls 0x0086c154(object+0x20, span_a, span_b, span_c)

0x0086c154:
  0x00188aa8(object) copies object+4 and derives a tag/off pair
  key     = *(u32 *)(object+0x08)
  bias    = *(u32 *)(object+0x0c)
  bucket  = key hash/split through *(0x0176c1f0)
  record  = bucket record + bias + derived offset
  target  = function pointer selected through the derived tag
  target(span_a, span_b, span_c)
```

Therefore, after `0x00b4e444` accepts a same-id BAP `0x0a` response, the
decoded response token and schema object must produce the correct dispatch
object. The callback spans are still important for `0x00bb89a8` and
`0x00bb8a40`, but they are not enough to reach those callbacks unless the
selector object first resolves to entry 18.

Follow-up disassembly tightened this boundary:

```text
0x0051b97c
  lhz decoded_result+0
  0x00411048(token) must return a valid table row
  0x0041109c(token) resolves the same token to the generated dispatch object
  0x0051cd48(dispatch_object, token, decoded_result, schema)

0x0051cd48
  span A = decoded_result+4 interpreted through schema from 0x00410fa0(token)
  span B = decoded_result+8/+0xc interpreted through *(0x017ba71c), if present
  span C = caller/schema-derived span from 0x00411048(token)
  0x0086c154(dispatch_object+0x20, span_a, span_b, span_c)
```

So the first halfword of a successful same-id `0x0a` response is not merely a
schema selector for payload decoding. It also drives `0x0041109c`, which chooses
the generated dispatch object whose `+0x20` selector is used by `0x0086c154`.
The remaining clean task is to identify the response token whose dispatch object
routes to entry 18 (`0x8080345b`) and then encode spans that satisfy
`0x00bb89a8` and `0x00bb8a40`.

This ties the stage-19 promotion callback to the generic data-driven BAP
dispatch machinery, but it still does not identify the exact BAP id or wire
shape. The next high-signal static task is to finish mapping
`0x01760194`/`0x0190ad84` entries back to concrete BAP ids, then inspect the
parser vtable slot that feeds the `0x0051b97c -> 0x0051cd48 -> 0x0086c154`
path.

## BAP Connection Manager

Global and layout:

```text
init:    0x007c6110 / 0x007c613c
global:  0x019e6e3c
size:    0x79e8
entries: 4 entries, 0x1e78 bytes each
ctor:    0x007c24d4
setup:   0x007c2720
```

`0x007c2720(entry, connection_id, context)` stores:

```text
entry+0x1114 = connection id
entry+0x10ec = context
entry+0x10f0 = current state/result, cleared during setup
```

`0x007c3080(entry, mode, envelope)` copies a 0x40-byte connection envelope into
`entry+8` and stores the caller's slot/mode at `entry+4`. It then reads the
low 32 bits of the first eight envelope bytes, effectively the word at
`envelope+4` in the currently observed wrappers:

```text
envelope+4 == 0 or 1 -> 0x007c2e04(entry, 1), then state/result 1 if ok
envelope+4 == 2      -> 0x007c2e04(entry, 3), then state/result 3 if ok
```

`0x007c2e04` is a transition helper used throughout the BAP state machine. It
is not the only state driver. The active tick/switch is at `0x007c5cf4`. The
corrected jump-table mapping is:

```text
internal state 1 -> 0x007c5b64: socket setup/bind/connect prep, then state 2
internal state 2 -> 0x007c5a04: socket readiness/options, then state 4/5/7
internal state 3 -> inline 0x007c5d70 receive/dispatch path
internal state 4 -> 0x007c57c0: queued-message/alternate transition path
internal state 5 -> 0x007c56a0
internal state 6 -> 0x007c5588
internal state 7 -> 0x007c5318
internal state 8 -> public readiness 5 / close-or-error
```

Current no-push status0 traces show the active BAP entry reaches internal state
`7` normally before stage `0x0f` selects cleanup `0xa0`:

```text
007c3110=1  setup stored state 1
007c5cb4=1  state 1 -> 2
007c5aec=1  state 2 -> 4
007c59d8=1  state 4 -> 5
007c57b4=1  state 5 -> 6
007c5694=1  state 6 -> 7
00327e34=1  stage cleanup selected
```

The obvious state-8 stores in the tick handlers were cold before cleanup, and
the slot-close helper callsite (`0x00414bd4 -> 0x007c5e34`) occurs after
`0x00327e34`. The entry-pointer trace then showed the final public readiness
`5` is still reported for the same active entry (`r31=0x405ae120` in that run)
that previously returned public `3` and hit the state-7 store. The next runtime
check is the raw `entry+0x10f0` word during those readiness returns, or the
writer that changes that same entry into public readiness `5`.

The state-1 handler `0x007c5b64` is the first confirmed socket setup path. If
the envelope flags byte at `entry+8` has bit `0x02` set, it copies
`entry+0x10` and `entry+0x14` into `entry+0x11d8` and `entry+0x11dc`; these
come from `envelope+0x8` and `envelope+0xc`. Otherwise it uses local helpers
`0x0012156c` and `0x0012157c`.

It then builds a sockaddr-like structure at `entry+0x11e0`:

```text
entry+0x11e0 = IPv4 address
entry+0x11f0 = port
entry+0x11f2 = 4 / IPv4-family marker
```

`0x001147dc -> 0x00115bb0` converts that structure into a platform sockaddr and
goes through the socket connect path. This means `envelope+0x8/+0xc`, and the
fallback helpers, are remote BAP endpoint data, not local bind data.

Default endpoint helpers:

```text
0x0012156c -> returns signon_global+0x41e4, the byte-swapped SignOn
              success.field6 IPv4 address
0x0012157c -> returns DAT_0176c550 override port if nonzero, otherwise
              signon_global+0x41e8, SignOn success.field7 as a halfword
```

Known envelope builders:

```text
0x0041481c(slot) -> zeroes a 0x40-byte stack envelope, sets flags byte only,
                    leaves envelope+4 zero, then calls 0x00414664.

0x00414774(slot, envelope) -> zeroes 0x40 bytes, stores 0 at envelope+4,
                              sets the same flag style as 0x0041481c.

0x00429be8-ish method -> chooses/saves BAP slot at object+0x58, calls
                         0x00414774, sets flag bit 0x02, stores object+0x30
                         into envelope+0x8, stores object+0x40 as halfword
                         into envelope+0xc, may set flag bit 0x10 and copy an
                         8-byte context into envelope+0x10, then calls
                         0x00414664(slot, envelope).
```

Only two callers of `0x00414664` are known so far: `0x0041481c` and the
`0x00429be8` method. Neither directly sets `envelope+4 == 2` in the observed
static path.

SignOn link:

```text
0x00126744 parses the SignOn root response.
root.field1 == 0 and root.field2 present -> 0x0012655c(signon_global, success)
success.field6 at +0x248 -> byte-swapped and stored at signon_global+0x41e4
success.field7 at +0x24c -> stored as halfword at signon_global+0x41e8
```

For the local server, to make the client connect to `127.0.0.1`, field 6 should
be encoded as `0x0100007f`, because the client byte-swaps it before storing the
network-order IPv4 value `0x7f000001`.

## Socket Frame Reader

The inbound reader around `0x007c3784` has a two-layer frame shape.

The first observed live client frame after advertising a local BAP endpoint in
SignOn was:

```text
01020000004a0019000000000a40...
```

This confirms the outer client frame starts with:

```text
+0  u8     0x01
+1  u8     0x02
+2  u32be  inner/body length
+6  body bytes
```

For the observed frame, outer length `0x4a` covered a 6-byte inner BAP header
plus a 68-byte payload:

```text
+6  u16be  BAP message id = 0x0019
+8  u32be  zero/context observed for this login message
+12 payload = 0x0a 0x40 followed by the 64-byte SignOn authority blob
```

This matches the expected first BAP login/registration send after the SignOn
success endpoint is present.

First, `0x007c3fbc` appears to read a 16-byte container header into
`entry+0x1248` while `entry+0x1230 == 2`. It then calls helpers including:

```text
0x007c743c copies the first 16 bytes into entry+0x1258
0x007c74f0 validates/allocates from entry+0x17e0, output entry+0x1394
entry+0x1240 = total container length
entry+0x1390 = entry+0x1240 - 0x10
```

When that succeeds, `entry+0x1230 = 6`.

Next, `0x007c3784` reads `entry+0x1390` bytes into the buffer at
`entry+0x1394`. Once the body is complete:

```text
copy first 6 bytes of body to entry+0x126c
0x007c7218(header_bytes, 6, out_header=entry+0x12f0)
lookup parser with 0x0041501c(message_id)
parser decoded-size vmethod -> entry+0x12ec
decode first entry+0x12ec bytes into entry+0x12f8
verify decoded first 6 bytes match entry+0x12f0
entry+0x137c = remaining payload length
entry+0x1380 = pointer to remaining payload bytes
entry+0x1230 = 7
```

`0x007c7218` treats header bytes `0..1` as a big-endian halfword BAP message
id, requires the id to be nonzero, and accepts ids `< 0x130`.

After state `7`, `0x007c3a84` continues reading `entry+0x137c` bytes into
`entry+0x1380`. `0x007c3bac` then dispatches the fully decoded message:

```text
entry+0x1384 == 1 -> tracked request handler
entry+0x1384 == 2 -> registered consumer at entry+0x10e8
```

The consumer call shape in the push case is:

```text
r3 = entry+0x10e8
r4 = entry+0x137c payload length
r5 = &entry+0x1380 payload pointer
call consumer vslot +0x04
```

This shape is consistent with the upstream route into `0x0051bdf4`, but the
exact 16-byte container header and parser-specific encoded headers are still
not fully mapped.

## Tracked Response `0x1a`

The tracked response handler around `0x007c6c64..0x007c6e70` maps a pending
request class through `0x007c6b94`; class `1` expects response id `0x1a`.

For `0x1a`, `0x0041501c(0x1a)` returns parser object `0x019067b4`. Its vtable
shape explains the response body:

```text
vslot +0x04 -> 0x00025e98 returns 2
              parser-specific header size is 2 bytes
vslot +0x0c -> 0x0041676c extracts the remaining payload
```

The status decoder object selected by `0x0051aad8(2)` reports bitmask `0x18`,
so the tracked handler checks a halfword status through vslot `+0x3c`
(`0x0051ae30`) and requires status `0xc8` / decimal `200`.

After that, the `0x1a` parser extraction function requires the remaining
payload, after the 2-byte status header, to be:

```text
+0x00  u32be payload_blob_len
+0x04  payload_blob_len bytes
```

It accepts only:

```text
remaining_payload_len <= 0x60
payload_blob_len == remaining_payload_len - 4
payload_blob_len <= 0x5c
```

The successful wire shape for the current mock is therefore:

```text
outer:
  01 02
  u32be body_len

inner:
  u16be message id = 0x001a
  u32be context/sequence = request context, currently observed as 0
  u16be status = 0x00c8
  u32be payload_blob_len = 0x50
  0x50-byte session/auth record body
```

The previous `0x1a` mock used status followed directly by a padded ASCII blob,
so the extractor would have read the first four ASCII bytes as the length
prefix and rejected the response.

Runtime result with the corrected shape:

```text
*(0x019e6e3c) = heap pointer to the 4 BAP entries
entry0+0x10f0 = 8
entry0+0x17dc = 0x25
entry0+0x1e50/+0x1e51/+0x1e61 contain copied mock blob bytes
```

So the corrected frame is accepted by the parser. The downstream state-3
handler (`0x007c57c0`) then fails semantic validation of the arbitrary session
blob:

```text
0x007c6a4c -> entry+0x1035 copied blob
0x007c75c8
0x007c75f8
0x007c7660
failure -> entry+0x17dc = 0x25, state 8
```

The next protocol requirement is a valid 0x5c-byte blob for this
`0x007c75c8/0x007c75f8/0x007c7660` path, not another change to the outer BAP
frame.

First field check inside `0x007c7660`:

```text
r4 = entry+0x1035 copied blob
r5 = *(entry+0x1035 + 0x5c)
u32 blob_len = *(entry+0x1035)
require blob_len + 4 <= r5
```

For the current parser shape, `blob_len` is `0x5c`, so the last copied word at
`entry+0x1091`-adjacent `blob+0x5c` must be at least `0x60`. The next mock
response sets that trailer word to `0x00000060`; deeper checks still likely
need real cryptographic/session contents.

Correction: `entry+0x1091` is written by the response handler as the copied
length. If the parser copies the maximum `0x60` bytes, that length write
overlaps the final four bytes of the copied record. A more coherent shape is:

```text
remaining_payload_len = 0x54
u32be blob_len        = 0x50
cipher_len            = blob_len - 0x30 = 0x20
signature offset      = blob + 0x14 + cipher_len = blob + 0x34
copied length word    = entry+0x1091, outside the copied 0x54 bytes
```

The mock now uses `blob_len = 0x50` as the next diagnostic. It still needs a
valid encrypted body and signature for `0x007c7660` to pass.

Important implementation detail: the parser length word is also the first word
of the encrypted record. The Go server must send:

```text
status(0x00c8) + u32be(0x50) + IV + ciphertext + HMAC
```

Do not send `status + u32be(0x50) + sessionRecord`, where `sessionRecord` also
starts with `u32be(0x50)`. That duplicate-length shape shifts the IV by four
bytes and truncates the HMAC tail; a preserved-failure diagnostic confirmed it
still ends in BAP error `0x25`.

With the corrected single-length shape, the unmodified crypto path accepts the
`0x1a` response and the client sends the next observed BAP frame:

```text
010100000016c3486628987510353689c5b060be6285b504eb4e1518
```

This is an outer prefix `01 01` frame with body length `0x16`. The current
server does not yet parse it. Runtime then reports BAP error `0x0b`, so this
post-session container is the next protocol blocker.

Disassembly and a Go AES-GCM regression test identified this `01 01` frame as
an encrypted BAP request:

```text
outer:
  01 01
  u32be body_len
body:
  16-byte AES-GCM tag
  encrypted inner BAP bytes
```

The session setup call is `0x007c7550(entry+0x17e0, plaintext+0x0c,
plaintext)`, which reaches `0x00b0cd30`. With the current mock plaintext:

```text
nonce base = plaintext[0x00:0x0c] = "d1-local-bap"
AES key    = plaintext[0x0c:0x1c]
client transmit nonce = nonce base with the last byte XOR 1
server transmit nonce = nonce base
```

The first observed `01 01` frame decrypts to:

```text
00 79 00 00 00 01
id      = 0x79
context = 1
payload = empty
```

`0x007c6b94` maps request class `3` to response id `0x7a`. Parser `0x7a` is
status-only, so the server should answer with encrypted inner bytes:

```text
00 7a <same u32 context> 00 c8
```

After that response is accepted, the next observed encrypted request is:

```text
id      = 0x12e
context = 2
payload = 40 bytes of NAT/address data
```

`0x007c6b94` maps request class `4` to response id `0x12f`. Parser `0x12f` is
also status-only, so the current server answers:

```text
01 2f <same u32 context> 00 c8
```

The next observed encrypted request is:

```text
00 fa <same u32 context>
```

`0x007c6b94` maps request class `2` to response id `0xfb`. Parser `0xfb` is
status-only, so the current server answers `00 fb <context> 00 c8`.

Crypto interpretation from the local mock keys:

```text
SignOn success field 2 -> 16-byte "d1-local-token-b"
  used by 0x007c75f8 -> 0x00b0ca68 as the AES object key

SignOn success field 3 -> 16-byte "d1-local-token-c"
  used by 0x007c75f8 -> 0x00b0d280 as the HMAC object key
```

`0x007c7660` first verifies:

```text
HMAC-SHA256(record[0 : 0x14+cipher_len]) == record[0x14+cipher_len : +0x20]
```

through `0x00b0d33c`, then decrypts the ciphertext through `0x00b0cb30` and
checks PKCS#7-style padding on the plaintext. The current Go mock generates
AES-128-CBC ciphertext and an HMAC-SHA256 signature with these local SignOn
keys.

## Outgoing Client Messages

One endpoint-like parser exists near the outgoing-message helpers but is not
yet tied to the BAP connection-manager envelope:

```text
0x0042a5a0(object, bytes, length)
  requires length == 0x10
  copies the first 16 bytes to object+0x18..0x27
  passes bytes+8 and low16(bytes+0xc) to 0x001dac14(object+0x28, ip, port)
  sets object+4 = 2
```

This may be a remote endpoint parser, but the surrounding vtable/global cluster
appears separate from the `0x01906780` BAP wrapper. Treat it as a lead, not a
confirmed BAP socket source.

The outgoing helper around `0x0042a34c` builds an application payload shape:

```text
+0   u8     0x01
+1   u32be  message id/type
+5   u32be  payload length
+9   u32be  request/sequence/context
+13  bytes  caller payload
```

It then calls:

```text
0x00414da4(slot, 0x11, header_struct, payload, payload_len+13, context_u64)
```

Outgoing BAP generators seen so far:

```text
0x007c648c -> BAP id 0x19
0x007c668c -> BAP id 0xfa, class/type 2, payload sentinel 0xdeadbeef
0x007c6794 -> BAP id 0x79, class/type 3, payload sentinel 0xdeaddead
0x007c689c -> BAP id 0x12e, class/type 4-ish, about 0x28-byte payload
```

## Raw Message Producers Needed Later

Registered raw-message table:

```text
0x01743c20 -> parser 0x00eb4c64, callback 0x00828844  // msg 0x19
0x01743c30 -> parser 0x00eb4cc4, callback 0x00828878  // msg 0x1a
0x01743c40 -> parser 0x00eb4d1c, callback 0x008288d0  // msg 0x1b
0x01743c50 -> parser 0x00eb4dc8, callback 0x00828908  // msg 0x1c
0x01743c60 -> parser 0x00eb4e20, callback 0x00828938  // msg 0x1d
0x01743c70 -> parser 0x00eb4e78, callback 0x00828974  // msg 0x1e
0x01743c80 -> parser 0x00eb4ed0, callback 0x008289b4  // msg 0x1f
```

Effects:

```text
raw msg 0x1d -> 0x00828938 -> 0x00303ef8(msg[0], msg[1], msg[2])
  writes account_record+0x8a0 = 6 and calls 0x0030ad38(selector1, selector2)

raw msg 0x1e -> 0x00828974 -> 0x003052cc(msg[0], msg[1], msg[2], msg+0x10)
  allocates/binds live profile object through 0x003050dc
  stores handle at account_record+0x8e0 and clears account_record+0x8e4
```

The stage-35 wait consumes selected character/investment state, including:

```text
FUN_003174c8(0) + 0x7f8 -> FUN_00eb1cc8() -> lhz +0
0x00329928 FUN_00287f18()
0x00329938 FUN_002885b0(out, investment_mgr, selected_halfword)
0x00329950 reads record+0x28
0x00329958 FUN_001f3a90(out, FUN_001f3a84(), &record+0x28)
0x0032995c..64 require lookup result != -1
```

The live active stage-35 tick first uses the profile selected-data wrapper,
not the `0x00329908` sibling state machine:

```text
0x00329170 FUN_003174c8(0)
0x00329178 wrapper + 0x7f8       // profile+0x6ba8 selected-data wrapper
0x0032917c FUN_00eb1cc8(wrapper) // returns wrapper+0xd8 if wrapper+0xd0 valid
0x00329188 selected id
0x00329194 selected variant
0x003291a4 FUN_0041eec8(global_selected, packed_id_variant, 1)
0x003291ac FUN_00322fb8(selected_data)
0x003291b0 FUN_00320358(0, 0x1a, 5)
```

The latest diagnostic proof seeded both selected wrappers and a type4/class2
row successfully, but the game still looped on the black loading screen. Treat
wrapper validity as necessary but not sufficient.

## Demonware 210 Is Not The BAP Transport

Encrypted Demonware 210 type-2 records route to `0x00a33b50`, the bdLobby outer
push dispatcher. Its first field is a typed u32:

```text
08 <u32le outer_push_event_type>
```

Explicit valid outer event ids include `0x1d` and `0x1e`, but those are not the
raw-message ids above. Static tracing found no path from `0x00a33b50` to:

```text
0x001e3054, 0x001e34ac, 0x001e3510, 0x00262a80, 0x0051bdf4, 0x00824d18
```

The earlier `0xab` experiment was therefore the wrong layer: `0xab` is the BAP
handler/registration id returned by `0x0041a078`, not a bdLobby outer event id.

## Demonware Lobby Service 0x8a Task 9

The character-list UI path issues a bdLobby service task through
`FUN_007bb6b4`. The observed decrypted request payload is:

```text
8a0309100008091759300a000000000000000009000000000000000000
```

Current field interpretation:

```text
service id      0x8a
task id         9
list key        0x30591709
object fields   zero-ish placeholder payload
```

Generic pending-task completions use encrypted 210 message type `0x05`, not a
typed 210 message type `0x01` service reply. The accepted empty completion
payload is:

```text
u64le(transaction_id) || 08 <u32le result_count>

0100000000000000 0800000000  // tx=1, result_count=0
```

The Go server's generic path now sends this type-5 completion. Service `0x8a`
task `9` is configurable with `-lobby-hold-character-list-task`. Completing it
with an empty result is accepted by the task object (`status=2`, result `0`),
but `FUN_007baee4` then frees the task wrapper and clears `DAT_019d75c8`; the
stage-35 render/list helper returns result `2` and the screen remains on the
black spinner. Holding it open keeps `DAT_019d75c8=1` and render result `1`,
but also leaves the UI waiting. The same behavior holds after the synthetic
`FUN_007fd628` writer path is forced past its final lookup miss and task `9`
uses handle `6`. The remaining blocker is the account/profile list data or
stage-35 handoff state that should make the render/list entry meaningful, not
just the 210 task completion envelope itself.

Service `0x8a` task `1` is reachable once the slot table target id is `0`
(the active Demonware account index). Task `1` uses the staging object at
`slot+0x5a0`; its serialized object body uses typed signed int32 (`0x07`),
float32 (`0x0d`), string (`0x10`), and blob (`0x13`) fields. Task `9` is
different: `FUN_00a27ca4` starts the pending task but does not attach an output
deserializer with `FUN_00a35d0c`, so the client appears to treat task `9` as a
status confirmation for data already copied out of the local render-list entry.

An echo-style trial for task `1` returned a type-5 completion with result code
`0` plus the serialized request body after the leading
`8a 03 01 10 00` fields. The task completed at the wire level but did not
populate the slot staging object or character-list state. Treat task `1` as a
profile-slot service call with a non-echo response schema still unknown; it is
not currently evidence that task `9` expects a rich response body.

Static tracing later identified the small task-1 output object:

```text
FUN_00bb8e68 -> FUN_00a26de4(..., slot+0x5a0, slot+0x868)
             -> FUN_00a35d0c(task, slot+0x868, 1)
```

`slot+0x868` is a 0x0c-byte result object that consumes exactly one 8-byte
blob. The current server response is:

```text
u64le(tx)
08 01000000              # result_count = 1
08 00000000              # secondary u32
13 08 08000000 <8 bytes> # blob result object
```

This response is accepted at the task layer, but it has not made the character
list render. Keep task `0x8a/9` as an empty result completion unless a real
client output object is found; no task-9 output deserializer is currently known.

Task `0x8a/9` request serialization is narrower than the render entry itself.
The render descriptor copies six qwords from each local entry, but
`FUN_007bb6b4` stores only:

```text
object+0x08 = FUN_00113204(six_qword_stack)  # qword at stack+0x28
object+0x10 = timestamp/int from FUN_0088a70c()
```

The per-entry serializer then emits:

```text
0a <u64>  # selected item/list handle
09 <i64>  # timestamp/check value
```

Forcing the synthetic entry qwords from zero to one changed the live request to:

```text
8a0309100008091759300a010000000000000009000000000000000000
```

The UI still remained at the black loading spinner, so the remaining issue is
local render/frontend state or upstream BAP/profile data, not a missing
multi-qword task-9 response body.

The later natural-writer trial, where the client itself called
`FUN_007fd628 -> FUN_00805288` for a synthetic record, changed the same task to
handle `6`:

```text
8a0309100008091759300a060000000000000009000000000000000000
```

The server still completed task `0x8a/9` with the accepted empty type-5 result,
and the screen stayed on the black spinner. This strengthens the current model:
task `9` is keyed by a local render/list handle, while the actual visible
character-list transition depends on later local state or on richer upstream
profile/list data rather than on a task-9 response body.

Retesting the same path with BAP pushes sent on `post-nat` instead of
`first-keepalive` matters. In one `d1param39sync` run the client stopped before
the first `0xfa` keepalive, so the server never sent any configured pushes when
`-bap-push-trigger first-keepalive` was used. With:

```text
-bap-push-trigger post-nat
-bap-push-cadence burst
```

the server sent the current six-push sequence immediately after the `0x12e` NAT
report:

```text
0x1b profile buffer
0x09 selected account
0x12d activity/status
0x14 compact auth/profile bind
0x7b parent snapshot
0x7b child schema full delta
```

The client accepted enough of this to reach the natural task `0x8a/9` request
with handle `6` and the active character-list render markers, but it still
parked in stage 24's param-39 UI mask wait. This makes the remaining blocker
more likely to be frontend/content mask state, or a richer local profile/list
record consumed by that frontend path, rather than BAP push timing alone.

## Open Questions

- What populates the endpoint/envelope passed to
  `0x0041481c -> 0x00414664 -> 0x007c3080`?
- Does the endpoint come from SignOn `success.field4`, SignOn `field3` detail,
  `/m`, a Demonware task result, or a local constant?
- What is the exact 16-byte BAP container header emitted by the server?
- Which server-originated BAP ids and payload bodies are needed before raw
  messages `0x1d` and `0x1e` are emitted?

## Stage-19 `0x1f7` Response Semantics

The same-id encrypted BAP `0x0a` response token `01 f7` resolves through
`0x0041109c` to generated row `0x30`, whose runtime type is `0x8080345b`.
That is the entry-18 generated dispatch object with callbacks
`0x00bb89a8` and `0x00bb8a40`; no new response token is currently indicated.

`0x00bb89a8` and `0x00bb8a40` both call `0x0001290c` on their span argument.
For this path `0x0001290c` simply returns the span pointer at `span+4`; it does
not perform schema conversion. The primary decoded `0x1f7` object is therefore
used directly as both:

```text
identity source copied by 0x00bb89a8 into *(0x017ba76c)
message body consumed by 0x00bb8a40 -> 0x00295794
```

This explains the delayed echo rejection: the request object begins with ASCII
`R` (`0x52`), while `0x00295794` treats message byte `0` as the only promotion
path. Byte `4` sets cleanup `+0x12d`; other nonzero values set error byte
`+0x12c`.

The next focused candidate is:

```text
-bap-0a-response token1f7-msg0-id1-handle1-term
```

It encodes the full structural `0x1f7` body, not the older truncated raw body:

```text
01 f7
00 00 00 00 00 00 00 00  # message type 0 in byte 0
00 00 00 00 00 00 00 01  # qword at message+8 / identity+8
00 ...                   # remaining 20 identity bytes
00 00 00 00 00 00 00 01  # scalar at decoded +0x28
00                       # no-extension bit
```

This is still a diagnostic candidate, but it is tied to the real entry-18
callback semantics. If it fails, the next likely unknown is the selected
identity object returned by `0x00298774`/`DAT_018ea990`, not the response token
or the outer `0x1f7` schema.

Runtime result on 2026-05-10: rejected. The client closed BAP and the
Demonware lobby immediately after the delayed `0x7b` snapshot and this queued
same-id `0x0a` response; screenshot
`.d1/screenshots/rpcs3-20260510-174843.png` showed `centipede`. Do not retry
the all-zero identity plus qword-1 body as a likely fix. The next unknown is
the route that invokes the field-2 selector for `0x00bb8a40`.

Follow-up static pass confirmed `0x0086c154` selects exactly one generated
field callback. The same-id encrypted BAP `0x0a` slot-3 path
`0x0051b97c -> 0x0051cd48` passes `dispatch_object+0x20`, whose live object
for row `0x30` is:

```text
8080345b 00000001 80a583df 00000050
```

The first word selects generated entry 18 and the second word selects field
index 1:

```text
0x0125d288 -> OPD 0x0174fc80 -> 0x00bb89a8
```

`0x0086c154` has a single indirect call site and no loop over the three fields.
The promotion callback would be selected by the adjacent field-2 object at
`dispatch_object+0x34`:

```text
8080345b 00000002 ...
0x0125d298 -> OPD 0x0174fc88 -> 0x00bb8a40
```

The sibling helper `0x0051ce6c` dispatches through that selector. The next
clean protocol task is to identify the BAP/raw carrier that reaches
`0x0051ce6c` or another equivalent field-2 dispatch, not to keep changing the
outer `0x1f7` response body.

## Stage-19 Table-Index Dispatch Split

`0x00414da4` preserves its `r4` argument as a local table index and passes it to
`0x00417f30`. `0x00417f30` then calls `0x0051b448(index)` and uses the returned
object's vtable to decide whether a decoded message is processed immediately or
queued as a simulation event.

The important split for the `0x0a`/investment family is:

```text
idx 0 -> object 0x0190ad88, vtable 0x012bc9a0
  id slot returns 0x0a
  vslot +0x0c -> 0x0007de30 returns 0
  path stays immediate and reaches the same-id response field-1 selector

idx 1 -> object 0x0190ad84, vtable 0x012bc968
  id slot returns 0x0a
  response-id slot +0x18 returns 0x0b
  vslot +0x0c -> 0x000a62a0 returns 1
  path queues through 0x008244d0
  queued consumer 0x004182c8 calls vslot +0x2c
  vslot +0x2c -> 0x0051b9d8 -> 0x0051ce6c -> field-2 selector
```

This makes table index `1`, not just BAP id `0x0a`, the natural route to
`0x00bb8a40`. The same-id encrypted `0x0a` response trials reached the direct
field-1 selector (`0x0051b97c -> 0x0051cd48`) and therefore could copy identity
state but could not promote the status-2 investment row on their own. The
queued completion candidate is now BAP id `0x0b` with the same request context
and a generated payload that decodes through the direction-1 `0x01f7`
descriptor schema (`0x80801825`).

The xrefs into `0x00414da4` also explain why the previous `0xa1` empty-blob
trial was not a route to promotion:

```text
0x0051c520  BAP 0xa1 handler passes table idx 5
0x0051c674  sibling BAP handler passes table idx 9
```

Neither is the queued idx-1 `0x0a` family object.

The stage-19 request builder is the high-signal idx-1 caller:

```text
0x00294100 -> 0x00412044
0x00412090  li r5,0x1f7
0x00412188  li r4,1
0x00412194  bl 0x00414da4
```

`0x00294100` is also the clearest status-state map for this stage. It scans the
single investment row and branches on the row's leading status byte:

```text
status 0: no active row; wait
status 1: build/send the 0x1f7 idx-1 request through 0x00412044,
          then copy the row locally as status 2
status 2: request is in flight; wait for promotion
status 3: ready path; consume the row's handle/data and publish local state
```

That makes the encrypted BAP `0x0a` request the client's real stage-19 request,
not just a random keepalive-side probe. The server-side response needs to
complete/promote that in-flight row from status `2` to status `3`.

The adjacent generated handler uses the direct idx-0 route:

```text
0x004121a0
0x004121ec  li r5,0x1f8
0x004122cc  li r4,0
0x004122d8  bl 0x00414da4
```

Other idx-1 generated callers found in the same table family are:

```text
0x004115f4 token 0x068 -> idx 1
0x00411750 token 0x069 -> idx 1
0x004119f4 token 0x131 -> idx 1
0x0041258c token 0x2bd -> idx 1
0x004126e8 token 0x2be -> idx 1
```

They share the same pattern: build a generated local object, ask the
token-manager vslot `+0x130` for the wire halfword, require
`FUN_00414540(0) == 3`, and call `0x00414da4` with table index `1`. The
stage-19 live path is still the `0x1f7` caller above, but these siblings are
useful for understanding the broader queued-message family.

Follow-up static work confirms the queued completion route really is BAP id
`0x0b`, not a same-id `0x0a` response:

```text
0x004182c8
  object = 0x0051b448(idx)
  response_id = object.vslot+0x18()      # idx 1 returns 0x0b
  parser = 0x0041501c(response_id)
  parser.vslot+0x0c(payload, len, out)   # 0x0b direction-1 generated decode
  object.vslot+0x2c(...)                 # idx 1 field-2 dispatcher
```

The relevant `0x0b` parser vtable starts at `0x01728688`. Its parse slots are
the direction-1 wrappers:

```text
0x00419fd8 -> 0x00b4e208(..., direction=1)
0x0041a00c -> 0x00b4e444(..., direction=1)
```

`0x00b4e444` first reads a 16-bit token from the payload. For the live
stage-19 request this is `0x01f7`; descriptor row `0x30` maps decode direction
1 to schema token `0x80801825`.

## Generated 0x0b Completion Schema

The static `0x80801825` root at `0x00f7653c` has object/stride size `0xe0`:

```text
field 0: +0x00 nested 0x80801796, runtime status enum
field 1: +0x08 type 6/u64
field 2: +0x10 type 9/u32
field 3: +0x14 type 9/u32
field 4: +0x18 nested 0x80801941
```

Static descriptor views around `0x80801796` are inconsistent; the local inline
view looked zero-field, but runtime is authoritative here. The first 4 bits are
a status enum: encoded `1` produces decoded `message[0] == 0`, encoded `0`
leaves `message[0] == 0xff`, and encoded `5` produces `message[0] == 4`.

The selected `0x80801941` root at `0x01100030` has object/stride size `0xc8`.
Static field entries are:

```text
field 0: +0x00 tag 0x00 typeword 0x06010000, type 6/u64, bits 0x40
field 1: +0x08 tag 0x01 typeword 0x06010000, type 6/u64, bits 0x40
field 2: +0x10 tag 0x03 typeword 0x01010000, nested 0x808045f0
field 3: +0x3c tag 0x04 typeword 0x01010000, nested 0x808046e7
field 4: +0x90 tag 0x2d typeword 0x01010000, nested 0x808047ad
field 5: +0xc4 tag 0x2e typeword 0x09010000, type 9/u32, bits 0x20
```

A structurally minimal absent `0x80801941` trailer is six zero presence bits
plus the generated decoder's trailing no-extra-data bit. Runtime tracing showed
the direction-1 decoder starts the selected schema at bit `0x40` and reads
through bit `0xba`, so the status-stripped parser payload must be at least 24
bytes (`0xc0` bits). The server pads this absent trailer with five additional
zero bytes to avoid the `0x00b0ddd0` bitstream-overrun rejection.

The minimal structural `0x0b` payload after the token is:

```text
01 f7
10 00 00 00 00 00 00 00 10 00 00 00 00 00 00 00
00 00 00 00 00 00 00      # status=success, field1=1, field2=0, field3=0,
                          # absent 0x80801941 bits + parser-overrun pad
```

The status-wrapped default server mode sends:

```text
00 c8 01 f7
10 00 00 00 00 00 00 00 10 00 00 00 00 00 00 00
00 00 00 00 00 00 00
```

The current trace-positive statusC8/keyed server mode is:

```text
id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-term

00 c8 01 f7
10 00 00 00 00 00 00 00 10 00 00 00 00 00 00 00
08 1f ff ff fb ff ff ff ff ff ff ff f8 00 00 00 00 00
```

This shape preserves the generated schema gate and promotion path, calls the
type-5 lookup, and avoids the descriptor-missing branch.

Runtime now confirms parser vslot `+0x0c` returns true, object vslot `+0x2c` is
called, and `0x00295794` is reached. With the status enum set to success,
`0x00295794` avoids its nonzero-status exits and reaches candidate lookup,
identity/update handling, route tick, and the source-ready predicate. BAP/lobby
still closes shortly after because the later type-`0x11` router sees
source-ready true but route-enabled false (`0x00419df0 r3=0`) and selects the
fallback route instead of the generated-completion route.

That marker now exists as `tools/patch_eboot.py
--patch-bap0b-completion-markers`. It writes to `0x01a72f60`:

```text
+0x00 last tag:
      0x0b10 inbound response path entered
      0x0b11 response-path state gate reached
      0x0b12 inbound response payload parsed
      0x0b13 decoded event applied through 0x00417740
      0x0b01 queued-completion parser boundary
      0x0b02 queued-completion dispatcher returned
      0x0b03 promotion helper entered
+0x04 parser return
+0x08 parser consumed length
+0x0c dispatcher return
+0x10..+0x28 r3..r9 at 0x00295794 entry
+0x34 response-path manager state
+0x38 inbound response parser return
+0x3c inbound response consumed length
+0x40 decoded event table index
+0x44 decoded event payload length
+0x48..+0x60 r4..r10 before 0x00417740
+0x64/+0x68 inbound response entry r3/r4
+0x6c 0x00417740 return
```

Runtime with `EBOOT.d1bap0bmark.elf` and server mode
`id0b-token1f7-msg0-handle1-term` reached SignOn, bdAuth, lobby auth, `/m`,
BAP login/NAT, sent BAP id `0x0b` context `3`, then disconnected. The marker
result was:

```text
tag                  = 0x0b13
response_state       = 1
response_parser_ret  = 1
response_consumed    = 0x40
event_index          = 1
event_payload_len    = 0x2f
apply args r4..r10   = 0, 1, 0x40130280, 0x40, 0x40110210, 0x2f, 0x40130210
apply_ret            = 0x43db1500
queued completion    = not reached: +0x04/+0x08/+0x0c and +0x10..+0x28 stayed zero
```

This changes the next blocker. The generated id `0x0b` payload parses through
the inbound response path and becomes a table-index-1 event, but `0x00417740`
does not lead into `0x004182c8` before disconnect. The next target is the
event application/simulation queue path at `0x00417740` and its callees, not
another generated `0x80801825` payload guess.

`0x00bb8a40` does not depend on the field-1 identity-copy callback as an
external side effect. It decodes both inputs in the same field-2 callback:

```text
span A -> *(0x017aa7b8) -> message body pointer
span C -> *(0x017ba76c) -> six-qword identity object
0x00bb8a40 -> 0x00295794(investment_mgr, identity qwords, message_ptr)
```

`0x00295794` then reads `message[0]`. Value `0` is the promotion path, value
`4` sets cleanup `+0x12d`, and other nonzero values set error `+0x12c`. On the
promotion path it scans status-2 rows, compares the supplied identity, writes
the qword at `message+0x08` into the row, and promotes the row to status `3`.

So a clean server fix must reach `0x0051ce6c` or an equivalent field-2 dispatch
with both spans present. A better field-1 same-id `0x0a` response can at most
exercise `0x00bb89a8`; it cannot promote the row by itself.

### 2026-05-10 Follow-Up: Event Apply Queue State

The `--patch-bap0b-completion-markers` patch was extended to observe
`0x00417740`'s queue path without forcing any bootflow state. The latest stable
marker layout additionally records:

```text
+0x70 apply validator return
+0x74/+0x78/+0x7c primary queue count/capacity/cursor at validation
+0x80 allocation return
+0x84/+0x88 primary queue count/cursor at allocation
+0x8c commit virtual-call return
+0x90 queued row pointer
+0x94/+0x98/+0x9c optional in-function process gate/count/cursor
+0xa0/+0xa4 optional in-function process-loop type/index
+0xa8 optional final callback return
+0xac/+0xb0/+0xb4 outer dispatcher manager/row/state
+0xb8..+0xd4 queued completion entry r3..r10
+0xd8..+0xe8 readiness predicate manager/count/cursor/return
+0xec..+0x114 queue-drain entry args/counters and return/cursor
```

Two runs with the existing
`id0b-token1f7-msg0-handle1-term` response, one delayed until the first
keepalive and one immediate, produced the same marker shape:

```text
last tag             = 0x0b23
response_state       = 1
response_parser_ret  = 1
response_consumed    = 0x40
event_index          = 1
event_payload_len    = 0x2f
apply_validator_ret  = 1
apply_alloc_ret      = nonzero row pointer
apply_commit_ret     = nonzero
apply_row_ptr        = nonzero
outer_dispatch_mgr   = 0
outer_dispatch_row   = 0
outer_dispatch_state = 0
completion entry     = not reached
completion parser    = not reached
promotion helper     = not reached
```

The accepted row had the expected table index/type `1` and preserved the
original 0x2f-byte generated request context, but the normal queued completion
consumer at `0x004182c8` still did not run before the client closed BAP and the
Demonware lobby. This makes the current `id0b-token1f7-msg0-handle1-term`
payload a useful parser-boundary proof, not a valid stage-19 answer.

Static follow-up through Ghidra:

```text
0x004185b8  primary-queue readiness/age check
0x0041865c  drain one primary queue row and advance manager+0x2124
0x004188bc  move/reset primary rows and optionally mirror to secondary queue
0x00418d80  process secondary queue rows and can call 0x008248cc
0x004192c8  cleanup/reset both queues and finally clear manager+0x8c
0x00419774  returns whether manager+0x8c is nonzero
0x00419dcc  simulation event handler; chooses 0x00418530 or 0x0041849c
```

`0x004192c8` is especially important: the decompiler shows it walks the primary
queue, clears row memory, drains the secondary queue, frees `manager+0x41c0`,
and then writes `manager+0x8c = 0`. If markers are read after the centipede
cleanup, zeroed queue counters can be cleanup aftermath rather than proof the
row was never created. The stable runtime markers still prove the dispatcher
was not reached before cleanup because all entry/dispatch marker slots stayed
zero.

A broader event-handler marker was briefly prototyped around `0x00419dcc`, but
the first generated EBOOT paused RPCS3 before SignOn with an SPU fatal
(`Unknown STOP code: 0x5`). That probe was removed from `tools/patch_eboot.py`
and should not be used as evidence about the protocol. Future marker expansion
needs a smaller, separately dry-run/runtime-verified cave rather than adding
many branch sites at once.

### 2026-05-10 Follow-Up: Queue Drain Proof

A later single run with `EBOOT.d1bap0bqueue.elf` and the same
`id0b-token1f7-msg0-handle1-term` server response proved the accepted row is
also drained from the primary queue:

```text
last tag                          = 0x0b41
readiness latest manager          = 0x405b5b30
readiness latest return           = 0
drain manager                     = 0x405b5b30
drain args r4/r5/r6/r7            = 3, 0xd01927a8, 0xd01927ac, 0xd01927a0
drain entry queue count           = 1
drain entry processed cursor      = 0
drain entry queue cursor          = 0
drain return                      = 1
drain after queue count           = 1
drain after processed cursor      = 1
```

`0x0041865c` is therefore reached and returns success for this generated
`0x0b` row. The current blocker is downstream of the primary response queue:
simulation-event delivery into `0x00419dcc`/`0x0041849c`, or the actual
completion parser/dispatcher once that delivery happens. Because the final tag
can be overwritten by a later readiness poll, the next runtime read must include
the full marker window, especially `+0xac..+0xd4` and `+0x04..+0x2c`, before
claiming whether outer dispatch or completion did or did not run in that trial.

The promotion-entry marker was also corrected to preserve and record `r10`.
That matters because `0x00295794` copies `r10` into `r31` immediately after the
prologue and then reads `message[0]` through it.

Static mapping after the queue-drain proof:

```text
0x0041865c  drains one primary row into an event serialization buffer and
            advances manager+0x2124
0x004188bc  retires the processed primary row; when the row/object requires it,
            mirrors a 0x78-byte copy into the secondary queue at manager+0x21bc
0x00418d80  processes one secondary row, rebuilds the generated object, and
            calls 0x008248cc with an event struct at stack+0x78
0x008248cc  serializes/inserts simulation event type 0x11
0x00824be0  applies/decodes simulation event type 0x11 and calls 0x00419dcc
0x00419dcc  routes to 0x0041849c, which can call the queued completion consumer
            at 0x004182c8
```

The next best marker target is therefore `0x004188bc`/`0x00418d80` and the
`0x0041912c -> 0x008248cc` call, not the generated BAP payload. This should show
whether the drained primary row is mirrored into the secondary queue and whether
the simulation event type `0x11` insertion succeeds before BAP closes.

### 2026-05-10 Correction: Real Secondary Queue Processor

The previous paragraph is superseded by a later Ghidra pass and runtime marker
trial. `0x00418d80` was a bad target for the next diagnostic. Ghidra's decompile
of `0x004192c8` shows the real queue processing/cleanup function for this
manager:

```text
0x004192c8  enter queue processor/cleanup
0x00419318  primary-row pointer load path
0x00419498  primary queue drain/clear loop
0x00419510  secondary queue count check
0x00419524  secondary queue cursor load
0x00419544  secondary-row class/message id load
0x00419550  class handler lookup result
0x00419590  secondary callback target before bctrl
0x00419598  secondary callback return value
0x004196c0  secondary queue drain/clear loop
```

The latest runtime with corrected markers proved:

```text
id0b-token1f7-msg0-handle1-term parses as BAP id 0x0b
the response event is accepted as table index 1
the primary response queue drains successfully
0x004188bc retires the primary row
the row is mirrored into the secondary queue: manager+0x21b8 changes 0 -> 1
0x004192c8 did not run before RPCS3 paused on a null-PC PPU fault
queued completion 0x004182c8 and investment promotion 0x00295794 were not reached
```

That means the current blocker is no longer "can we make a parseable `0x0b`
response?" It is now either:

```text
1. the scheduler/caller that should invoke 0x004192c8 is not running before BAP
   teardown,
2. the mirrored secondary row is malformed enough that a later callback would
   jump through a null/invalid target,
3. a diagnostic marker is still perturbing state, although the latest null-PC
   fault also occurs after clean primary drain/mirror evidence.
```

For the next session, inspect callers/scheduler state for `0x004192c8` in
Ghidra before adding more server payload variants. Also build tooling to dump
the marker window with labels automatically; reading raw `read32` output by hand
is now too error-prone.

### 2026-05-10 Generated 0x0b Dispatcher Span Model

Later static inspection of the idx-1 generated completion path shows that the
`0x0b` wire body is only one of the callback inputs. The response object route
is:

```text
idx 1 response id slot -> 0x0b
vslot +0x2c -> 0x0051b9d8
0x0051b9d8 -> 0x0051ce6c
0x0051ce6c -> 0x0086c154(dispatch_object+0x34, spanA, spanB, spanC)
field-2 callback -> 0x00bb8a40
0x00bb8a40 -> 0x00295794
```

`0x0051ce6c` builds the callback spans separately:

```text
span A  generated message body decoded from the response payload
span B  optional payload span from the intermediate event object
span C  original row/header pointer decoded through the descriptor returned by
        0x00411048
```

This matters for the current minimal generated response:

```text
01 f7 00 00 00 00 00 00 00 01 00 00 00 00 00 00 00 00 00
```

That body is structurally valid for the root token `0x01f7` /
descriptor `0x80801825` and can be accepted into the queue, but it does not
directly encode the identity object consumed by `0x00bb8a40`. That identity is
expected through span C. The next protocol question is therefore whether the
server's request/response ordering leaves a valid original row/header for span
C by the time the secondary event is dispatched.

### 2026-05-10 Response Queue/Event Path Correction

Static inspection of the request/response queue path corrected one older
assumption: `0x004192c8` is not the normal generated-completion dispatcher for
the stage-19 `0x0b` response. The normal path is split into three phases:

```text
0x00414da4  original generated request setup
0x00417f30  outgoing generated request packager/dispatcher
0x004181cc  incoming response/event parser
0x00417740  accepted response queue insert
0x0041865c  queued-row serializer/drain
0x00419dcc  simulation event replay
0x0041849c  replay route for manager+0x8c == 1
0x004182c8  generated response completion consumer
```

For the stage-19 request, `0x00414da4` builds an 88-byte original request header
on stack. It copies 74 bytes from the request argument at header offset `0`, then
writes the high/low halves of the token argument into header offsets `0x50` and
`0x54`. That header becomes the original-row/span-C source for later completion.

`0x00417f30` is reached from the original generated request setup. If the idx-1
object says it needs queued handling (`vslot +0x0c -> 1`), it allocates a large
request/event object, stores:

```text
+0x00 current event/sequence from manager+0x41c4
+0x04 manager+0x90
+0x08 response id/index argument
+0x0c decoded payload handle
+0x10.. original 88-byte request header
```

and then serializes that object through `0x008244d0`. If the object does not
require queued handling, `0x00417f30` calls `0x00417740` directly with the same
original header. The inbound response/event replay path around `0x004181cc`
parses a returned event and also calls `0x00417740` with the original header and
decoded payload handle.

`0x00417740` is the queue insert function. It allocates a 0x78-byte queue row,
copies a compact row header plus the original request header into that row, and
increments the primary pending count at manager offset `0x120`. The row layout
observed from the insert/drain code is:

```text
+0x00 event sequence
+0x04 generated table index / response object id
+0x08 response id/index argument
+0x0c decoded payload handle
+0x10 allocation/helper field
+0x18 flags byte
+0x20 optional qword field 1
+0x28 optional qword field 2
+0x30 optional qword field 3
+0x38 optional u32 field 4
+0x3c optional u16 field 5
+0x3e optional blob/string field 6
+0x70 queue timestamp/sentinel
```

`0x0041865c` drains a pending row into an outgoing event. It writes the row's
generated index and response id/index back to its output parameters, serializes
the optional fields according to the flags byte at `+0x18`, stores the serialized
payload handle at the output event's `+0x80`, and advances the drain cursor at
manager offset `0x2124`.

`0x00419dcc` then replays simulation events. If the live/network gate
`0x66c1fc && 0x66c2d4` is false, it picks the per-manager instance from
global `0x019068a0 + event[1] * 16840` and calls `0x0041849c`. That route
requires manager `+0x8c == 1` before it calls `0x004182c8`. The alternate route
`0x00418530` uses a null placeholder argument in place of the manager pointer,
so it is unlikely to be the normal stage-19 promotion path.

Ghidra decompilation shows those two gates are game-instance/simulation state,
not response-body fields:

```c
0x0066c1fc:
  DAT_0197ede0 != 0 &&
  DAT_0197ede0[0x2740] != 0 &&
  DAT_0197ede0[0] == 0 &&
  DAT_0197ede0[1] != 0

0x0066c2d4:
  DAT_0197ede0 != 0 &&
  (DAT_0197ede0[0] != 0 || DAT_0197ede0[1] != 0) &&
  *DAT_0197ede4 != 0
```

The next GDB probe should read `DAT_0197ede0`, `DAT_0197ede4`, the bytes at
`DAT_0197ede0+0/+1/+0x2740`, event words `+0/+4/+8/+0xec/+0x200f0`, and
manager `+0x8c` using base `0x019068a0` at the first `0x00419dcc` hit after
sending generated `0x0b`. A hit at `0x00419dfc` means both gates were true and
the client is taking the alternate `0x00418530` path; a hit at `0x00419e20`
means fallback manager replay into `0x0041849c`. This will distinguish "wrong
replay branch" from "right replay branch but manager state rejects completion".

This keeps the current server-side question narrow: our `0x0b` payload can parse,
but the client closes before the queue/event replay demonstrably reaches
`0x004182c8 -> 0x0051b9d8 -> 0x0051ce6c -> 0x00bb8a40`. The next runtime probe
should verify the actual branch through `0x00419dcc` and the decoded event row
fields, rather than adding more guessed optional fields to `0x80801941`.

2026-05-10 runtime caveat: the first GDB probe accepted software breakpoints at
`0x00419dcc`, `0x00419dfc`, and `0x00419e20`, but none fired before the
generated `0x0b` response led to BAP/lobby close. Hardware breakpoints were
rejected by RPCS3's stub, and attaching GDB itself stops the emulator until
`continue`. This does not prove `0x00419dcc` is impossible, but it makes the
next useful reverse-engineering target the upstream event producer/decoder
around `0x00824be0` rather than more response-body guessing.

Follow-up static correction: `0x00824be0` is the type-`0x11` decode/apply side,
but the generated response path also has a serialize/local-dispatch side:

```text
0x008248cc  serializes/inserts type-0x11 object
0x008248b0  calls 0x00419d90 if serialization status is clean
0x00419d90  derives manager from object[1] through DAT_019068a0
0x004181cc  parses the generated response object when manager+0x8c == 1
0x00418270  schema parser return check
0x004182b4  call into 0x00417740 queue insert on parse success
0x00417740  queue insert
0x0041865c  primary queue drain/serialize
0x004182c8  generated completion consumer
```

This route explains why `0x00419dcc` may not be the first useful live
breakpoint for the generated `0x0b` response. The next runtime probe should use
`tools/rpcs3_gdb_probe.py response-dispatch --continue-after-hit` and capture
which of these addresses fires after the server sends the delayed `0x0b`.

The first live response-dispatch attempt was inconclusive because RPCS3's GDB
stub stopped on the recurring `SIGTRAP` at `0x000f7cf8` immediately after
continue. No watched dispatch address printed. `tools/rpcs3_gdb_probe.py` now
emits `handle SIGTRAP nostop noprint pass`; rerun the probe before treating
`0x004181cc` or `0x004182c8` as ruled out.

Practical update: GDB attach/continue is still not reliable enough on the
current RPCS3/macOS build, so the active runtime diagnostic is now
`tools/patch_eboot.py --patch-bap0b-secondary-markers`. It instruments only the
post-primary-queue area already identified as the blocker:

```text
0x004188bc  primary-row retire entry
0x00418b50  primary-row retire return/mirror result
0x004192c8  secondary queue processor entry
0x00419544  secondary row before generated handler lookup
0x00419550  generated handler lookup result
0x00419590  callback target before bctrl
0x00419598  callback return
```

Use `tools/read_bap0b_markers.py` to decode the marker window at `0x01a72f60`.
This is marker-only instrumentation; it should not be interpreted as a clean
server success path by itself.

First run of this restored marker patch hit the null-PC fault after the client
sent BAP `0x0a` but before the server sent generated BAP `0x0b`; no BAP `0xfa`
keepalive arrived to trigger the queued response. The marker window showed
`0x0b51` primary-row retire/mirror, but that cannot be attributed to the
generated `0x0b` row because the generated response had not gone out. Refine
the marker to record/predicate row identity before using the retire/secondary
markers as protocol evidence.

2026-05-10 correction after row-identity and parser-wrapper markers:

```text
server mode:
  -bap-0a-trigger immediate
  -bap-0a-response id0b-token1f7-msg0-handle1-term

observed:
  generated encrypted BAP id 0x0b context 3 is sent
  RPCS3 pauses on null-PC immediately afterward
  primary-row retire marker row contains the live outgoing 0x0a request body
  0x0041a00c BAP 0x0b parser wrapper marker does not fire
  0x004182c8 generated-completion consumer markers do not fire
```

So the current short generated `0x0b` body is **not** proven to parse or enqueue
in this clean marker-only setup. The known-good conclusion is narrower: the
client accepts the session far enough to send the real encrypted `0x0a` request,
and the server can send an encrypted BAP id `0x0b` response, but the client
faults before the static `0x0b` generated parser wrapper is entered.

Treat previous rows saying "`id0b-token1f7-msg0-handle1-term` parses/enqueues"
as historical/ambiguous until reproduced with one of:

```text
0x0041a00c parser-wrapper entry marker hit
0x004181cc response-path parser marker hit with row identity
0x004182c8 generated-completion consumer marker hit
```

The next protocol/RE target is the BAP response id dispatch layer that resolves
the received encrypted id `0x0b` to the parser OPD. A null parser object, null
OPD, or wrong table index there would explain the null-PC fault while leaving
the parser-wrapper marker untouched.

2026-05-11 parser-lookup correction: the BAP parser table itself is not the
null target for generated id `0x0b`.

Live marker values after the server sent generated encrypted BAP id `0x0b`:

```text
parser_lookup_shifted_index = 0x2c  # id 0x0b
parser_lookup_table_base    = 0x0175fba8
parser_lookup_result        = 0x01906794
parser_lookup_lr            = 0x00418ce4
```

`0x00418ce4` is in the primary queue drain path, immediately after
`bl 0x0041501c`. That caller then loads parser object vtable slot `+0`:

```text
0x00418ce0  bl 0x0041501c
0x00418ce4  lwz r4,0(r3)
0x00418ce8  lwz r4,0(r4)
0x00418cec  lwz r4,0(r4)
0x00418cf0  mtctr r4
0x00418cf4  bctrl
```

The live parser object chain is non-null:

```text
table[0x0b]      = 0x01906794
object[0]        = 0x012b9a40
vtable[0] OPD    = 0x01728688
OPD code         = 0x000614a0  # decompiles to "return 0xb"
vtable[0x0c] OPD = 0x017286a0
OPD code         = 0x0041a00c
```

So the current null-PC is not explained by a missing id-table entry or null
slot-0 OPD. The `0x0041a00c` wrapper marker also did not fire because the live
caller used slot `+0`, while `0x0041a00c` is behind another vtable slot. The
post-retire marker run then recorded that this caller and the next outer BAP
pump layer return normally:

```text
primary_drain_slot0_target        = 0x000614a0
primary_drain_slot0_ret           = 0x0000000b
primary_ret_epilogue_saved_lr     = 0x007c4950
caller_epilogue_return_r3         = 1
caller_epilogue_saved_lr          = 0x007c4de0
outer_virtual_target              = 0x004185b8
outer_virtual_ret                 = 0
outer_epilogue_return_r3          = 1
outer_epilogue_saved_lr           = 0x007c53c8
```

Current fault boundary:

```text
server sends generated encrypted BAP id 0x0b
0x00418cf4 slot-0 id method returns normally
0x007c47d8 caller returns normally
0x007c4c7c outer BAP pump caller returns normally
0x007c5318 high BAP/profile tick returns 0
0x007c5cf4 state-machine tick returns 0 with state 7
client later null-PC faults after returning to 0x00414a70
```

The next protocol/RE target is therefore the higher-level caller loop around
`0x00414a70`, not the parser table or immediate BAP retirement path. Static
context shows this loop resolves BAP/profile state-machine objects from
`manager+0x6780` and calls `0x007c5cf4` after the `0x007c5f94` and
`0x007c2b04` checks pass.

2026-05-11 scheduler correction: the fault boundary moved past the bootflow
caller loop and into normal scheduler/event processing after return to
`0x0079740c`.

The marker-only EBOOT now records scheduler callbacks. Latest live values:

```text
scheduler_global_target      = 0x00693a6c
scheduler_global_ret         = 0
scheduler_event_target       = 0x00122090
scheduler_inner_target       = 0x002fef8c
scheduler_inner_ret          = 1
bootflow_caller_epilogue_lr  = 0x0079740c
```

So the null-PC is not explained by:

```text
BAP id 0x0b parser table lookup
BAP primary drain slot-0 OPD
outer BAP pump virtual callback
high BAP/profile tick
0x00414940 bootflow loop return
first scheduler event callback target
first inner callback inside 0x00122090
```

The current BAP response is still semantically wrong for investment sign-in:
promotion markers and generated-completion markers stay zero, and stage 19
remains at local state `+0x30=7`, `+0x34=2`. But do not spend more time on
parser table null hypotheses; the parser/scheduler markers have ruled those
out.

`id0b-token1f7-entry18-selector-term` is also an invalid candidate. It was a
diagnostic response based on the generated callback resolver reading
`object+0x08/+0x0c` and the suspected entry-18 type `0x8080345b`; runtime
behavior was unchanged from `id0b-token1f7-msg0-handle1-term`.

2026-05-11 scheduler follow-up: the post-inner/completion markers show that
`0x00122090` sometimes reaches the completion block and calls `0x00121e40`, but
the observed queue-pop return was `0`:

```text
scheduler_completion_event_field10 = 0x00812001
scheduler_completion_event_field14 = 0x03ff4002
scheduler_lookup_arg_r3            = 0x4423af80
scheduler_lookup_arg_r4            = 0x4423af98
scheduler_lookup_ret               = 0
```

Static disassembly says `0x00121e40` is a ring/queue pop helper. In this caller,
a zero return branches back to the normal exit at `0x00122100`; it is not a
null function pointer call by itself.

The final marker before the null-PC crash was still `last_tag=0x0bf2`, with
`scheduler_inner_target=0x002fef8c`. The `0x0bf3`-`0x0bf5` slots were populated
by earlier scheduler events, but the crashing event appears to enter the
`0x002fef8c` inner callback and never reach the post-inner marker. The next BAP
diagnostic should narrow the call chain inside `0x002fef8c` rather than chase
the already-ruled-out parser table, BAP pump, or empty completion queue paths.

2026-05-11 scheduler/callee update: fixed-point markers in `0x0079666c` show the null-PC after generated BAP `0x0b` reaches the large init block and passes the first init call. The last marker is `0x0c1a` at `0x0079671c`; the client does not reach the coarse marker at `0x00796798`. The next protocol/RE target is the init-call group from `0x00796724` through `0x00796794`, not the BAP parser table or the empty scheduler completion queue.

2026-05-11 correction: clean baseline after generated BAP `0x0b` is Centipede, not a null-PC crash. Server log `.d1/runlogs/server-baseline-20260511-023525.log` shows the implemented path completes through `0x0a`, first keepalive `0xfa`, and generated encrypted `0x0b`; the client then closes BAP/lobby and the UI shows `centipede`. The next BAP work should focus on the semantic contents/timing of the investment/profile response, not the diagnostic scheduler null-PC path.

## 2026-05-11 Correction: Stage19 Callback Hypothesis Needs Revalidation

A narrow marker around the suspected `0x00bb8a40` generated-completion callback did not fire during a clean centipede run, even though the server sent the generated encrypted BAP id `0x0b` response. The wrapped sites were:

```text
0x00bb8aac -> 0x0028d1d0 lookup gate
0x00bb8b04 -> 0x00295794 stage-row processor
```

Because those markers stayed zero, do not assume that `0x00bb8a40` is the live consumer for the current `id0b-token1f7-msg0-handle1-term` response. Older notes about this path should be treated as a hypothesis from marker-heavy runs.

The marker-free baseline still reaches centipede after generated `0x0b`; that remains the important server blocker. Before changing payload semantics further, re-map the fresh id `0x0b` drain/dispatch chain from the runtime-supported path: primary drain slot-0 target `0x000614a0` returns id `0x0b`, outer virtual target `0x004185b8` drains queued rows, and then control returns to bootflow/scheduler.

2026-05-11 follow-up: a narrower dispatch-only marker EBOOT reproduced the
clean centipede flow but did not hit `0x0041a00c` or `0x004182c8` at all.
Server log `.d1/runlogs/server-dispatch-20260511-030541.log` shows the
generated encrypted BAP id `0x0b` context `3` was sent immediately after the
`0xfa -> 0xfb` keepalive response, then the client closed BAP/lobby. Marker
readout had `last_tag=0x0000` and all dispatch/parser slots zero.

Current interpretation: the active failure is earlier than the generated
completion consumer for this server response, but not necessarily earlier than
the encrypted frame parser. Older ingress markers showed `0x004181cc` can parse
and apply the same frame as a table-index-1 event. The next useful target is
the handoff from `0x004181cc`/`0x00417740` into whatever queue or scheduler path
should later invoke `0x004182c8`.

Also re-check response ordering: the server sends delayed context-`3` after it
has already answered keepalive context `4`. That may be valid for the wire
channel but invalid for this table-index-1 completion path. Do not spend another
pass changing the `0x01f7` generated body until the handoff from event apply to
queued consumption is understood.

2026-05-11 ingress+dispatch marker result: `--patch-bap0b-ingress-markers`
combined with `--patch-bap0b-dispatch-markers` reconfirmed the exact boundary.
The generated encrypted BAP id `0x0b` response reached:

```text
0x004181cc entry
0x004181e8 manager state == 1
0x00418270 parser returned 1, consumed 0x40
0x004182b4 / 0x00417740 event apply returned 0x43db1500
```

The generated-completion consumer still did not run:

```text
0x004182c8 entry marker stayed zero
0x0041a00c parser-wrapper marker stayed zero
completion/selected-callback slots stayed zero
```

Run artifacts:

```text
.d1/runlogs/server-ingressdispatch-20260511-031350.log
.d1/screenshots/rpcs3-20260511-031602.png
```

Therefore the current response is structurally parseable as a table-index-1
inbound event, but it is not semantically becoming the pending generated
completion for the stage-19 `0x0a` request. The high-signal static/runtime target
is now inside `0x00417740` and the queue predicates it uses before work reaches
`0x004182c8`.

2026-05-11 event-apply follow-up: `--patch-bap-event-apply-markers` shows the
response gets one step farther than the prior boundary. The validator returns
`1`, allocation returns row `0x43db1500`, and the row is inserted with queue
count becoming `1`:

```text
last_tag                         = 0x0b24
apply_validator_ret              = 1
apply_alloc_ret                  = 0x43db1500
apply_row_ptr                    = 0x43db1500
apply_process_count              = 1
apply_loop_type                  = 1
apply_loop_index                 = 0
```

The generated-completion dispatcher still does not run (`0x004182c8` and
`0x0041a00c` markers stay zero). The inserted row begins:

```text
43db1500: 00000000 00000001 43d31550 0000002f
43db1510: 43d31500 00000038 00000000 00000000
```

This changes the working model: the current server response is structurally
accepted and queued, but it is not drained into generated-completion handling
before the client closes BAP/lobby. Investigate `0x004185b8`/`0x0041865c`
readiness/drain predicates and response ordering before changing the
`0x01f7` body again.

2026-05-11 ordering follow-up: server flag
`-bap-0a-first-keepalive-order before-status` was added and tested against
`EBOOT.d1bapapply.elf`. It sends the queued generated `0x0b` response for the
original `0x0a` context before the `0xfa -> 0xfb` keepalive ack. Runtime still
ended in `centipede`, and event-apply markers stayed at the same boundary:
parsed, validated, row allocated/inserted, no `0x004182c8` drain/dispatch.

This rules out simple response ordering around the first keepalive as the
primary cause. The generated row's table-index/state-id pairing or the drain
readiness predicate is now the higher-signal target.

2026-05-11 secondary queue processor follow-up: the generated `0x0b` response
does get drained into the secondary queue processor at `0x004192c8`. Runtime
markers show one secondary row, row word `+0x04 == 1`, handler lookup
`0x0051b448(1) -> 0x0190ad84`, callback target `0x0007de30`, and callback
return `0`.

The generated-completion dispatcher still does not run. A follow-up parser
object marker corrected the interpretation of this route: after the current
`id0b-token1f7-msg0-handle1-term` response, the object passed to
`0x00417740` has table/event index `1`, payload length `0x2f`, and payload
bytes beginning `01 f7 52 50 43 53 33 5f`. Those bytes are the original client
stage-19 `0x0a` request payload (`01 f7 RPCS3_...`), not the 19-byte server
response body.

Current interpretation: the response parser accepts the server frame enough to
select or resurrect the pending request as a table-index-1 event, then
secondary queue processing routes that event to object `0x0190ad84` and vslot
target `0x0007de30`, which returns `0`. The missing protocol piece is therefore
not basic encryption, framing, or table-index parsing; it is the response fields
or route flags needed to convert the pending stage-19 request into a generated
completion path (`0x004182c8` / suspected callback family around `0x00bb8a40`)
instead of the secondary empty-stub path.

2026-05-11 primary-route check: the combined ingress/event-apply/router marker
EBOOT `EBOOT.d1routerprimary.elf` also instrumented primary queue callback sites
`0x00419368` and `0x00419370`. In the current `id0b-token1f7-msg0-handle1-term`
run, those primary markers stayed zero while the secondary queue markers fired:

```text
secondary_router_primary_count   = 0
secondary_router_secondary_count = 1
secondary_router_row_word_04     = 1
secondary_router_callback_target = 0x0007de30
primary_router_callback_target   = 0
```

So the current response is not briefly passing through the primary queue before
secondary cleanup. The protocol/server problem is earlier: the generated `0x0b`
payload is selecting the wrong event route for the pending stage-19 `0x0a`
request.

Follow-up route-decision instrumentation was added to the existing
`--patch-bap-event-apply-markers` set. It wraps `0x00418910` inside
`0x004188bc`, preserving the original virtual call, and records:

```text
retire_route_target
retire_route_arg_r4
retire_route_row_ptr
retire_route_row_word_00/+04/+08/+10/+14
retire_route_primary_count
retire_route_secondary_count
retire_route_ret
retire_secondary_alloc_ret
retire_copied_secondary_row_ptr
retire_copied_secondary_word_00/+04/+08/+10/+14
```

This marker is observational: it should identify the vtable target and predicate
that converts a primary row into a secondary row, not force the generated
completion route.

Runtime result: the route vcall target was `0x00418b60` via OPD
`0x017285c0`, called with `r4 == 0` while the primary row had:

```text
row+0x00 = 0
row+0x04 = 1
row+0x08 = 0x43d31550
row+0x10 = 0x43d31500
row+0x14 = 0x38
```

`0x00418b60` returned `0x0b`, so `0x004188bc` copied the 0x78-byte primary row
into the secondary queue. The copied secondary row then looked up class/index
`1` and called vslot `+0x28`, target `0x0007de30`, which returned `0`.

This makes the current failure more concrete: the server response is producing
a valid-but-wrong queued row. It selects the original stage-19 request row and
routes it to class/index `1` cleanup, not to a stage-19 success completion path.

The event-apply call also receives a fixed sidecar pointer at `r10 =
response_object + 0x20010`. For the current generated `0x0b` response, the
first 32 bytes of that sidecar are all zero. Static outer-parser context around
`0x008244d0`/`0x00824750` suggests this object contains four leading 32-bit
fields, a variable `field3 * 8` bit block at object+0x10, and a fixed
`0x2c0`-bit (`0x58` byte) sidecar at object+0x20010. The current server
response leaves the decoded sidecar empty, so the next protocol target is the
outer generated-response object shape, not the inner stage-19 token alone.

2026-05-11 outer-object decoder probe: `--patch-bap0b-ingress-markers` now
also records the entry to `0x00824750` and the decoded object at `0x008248b0`
before `0x00419d90` dispatches it. In a clean `id0b-token1f7-msg0-handle1-term`
centipede run, the serialized source object was already request-shaped:

```text
outer_source_len      = 0x97
outer_source_word_00  = 0
outer_source_word_04  = 0
outer_source_word_08  = 1
outer_source_word_0c  = 0x2f
outer_source_word_10  = 0x01f75250
outer_source_word_14  = 0x4353335f
outer_source_word_18  = 0x374b434a
outer_source_word_1c  = 0x30554955

outer_decoded_word_00 = 0
outer_decoded_word_04 = 0
outer_decoded_word_08 = 1
outer_decoded_word_0c = 0x2f
outer_decoded_word_10 = 0x01f75250
outer_decoded_word_14 = 0x4353335f
```

The `0x97` length equals four u32 fields, the 47-byte pending request payload,
and the 88-byte sidecar. This proves the object handed to `0x004181cc` is not a
direct copy of the 19-byte server response body with data lost later; it is the
pending outer event/request object as serialized before `0x00824750`. The next
reverse-engineering target is therefore the upstream builder/serializer path
that feeds `0x008244d0` and decides the sidecar/row fields, plus the response
parser state that should convert the pending `0x0a` request into the generated
`0x0b` completion route.

2026-05-11 sidecar correction: the earlier "sidecar empty" note only sampled
the first 32 bytes. Static inspection shows the sidecar is 0x58 bytes, with
`0x00414da4` writing token halves at sidecar `+0x50/+0x54` before `0x00417f30`
copies it into the outer object. A refined marker run with
`EBOOT.d1outerobject2.elf` showed:

```text
response_extra_word_00 = 0
response_extra_word_04 = 0
response_extra_word_08 = 0
response_extra_word_0c = 0
response_extra_word_40 = 0
response_extra_word_44 = 0
response_extra_word_50 = 1
response_extra_word_54 = 0x00876000
```

The current response therefore preserves the sidecar token tail, but still
routes the pending stage-19 request to class/index `1` secondary callback
`0x0007de30`. Next protocol question: what `0x00414da4` inputs or `0x00417f30`
queue/object fields should differ for a successful stage-19 completion.

2026-05-11 builder probe: instrumentation at `0x00417f30` entry and
`0x00418138` before the `0x008244d0` serializer showed the bad object already
exists before serialization:

```text
builder_arg_r4              = 1
builder_arg_r7              = 0x10
builder_sidecar_word_50     = 1
builder_sidecar_word_54     = 0x00876000

serialize_object_word_08    = 1
serialize_object_word_0c    = 0x2f
serialize_object_word_10    = 0x01f75250
serialize_object_word_14    = 0x4353335f
serialize_object_word_18    = 0x374b434a
serialize_object_word_1c    = 0x30554955
serialize_sidecar_word_50   = 1
serialize_sidecar_word_54   = 0x00876000
serialize_ret               = 1
```

This moves the working boundary one step earlier: the serializer/decoder pair
is behaving consistently. The active question is which caller/parser state
chooses `0x00414da4 -> 0x00417f30` arguments for the generated `0x0b`
completion, especially class/index `1`, payload pointer/length, and the token
tail.

A direct-call scan found the runtime class/index and length constants in a
small subset of `0x00414da4` callers:

```text
r4 == 1, r7 == 0x10 callers:
0x00411744
0x004118a4
0x00411b64
0x00412194
0x004126dc
0x00412848
```

Those call sites are now better targets than the serializer. They should reveal
which branch/parser result interprets the generated `0x0b` as the current
class/index-1 pending request route.

2026-05-11 enqueue caller probe: a runtime marker at `0x00414da4` captured the
actual caller for the current generated `0x0b` run:

```text
enqueue_caller_lr = 0x00412198
enqueue_arg_r4    = 1
enqueue_arg_r7    = 0x10
enqueue_arg_r8    = 0x00000001_00876000
```

The call site is `0x00412194`, inside the `FUN_00412044` stage-19 request
builder that loads generated token `0x1f7`. This means the outer object seen
by `0x00824750 -> 0x004181cc` is the pending request object created when the
client sent BAP `0x0a`, not a response object built after the server reply.

The protocol boundary is now: encode a BAP id `0x0b` body that causes the
pending `FUN_00412044` request to complete through its generated-completion
path, instead of retiring the pending class/index-1 row into secondary callback
`0x0007de30`.

2026-05-11 optional-scalar response probe: the server mode
`id0b-token1f7-msg0-handle1-opt-scalars-term` populated the scalar-looking
optional fields of nested `0x80801941`:

```text
01f7
0000000000000001
00000000
00000000
8000000000000000
c000000000000000
4400000004
```

This did not change the runtime route. The client still showed centipede after
generated BAP id `0x0b`, `retire_route_ret` stayed `0x0b`, the secondary
callback target stayed `0x0007de30`, and row words `+0x18..+0x2c` stayed zero.
The object being retired still exposed the original stage-19 request payload
starting at `0x01f75250` with payload length `0x2f`; the generated 39-byte
response body is not what is copied into the queued row sidecar.

The next useful marker is not another guessed `0x80801941` payload. Capture the
decoded result object/manager state passed from `0x004181cc` into
`0x00417740`, then inspect the state used by `0x004188bc -> 0x00418b60` when
the pending row is retired. That boundary should reveal whether the server body
is decoded into a separate result object, rejected by class/index-1 matching, or
only used as an acknowledgement to retire the original pending request.

2026-05-11 decoded-result marker: the `r6` object passed from `0x004181cc` to
`0x00417740` is request-derived. With the optional-scalar response mode, the
recorded words were:

```text
response_result_ptr      = 0x40130280
response_result_word_00  = 0x00300000
response_result_word_04  = 0x40130290
response_result_word_08  = 0
response_result_word_0c  = 0
response_result_word_10  = 0x52504353  # "RPCS"
response_result_word_14  = 0x335f374b  # "3_7K"
response_result_word_18  = 0x434a3055  # "CJ0U"
response_result_word_1c  = 0x49556355  # "IUcU"
response_result_word_38  = 0xc38473a5
response_result_word_3c  = 0x3c17a79e
```

So neither the queued row nor the decoded-result object contains the generated
39-byte optional-scalar response body. The body appears to be used earlier to
match/unblock the pending request; then `0x00417740` applies the original
stage-19 request object/result tuple. The active protocol question is now the
class/index-1 pending-request completion contract: what must the BAP id `0x0b`
body contain so the class vslot `+0x10`, parser vslot `+0x1c`, or route helper
`0x00418b60` vslot `+0x18` returns a success/completion path instead of
`retire_route_ret = 0x0b` and secondary callback `0x0007de30`.

2026-05-11 validator-marker split: `--patch-bap0b-ingress-markers` now records
only the inbound parser, decoded-result, and outer response dispatch markers.
The class-1 validator at `0x0051b908` has a separate
`--patch-bap0b-validator-markers` flag. Use that only after reproducing a clean
generated-`0x0b` run without it; the first combined validator build failed
before the encrypted `0x0a` request and therefore did not exercise the pending
request completion path.

2026-05-11 parser-object probe: class/index `1` uses parser object
`0x01906790`, vtable `0x012b9a18`. Its slot `+0x14` target is `0x00419f90`,
which forwards to `0x00b19810` and returns the leading `u16` from the decoded
result object. Its slot `+0x1c` target is `0x0007de30`, the empty callback.
This means the current generated `0x0b` body is not reaching a rich
generated-completion parser; it releases the pending stage-19 row, then the row
is retired through the class/index-1 secondary path. Next focus: why
`0x008248b0`/the event dispatcher does not select
`0x00419dcc -> 0x00418530` generated-completion routing for this response.

2026-05-11 simulation-event boundary probe: the direct encrypted `0x0b`
inbound response path is `0x00824750 -> 0x00419d90 -> 0x004181cc`. The
type-`0x11` replay path is separate: `0x008248cc` serializes/inserts the replay
event, while `0x00824be0 -> 0x00419dcc` decodes/replays it. The new
`--patch-bap-sim-event-markers` flag records those four boundaries so we can
tell whether the queued row ever becomes the replay event that reaches
`0x0041849c`/`0x004182c8`.

Runtime result for that probe: after the generated encrypted BAP `0x0b`
context `3` response, the direct inbound parser returned success and the row
retired through `0x00418b60` with return `0x0b`. The secondary queue callback
target was still `0x0007de30`. All type-`0x11` simulation-event markers stayed
zero, including the serialize entry, insert return, replay decoder entry, and
`0x00419dcc` dispatch. This proves the current server response is not merely
taking the wrong replay branch; it never creates/replays the type-`0x11` event
before BAP teardown.

Static check of `0x00418b60`: it scans manager primary and secondary queues for
a row whose `word_00` matches its `r4` argument, resolves the class handler from
`row+0x04`, then calls handler vslot `+0x18` and parser slot `+0x00`. For the
current class/index-1 row that returns id `0x0b`; it is not the type-`0x11`
builder. The type-`0x11` builder is `0x00418d80`, reaching
`0x0041912c -> 0x008248cc`, and the current row does not select that OPD.

2026-05-11 type-`0x11` builder entry probe: added
`--patch-bap-type11-builder-markers` to record whether `0x00418d80` is reached
and, if it is, where it exits before `0x008248cc`. Marker tags:

```text
0x0d70  0x00418d80 entry/generic args and secondary queue count/cursor/table
0x0d71  selected secondary row pointer and key row words
0x0d72  class vslot +0x18 route id and parser object from 0x0041501c
0x0d73  parser flag byte before the `0x10` branch
0x0d74  parser status halfword before the `0xc8` branch
0x0d75  object passed to `0x008248cc` and serializer return
```

The current expected diagnostic result is binary: if these stay zero while
`0x0d40..0x0d45` secondary no-op markers still fire, the generated `0x0b` row is
only taking the cleanup/secondary-callback processor and never enters the
type-`0x11` replay builder.

2026-05-11 type-`0x11` builder runtime correction: the builder markers did fire.
The current generated encrypted BAP `0x0b` response reaches `0x00418d80`, selects
the secondary row, resolves route id `0x0b`, and gets parser object
`0x01906794`. The branch blocker is the status gate inside the builder:

```text
type11_builder_flag_byte       = 0x18
type11_builder_status_halfword = 0x01f7
```

The flag byte has bit `0x10` set, so the first gate passes. The status halfword
is compared against `0x00c8`; because the current response produces `0x01f7`,
execution takes the non-success path and the serializer marker at
`0x0041912c -> 0x008248cc` does not fire. That makes the active protocol
question narrower: the BAP `0x0b` generated-completion body must decode a
success/status value of `0x00c8` at this parser accessor, instead of surfacing
the root `0x01f7` token as the status.

2026-05-11 status-prefixed BAP `0x0b` result: the new server mode
`id0b-statusc8-token1f7-msg0-handle1-term` prepends `00 c8` to the existing
direction-1 generated-completion payload:

```text
00c8 01f7 0000000000000001 00000000 00000000 00
```

Runtime markers show this is the right status-wrapper convention:

```text
type11_builder_status_halfword = 0x00c8
type11_builder_serialize_obj   = nonzero
sim_serialize_entry_arg_r3     = nonzero
sim_serialize_insert_handle    = nonzero
```

The client now passes the type-`0x11` builder status gate and inserts a
simulation event. It still closes BAP/lobby about five seconds later, and the
type-`0x11` replay markers (`0x00824be0`, `0x00824cfc`, `0x00419dcc`) remain
zero. The next protocol boundary is therefore event replay/queue consumption,
not the top-level BAP `0x0b` status field.

Caveat: a follow-up global event-queue marker wrapping `0x001e3510` and
`0x001e3620` paused before SignOn with an SPU illegal instruction after only an
unrelated early event type `0x48` submit. Treat that marker build as too
invasive. The reliable evidence remains the prior status-prefixed run, which
reached `0x008248cc` and returned a nonzero handle from `0x001e3200`.

2026-05-11 insert/gate caveat: the first post-`0x001e3200` copy-gate marker
patched both `0x00824b84` and `0x00824b88`, which are adjacent load/compare
instructions. That run recorded a nonzero stack handle at insert return but
zero at the following gate, with no original instruction in between. Treat that
as marker-interference until reproduced. The active marker now patches only
`0x00824b84`, replays both original instructions in one cave, and records:

```text
type11_insert_gate_marker_hit
type11_insert_gate_loaded_r4
type11_insert_gate_stack_handle
```

Use those values, plus the copy-start and submit markers, to decide whether the
status-prefixed `0x0b` response really produces a type-`0x11` event handle that
is copied/submitted for replay.

2026-05-11 replay-router result: the tightened insert/gate run confirmed the
status-prefixed generated BAP `0x0b` body now reaches all the way through event
submit and replay decode:

```text
type11_copy_handle_ptr     = nonzero
type11_submit_ptr          = nonzero
sim_replay_entry_arg_r3    = nonzero
sim_replay_dispatch_arg_r3 = 0x40110200
router_entry_arg_r3        = 0x40110200
```

The remaining `centipede` is no longer explained by failing to create or replay
the type-`0x11` event. `0x00419dcc` runs, but selects fallback route
`0x0041849c` instead of generated-completion route `0x00418530`:

```text
router_gate1_ret = 1
router_gate2_ret = 0
```

The route decision is:

```text
if 0x0066c1fc() && 0x0066c2d4():
    0x00418530(event)  # calls 0x004182c8 generated-completion path
else:
    0x0041849c(manager, event)  # fallback path
```

Static summaries:

```text
0x0066c1fc:
  DAT_0197ede0 != NULL
  *(DAT_0197ede0 + 0x2740) != 0
  *(DAT_0197ede0 + 0) == 0
  *(DAT_0197ede0 + 1) != 0

0x0066c2d4:
  DAT_0197ede0 != NULL
  (*(DAT_0197ede0 + 0) != 0 || *(DAT_0197ede0 + 1) != 0)
  *DAT_0197ede4 != 0
```

Since gate1 passed, gate2 most likely failed because `*DAT_0197ede4` was zero.
The known setter `0x0066c31c(arg)` writes that value; xrefs at `0x008187e8`
and `0x008187f4` set it to `0` or `1` based on a caller state word. This is now
the next protocol/state boundary: find what legitimate server/account/profile
state should make the client set that route-enable value before replay, rather
than forcing `0x00419dcc` to take the generated route.

2026-05-16 focused return-state update: after fixing the leading direction-1
status enum, a software breakpoint at `0x00419df0` confirmed the failure is
exactly the route-enabled global predicate. The source-ready block is active
and passes the first gate, but the copied route word is still zero:

```text
DAT_0197ede0 = 0x700000a0
DAT_0197ede4 = 0x404b5360
route b0=0x00 b1=0x01 active(+0x2740)=0x01
route flag2748=0x00 count274c=0
*DAT_0197ede4 = 0x00000000
route mode owner +4 = 2
```

The same run kept the broader progress/account markers inactive
(`DAT_0175ea28=0xffffffff`, `DAT_018daa9c=0`, `DAT_018ea488=0`). This narrows
the live blocker to the upstream profile/activity lifecycle that should
populate the route word or transition the mode owner to `1`; the generated
`0x0b` parser and promotion helper are no longer the failing boundary.

The paired generated `0x0a`/`0x0b` retry with the corrected id0b status is not
the fix. It sent both responses, then disconnected before any
`route-router-decision` breakpoint fired:

```text
0x00419dcc=0 0x00419de4=0 0x00419df0=0 0x00419e20=0
```

Keep the clean baseline on id0b-only while chasing route/profile lifecycle
state.

Adding account/profile globals to the exact `0x00419df0` dump confirmed the
same profile-bind gap at the real fallback point:

```text
account_mgr+0x8a0 selected: ffffffff...
account_mgr+0x8e0 profile bind: ffffffff...
profile slot0+0x7eb8: 0
route registry slots 0x03/0x09/0x0a/0x0b/0x0c/0x11 state: 0
```

So the status-correct clean server path still lacks the raw/account-profile
lifecycle that older diagnostic patching could synthesize. Do not continue
permuting generated `0x0b`; the next useful server work is locating a clean
transport or payload sequence for the account/profile bind and selected profile
state.

One clean transport candidate was rechecked: encrypted Demonware 210 records
whose record types are directly `0x1d` and `0x1e`. The server sent both after
lobby ready and the client still reached the normal BAP boundary, but the raw
callback/body counts stayed zero:

```text
0x00828938=0 0x00303ef8=0 0x00828974=0
0x003052cc=0 0x003050dc=0 0x00305298=0
```

Therefore neither bdLobby type-2 outer pushes nor direct encrypted 210 record
types `0x1d/0x1e` are the account/profile ingress.

2026-05-11 route-state probe result: `--patch-bap-route-state-markers` confirmed
that the route-enable setter did not run during the status-prefixed `0x0b`
trial. The direct router markers are still:

```text
router_gate1_ret = 1
router_gate2_ret = 0
```

The route-state gate marker at `0x0066c2d4` is broad and can be overwritten by
other callers after the router decision, so use the router markers above as the
reliable boundary. Static follow-up found that the setter is reached from the
callback around `0x00818794`, which reads `*(FUN_007988f8() + 4)` and calls
`0x0066c31c(1)` for mode `1` or `0x0066c31c(0)` for mode `2`. That callback
appears to be referenced from a profile/account lifecycle table rather than as
a direct call. The next server-side question is what account/profile/activity
message sequence makes that lifecycle state become mode `1` before generated
completion replay.

The valid bootstrap-push rerun with `direct-bootstrap-valid-14-zero` did send
the five existing bootstrap pushes before generated encrypted `0x0b`, but the
route setter still did not run and `router_gate2_ret` stayed zero. This rules
out that current bootstrap push set as sufficient route-state initialization;
it does not rule out a better-formed profile/account/activity push.

2026-05-11 live descriptor resolver update: `tools/resolve_bap7b_descriptors.py`
now resolves BAP `0x7b` child descriptor handles through the live schema
registry. The registry pointer at `0x0175c1f0` is an owner pointer and must be
dereferenced twice. The bucket calculation is the PowerPC hash sequence from
the resolver, not just `handle >> 13`.

Current resolved descriptors:

```text
parent 0 class 0: handle 0x80801921 -> schema 0x01022ed8 token 0x1d7bb8f6
parent 0 class 1: handle 0x808017fd -> schema 0x00fd0b04 token 0xa0a1bc80
parent 1 class 2: handle 0x80801732 -> schema 0x00f89c08 token 0x264e4bef
parent 4 class 2: handle 0x80801732 -> schema 0x00f89c08 token 0x264e4bef
parent 4 class 1: handle 0x80801743 -> schema 0x00f88a18 token 0x242b2f61
parent 5 class 3: handle 0x80801941 -> schema 0x010fffd0 token 0xf3eabc94
```

Parent `0`, class `1` schema object `0x00fd0b04` has root `0x00fd0b64`,
handle token `0x808017fd`, stride `0x7b0`, and five top-level fields. Field 0
is a present 64-bit scalar; fields 1-4 are nested handles:

```text
field0: type 6/u64, width 64
field1: nested 0x808017fc
field2: nested 0x8080181a
field3: nested 0x80801855
field4: nested 0x80801923
```

The active parent0/class1 server probe uses the resolved child header token
`0xa0a1bc80`, child key `1`, and a minimal bitstream body that sets only the
first qword to `1`:

```text
800000000000000080
```

Runtime with push mode `direct-bootstrap-valid-14-zero-7b0c1` proved that this
is not enough to initialize generated-completion routing. The status-prefixed
generated `0x0b` still reaches type-`0x11` replay and router entry, but
`router_gate2_ret` stays `0` and `route_setter_*` stays unhit.

2026-05-11 route-state initializer/activation update: the marker set now also
records `FUN_0082a698` at `0x0082a6d4` and `FUN_0066c23c` at `0x0066c254`.
The valid long run in `.d1/runlogs/markers-routeinit3-20260511.txt` showed:

```text
route_init_mode_arg       = 0
route_activate_value      = 1
route_activate_byte_01    = 1
route_activate_byte_2740  = 0
route_gate_global_value   = 0
router_gate1_ret          = 1
router_gate2_ret          = 0
```

`FUN_0081a124` initializes the world/profile route object by calling
`FUN_0066c2c0()` and passing its return value to `FUN_0082a698`. Since
`FUN_0066c2c0()` just returns `*DAT_0197ede4`, the current clean flow starts
with route word `0`, initializes object mode `2`, and never runs the
`0x00818794` callback that would call `FUN_0066c31c(1)`. The activation wrapper
`0x006885d4` does run and calls `FUN_0066c23c`, which sets
`DAT_0197ede0+0x2740 = 1`, but that only calls `FUN_008193e8`; it is not the
route-enable setter path. The next protocol target is the registered lifecycle
or server message path that makes the world/profile object mode become `1` and
invokes callback `0x00818794`.

2026-05-11 lifecycle dispatcher update: `0x00818794` is callback index `8` in
the 31-entry game-state lifecycle phase dispatched by `0x0068c4b0` from table
`0x01764664`.

```text
0x01764684 -> OPD 0x01743a68 -> target 0x00818794
```

An extra phase-entry marker at `0x0068c4c0` (`tag 0x0d95`) was briefly added
using cave `0x01273cb0`, but the resulting `EBOOT.d1routestate.elf` stalled
after manifest `/m` and never opened BAP. Since the hook did not fire in that
run, the cave write itself is the suspect. The route-state marker flag has been
returned to the prior non-lifecycle marker set; only retry this lifecycle probe
after moving it to a proven-safe cave.

Rollback validation:

```text
.d1/runlogs/server-route-validate-20260511-103227.log
.d1/runlogs/markers-route-validate-20260511-103227.txt
```

The rebuilt non-lifecycle route-state EBOOT reaches BAP again and displays
`centipede` after the generated encrypted `0x0b` response. Markers confirm the
response parses and queues (`response_parser_ret=1`,
`apply_ret=0x43db1500`), reaches type-`0x11` replay, and still falls back at
the route gate (`router_gate1_ret=1`, `router_gate2_ret=0`,
`route_setter_* = 0`). This remains the current clean server/protocol boundary.

## 2026-05-11 - Route Lifecycle Call Chain Notes

After restoring the non-lifecycle route-state marker build, static follow-up traced the route lifecycle machinery further:

```text
FUN_0068b678 main lifecycle builder/transition helper
  0x0068b6a4 calls FUN_0066c2d4 route gate
  if gate false, calls 0x0081867c
  0x0068b6c0 calls FUN_0068c2e8 (phase 3 table at 0x01764624)
  ...
  0x0068b918 calls FUN_0068c368 (phase clear table at 0x0176462c)

FUN_0068b968(param)
  calls FUN_0068b678(1, 1, 0, 0, param, 0)

0x002d4880 wrapper
  calls FUN_0068b968(r4)
  OPD at 0x01723f70
  pointer table around 0x012b7ae0 references 0x01723f70
```

The route-enable callback itself is still `0x00818794`, table index 8 of the 31-entry dispatcher `0x0068c4b0` (`0x01764664`). Direct xrefs to `0x0068c4b0` are absent, and raw data searches found `0x00818794` only in its OPD slot (`0x01743a68`). That suggests this phase is reached through an engine lifecycle/object table rather than a simple stored pointer to `0x0068c4b0`.

Current interpretation: we should locate the owner/registration path for the table around `0x012b7ae0` / OPD list `0x01723f30..0x01723ff0`, then identify what game-state transition or server response drives the later 31-callback phase. This is preferable to adding another broad marker in an unproven cave.

Concrete slot to chase next:

```text
0x012b7b40 -> 0x01723f70
0x01723f70 OPD -> 0x002d4880
0x002d4880 -> 0x0068b968(r4)
0x0068b968 -> 0x0068b678(1, 1, 0, 0, r4, 0)
```

The surrounding table at `0x012b7a20` appears to be a broad engine
object/vtable surface. Identifying the owner of this table should be more
productive than more socket/BAP instrumentation for the current route-state
blocker.

## 2026-05-11 - Route-State Source Copy Probe

Static follow-up on the route gate found the route-word owner:

```text
FUN_0066b730(param)
  DAT_0197ede0[0] = 1
  memcpy(DAT_0197ede0 + 0x10, param, 0x2730)
  memcpy(DAT_0197ede4, param + 0x2730, 0x10)
  ...
  DAT_0197ede0[0] = 0
  DAT_0197ede0[1] = 1

0x00d340fc wrapper:
  FUN_0066b730(object + 0x10)
```

For the wrapper object, the route-state source block copied into `DAT_0197ede4`
is therefore `object+0x2740`. The current route-copy probe records this source
and destination without changing behavior:

```text
tools/patch_eboot.py --patch-bap-route-copy-markers

0x0066b778 tag 0x0da8 records param, DAT_0197ede0, DAT_0197ede4, source words
0x0066b784 tag 0x0da9 records DAT_0197ede4 words after the copy
```

Runtime with the usual baseline server mode reached the normal BAP disconnect
boundary. The copied source block was all zero:

```text
route_copy_source_ptr            = 0x01ab5500
route_copy_state_ptr             = 0x700000a0
route_copy_global_ptr            = 0x404b5360
route_copy_source_word_00        = 0
route_copy_source_word_04        = 0
route_copy_source_word_08        = 0
route_copy_source_word_0c        = 0
route_copy_global_word_00_after  = 0
route_copy_global_word_04_after  = 0
route_copy_global_word_08_after  = 0
route_copy_global_word_0c_after  = 0
```

This proves `FUN_0066b730` is not discarding a valid route word. The upstream
object feeding it never received/populated the route-state 16-byte block before
the copy. The next target is not `DAT_0197ede4` itself; it is the writer or
server-driven message that should populate wrapper object `+0x2740` before
`0x00d340fc` runs.

## 2026-05-11 - Route Builder Source Object

The upstream object copy path is now:

```text
0x00302728  builds a 0x2740-byte stack object at r1+0x70
0x00302bb0  calls 0x004282d4(0x2740, r1+0x70)
0x004282d4  copies that object into the global wrapper at 0x01ab5500
0x00d340fc  later passes object+0x10 to FUN_0066b730
FUN_0066b730 copies param+0x2730 into DAT_0197ede4
```

The route source block is therefore stack `r1+0x27a0` during `0x00302728` and
global wrapper `0x01ab5500+0x2730` after `0x004282d4`.

The first route-build marker trial captured the source object after
`0x0066be30` but before the local byte clear at `0x003029f4`:

```text
source word0 = 0x1590
source +0x1581 = 0
source +0x0a51 = 0
source +0x0a50 = 0
stack route block +0x2730..+0x273c = all zero
```

Static flow explains the zero block:

```text
0x003027fc  require source+0x1581 == 0
0x00302808  require source+0x0a51 != 0
0x00302814  optionally copy source+0x0a60 when source+0x0a68 != 0
0x00302828  optionally copy source+0x0a58 when source+0x0a5c != 0
...
0x003029f0  calls 0x0066be30(1, 0, stack_object)
0x003029f4  clears byte stack+0x2734
```

Because the live source object has `+0x0a51 == 0`, the builder skips the route
construction branch before the stack route block is ever populated. The current
server work should focus on the BAP/profile/activity message that sets those
source-object fields before this builder runs; forcing `DAT_0197ede4`,
`FUN_0066c31c`, or the router branch would hide the actual missing protocol
state.

## 2026-05-11 - Route-Enabled Builder Selection

Static analysis found a second path into the route object builder:

```text
0x00302f14  route-enabled source path
  0x00302f24  call 0x0066c1fc
  0x00302f6c  call 0x0066b948, read global route wrapper
  0x003030c4  set source +0x0a51 = 1 and related flags
  0x003030fc  call 0x00302728
```

This differs from the fallback/default path through `0x00301708`, which calls
the `0x1590` constructor `0x00d24a4c` with `r6 = 0`, causing source
`+0x0a51 = 0`.

The new `--patch-bap-route-source-markers` probe records the `0x00302f14` gate
and the source object passed into `0x00302728`. With the usual baseline server
mode (`direct-bootstrap-valid-14-zero`, first-keepalive pushes, generated
`0x0b`) the client reached centipede and none of those route-source slots were
hit. That means the current server responses do not yet trigger the
route-enabled builder path; the client is still using the fallback/default path
that cannot populate the route block.

Important failed instrumentation note: hooking the generic constructor
`0x00d24a4c` perturbed the run and crashed after BAP `0x12e/0x12f` but before
the first `0xfa` keepalive. Do not use that constructor hook as part of the
normal diagnostic EBOOT.

## 2026-05-17 - Generated-Completion Ack And Lifecycle Boundary

The client sends one encrypted BAP `0x0c` after the two generated-completion
requests:

```text
000c00000005040000000100000000
```

The Go server now treats this as `generated-completion-ack-request` and replies
with encrypted status id `0x0d`/200. Validation shows the reply is accepted and
the session continues into keepalives/pushes:

```text
client: ... -> 0xc(generated-completion-ack-request) -> 0xfa(...)
server: ... -> 0xd(generated-completion-ack-status) -> 0xfb(...)
```

This closes a real transcript gap, but it does not unlock the current route
lifecycle blocker. With the clean `14clear`/type4-class0 baseline plus the
`0x0d` reply, stage20 still requests local action `0x16` and waits:

```text
0032e6a4=1967
0032e6e0=1
0032e6f0=1
0032e800=0
0032e880=0
006d1450=0
006d1570=0
```

The route lifecycle split is also still cold:

```text
0x0068c450  6-entry dispatcher, table 0x01764650
0x0068c4b0  31-entry dispatcher, table 0x01764664

0068c450=0
0068c480=0
0068c490=0
0068c4b0=0
0068c4d4=0
0068c4e4=0
00818794=0
```

Direct id0b remains diagnostic-only in the same flow: the mode builder reads
`DAT_018daa9c` thousands of times but never sets bit 1, so the direct
materializer branch stays cold (`0029e4f8=0`, `0029e71c=0`, `00301af0=0`).
The next protocol target is still the state update that advances the
first-person component/game-state lifecycle into route slots `+0x234/+0x238`
or enters the `0x0068c450` lifecycle phase.

## 2026-05-17 - Post-Ack Push Timing Advances Stage20 Event Delivery

Added diagnostic push trigger `post-generated-ack`, which sends the configured
BAP push burst immediately after the encrypted generated-completion ack
`0x0c -> 0x0d` instead of waiting for the first keepalive. Validation artifact:

```text
.d1/runlogs/summary-20260517-200427-header3ffffff-7b4-keyhi-class0-min-14clear-0c0d-postack-stage20-bridge-source.json
.d1/runlogs/server-20260517-200427-header3ffffff-7b4-keyhi-class0-min-14clear-0c0d-postack-stage20-bridge-source.log
.d1/runlogs/rsp-20260517-200427-header3ffffff-7b4-keyhi-class0-min-14clear-0c0d-postack-stage20-bridge-source.log
```

This is the first clean run where the stage20 registered-subobject event path is
not cold:

```text
0032e6a4=2045  stage20 tick
0032e6e0=1     request action 0x16
0032e6f0=1     set substate 1
0032e880=2     registered-subobject event handler
0032e8b8=1     event 0x23 bumps substate 1 -> 2
006d1450=2     progress dispatch bridge event method
006d1464=2     handler getter
006d149c=2     handler vslot +0x18 call
```

The run still stalls before stage21 and before route lifecycle admission:

```text
0032e800=0
002d4848=0
002d4880=0
0068c450=0
0068c4b0=0
00818794=0
```

Static stage20 tick context shows the next expected sequence: after event
`0x23` changes substate `1 -> 2`, the tick should request local action `0x15`,
set substate `3`, and then wait for event `0x22` to change `3 -> 4`. The
post-ack timing therefore gets through the first local action/event boundary,
but not the second.

The post-ack run also reveals later generated-completion requests with a large
payload beginning `02 bd e0` and length 1080. A conditional diagnostic mode,
`id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-echo-term`,
keeps the proven early `01 f7` response but answers those large `02 bd e0`
requests with statusC8 plus the request body. That branch fired:

```text
.d1/runlogs/server-20260517-201135-header3ffffff-7b4-keyhi-class0-min-14clear-0c0d-postack-stage20echo-bridge-source.log

context=13 payload_len=1080 request_head=02bde0...
response payload_len=1082 payload_head=00c802bde0...
```

It did not advance the counters beyond the plain post-ack result:

```text
.d1/runlogs/rsp-20260517-201135-header3ffffff-7b4-keyhi-class0-min-14clear-0c0d-postack-stage20echo-bridge-source.log

0032e880=2
0032e8b8=1
0032e800=0
0068c450=0
00818794=0
```

Keep `post-generated-ack` as a useful timing trigger. Treat the large-request
echo response as a negative diagnostic; the next target is the semantic response
or client-local producer that completes action `0x15` / event `0x22`.

## 2026-05-17 - Stage20 Now Blocks After Publishing Event 0x24

Extended the `stage20-action-plumbing` trace to include the registered-subobject
handler branch targets:

```text
0032e880  registered-subobject handler entry
0032e8b8  event 0x23 bumps substate 1 -> 2
0032e8d0  event 0x22 bumps substate 3 -> 4
0032e8e8  event 0x24 bumps substate 5 -> 6
```

The long post-ack baseline reaches actions `0x16`, `0x15`, and `0x17`.
Events `0x23` and `0x22` are delivered, but event `0x24` is not:

```text
.d1/runlogs/rsp-20260517-204008-header3ffffff-7b4-keyhi-class0-min-14clear-0c0d-postack-stage20-progress-snap.log

00325b18=17
00325b40=17
00325b84=4
00325bac=4
0032e72c=1
0032e73c=1
0032e880=2
0032e8b8=1
0032e8d0=1
0032e8e8=0
0032e754=0
0032e800=0
```

The critical sequence is:

```text
action 0x16 -> progress code 0x23 -> bridge dispatch -> 0032e8b8
action 0x15 -> progress code 0x22 -> bridge dispatch -> 0032e8d0
action 0x17 -> progress code 0x24 -> no subsequent bridge dispatch
```

This rules out the earlier reading that the second stage20 event was missing.
The current live blocker is narrower: `0x24` is published, but the progress
bridge/listener path is not awakened to deliver it to `0x0032e8e8`.

Two diagnostics were negative:

```text
.d1/runlogs/summary-20260517-203603-header3ffffff-7b4-keyhi-class0-min-14clear-0c0d-postack-stage20-seq-msg1-from-third.json
.d1/runlogs/summary-20260517-205521-header3ffffff-7b4-keyhi-class0-min-14clear-0c0d-postack-stage20-repeatburst3-prearmed-progress-snap.json
```

Changing only the third stage20 generated response to the `msg1` variant did
not deliver `0x24`. Repeating the full six-push burst after the third stage20
generated request did fire on the wire, but the valid prearmed trace still
ended with `0032e8e8=0`, `0032e754=0`, and `0032e800=0`. The next target is
therefore the client-local progress bridge/broadcaster condition that causes a
third dispatch after code `0x24` is stored, not another immediate BAP payload
permutation.

Follow-up listener traces narrowed and then corrected that condition. Progress
global `0x018ec7b8` persists at `0x24`, the broadcaster keeps seeing it, and
the matching listener entry is reached. Static decode shows `0x006a814c` gates
on bit `0x2` of `listener+0x1b0`; the `0x24` hit is not blocked there. The
focused event-split trace shows `0x24` reaches the default listener path through
`0x006a8234` and `0x006a828c`, but only the earlier `0x23`/`0x22` events reach
bridge method `0x006d1450` and handler `0x0032e880`. Current boundary: the
default event builder/dispatch result downstream of `0x006a828c`, not another
immediate BAP payload permutation. The dispatch-input trace shows the same
listener object handles `0x23` and `0x24`; by the failed `0x24` call its state
snapshot has advanced from `listener+0x1b0 == 0x6` to `0x7`.

Static decode now maps `0x006a828c` to recursive dispatcher `0x006b657c`.
A focused top-level memory trace shows the failed `0x24` dispatch has a
different child-list head (`listener+0x64 -> 0x4374c9ec`, child listener
`0x4374c990`) from the successful `0x23` dispatch
(`listener+0x64 -> 0x4375075c`). A dynamic follow diagnostic can derive this
live child pointer, but the current software-step probe times out at the
top-level callsite, so this remains a probe boundary rather than proof that the
child path is absent.

Later `stage20-event-pump` tracing narrowed the boundary again. The failed
`0x24` event reaches dispatch core `0x006b5758` 60 times and reaches the scalar
row construction/copy call at `0x006b5bec` 86 times; vector row output remains
cold. Static disassembly shows the `0x006b5bec` callee (`0x008921d4`) is a
memcpy-style helper, so this is row construction/copy rather than a work-submit
callsite. The generic local-event consumer at `0x0076fe20` still sees only
`0x12`, `0x13`, `0x1a`, `0x20`, `0x22`, and `0x23`; `0x24` never reaches that
vcall layer. Successful `0x22` reaches it twice, once selecting the bridge
target `0x006d1450`, and `0x23` reaches it once with `ctr=0x006d1450`.

Stage20 `0x0a` response status `0` is also negative. Two no-RSP controls used
the normal `0xc8 + 01f7...` response for the early generated requests, then
changed only the first large `02bd...` request response:

```text
.d1/runlogs/server-20260518-003340-header3ffffff-7b4-keyhi-class0-min-14clear-0c0d-stage20status0-norsp-wait1080.log
.d1/runlogs/server-20260518-003624-header3ffffff-7b4-keyhi-class0-min-14clear-0c0d-stage20status0small-norsp-wait1080.log
```

`0000 + 02bd...` and `0000 + 01f7...` both reached the first
`payload_len=1080` request and were then followed by an immediate BAP
disconnect, without a stage20 `0x0c` ack or second large generated request.
Keep the outer status `0xc8` for viable stage20 probes; the failed `0x24` row's
low `0x0006` is not fixed by changing the encrypted generated-response outer
status to zero.

Static parsing of the class0 parent-4 bootstrap schema gives the concrete shape
currently being minimized. Parent `0x80801803` has one no-presence nested field
using schema `0x808018c7`. The nested root has 14 fields and stride `0x1ff8`.
Field 0 is the key at offset `0`; fields 1-7 are optional nested/scalar fields;
field 8 is no-presence schema `0x80801807`; fields 9-13 are optional
nested/scalar fields. `0x80801807` itself contains a no-presence 256-entry
`0x808047d8` scalar block. The current `type4Class0MinimalBody` therefore sends
only the key, the default/absent field-8 bitmap, and absence markers for all
presence-gated fields.

The latest `stage20-event-pump` target trace moves the `0x24` boundary one
step later. The descriptor target at `0x006b8984` is hot, not missing:

```text
.d1/runlogs/summary-20260518-014102-stage20-0x24-target-trace.json
.d1/runlogs/rsp-20260518-014102-stage20-0x24-target-trace.log

006b8984=50  descriptor target entry
006b899c=50  current object load
006b89b4=0   create path
006b89e8=0   create helper call
006b89ec=0   create helper returned
006b8a0c=0   store created object
006b8a34=50  exit
00d769a4=0   lookup/create helper
```

Every captured `0x24/0x0006` target object kept the same active object pointer
at `+0xcc`:

```text
w14=0x00240006
w74=0x00000406
wcc=0x43779634
```

Static decode of `0x006b8984` matches the counts: the function calls
`0x006b0984`, loads `*(target+0xcc)`, and only enters the create/helper path
when that pointer is zero or the referenced object's byte `+0x12` is clear.
In the live baseline the referenced object is already present and active, so
the `0x24` descriptor target returns without calling `0x00d769a4`. The blocker
is now the stale/active existing target object or its lifecycle state, not
absence of the descriptor target itself.

Two diagnostic class0 field-8 variants tested that hypothesis:

```text
direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field8-24-apply
direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field8-all1-apply
```

They preserve the working `14clear`, key-high parent, and class0 apply shape.
The only changed data is `0x808018c7` field 8: one mode marks index `0x24`
present with scalar value `1`, and the other marks all 256 entries present with
scalar value `1`. Both reached the first large stage20 generated request and
kept the same descriptor-target counts: `0x006b8984=50`, `0x006b899c=50`,
create path `0x006b89b4=0`, helper `0x00d769a4=0`, exit `0x006b8a34=50`, and
generic local-event vcall `0x0076fe20=7` with no `0x24` row. Class0 field 8 is
therefore negative as the missing switch; the live boundary remains the
already-active object at `target+0xcc`.

A later baseline current-object trace armed after `payload_len=1080` confirms
the active-object branch directly. At `0x006b8a34`, `r4` is the loaded
`target+0xcc` object. Captured `0x24/0x0006` targets had `wcc` values such as
`0x4375f2f8`, `0x4375f140`, and `0x43779664`; the pointed objects all had
byte `+0x12 == 0x01` (`object+0x10` words like `0x00020100` or
`0x000201b0`). That matches the static branch and keeps the next focus on the
producer/updater of the existing current object.

A same-run trace of the known generic object helper (`0x007712d4` and return
`0x007713ac`) shows it is not the direct producer of the `0x24/0x0006`
`target+0xcc` objects. That run reached `payload_len=1080` with
`0x006b8a34=50`, `0x0076fe20=7`, and only five `0x007712d4`/`0x007713ac`
helper hits, all for other objects. The `0x24/0x0006` descriptor exits appear
under both global `0x22` and global `0x24`, always with active current-object
state (`byte +0x12 == 1`), while the local-event vcall rows remain other
idents only (`0x00030000`, `0x001b0000`, `0x000c0000`, `0x000e0000`,
`0x00460000`, `0x004d0000`). A dynamic watchpoint probe can derive the current
object at `0x006b8a34`, but pre-arming that software breakpoint from RPCS3
start perturbs bootflow before `payload_len=1080`, and arming after
`payload_len=1080` is too late to see hits. The useful window is during or
immediately before the first large stage20 generated request.

A live shallow dump of nested class0 schema `0x808018c7` shows the remaining
presence-gated scalar fields: field 2 is a u64 at `+0x60`, field 4 is a 2-bit
bias-1 scalar at `+0x498`, field 12 is a bias-`0x80000000` u32 at `+0x1fec`,
and field 13 is a u32 at `+0x1ff0`. The mode
`direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-scalars-apply` leaves
all nested fields and field8 absent while setting those scalar fields to value
`1`. It reached repeated `payload_len=1080` requests but kept
`0x006b8984=50`, `0x006b899c=50`, create path `0x006b89b4=0`, callsite
`0x006b89e8=0`, exit `0x006b8a34=50`, and local-event vcall `0x0076fe20=7`.
Scalar fields 2, 4, 12, and 13 are negative as the missing switch. The hot
`0x00d769a4=198` in that run is unrelated to the stage20 create-helper path
because the direct callsite and return stayed cold.

`tools/resolve_bap7b_descriptors.py` now validates schema roots before walking
fields, includes `schema+0x68` as a root candidate, and has
`--scan-root-candidates` plus `--print-field-limit` for safer compact live
schema dumps. The compact class0 nested dump shows field6 as a 128-entry
present biased-u32 array, field9 as a 27-entry no-presence biased-s16 vector,
and field10 as a 5-entry no-presence biased-s16 vector. The bounded mode
`direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-numeric-nested-apply`
fills those three numeric nested fields with encoded value `1` while leaving
the unresolved nested/profile branches absent. It reached repeated
`payload_len=1080` requests but kept the same target counts:
`0x006b8984=50`, `0x006b899c=50`, `0x006b89b4=0`, `0x006b89e8=0`,
`0x006b8a34=50`, `0x0076fe20=7`, and unrelated `0x00d769a4=198`. Class0
field6, field9, and field10 are therefore negative as the missing switch.
The resolver now accepts 1024-field schemas, which validates handle
`0x80804595` as a present-gated 1024-entry, 2-bit, bias-1 array. The bounded
mode `direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-numeric-nested-field7-apply`
fills that field7 array on top of field6/9/10 and reaches the same target
counts: `0x006b8984=50`, `0x006b899c=50`, `0x006b89b4=0`,
`0x006b89e8=0`, `0x006b8a34=50`, `0x0076fe20=7`, and unrelated
`0x00d769a4=198`. Field7 is also negative. Four follow-up modes then filled
field1, field11, field5, and the resolved side of field3:
`direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field1-apply`,
`direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field11-apply`,
`direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field5-apply`, and
`direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-apply`. Each
reached `payload_len=1080` and kept the same blocked counts:
`0x006b8984=50`, `0x006b899c=50`, `0x006b89b4=0`, `0x006b89e8=0`,
`0x006b8a34=50`, `0x0076fe20=7`, `0x00d769a4=198`. The only class0 content
still not represented is the unresolved side of field3
(`0x80801716.field1 -> 0x808017d6`, through unresolved schemas `0x808017f0`
and `0x808018c5`). The repeated negative counts now point away from broad
class0 payload guessing and back to the dynamic producer/owner state for the
existing `0x24/0x0006` `+0xcc` object.

A later current-object trace captured 12 `0x24/0x0006` descriptor exits in the
same first-stage20 window. In every case the live object pointer matched both
`target+0x48` and `target+0xcc`, and the object was already active
(`byte +0x12 == 1`). The exits covered listener/key groups `0x80822007` and
`0x80822009`, so the remaining blocker is still the owner/producer state of an
existing active object rather than a missing descriptor target. The resolver
now treats field type `2` as a zero-width opaque presence field, which resolves
`0x808017f0` under the class0 field3 sibling branch. Two diagnostic encodings
of `direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-sibling-apply`
were tried: one with all `0x808017f0` type-2 fields present and one with only
scalar fields 1-6 present. Both sent the six-push plan but timed out before
`payload_len=1080`, with only keepalives afterward and no stage20 trace hits.
That makes the currently encodable field3 sibling shapes negative unless the
still-invalid `0x808018c5` branch or real `0x808017f0` values can be recovered.

RPCS3-side auto memtracing at `0x006b8a34` now distinguishes transient and
persistent `0x24/0x0006` objects. The GDB stub can arm memtraces for the live
current object (`r4`) and `target+0xcc` slot (`r30+0xcc`) only when
`target+0x14 == 0x00240006`. In the baseline stage20 run, early current
objects are populated by `0x00d769a4` at `object+0x2c`, then the stage20 tick
at `0x0032e6a4` unlinks them and zeros their `target+0xcc` slots. The last
three watched objects stay unchanged and active. A filtered target-map run
showed the persistent pairs as `target 0x43777f80/object 0x4375f2b8`,
`target 0x4375c250/object 0x4375f100`, and
`target 0x43760e70/object 0x43779634`, with the first two under the late owner
group rooted around `r27=0x43756060`. This moves the live boundary away from
generic "stale object" or class0 bootstrap content: earlier entries clear
correctly, while the repeated stage20 `02 bd e0` request is still blocked by a
persistent late owner/list group whose active `target+0xcc` objects remain in
place when the descriptor target exits.

The generated response parser accepts an `id=0x0b/status=0x00c8` response that
echoes the large stage20 `0x02bd` request body. A focused
`stage20-generated-response` RSP preset showed parser success at
`0x00418270`, queue apply at `0x004182b4`, no first-error hit at `0x0028d4c0`,
and selected-schema success through handles `0x808016dd` and `0x8080189b`.
That makes the generated response channel syntactically valid for
`00 c8 + 02 bd`; remaining failures are semantic/app-layer behavior after the
queued response. Offline ELF schema decoding now supports `--elf-image` and
field type `11` (`opaque11`). It resolves `0x808018c5` as two zero-bit opaque11
fields, and the captured `02bd` request uses the class0 field3 branch
`0x80801716.field1 -> 0x808017d6.field0 -> 0x80801705.field0 -> 0x808018c5`.
The push mode
`direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-stage20-request-apply`
encodes that exact observed branch for the next bounded runtime test.

Runtime narrowed those candidates further. The observed class0 field3 branch
push sent successfully but still repeated stage20 and disconnected, so it is
negative as a bootstrap fix. The parser-valid `02bd` echo also repeated
stage20 without RSP attached. A smaller stage20 response mode,
`id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-token02bd-zero-term`,
sends `status=0x00c8 + token=0x02bd + zero-body` based on
`0x8080189b -> 0x80801796`; RSP confirmed this minimal response is also
selected-schema valid and queue-applied (`0x0028d4c0=0`, `0x004182b4` hot,
`0x8080189b` success, `r27=1`). It still does not advance cleanly. The current
protocol boundary is therefore post-queue semantic handling of accepted `02bd`
rows, not BAP encryption, response id/status, selected-schema decode, or class0
bootstrap payload shape.

A new bounded push mode now covers the remaining combined class0 field3 shape:
`direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-stage20-request-sibling-apply`.
It sends the observed `0x80801705/0x808018c5` branch and the
`0x808017f0` sibling branch inside the same `0x808017d6` object. The
`0x808017f0` values are still conservative decoded scalars, not recovered live
values, so this is a targeted diagnostic mode rather than a confirmed fix. The
runtime result is negative: it reaches repeated large stage20 requests and
disconnects, while prearmed action counts keep `0x0032e8e8=0` and
`0x0032e800=0`. The currently encodable class0 field3 variants are therefore
exhausted as direct bootstrap fixes.

The post-queue semantic gate is now identified more precisely. The accepted
minimal `02bd` response row reaches the generated-completion consumer and
handler target `0x0051b9d8`, but its generated row token is `0x36`.
`0x00411048(0x36)` returns `-1`, so the branch at `0x0051ba08` exits before
`0x0051ba28`/`0x0051ce6c` can build the field-2 callback span. Earlier rows
with tokens `0x30` and `0x23` do resolve (`0x80803485`, `0x808034a6`) and reach
`0x0086c154`; the stage20 `02bd` row does not. The next protocol target is the
generated dispatch registration/token mapping, not another parser-valid `02bd`
payload variant.

A control that answered the same stage20 `02bd...` request with the registered
early `status=0x00c8/token=0x01f7` body did not change the carrier lookup:
`0x0051b9d8` still received row token `0x36`, and `0x00411048(0x36)` still
returned `-1`. So this is not solved by changing the response body's leading
wire token. Static caller context at `0x0041258c` shows `0x02bd` is an idx-1
queued generated request creator; the missing requirement is that generated row
`0x36` be registered/populated before the response is consumed, or that a
different non-generated-response state update satisfy this stage.

A full row-table dump at the generated-completion lookup confirmed that row
`0x36` is not merely resolving through the wrong response body: the live table
has count `0x42`, valid rows including `0x23` and `0x30`, and row `0x36`
contains all `0xffffffff` descriptor/key values. A split diagnostic mode then
sent the known-good minimal class0 bootstrap at `post-generated-ack` and
deferred the observed class0 field3 stage20 request branch until after the
first large generated `02bd` request. The follow-up push was accepted on the
wire, but RSP counts still showed repeated stage20 ticks/action-ready gates
with no request actions `0x15`/`0x16`/`0x17`, no `0x24` event transition, and no
stage `0x15` transition. That makes replaying the captured field3 branch a
negative timing/producer fix; the next target remains the producer that
registers/populates generated row `0x36` or emits the missing `0x24` state
event.

Follow-up absolute snapshots corrected one early misleading capture. A
non-stopping snapshot at stage20 start saw `0x80a5...` words at the row36
absolute address, but multi-PC snapshots across generated queue insertion,
generated-completion consumption, `0x0051b9d8`, `0x0051ba00`, and `0x0051ba08`
show that this was pre-table/reused memory, not the initialized dispatch row.
Low-overhead row36 writer traces did not add reliable protocol evidence because
none reached a valid row36 consumption window.

The diagnostic response mode
`id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-off` keeps
the early accepted `0x01f7` generated response and suppresses only large
stage20 `0x02bd` generated responses. With immediate early responses it reaches
stage20, suppresses contexts `13` and `21`, then the client repeats the large
request and disconnects. So the server should not simply ignore the stage20
generated request; doing so avoids the blank row36 consumer path but still does
not produce the missing local progress/state transition. A prearmed local
action trace under this mode still delivers `0x23` and `0x22` but not `0x24`
(`0032e8e8=0`, `0032e800=0`), matching the earlier post-ack boundary.
In the live consumer path, row `0x36` is consistently:

```text
ffffffff ffffffff ffffffff 00000000 ffffffff
```

The same run resolves row `0x30` to `80803485 8080345b 808033b7` and row
`0x23` to `808034a6 80803419 80803487`, so the table base, row size, and
lookup path are valid. The failed stage20 carrier specifically arrives with
`r5/r29` row token `0x36`, loads `r3/r4=0x80133cd8`, and exits with
`r3=0xffffffff`. This strengthens the current boundary: stage20 needs the
producer that installs row `0x36` in the generated dispatch table, or an
alternate state update that avoids consuming that unregistered generated row.

Static disassembly agrees with that runtime boundary. `0x0051b9d8` calls
`0x00411048(row_token)` and exits before `0x0051ce6c` when the returned row word
is `-1`. `0x00411048` delegates to `0x0028b13c`, which obtains the generated
row table and computes rows as `table + table[4] + token * 0x14 + 0x14` after a
count check. The stage20 creator at `0x0041258c` hardcodes request token
`0x02bd`; the live carrier token remains `0x36` regardless of whether the
server echoes `0x02bd` or substitutes the older registered `0x01f7` response
body. Recent write-watch attempts around row36 were discarded because trace-only
hits cannot arm `--memtrace-abs-on-hit`, and stopping at the queue-insert
breakpoint perturbs the client. Treat row36 as a real blank generated-dispatch
row, not a transient write race, until a non-stopping writer trace proves
otherwise.

Later low-overhead memtrace attempts added `--arm-only-on-hit` and
`--memtrace-no-baseline`, but still did not add protocol evidence: the one run
that armed at stage20 start never reached the large `0x02bd` request, and the
after-wait non-stopping memtrace also saw zero generated-consumer hits before
RPCS3 failed. So the row36 claim is intentionally narrower: row `0x36` is blank
at the observed stage20 consumer path; we have not proven a global absence of
writers.

A direct static sweep of `0x00414da4` callers keeps `0x02bd` on the idx-1
generated-response route. The idx-1 builder set is `0x068`, `0x069`, `0x131`,
`0x1f7`, `0x2bd`, and `0x2be`; neighboring generated builders mostly use idx
`0`, and the small direct-message helpers nearby are a different call shape.
So the stage20 route is not failing because the server should answer with a
different BAP response id/table index. It is failing because the correct idx-1
route carries local row token `0x36`, and that row is not installed.

An invasive current-object experiment also came back negative. A dynamic
non-stopping trace of `0x006b8a34` located live `0x24/0x0006` target exits by
checking captured `r30+0x14` and `r30+0xcc`; the harness then cleared the
matching `object+0x12` bytes via PINE. Clearing after the first stage20 `02bd`
request did not prevent the repeated request/disconnect, while clearing before
the first stage20 `02bd` request suppressed that request entirely and then the
client disconnected after keepalives. Treat `object+0x12` as a symptom/gate in
the local producer path, not as a safe server-emulable fix.

A prearmed generated-queue trace finally pinned down where the `0x36` carrier
is introduced. At `0x00417740`, the queued original payloads already carry
their sidecar rows: early `0x01f7` carries row `0x30`, the `0x00ce...` response
path carries row `0x23`, and the large stage20 `0x02bd...` request carries row
`0x36` before any server response is consumed. At `0x00417c98`, the stage20
request uses the same receiver object as the valid row `0x30`
(`r30=0x0190ad84`), but the local row remains `0x36`. The same run resolves
rows `0x30` and `0x23` through populated table entries and resolves row `0x36`
to `ffffffff ffffffff ffffffff 00000000`. Artifact set:

```text
.d1/runlogs/summary-20260518-094129-stage20-generated-row-args-prearmed.json
.d1/runlogs/rsp-20260518-094129-stage20-generated-row-args-prearmed.log
.d1/runlogs/server-20260518-094129-stage20-generated-row-args-prearmed.log
```

This makes the current BAP boundary sharper: the stage20 generated request's
local carrier row is not derived from the wire response body. A parser-valid
`0x0b` response can be accepted and queued, but it cannot turn that request's
sidecar row into a registered callback row. The server-side protocol target is
therefore not another `02bd`/`01f7` response encoding; it is whichever earlier
bootstrap/state action causes the client to register row `0x36` or to take a
different local completion path for stage20.

Current local-route boundary: `0x24` rows are built at `0x006b5bec` and
`0x24/0x0006` target exits at `0x006b8a34` carry active `target+0xcc` current
objects. A later global-cap trace shows global progress `0x24` also reaches
generic dispatch entry `0x0076fd80`, but it does not reach `0x0076fda8`,
`0x0076fdfc`, or handler vcall `0x0076fe20`. Static decode explains the gate:
`0x0076fd9c` loads `object+0x60`, `0x0076fda4` exits when that current-row
pointer is null, and only non-null rows continue toward the vcall. Helper
`0x007712d4` is the row create/update path that copies its input row into
`object+0x60..0x70`; a perturbing helper trace saw updates for caps `0x12`,
`0x13`, `0x1a`, `0x20`, and `0x23`, but not `0x24`. A later
milestone-positive route-admission trace confirmed the static
`0x00761ed4 -> 0x00762114 -> 0x007712d4` update path only ran for caps
`0x13`, `0x1a`, `0x20`, and `0x23`, all carrying the same row
`0000000d 00000000 00000000 000000ff ...` with decoded row id `0x0c`;
global `0x24` never reached that update path. A subsequent recursive-handoff
trace moved the boundary one step later: global `0x24` reaches the local-mask
test at `0x006b65c0` and the direct recursive call at `0x006b6604` 13 times.
Those `0x24` local-slot calls use `r30=0x91a2` and split across slot `0`,
slot `9`, and slot `0xa`, with per-slot stack-row first words `f463098e`,
`5590e1a5`, and `6d22622c`. A later recursive-core trace moved the boundary
past `0x006b6378` as well: global `0x24` reaches descriptor-result site
`0x006b649c` and submit-worker call `0x006b6514` 21 times. The generated
submit rows carry row token `0x9147`, but still do not enter
`0x00761ed4 -> 0x00762114`. A counts-only owner-pump check showed
`0x006ffba4` and its selected inner sites stayed cold in a milestone-positive
stage20 window, so that pump is not the observed handoff. A later
submit-output trace showed the worker output itself is populated:
`0x006b5f14` copied 328 scalar output rows, 86 of them under global `0x24`,
while the vector-output path `0x006b62c0` stayed cold. Thus the missing step is
not row generation; it is the downstream consumer that should turn those scalar
output rows into the generic dispatch object's `object+0x60` current row. A
scan of all direct `bl 0x0076fd80` callsites found them cold while
`0x0076fd80` itself was hot (`6270` hits), so the active generic-dispatch entry
path is indirect/vtable-based. Attaching after `stage20_0a_index=1` saw zero
generic-dispatch hits, which places the failed `0x24` handoff before the first
large stage20 generated request marker. A filtered prearmed trace then showed
every retained `0x0076fd80` hit returned to `lr=0x006a0458`, immediately after
the indirect `0x006a0454 bdnzctrl` whose target is loaded from
`*(r5+0x1c)->0`. A later one-hit breakpoint on `0x0076fd80` with
global progress still `0x24` captured dispatch object `0x4375e330` and directly
confirmed `object+0x60 == 0`, matching the early `0x0076fda4` exit. Static
constructor review found that this object class is allocated by `0x00db1ba0`,
which stores vtable `0x012bf4f0`, descriptor `0x017a6638`, and `object+0x6c =
1`, but never initializes `object+0x60`; the missing step remains the later
row-admission/update path. The next target is the `0x006a04xx` owner/list
walker, or the consumer between the `0x006b5758` scalar output list and that
indirect `0x0076fd80` call. Static follow-up narrowed the immediate handoff
inside the listener event body: `0x006a8128` loads the queued progress token,
`0x006a8234` calls default-progress route lookup `0x006b55a8`,
`0x006a8250` stores that result at listener `+0x2a0`, and `0x006a828c` calls
the recursive dispatcher `0x006b657c`. Probe preset `stage20-route-handoff`
now samples that path plus `0x006b55a8`, slot table `0x01990d20`, submit row
setup, and scalar row append. Probe preset `stage20-route-handoff-lite` keeps
only the seven decisive handoff PCs and should be used with repeated
`--trace-dump-filter-pc` args for the next runtime check before changing the
server again.

Static decode also identifies the hot generic-dispatch caller as the
`0x006a03a4` owner/list walker. The failing `0x24` dispatch object's LR
`0x006a0458` is the checkpoint after the indirect `0x006a0454 bdnzctrl`,
whose target is loaded from `*(object+0)->+0x1c->0`. Probe preset
`stage20-owner-list-walker` now captures that walker, the vslot target, and the
generic dispatch object's `current60` field so the next runtime run can compare
the null-row `0x24` case with successful `0x22`/`0x23` entries.

A static xref pass over the row installer `0x007712d4` found 19 direct callers.
The known route-admission handoff is `0x00762114`, but other installer families
remain available around `0x006ef548`, `0x006ffdf0`, `0x00771d6c`, and
`0x00772568`. Probe preset `stage20-row-installer-callers` samples these
callers and the helper entry/return as a lower-volume alternative to tracing
every `0x0076fd80` generic-dispatch hit.

One of those callers is in an owner pump at `0x00708984`: it loops 0x24 list
slots, loads each slot's `+0x688` object, and calls the same owner/list walker
at `0x0070899c`; it can also install a row at owner slot `+0xc4` through
`0x007089dc`. The owner/list walker preset includes these pump PCs because
they are likely to identify the immediate source of the `lr=0x006a0458`
generic-dispatch entries with much less volume than sampling `0x0076fd80`
alone.

The row-installer preset now uses a dedicated dumper that records the slot
pointer, current object pointer, input row, and installed object row fields
`+0x60..+0x70`; it also samples the existing-object copy path at `0x0077139c`.
This should make the next runtime trace useful even if only a few successful
non-`0x24` installers fire.

The failing dispatch object's descriptor/vtable path is now resolved enough to
rule out constructor initialization as the cause. Descriptor `0x017a6638`
points at constructor `0x00db1ba0` and bridge method `0x006d1450`; vtable
`0x012bf4f0` routes slot `+0x1c` to `0x0076fd80` and slot `+0x24` to
`0x006d1450`. The constructor and base constructor leave `object+0x60` null,
so the remaining target is the later row-installer/update path that should
populate `object+0x60` before the owner/list walker calls `0x0076fd80`.

Runtime follow-up with `stage20-route-handoff-lite` shows global `0x24` is not
losing its data at row generation time. In a milestone-positive run it reached
the recursive local-slot call `0x006b6604` 17 times, the submit-worker call
`0x006b6514` 114 times, and the scalar-output copy `0x006b5f14` 199 times.
Those `0x24` scalar output rows are populated; captured rows all carry row1
`40fb9d24` and include object/list values such as
`43755c60 40fb9d24 00000000 e8d34c93 01abc8b8 00000010 00000000 00000010`.

The row-installer caller trace narrows the remaining gap. Route-admission caller
`0x00762114` still fires only for global progress `0x13`, `0x1a`, `0x20`, and
`0x23`, always with the special dependency row
`0000000d 00000000 00000000 000000ff ...`; it never fires for global `0x24`.
Global `0x24` does enter the installer helper through
`0x0077ba98 -> 0x007712d4`, but only with generic/system row `0x25` inputs of
shape
`00000000 00000000 00000025 00000000 00000000 00000000 00000000 <object>`.
So the current boundary is after populated `0x24` scalar output and after row
`0x25` installation, but before the owner/list walker sees a non-null current
row for the failing `0x0076fd80` dispatch object.

An owner/list walker counts pass confirms the low-volume owner pump at
`0x00708984` is not the hot path. The broad walker `0x006a03a4` is very hot,
`0x0076fd80` and no-current gate `0x0076fda4` each fired 11,490 times, and only
13 entries reached `0x0076fda8`. Dumping those 13 current-row entries shows why
generic global `0x24` hits must be separated from the stage20-relevant object
class. The successful `0x22`/`0x23` stage20 entries use
`vtable=0x012bf4f0, desc=0x017a6638`, enter handler `0x006d1450`, and return
toward `0x0032e880`. The five `0x24` current-row hits instead use
`vtable=0x012c2808, desc=0x017a7528` and handler `0x0076da2c`. They prove that
some global `0x24` generic/system rows are installable, but they are not the
missing stage20 registered-subobject path. The failing stage20 class remains the
`0x012bf4f0/0x017a6638` dispatch object with row40 `0x2c` and null
`object+0x60`.

Conditioning the no-current gate on that row value is high-volume:
`Qd1TraceCond:0076fda4,r24,0x2c` was accepted and then counted 1,932
`0x0076fda4` hits in a milestone-positive run. The trace-memory dump for that
condition timed out from volume, so future sampling should use a one-hit
software breakpoint or a much smaller trace window. This keeps the blocker
specifically on the `row40/r24 == 0x2c` `0x012bf4f0/0x017a6638` object class,
not on all global `0x24` generic dispatch.

A one-hit software breakpoint at `0x0076fda4:r24:0x2c` sampled the failing object
without perturbing the later stage20 request. The hit had global progress
`0x24`, default token `0x6d22622c`, `r22=0x0d`, and dispatch object
`0x43771c00` with `vtable=0x012bf4f0`, `desc=0x017a6638`,
`event_word=0x80822009`, `row40=0x0080002c`, `row50=0x00002c17`,
`state5c=0x01800000`, and `current60=0`. The missing install is now precisely a
non-null `object+0x60` for that stage20-relevant row-`0x2c` object before the
owner/list walker reaches the no-current gate.

Forced Ghidra disassembly in
`.d1/runlogs/ghidra-force-stage20-row-installer-20260518-1418.log` confirms the
same boundary statically. `0x0076fd9c` loads `object+0x60`, `0x0076fda4` exits
when it is null, and the non-null path reaches the handler vcall at
`0x0076fe20`. Row-installer helper `0x007712d4` writes newly created objects
into `+0x60..+0x6c`, while route-admission caller `0x00762114` is guarded by
the final `r27`/`r28` gate at `0x007620fc..0x00762108`. The generic/system
caller `0x0077ba98` explains the observed global-`0x24` row-`0x25` installs but
not the missing `0x012bf4f0/0x017a6638` row-`0x2c` current row. The next runtime
probe should sample that route-admission final gate for the row-`0x2c` case.

The route-admission full static dump in
`.d1/runlogs/ghidra-force-route-admission-full-20260518-1422.log` shows
`0x00761ed4` decodes its input row id into `r26` and has special pair logic for
rows `0x0c/0x0d` through route bits `0x4c/0x4e`, and rows `0x2b/0x2c` through
route bits `0x4d/0x4f`. A final-gate-only runtime run,
`.d1/runlogs/rsp-20260518-143241-stage20-route-final-gate-r26-next.log`, hit
`0x007620fc` only four times, all `r26=0x0c`, `r27=1`, `r28=0`, with global
progress `0x13`, `0x1a`, `0x20`, and `0x23`. There were no row-`0x2b` or
row-`0x2c` final-gate hits. The blocker is therefore upstream of
`0x00761ed4`: global `0x24` produces scalar output rows, but the current server
mode never hands a row-`0x2c` input to route admission.

Forced recursive-dispatch disassembly in
`.d1/runlogs/ghidra-force-recursive-dispatch-submit-20260518-1438.log` keeps
that boundary tight. The local-slot dispatcher at `0x006b657c` bit-gates each
slot, loads rows from `0x01990d20 + slot*4`, and calls recursive core
`0x006b6378`; new descriptor paths then build submit rows and call submit worker
`0x006b5758` at `0x006b6514`. This matches runtime evidence that global `0x24`
reaches local-slot dispatch, submit, and scalar-output copy with populated rows.
The missing piece is therefore the post-scalar consumer that should hand a
row-`0x2c` input to route admission, not another broad class0/field3 payload
guess.

Additional static dumps
`.d1/runlogs/ghidra-refs-stage20-consumer-20260518-1450.log`,
`.d1/runlogs/ghidra-force-stage20-consumer-callers-20260518-1500.log`, and
`.d1/runlogs/ghidra-data-route-admission-vtable-20260518-1510.log` connect the
successful route-admission object to vtable `0x012c2438`, where slot `+0x2c`
points through OPD `0x0173e898` to `0x00761ed4`. That is distinct from the
failing `0x012bf4f0/0x017a6638` dispatch object, so the stage20 row-`0x2c`
object is waiting for a route-owner admission/update rather than dispatching
route admission itself. Static installer callers at `0x006ffdf0`, `0x007089dc`,
and `0x00765908` were already present in the row-installer runtime preset and
all stayed cold in the milestone-positive Stage20 window; they are not the
current missing handoff.

Follow-up static analysis moved the live boundary into descriptor lookup rather
than BAP response syntax. The tuple/key `0x40fb9d24` from populated global
`0x24` scalar rows is referenced by the descriptor lookup path: `0x006b5208`
classifies the caller tuple with `0x007300c8`, builds a standard tuple from
constants at `0x01220680..0x012206a8`, compares through `0x0073025c`, and then
queries child-table lookup `0x006b4f50`. That child-table lookup searches tuple
records with comparator `0x0073032c`, then checks child key words and row/range
intervals before returning a selected row candidate. A new probe preset,
`stage20-descriptor-lookup`, samples these gates around `0x006b5208` and
`0x006b4f50`. The next runtime run should determine whether global `0x24` row
`0x2c` dies at tuple matching, child key matching, row/range interval matching,
or after a successful descriptor output.

Runtime answered that question for the current server mode. Counts-only
`stage20-descriptor-lookup` reached normal generated-completion and keepalive
milestones, but row `0x2c` had zero output stores at `0x006b536c/0x006b5370`
and zero row-match selections at `0x006b51f8`. A non-stopping `0x006b5124`
trace captured five `listener_progress=0x24` hits with tuple
`701cfa3e 7f9b89af ecbabae3 40fb9d24`; three failed the child key-record gate,
and two passed that gate but still did not select a row interval. So the
remaining BAP/server gap is not generated-response syntax or tuple
classification. It is the child key/row material needed for descriptor lookup
to emit a row-`0x2c` handoff.

A follow-up diagnostic mode that writes value `1` into the resolved
`0x8080172c` branch of the Stage20 field3 request+sibling payload did not change
that boundary. Descriptor lookup still produced no output stores and no
`0x006b51f8` row selection. The row-candidate trace showed the first available
candidate interval begins at halfword `0x0034`, which is above incoming row
`0x2c`; therefore branch value population is not the missing handoff material.
The child-table tuple layout is now decoded well enough to name the exact
records. `tools/rsp_trace_summary.py --stage20-final-tuple` merges the final
tuple builder `r29` captures and reads the sibling key table by the
`0x006b4f50` layout. Under the Stage20 tuple
`701cfa3e 7f9b89af ecbabae3 40fb9d24`, the matching key records are
`0x869e4b9f` and `0xb5fe16a5`; both have `row_count=1`, and both expose only a
row interval starting at `0x0034`.

The later descriptor-builder traces narrowed this further. Row `0x2c` is
accepted by the final tuple source walker and its children reach row-span
installer `0x00738200`, so the miss is not source-row filtering or child
expansion. The row `0x2c` children still do not derive the final Stage20 key
intervals, while row `0x34` children do. A split follow-up mode that sends the
field3 Stage20 request+sibling-values payload only after the first Stage20
generated request is also negative: row `0x2c` still sees two candidate
intervals, both starting at `0x0034`, and `0x006b51f8` remains cold. The
remaining gap is the descriptor source material that makes those key intervals
cover row `0x2c`, not this field3 branch's content or timing.

The span-store callback split was initially useful but needed refinement. In
the milestone-positive non-stopping trace at `0x007385b8`, row `0x2c` has both
direct and mapping records: direct selected keys `51b5ee76a2571164` and
`f1c2f4c2bcc0c446`, plus mapping records for `76fadc9a6ef5051c`. What remains
absent from row `0x2c` records are the final lookup keys `0x869e4b9f` and
`0xb5fe16a5`; row `0x34` still lines up with the later failing intervals. So
the server gap is no longer a pure "row `0x2c` selects mapping, row `0x34`
selects direct" callback distinction. The unresolved boundary is the later
selected-key/final-key interval source that should make those final lookup
intervals cover incoming row `0x2c`.

Follow-up static analysis shows that the row `0x2c` mapping itself is static
client data. Function `0x0077f4b8` initializes a four-entry table at
`0x019b44d8` containing `76fadc9a6ef5051c` and passes it to `FUN_0073d6d0`,
which installs a mapping object from record-table and index-table ranges. That
makes the mapping callback path intentional; the likely server lever is the
selected route/activity/object state that makes descriptor lookup expose
intervals starting at `0x34` rather than covering incoming row `0x2c`.

The follow-up probe mode
`direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-12d16` preserves
the minimal parser-safe bootstrap and delays the richer mode-16 `0x12d`
activity payload until Stage20 generated traffic. Use it to test selected
activity/route state without changing the early class0 descriptor input.

Implementation note: split follow-ups under `stage20-off` response modes require
the encrypted `0x0a` no-reply path to call `maybeSendPush` before returning.
That regression is covered by
`TestStage20PushTriggerRunsWhenZeroAResponseIsDisabled`.

Corrected runtime runs with that fix show both delayed follow-ups are negative:

```text
.d1/runlogs/summary-20260518-175204-stage20-split-12d16-descriptor-fixed.json
.d1/runlogs/summary-20260518-175411-stage20-split-sibling-values-descriptor-fixed.json
```

In both runs the server sent the intended post-Stage20 follow-up after
`bap 0x0a response disabled`, reached `payload_len=1080`, and descriptor lookup
still saw two row-`0x2c` candidates with intervals beginning at `0x0034` and no
selection at `0x006b51f8`. Delayed mode16 activity and delayed field3
sibling-values content are therefore not the missing route handoff material.

Static MCP reads show the row-`0x2c` mapping key `76fadc9a6ef5051c` is one of
four literal keys copied from `0x0077f490` into the mapping object constructed
by `0x0077f4b8`. The direct span callback path uses a separate OPD table through
`0x0177f420 -> 0x017422c0 -> 0x0077f838`. Treat the mapping key as client static
alias data, not as a missing BAP literal.

The diagnostic mode
`direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-12d-stage20-key`
keeps the corrected split timing and the accepted mode16 `0x12d` envelope, but
seeds the 36-byte direct-`0x12d` activity key with the Stage20 tuple
`701cfa3e 7f9b89af ecbabae3 40fb9d24`, row-`0x2c` source keys
`76fadc9a6ef5051c` and `f1c2f4c2bcc0c446`, and marker word `0x24`. Use this to
test selected activity identity as the descriptor interval lever.

Runtime result: the tuple-seeded activity mode is negative. The server delivered
the post-Stage20 `0x12d` follow-up with digest `015cd4b79f29a0f8`, reached
`payload_len=1080`, and descriptor lookup still reported
`006b51f0=2`, `006b51f4=2`, `006b51f8=0` with both row-`0x2c` candidates
starting at interval `0x0034`. Activity identity is therefore not the observed
descriptor interval lever.

Static disassembly of the descriptor builder identifies the row-specific object
switch. At `0x00738b48`, the source-row walker indexes the global row table with
`source_row + row_base`, loads the row object into `r8`, and passes that object
to `0x00738a00`; `0x00738a00` then uses the embedded callback object at
`row_object+0x0c` for span expansion. The direct callback slot
`0x0077f838` resolves keys through the object's table at `+0x54`, while the
mapping callback slot `0x0073d754` binary-searches its static alias table. The
next runtime boundary is therefore the row-table object chosen for accepted
source rows `0x2c` and `0x34`, not another delayed payload variant. The
`stage20-descriptor-builder` probe now prints the accepted source row, row
object, embedded interface, vtable, and callback slot targets at `0x00738c68`.

Corrected row-object runtime confirms that boundary. With
`direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-apply`, the run
reached `payload_len=1080` and accepted row `0x2c` loaded class
`0x012bef00` with table field `+0x54=0x01aba028`, while accepted row `0x34`
loaded class `0x012be408` with table field `+0x54=0x01ab99e8`. Rows
`0x31/0x33/0x34` share the `0x012be408` class; rows `0x2c/0x36/0x39` share the
`0x012bef00` class. The remaining gap is the row-object construction/table
population path that causes Stage20 source row `0x2c` to be represented by the
mapping-class object instead of the direct interval material.

Static constructor lookup ties those runtime fields to two factory records.
The direct row-object constructor `0x00d768c0` is referenced by factory record
`0x017a5f40` (`725ad1d8 87a7707b`, flags `0x146`) and initializes table field
`0x01ab99e8`, matching accepted row `0x34`. The mapping row-object constructor
`0x00d9a3c0` is referenced by factory record `0x017a6380`
(`9a2db52b faa93a20`, flags `0x146`) and initializes table field `0x01aba028`
before overriding the base class to `0x012bef00`, matching accepted row `0x2c`.
The RSP probe preset `stage20-row-object-constructors` can sample just these
constructor entry/exit sites if the next runtime needs object creation timing.

The recursive descriptor processor `0x00738e4c` binds rows through
`0x007376c0` after tuple classification and row updates. `0x007376c0` checks
the global row table first; if a slot is empty it calls `0x00e5dbf4`, which
binary-searches a prebuilt row-object list at `manager+0x4c` by the halfword at
`candidate_object+0x14`, recursing through `manager+0x08` if needed. This makes
the row-`0x2c` mapping object a fallback binding, not proof that direct
Stage20 material exists for row `0x2c`.

A route-bitset accessor trace under the current Stage20-off baseline now
separates route-owner state from the missing input. The row-`0x0d` dependency
setters are hot (`0x4c` and `0x4e`), the corresponding route admissions are
installed, and the row-`0x2c` dependency branch stays cold because no row-`0x2c`
input reaches route admission in that window. The `0x4d`/`0x4f` setter rows
exist but were not exercised. This keeps the protocol boundary upstream of
route-owner bit mutation: the server still needs an earlier generated-response
or push/state sequence that produces the row-`0x2c` route input or current-row
installation for the `0x012bf4f0/0x017a6638` dispatch object.

Two delayed row-`0x34` diagnostic modes are available for the next bounded
runtime test. They keep the known Stage20-reaching selector-1 class0 bootstrap
and send key-high-9 material only after `post-stage20-generated-*`:
`direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-key9-childclass0-min-apply`
and
`direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-bodykey9-childclass0-min-apply`.
These are not a clean server default; they are targeted probes for whether
direct row-object material can be introduced after the early key9 modes'
pre-Stage20 disconnect point.

The delayed key-high-9 variant was runtime-negative for route admission:
`20260519-011540-stage20-split-key9-route-bitset` sent the post-Stage20
`stage20-key9-childclass0-followup` after the first large generated `0x0a` and
kept the session alive, but the `stage20-route-bitset-accessors` counts were
unchanged from baseline. Row `0x0d` admission still fired, `0x007620b4` stayed
cold, and the `0x4d`/`0x4f` setter rows were not exercised. Keep this mode as a
negative diagnostic, not a candidate clean default.

Static route-admission decode splits the next probe target more precisely:
`0x00761f98/0x00761fa0` test the direct row bit, while `0x007620b4` is the
fallback dependency check for row `0x2c`/`0x2b` and for row `0x0d` only when the
direct row bit is absent. The route-bitset preset now samples those direct-bit
PCs, so the next runtime can verify whether the hot row-`0x0d` installs are
direct-bit admissions and reserve `0x007620b4` specifically for missing
dependency fallback evidence.

The same preset now also samples the direct row-bit setters for row `0x0c`,
`0x0d`, `0x2b`, and `0x2c` (`0x00e80f50/0x00e80f94/0x00e81398/0x00e813dc` and
their stores). For Stage20, the useful positive signal is either the row-`0x2c`
setter/store pair or a dependency fallback hit at `0x007620b4`; repeated
row-`0x0d` direct-bit admissions alone are not sufficient evidence of the
missing final route state.

The first direct-bit runtime,
`20260519-013033-stage20-route-direct-bits`, kept the same Stage20-positive
milestones but showed no row-`0x2c` progress: `00e813dc/00e81400=0`,
`007620b4=0`, and `00e81824/00e81848/00e818ac/00e818d8=0`. The hot route
inputs decoded to row id `0x0c`; `0x00761fa0=0` proved they were not direct-bit
matches, while `0x4c/0x4e` companion bits allowed the existing row-`0x0d` style
installs. The preset now also counts `0x00761fb4`, `0x00761fc8`, and
`0x00762070` to split future row-`0x2c` compares from the row-`0x0c/0x0d`
companion path.

The registered-target trace narrows the current-row replacement boundary:
`0x006b8984..0x006b8a34` is hot, but it only observes active current objects on
`0x017a5f38`/`0x017a6378` targets and skips the replacement store at
`0x006b8a0c`. No dumped target-current hit uses `desc=0x017a6638`. In the same
window the `0x017a6638` dispatch-object constructor runs five times and the
bridge method `0x006d1450` runs for the successful progress events, but
`0x006d1570` stays cold. The failing registered-subobject is therefore not
missing because the target-current helper refuses to replace an inactive slot;
it never reaches that helper.

Static route-record decode shows the companion route bits are ordinary boolean
records. Rows `0x4c..0x4f` all use schema slot `0x01abc868`; the generated
accessor `0x00d666a8` extracts a single byte from the decoded object, and
`0x00d665f8` serializes the same one-byte object. The missing `0x4d/0x4f`
state is therefore missing boolean route-record input, not a special callback
path. The route-bitset RSP preset now dumps the route record key/schema and
`r24/r25` source spans on setter entry hits so the hot `0x4c/0x4e` carrier can
be copied deliberately before adding a server-side payload mode.

The trace-only source-span follow-up,
`20260519-025126-stage20-route-bool-trace-spans`, reached normal
generated-completion and keepalive milestones without perturbing boot. It
confirmed that the current baseline sets only the `0x4c`/`0x4e` boolean rows:
`00e817e0/00e81804=6`, `00e81868/00e8188c=4`, while
`00e81824/00e81848=0`, `00e818ac/00e818d8=0`, and the row-`0x2c` admission
fallback `0x007620b4=0`. A shared `r24/r25` source-span capture shows one
decoded parent/object carrier can drive both hot rows, but the adjacent static
rows `0x4d` and `0x4f` remain absent. Keep the boundary upstream of route-owner
bit mutation: a raw bool payload should wait until the `DAT_01abc868` BAP child
header/wire carrier is known and row-`0x2c` route input is observed.

Static decode of the failing `0x012bf4f0/0x017a6638` Stage20 dispatch object
shows it is not using the active `0x012c2438/0x017a7368` route owner directly.
Its constructor binds route table `0x01aba5a8`, and descriptor init
`0x006d14f0` registers exactly one bool route record at `0x0176c308` with key
`41ab3c3150b09277` and schema slot `0x01abc868`. The generic dispatch consumes
its current-row pointer from `object+0x60`, while observed current-row
installation currently only feeds generic `0x012bf114/0x017a7728` row objects.
The next clean protocol target is therefore the single-record
`0x01aba5a8`/`0x0176c308` bool route path or the dispatch object's
`object+0x60` current pointer, not speculative direct mutation of the adjacent
`0x4d`/`0x4f` companion bits.

Runtime trace `20260519-032820-stage20-dispatch-bool-route` confirms that
single-record table is initialized and live in the normal Stage20 window. The
trace reached generated-completion and keepalive milestones, stopped RPCS3
cleanly, and captured `0x01aba5a8 -> 0x0176c308` with route key
`41ab3c3150b09277`, schema slot `0x01abc868`, and schema value
`0x9cd3e72520143105`. The callback table resolves through
`0x01735960` to `0x00db1c70 -> 0x00d665f8` and
`0x00db1ca0 -> 0x00d666a8`, so this record is another plain one-byte
`DAT_01abc868` bool route.

That trace is still negative for the bootflow blocker. The constructor path for
the `0x012bf4f0/0x017a6638` dispatch class ran five times, but row-`0x2c`
route admission stayed cold (`0x007620b4=0`) and retained current-row samples
covered nearby `0x012c2808/0x017a7528` generic rows rather than the blocked
dispatch object. Treat `0x20143105` as a plausible schema/token clue only; a
raw bool child payload is not proven until the BAP carrier/key mapping for
`DAT_01abc868` records is identified or row `0x2c` reaches
route-admission/current binding.

Static route-owner decoding narrows the carrier search. The active
`0x017a7368` owner is registered by the table initializer at `0x007621f8` with
`0x34` records rooted at `0x01778380`. Runtime-hot keys
`e5ad5231721d2d43` and `39103557c456a048` are records `0x30` and `0x32`; their
cold neighbors `93179419e7eb3bb2` and `fd783812182c38e3` are records `0x31`
and `0x33`. The aggregate record at index `0x03` uses key
`9c36f3962b173339` and schema slot `0x01abcc00`, while the four companion
records all use bool schema `0x01abc868`.

The Stage20 dispatch class remains separate. The global route-owner list places
active owner `0x017a7368` at offset `0xb4`, but the failing dispatch owner
`0x017a6638` at offset `0x19c`; its only route record is still
`0x0176c308/key=41ab3c3150b09277/schema=0x01abc868`. The bridge method at
`0x006d1450` reads `object+0x6c` and chooses the downstream vslot from that
byte; the constructor already sets `object+0x6c = 1`. That makes the
single-record bool table less likely to be the missing current-row fix. The
blocked pointer remains `object+0x60`.

Static token checks also make a raw `0x20143105` bool-child payload too
speculative: known `0x7b` child headers are wrapper tokens (`0x264e4bef` for
class2 and `0x88190fe1` for class0), whereas `0x20143105` is only observed as
the low word of the bool checksum/blob at `0x0073b1b0`. Keep future payload work
anchored to a proven parent/class carrier or to a generated-response sequence
that creates the row-`0x2c` current-row binding.

The latest owner/list-walker samples correct the next protocol target again:
the hot no-current object in the retained trace is
`0x012c2808/0x017a7528`, not `0x012bf4f0/0x017a6638`. Static init
`0x0076dab0..0x0076db4c` registers `0x017a7528` with route table
`0x0177a968`, key `00000000603b1b64`, and schema slot `0x01abc880`.
The current-row setter boundary is now instrumented as
`stage20-current-row-setters-focused`; use
`tools/rsp_trace_summary.py --stage20-current-row-setters` on the next trace to
identify which setter callsite should populate `object+0x60` for this owner
before adding another BAP payload mode. The preset includes the row-`0x25`
system caller `0x0077ba98`, which passes `r30+0x64` to the shared setter.

The corresponding server-side probes are
`id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key603b1b64-term` and
`id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key603b1b64-stage20-off`.
They use the existing trace-positive `0x01f7` wrapper and encode
`00000000603b1b64` as the nested key, matching the `0x017a7528` static route
record. Prefer the `stage20-off` variant for the next runtime trace because it
still suppresses large `0x02bd...` Stage20 generated responses and isolates the
normal-response key change. Keep both opt-in until runtime proves one changes
the current-row setter or no-current counts.

Runtime proved the `603b1b64` normal-response carrier negative. The
`stage20-key603b-current-row-setters` run sent the expected
`00c801f7...603b1b64...` payload, then disconnected before keepalive and before
any pushes. The clean baseline with the updated row-`0x25` caller capture still
reaches keepalive; its `0x0077ba98` hits install row `0x25` on
`0x012c3030/0x017a7a28` system objects, not on the corrected
`0x012c2808/0x017a7528` owner. The next payload work should therefore look for
an upstream sequence or another setter path that binds the `0x017a7528`
owner's `0x21`/`0x22` rows, rather than promoting the key603b `0x01f7` wrapper.
The corresponding opt-in `0x7b` carrier probe is
`direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-key603b-childclass0-min-apply`:
it keeps the key-1 bootstrap and delays a key603b parent/class0-min child
snapshot until the Stage20 generated-request trigger.
Runtime shows this `0x7b` carrier is accepted but negative: it reaches keepalive
and sends the key603b parent/child snapshots, but the setter trace remains
baseline-equivalent with no `0x017a7528` current-row install. Treat both
key603b carriers as exhausted until a different schema/callsite explains how
the owner should bind rows `0x21`/`0x22`.

The current-row setter trace was widened after a static executable scan found
19 direct calls to `0x007712d4`, not just the five callsites covered by the
earlier focused traces. `stage20-current-row-setters-focused` and
`tools/rsp_trace_summary.py --stage20-current-row-setters` now include all 19
direct callers. Re-run the baseline or key603b `0x7b` carrier with the expanded
preset before treating the direct setter search as closed.
The expanded baseline run confirms the added 14 caller breakpoints stay cold in
the clean bootflow window; only route-admission `0x00762114` and row-`0x25`
system `0x0077ba98` fire, and neither binds `0x012c2808/0x017a7528`.
The expanded key603b `0x7b` carrier run is baseline-equivalent at this layer:
the same added 14 direct callers stay cold, and no direct `0x007712d4` setter
binds `0x017a7528`.

Static decode of the active route initializer gives a more plausible carrier
for the corrected rows than raw `0x603b1b64`: active table records at offsets
`0x30` and `0x60` use schema slot `0x01abc880` with key
`0x000000006c81dc24`. This matches retained runtime captures where the
`0x012c2808/0x017a7528` row-`0x21` and row-`0x22` no-current objects were
carried under `0x6c81dc24`.

The corresponding opt-in probes are:

```text
id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key6c81dc24-term
id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key6c81dc24-stage20-off
direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-key6c81dc24-childclass0-min-apply
```

They mirror the exhausted key603b normal-response and delayed-`0x7b` carriers,
but encode/snapshot the observed row binding key `0x6c81dc24`. Runtime status:
the delayed `0x7b` carrier is accepted but negative. With
`--bap-push-trigger post-generated-ack,post-stage20-generated-1`, the server
sent `stage20-key6c81dc24-childclass0-followup` after the first Stage20
generated request and both payloads carried the expected
`0000000100000004000000006c81dc24` prefix. The client stayed on keepalives,
but the widened current-row setter trace remained baseline-equivalent and did
not install `0x017a7528`.

The descriptor row-object installer now gives exact source keys for the later
`0x012bf4f0/0x017a6638` row-`0x3c` dispatch blocker. At installer checkpoint
`0x00739308`, row `0x3c` comes from source entry
`829f401b ef391fd2 cc635276 00000000`, while adjacent row `0x3d` comes from
`829f401b ef391fd2 efcc9d19 00000000`. The object is created with
`event=80822009`, `ident=003c0000`, `obj40=0000ffff`, `obj50=00800000`, and
non-null initial `current60=01800000`; later no-current samples show the same
row after mutation to `obj40=0080002c`, `obj50=00002c17`, and
`current60=00000000`.

Server-side Stage20 response probes for these keys are opt-in and still
negative:

```text
id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-key829f401bef391fd2-term
id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-key:<hex>
```

Runtime runs with `829f401bef391fd2` and parameterized `cc635276` both kept
the proven early sentinel response, sent a keyed `0x0b` to the first large
Stage20 `02bd...` request, then returned to keepalives and disconnected. These
results make the row-source key response a negative diagnostic, not a protocol
fix. The next boundary is why the installed row `0x3c` loses `current60`, not
which header3ffffff key to echo.

Follow-up traces with the `cc635276` keyed Stage20 response sharpen that
conclusion. The narrow `0x0076fda4:r24=0x2c` no-current sample went cold, and a
focused `0x0076fda8` trace showed seven current-row branch hits, including rows
sourced from `cc635276`. The bootflow still looped: the server answered
repeated large Stage20 generated requests with payload hash
`8457e85b1941d73d`, then the client returned to keepalives and disconnected.
Most importantly, the row-`0x2c` descriptor candidate trace stayed at the same
semantic blocker:

```text
006b51f0 row candidate gate: 2
006b51f4 row match gate:     2
006b51f8 row match selected: 0
r31=0000002c
r4m=00340000 00000001 00000018 00000000
```

So `cc635276` can move the late row/current symptom, but it does not lower the
descriptor interval below row `0x0034`. Treat header3ffffff key echoes as
diagnostic only; the protocol gap is still the upstream state that makes the
descriptor builder expose a row interval covering incoming row `0x2c` for tuple
`701cfa3e 7f9b89af ecbabae3 40fb9d24`.

A combined `cc635276` + delayed key9 follow-up is also negative. In
`20260519-073804-stage20-keycc-key9-descriptor-row2c`, the server sent the
minimal bootstrap, answered repeated large Stage20 requests, and delivered the
key9 parent+child follow-up, but the descriptor trace still showed two
row-`0x2c` candidates starting at `0x0034` and no selected row. The body-only
key9 follow-up at post-Stage20 timing disconnected before keepalive
(`20260519-074102-stage20-keycc-bodykey9-descriptor-row2c`) and kept the
descriptor PCs cold, making it a timing/session negative.

The harness now supports a narrower follow-up timing for these split Stage20
modes: include `first-keepalive` in `PushTrigger` and pair it with
`ZeroATrigger=stage20-first-keepalive` plus `ZeroAOrder=after-pushes`. That
leaves early non-Stage20 generated responses immediate, queues only the large
Stage20 `0x0b`, sends the split follow-up after the first keepalive status, then
releases the queued `0x0b`. This is only an opt-in diagnostic path for delayed
carrier timing.

The corrected timing run
`20260519-075810-stage20-keycc-bodykey9-stage20-first-keepalive-row2c` confirmed
that ordering: contexts 3/4 got immediate non-Stage20 `0x0b` responses, context
5 sent `bootstrap-min`, context 6 queued the keyed Stage20 `0x0b`, and context
7 sent keepalive status, the bodykey9 `0x7b`, then the queued `0x0b`. The client
reached generated-completion and keepalive, so the timing is accepted. It is
still negative for the descriptor interval: `006b51f0=2`, `006b51f4=2`,
`006b51f8=0`, with both row-`0x2c` candidate records still starting at
`0x0034`. Bodykey9 timing does not lower the descriptor range.

The follow-up row-object binding trace
`20260519-081132-stage20-row-object-binding-r26-1e-targetobjects` narrowed the
new target-window dump to `0x00737824:r26=0x1e`, avoiding the broad trace
timeout. It captured target object windows for the active Stage20 manager
`0x800355f0` and showed source rows `0x19`/`0x1d` binding into target row
`0x1e` (`017a7468`/`017a6398` -> `017a75c8`). Row `0x2c` still does not appear
at this gate, so `0x007376c0` remains excluded as the site that creates the
final `0x2c`/`0x34` interval split. Keep the next pass on the builder/final-key
table that installs `0x869e4b9f` and `0xb5fe16a5`.

For split `-then-` push modes, `tools/bootflow_probe.py` now derives the
default trigger list as `post-generated-ack,post-stage20-generated-1`; normal
single-phase push modes keep the old `post-generated-ack` default. This avoids
bootstrap-only false negatives when testing delayed Stage20 carriers.

The adjacent bool-route diagnostic
`direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-routebits4d4f-childclass0-min-apply`
also proved negative. It delays parent/class0-min snapshots for the cold route
bit keys `0x93179419e7eb3bb2` and `0xfd783812182c38e3` until the first Stage20
generated request. Runtime accepted the carrier and kept keepalives, but the
route-bit trace stayed baseline-equivalent: the `0x4d` and `0x4f` setters did
not fire, and the row-`0x2c` dependency path stayed cold. Do not promote this
carrier; it is evidence that these bool-route records need a different
DAT_01abc868 wire carrier or producer sequence.

The generated bool callback trace confirms that conclusion. Under the clean
Stage20 window, the active route owner reaches the `DAT_01abc868` deserializer
callbacks only for the hot route records:

```text
0x00e84970 -> 0x00e817e0  key=e5ad5231721d2d43  route bit 0x4c
0x00e84b68 -> 0x00e81868  key=39103557c456a048  route bit 0x4e
```

The static neighbors remain cold at the generated callback boundary:
`0x00e84a6c=0` for `93179419e7eb3bb2` and `0x00e84c64=0` for
`fd783812182c38e3`. The observed parent4/class0-min follow-up therefore did
not merely carry the wrong boolean value; it failed to reach the record
producer/dispatcher for those keys.

The Stage20 dispatch object's separate bool route also deserializes:
`0x00db1ca0` hits key `41ab3c3150b09277/schema=0x01abc868` twice with
`r3_bool=00`, but no corresponding current-row install appears. Protocol work
should now target the upstream callback source tuple that invokes these bool
record wrappers, especially the hot source fingerprint
`ecbabae3 40fb9d24 c1b37404`, instead of adding more raw adjacent-key
snapshots.

A follow-up stack capture on the bool wrappers found the common upstream
caller. All hot route wrapper hits and all dispatch bool wrapper hits saved
`LR=0x0077f7ec`, the instruction after a generic indirect callback at
`0x0077f7e8`. That caller loads the callback target through `r29+0x24`, passes
`r30/r28/r31`, then `bctrl`s into the record wrapper. Route hits carry active
descriptor `0x01ac15a0`; dispatch bool hits carry `0x01aba5a8`; both stacks
include direct table lookup helper `0x006a3238`.

This moves the next protocol boundary above `DAT_01abc868` bool
deserialize/setter code. The missing `0x4d`/`0x4f` route records are not being
selected by the direct-descriptor walker before the wrapper call, while the hot
`0x4c`/`0x4e` route records and dispatch bool `0x05` are. The next trace should
capture `CTR`, `r29`, `r30`, `r28`, and `r31` at `0x0077f7e8/0x0077f7ec` and
compare selected hot records with the absent cold callback OPDs.

The first focused direct-descriptor caller run used `CTR=0x00e84950` and
captured five route-bit `0x4c` calls at `0x0077f7e8`. Each call selected
`r29=0x01778c80`, key `e5ad5231721d2d43`, schema `0x01abc868`, callback slots
`0173eef8/0173ef00`, owner `0x017a7368`, and source fingerprint
`ecbabae3 40fb9d24 c1b37404`. The captured `r29` block includes the adjacent
cold key `93179419e7eb3bb2` and slots `0173ef08/0173ef10`, but that neighbor
is not the selected entry for these calls. Use the same caller preset with
`CTR` filters for `0x00e84a4c`, `0x00e84b48`, `0x00e84c44`, and `0x00db1c80`
to verify cold absence and compare the dispatch bool source context.

Those follow-up caller traces now confirm the split. Clean runs with
`CTR=0x00e84a4c` and `CTR=0x00e84c44` both reached generated-completion and
keepalive with zero `0x0077f7e8` caller hits, so the cold `0x4d`/`0x4f`
wrappers are not selected upstream. A clean dispatch run with
`CTR=0x00db1c80` produced two caller hits selecting `r29=0x0176c308`, key
`41ab3c3150b09277`, schema `0x01abc868`, callback slots `01735960/01735968`,
owner `0x017a6638`, and the same source fingerprint
`ecbabae3 40fb9d24 c1b37404`. Dispatch stacks use the direct descriptor
expand/copy path around `0x0077f914`; hot route-bit stacks carry the
`0x006a3238` direct-table lookup marker.

Decoded `r30` fields show those live dispatch bool calls target
`80822007/004e0000` and `80822009/003d0000`, not the blocked
`80822009/003c0000` object whose `obj40` selects incoming row `0x2c`. The
current-row problem is therefore still the missing/unbound row-`0x3c` dispatch
object, even though the same class's row-`0x3d` bool record is selected.

The descriptor final-key update probe now excludes another tempting writer.
`0x00737f44` walks key/row records and stores into row-object bitfields at
`0x007380cc`, but the active keys for those stores are the 11 local slot-table
tokens from `0x01990d20` (`f463098e`, `8803e48b`, ..., `6d22622c`). The final
lookup keys `0x869e4b9f` and `0xb5fe16a5` can appear nearby in the captured
key table, but they are not the keys whose slot bits are stored. A representative
Stage20-adjacent store uses `key=6d22622c` with adjacent `key_words` containing
`869e4b9f` and `b5fe16a5`, and it marks `row_ident=00030200` under
`desc=017a7368`. No store hit in the completed run targeted adjusted row
`0x2c` or row `0x34`.

The `0x00738200` row-span installer boundary now has an automated summary via
`tools/rsp_trace_summary.py --stage20-row-span-install`. On the saved
`20260518-165232` row-span trace, all 82 installer hits decode cleanly. Row
`0x2c` contributes only `76fadc9a6ef5051c` under schema `0x01abc8b8` section
2 and `f1c2f4c2bcc0c446` under schema `0x01abc8c0` section 0. Row `0x34`
contributes its expected source keys across the bool/scalar/vector schemas.
Neither `0x869e4b9f` nor `0xb5fe16a5` appears anywhere in that installer
summary, but static follow-up shows this absence is structural:
`0x00738200` expands source child records, while the final lookup keys live in
the sibling key table of the matched tuple.

Protocol implication: `0x00737f44` is a later slot-token capability bit pass,
not the creator of the final `0x869e4b9f`/`0xb5fe16a5` row intervals consumed
by `0x006b4f50`. The row-span installer confirms the source-child side of the
split, not final-key creation. The next builder trace should target the matched
tuple's sibling final key table and row interval table directly. A fixed
prearmed watch on the previously stable `0x8036c600` key-table range failed
with `E03` because that heap range is not mapped at trace start.

The next dynamic boundary is now instrumented as `stage20-final-key-append`.
Static disassembly of `0x00738460` shows the sequence:

```text
0x007388f0 calls 0x00738200 with output at stack+0x80
0x007388f4 checks stack+0x84 for a produced append record
0x0073891c calls the builder object +0x18 vslot with stack+0x80
```

`tools/rpcs3_rsp_probe.py stage20-final-key-append` captures those PCs plus the
caller stack window containing append input/output records, and
`tools/rsp_trace_summary.py --stage20-final-key-append` groups the generated
output key/count/offset by source row and selected child key. The first two
clean baseline runs reached `payload_len=1080`, but the RSP dump timed out
because the initial preset captured too much memory for up to 512 hits per PC.
The preset is now stack-focused by default, and the local GDB stub supports
limited dumps via `Qd1TraceDump:<pc>:<limit>` (`--trace-dump-limit` in
`tools/rpcs3_rsp_probe.py`). `--trace-no-default-memory` also allows
register-only discovery before paying for stack captures.

The low-overhead append-return run at `0x007388f4` found row `0x34` in the
register ring with `r30m=800462700000003400000000800461b0`; `r3=0x012be0c8`
or `r8=0x01abc868` narrowed the visible hit set while retaining that row. A
limited stack run with `r3=0x012be0c8` reached `payload_len=1080` and captured
the row-`0x34` return context:

```text
span_words=80046270 00000034 00000000 800461b0
selected_key=80bd319f1d3d54f9
schema=01abc868
input_words=80bd319f 1d3d54f9 01abc868 00000000 00000003 20000000 00000000 00000000
output_words=01abc868 01abc868 00000000 01000000 012be0c8 01fe676d 80802070 80814026
```

So the row-span return boundary is no longer the blocker. A vslot-focused
limited dump of `0x0073891c`/`0x00738924` also reached `payload_len=1080` and
showed the row-`0x34`/schema `0x01abc868` append crossing the builder object
`+0x18` call successfully:

```text
pc=0073891c phase=append_call source_row=0034
selected_key=80bd319f1d3d54f9
schema=01abc868
input_words=80bd319f 1d3d54f9 01abc868 00000000 00000003 20000000 00000000 00000000
output_words=01abc868 01abc868 00000000 01000000 012be0c8 01fe676d 80802070 80814026

pc=00738924 phase=append_return source_row=0034
r3=00000001 r4=00003f0d r5=01abc868 r6=00082406 r26=4375020c
```

The next dynamic boundary is therefore later than append production and append
admission: trace where this successful row-`0x34` append is inserted into, or
consumed from, the final lookup-key table before the failing descriptor lookup.

A tail-focused append trace now rules out immediate post-append cleanup as that
blocker. `20260519-103120-stage20-final-key-append-tail-limited-trace` reached
`payload_len=1080` and showed `0x00738924` and `0x00738930` both hit 3371
times, while the cleanup vslot path `0x00738940/0x00738954` stayed cold. The
row-`0x34`/schema-`0x01abc868` append still returned success at `0x00738924`
with selected key `80bd319f1d3d54f9`; `0x00738930` is the post-return flag
check, and static dump shows the hot path continues into the finalize calls at
`0x007389a4` or `0x007389dc` before the builder count decrement at
`0x007389ec`. Do not chase the local cleanup branch for this row. The next
protocol boundary is finalize result materialization or the later
`0x006b4f50` final lookup consumer.

The finalize-object follow-up moves the boundary one step later again. In
`20260519-104145-stage20-final-key-finalize-object-trace`, the same builder
object that accepted the row-`0x34` append (`r26=0x4375020c`) reaches the
finalize gate, aggregate-finalize path, single-finalize path, loop-continuation
gate, and expansion exit. The captured `r23+0x80` countdown is `3 -> 2 -> 1`,
with aggregate finalize used at `3/2` and single finalize at `1`. Do not chase
the row-span return, `+0x18` append, cleanup branch, or local finalize path for
this row. The remaining protocol target is the materialized final-key table or
the `0x006b4f50` consumer that still sees `0x869e4b9f`/`0xb5fe16a5` intervals
starting at row `0x0034` rather than covering incoming row `0x002c`.

One later check refines how to repeat that trace. Broad final-key append dumps
after the row-`0x34` finding are too expensive and can time out or crash RPCS3.
`20260519-110351-stage20-final-key-append-builder4375020c` proved that exact
register trace conditions work, but also showed that heap builder object
addresses are not stable across independent runs: filtering on `r26=0x4375020c`
captured different append records and did not recapture the prior
row-`0x34`/schema-`0x01abc868` append. Use same-run dynamic capture or stable
append-return fields such as `r4=0x00003f0d`, `r5=0x01abc868`, and
`r6=0x00082406` when narrowing the next final-key materialization probe.
Stopped-breakpoint follow-ups confirmed that `r6=0x00082406` reliably isolates
the row-`0x34` append return in a fresh run, but that breakpoint/watchpoint
continuation is not reliable on this path. Single-step after the hit timed out,
and a diagnostic emulation of the checkpoint instruction still left the
selected thread parked at the successor PC until interrupt. Prefer
non-stopping tracepoints. In the existing tail trace, the `r6=0x00082406`
discriminator is present only at `0x00738924` and `0x00738930`; by finalize,
`r6` is no longer row-specific.

The descriptor lookup consumer now has a safer summary path for the next
runtime comparison. `tools/rpcs3_rsp_probe.py` gives `stage20-descriptor-lookup`
default non-stopping memory captures around `0x006b4f50`, `0x006b5124`, and
the row gates, and `tools/rsp_trace_summary.py --stage20-descriptor-lookup`
joins the key-record gate to later row cursor checks. Running it on existing
row-gate logs confirms the same active mismatch in a directly readable form:
incoming row `0x002c` tests final keys `0x869e4b9f` and `0xb5fe16a5`, but both
cursor intervals still start at row `0x0034` with one `0x18`-byte interval, and
`0x006b51f8` remains cold. Use this summary for future server payload
comparisons instead of manually correlating `0x006b5124` key hits with
`0x006b51f0/0x006b51f4` row cursor addresses.

Treat raw adjacent-key bool payload experiments as closed. The current blocker
is the source/record selection feeding the dispatch/current-row direct
descriptor path.

The direct-descriptor caller summary now decodes the `r24` source-row vector
for the common bool callback boundary at `0x0077f7e8`. On the existing dispatch
bool caller trace, the live `80822009/003d0000` selection carries rows
`0x1d,0x09,0x0f,0x03,0x1e,0x1f,0x26,0x34,...` and
`source_has_003c=0`, while preserving the same source fingerprint
`ecbabae3 40fb9d24 c1b37404`. This confirms the blocked
`80822009/003c0000` row is constructed earlier from the `cc635276` source entry
but is not present in the later direct-descriptor source list that selects the
adjacent row-`0x3d` dispatch bool. Keep the next investigation on the
source-list/filter/range pass feeding `0x0077f7e8`, not on another
header3ffffff key echo or raw bool wrapper payload.

Static decode now pins that source-list pass to the `0x00738b48` source-row
walker. It loads the global row-table slot, optionally checks a `param_5`
source-row bitset, and only then calls `0x00738a00` for row expansion. The
existing accepted-source trace already has rows `0x003a`, `0x003b`, and
`0x003d`, but not `0x003c`, so the blocked dispatch row drops before
`0x00738a00`, `0x00738200`, or `0x0077f7e8`. Use
`stage20-source-row-gate` plus `--stage20-source-row-gate` for the next
non-stopping runtime trace; the immediate question is whether row `0x003c`
loses at a null row-table slot or at the optional bitset gate.

The existing accepted-source pass already answers that question for the matched
tuple: its row `0x003b` source record is at `0x8036b9dc`, and row `0x003d` is
the immediately following 12-byte record at `0x8036b9e8`, with `bitset_ptr=0`
for the pass. Row `0x003c` is therefore absent from the tuple's source-record
list rather than rejected by the row-table slot or bitset checks. The next
boundary is the upstream tuple/source-list material that contains the
row-`0x003b` and row-`0x003d` direct-dispatch source records but omits
row `0x003c`.

The row-span installer trace mirrors the same omission: rows `0x003a`,
`0x003b`, and `0x003d` have source-child span entries, but row `0x003c` has
none. The row-`0x003d` entry still carries the dispatch bool key
`41ab3c3150b09277`. To make the next runtime pass identify the source-list
owner directly, `stage20-source-row-gate` now also captures the `0x00738b48`
entry tuple (`r4`), and `--stage20-source-row-gate` emits `entry_groups` with
the tuple source/key offsets and decoded source-row order.

The first delayed post-ack software-breakpoint capture at that entry was
`20260519-124119-stage20-source-row-gate-entry-break`. It hit the final tuple
`701cfa3e 7f9b89af ecbabae3 40fb9d24` with `r7=0`, `r8=0`, `r9=9`,
`source_count=8`, `source_offset=0x1c`, `key_count=0`, and decoded source rows
`0x0000..0x0007`. That is a separate final-tuple walker pass, not the later
direct-dispatch source list that contains rows `0x003a`, `0x003b`, and
`0x003d`. The row-`0x003c` omission therefore remains upstream in the direct
dispatch bool source-list material, not in this final tuple pass.

A targeted one-shot entry capture,
`20260519-124833-stage20-source-row-gate-entry-r9-3e`, then stopped on that
direct-dispatch pass by requiring `r9=0x3e` at `0x00738b48`. The tuple pointer
was `r4=0x8036b8c0`; the tuple header was
`701cfa3e 7f9b89af ecbabae3 40fb9d24`; `source_count=0x13`,
`source_offset=0x1c`, `key_count=2`, and `key_offset=0x0d34`. The decoded
source rows were
`0x0000,0x001c,0x001e,0x0029,0x002c,0x002f,0x0030,0x0031,0x0032,0x0033,0x0034,0x0035,0x0036,0x0037,0x0038,0x0039,0x003a,0x003b,0x003d`.
Row `0x003c` is absent from the direct-dispatch tuple itself. The tuple's final
keys are `0x869e4b9f` and `0xb5fe16a5`, and both key row lists contain one row
interval starting at `0x0034`. The row-`0x003d` source child span still carries
the dispatch bool key `41ab3c31 50b09277` at child offset `0x1c8`. This makes
the current server-side target explicit: preserve the row-`0x002c` source and
row-`0x003d` dispatch bool material, but identify why the generated tuple
omits the row-`0x003c` source record needed by `80822009/003c0000`.

One narrowly scoped field3 diagnostic is now closed. Static schema decode of
`0x80801705` shows two present nested `0x808018c5` fields. New push mode
`direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-stage20-request-sibling-values-01705-both-apply`
keeps the populated resolved `0x8080172c` branch and the `0x808017f0` sibling
values, but also marks `0x80801705.field1` present. Runtime
`20260519-130113-stage20-01705-both-source-row-entry-r9-3e-rebuilt` sent that
1144-byte final `0x7b` payload (`sha256_8=4af712d01fc5814a`), reached
`payload_len=1080`, and hit the `r9=0x3e` source-row entry. The tuple was
unchanged: the source rows remained
`0x0000,0x001c,0x001e,0x0029,0x002c,0x002f,0x0030,0x0031,0x0032,0x0033,0x0034,0x0035,0x0036,0x0037,0x0038,0x0039,0x003a,0x003b,0x003d`,
with no row `0x003c`, and final keys `0x869e4b9f` and `0xb5fe16a5` still had
single row intervals starting at `0x0034`. Treat `0x80801705.field1` as
negative for the row-`0x003c` source-list omission. The earlier
`20260519-125748-stage20-01705-both-source-row-entry-r9-3e` run is invalid
protocol evidence because it used a stale `.d1/d1-server-test` binary and
rejected the new push mode before sending pushes.

The next upstream trace moves the row-`0x003c` omission from the tuple walker
to the descriptor table selected by the recursive processor. A delayed-push
attempt (`20260519-131211-stage20-classifier-entry-r8-3e`) is invalid protocol
evidence because the 15s push delay let the client close after only the first
push. The no-delay retry
`20260519-131523-stage20-classifier-entry-r8-3e-nodelay` hit
`0x00738c84` with `r8=0x3e`:

```text
pc=00738c84 lr=00738fe4 ctr=006b1b74
r4=8036b5d0 r5=00000001 r6=00000000 r7=00000000 r8=0000003e
r20=80822010 r26=8036b5d0 r29=0000003e r30=00000000 r31=00000001
```

At `0x00738c84`, the tuple-array bounds are derived from the table header:
`*(0x8036b5d0+0x24)=1` tuple and `*(0x8036b5d0+0x28)=0x2b8`, placing the single
tuple at `0x8036b8c0`. That is exactly the later direct-dispatch tuple whose
source rows skip `0x003c`. The owner context is the recursive descriptor
processor's `r20=0x80822010`; treat this as a runtime descriptor-table
selection boundary, not as evidence for another class0 field3 leaf toggle.

Static follow-up separates the row-object installer from this tuple source
selection. `FUN_00739148` installs row objects from the resolved table's
0x10-byte row-object list; the existing `0x80822009` installer trace shows
row `0x003c` installed from `0x8036b770` with source
`829f401b ef391fd2 cc635276`, and row `0x003d` installed from `0x8036b780`
with source `829f401b ef391fd2 efcc9d19`. Both are present before the later
classifier tuple at `0x8036b8c0`. The active gap is therefore not row-object
construction or installation; it is the later tuple/source-list material that
omits `0x003c` while retaining `0x003d`.

The tuple child spans now decode cleanly. The row `0x003b` source record has
child key `537e615d7dccd2d7`; row `0x003d` has child keys
`00000000609a75f0` and `41ab3c3150b09277`. The corrected row-span installer
summary independently shows `source_row=003b` selecting `537e615d7dccd2d7` and
`source_row=003d` selecting those two child keys, while `source_row=003c` is
absent. That rules out child expansion or span installation as the place where
row `0x003c` is lost; the source-record list selected for owner `0x80822010`
never contains it.

Static mapping puts two adjacent child keys on known descriptor registries.
`537e615d7dccd2d7` is at `0x006c3890` and `FUN_006c38a0` registers it in the
`DAT_01ab9f50` set with schema `0x01abc8c0`; `41ab3c3150b09277` is at
`0x006d14d0` and `FUN_006d14d8` registers it in the dispatch-bool set
`DAT_01aba5a8`. The `609a75f0`, `cc635276`, and `efcc9d19` lows are absent
from static EBOOT byte-pattern searches, so treat those as runtime/generated
row/source material. The next targeted runtime probe is
`stage20-descriptor-recursive-owner`, filtered to `0x00738e4c:r4:0x80822010`
and `0x00738fe4:r20:0x80822010`, to capture the recursive descriptor
processor's owner path and resolved table before broader payload experiments.
Decode the resulting log with
`tools/rsp_trace_summary.py --stage20-descriptor-recursive-owner`; it reports
entry owner groups, return table groups, row-object `cc635276`/`efcc9d19`
presence, and whether the selected tuple source rows include `0x003c`.
Use the non-stopping trace path, for example:

```sh
python3 tools/rpcs3_rsp_probe.py stage20-descriptor-recursive-owner --trace-only --wait-timeout 30 --trace-dump-filter-pc 0x00738e4c --trace-dump-filter-pc 0x00738fe4 --trace-condition 0x00738e4c:r4:0x80822010 --trace-condition 0x00738fe4:r20:0x80822010
python3 tools/rsp_trace_summary.py --stage20-descriptor-recursive-owner .d1/runlogs/<recursive-owner-log>
```

The server also has a parameterized delayed Stage20 `0x7b` carrier for this
specific source-key question:

```text
direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-key:<hex>-childclass0-min-apply
direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-key:<hex>-childclass0-field3-stage20-request-sibling-values-01705-both-apply
```

The `key:cc635276` concrete forms are listed in `KnownPushModes`, and arbitrary
hex keys are parsed at runtime. Use these only as targeted probes alongside the
recursive-owner capture: they should answer whether delayed direct descriptor
material for a runtime source low changes the final tuple/source list, not
replace the row `0x003c` source-list investigation. The minimal suffix sends a
parent+class0-min pair; the field3 suffix sends the Stage20 request
sibling-values body under the supplied key.

That targeted probe is now negative. In
`20260519-142657-stage20-param-keycc-recursive-owner`, the server sent the
known selector-1 class0 bootstrap at `post-generated-ack`, then sent the
`cc635276` parent+class0-min pair after the first Stage20 generated `0x0a`.
The run still reached keepalives and then a second Stage20 generated `0x0a`.
The recursive-owner trace matched three owner `0x80822010` entries and three
classifier returns; all returns resolved the same tuple
`701cfa3e 7f9b89af ecbabae3 40fb9d24` at `0x8036b8c0` with
`source_count=0x13`. The row-object table did contain both the `cc635276` and
`efcc9d19` source entries, but the selected source rows stayed
`0000,001c,001e,0029,002c,002f,0030,0031,0032,0033,0034,0035,0036,0037,0038,0039,003a,003b,003d`;
`source_has_003c=0` and `source_has_003d=1`. So the next target is the
recursive classifier's source-row inclusion/suppression rule for row `0x003c`,
not another delayed direct carrier for the row-source low.

The richer parameterized carrier is also negative. In
`20260519-143820-stage20-param-keycc-field3-recursive-owner`, the server sent
plan `stage20-param-key-field3-stage20-followup` for `key:cc635276` after the
first Stage20 generated request and then remained in keepalives until harness
stop. This changes the symptom slightly from the minimal run because no second
large Stage20 request arrived before timeout, but it does not fix bootflow. The
recursive-owner classifier still selected table `0x8036b5d0`, tuple
`0x8036b8c0`, and the same source rows
`0000,001c,001e,0029,002c,002f,0030,0031,0032,0033,0034,0035,0036,0037,0038,0039,003a,003b,003d`;
`source_has_003c=0` and `source_has_003d=1`.

`tools/rsp_trace_summary.py --stage20-descriptor-recursive-owner` now emits the
row-object entries in addition to the selected tuple source rows. The field3
run shows row object index 11 at `0x8036b770` as
`829f401b ef391fd2 cc635276 00000000` and index 12 at `0x8036b780` as
`829f401b ef391fd2 efcc9d19 00000000`. So `cc635276` and `efcc9d19` are both
materialized in the row-object table, while row `0x003c` is still absent only
from the tuple source-record list.

Static descriptor tooling now prefers non-empty validated roots over zero-field
metadata stubs. In particular, `0x808018c7` resolves to root `0x010b8090`
with 14 fields instead of the alternate zero-field root `0x00fc3cac`.

Operational note: the local RPCS3 trace-memory stub caps each capture rule at
`0x400` bytes. The `stage20-source-row-gate` default tuple capture is split into
four `0x400` windows, and the summary merges those windows. The bootflow probe
also forwards the server's existing BAP push delay flags, which allows an
after-ack RSP attach before the delayed push burst.

For the next non-stopping classifier-table pass, use
`stage20-descriptor-builder` filtered to `0x00738c84:r8=0x3e`. Its default
trace-memory rules now capture `r4` across five `0x400` windows, and
`tools/rsp_trace_summary.py --stage20-classifier-entry --reg-eq r8=0x3e`
decodes the descriptor-table sections. The summary reports whether the
row-object list still contains `cc635276`/`efcc9d19`, whether the tuple source
list contains `0x003c`/`0x003d`, the preserved owner/table registers
(`r20`/`r26`), and the seven iterator sections built by `0x007362c8` from
`table+0x2c`. The existing no-delay classifier log is a stopped breakpoint
dump, not a raw tracepoint log, so it is useful as manual evidence but not
input for that summary.

The non-stopping classifier-entry pass is now captured. Runtime
`20260519-144603-stage20-classifier-entry-r8-3e-trace` used the parameterized
`key:cc635276` field3 Stage20 follow-up and traced `0x00738c84` with
`r8=0x3e`. The server sent plan
`stage20-param-key-field3-stage20-followup` after the first large Stage20
generated request; the client still did not progress cleanly, and this longer
trace later saw a second large Stage20 generated request before keepalives.
Treat the payload shape as accepted but still negative for bootflow.

The classifier summary matched three `0x00738c84` hits. All selected table
`0x8036b5d0` and tuple `0x8036b8c0` with tuple head
`701cfa3e 7f9b89af ecbabae3 40fb9d24`, `source_count=0x13`,
`source_offset=0x1c`, `source_base=0x8036b910`, `key_count=2`, and
`key_offset=0x0d34`. The row-object table still contains both runtime sources:
index 11 at `0x8036b770` is
`829f401b ef391fd2 cc635276 00000000`, and index 12 at `0x8036b780` is
`829f401b ef391fd2 efcc9d19 00000000`. The selected tuple source rows remain
`0000,001c,001e,0029,002c,002f,0030,0031,0032,0033,0034,0035,0036,0037,0038,0039,003a,003b,003d`;
`source_has_003c=0` and `source_has_003d=1`.

`tools/rsp_trace_summary.py --stage20-classifier-entry` now also emits
`source_details` for each tuple source record. In this trace, row `0x003a`
carries child keys `c4c1a72b de05f47f` and `e0483696 a51e3097`; row `0x003b`
carries `537e615d 7dccd2d7`; and row `0x003d` carries
`00000000 609a75f0` plus the dispatch bool key `41ab3c31 50b09277`. There is
no row `0x003c` source record at classifier entry. This moves the active
blocker one step earlier: row `0x003c` is absent from the selected tuple/source
list before `FUN_00738b48` walks it, even though the row-object table already
contains the `cc635276` source row object.

Static search of `EBOOT.elf` found the tuple head once at file offset
`0x720090`, which maps through the first LOAD segment to VA `0x730090`.
The exact row-object sources `829f401b/ef391fd2/{cc635276,efcc9d19}` and the
runtime source-tail rows `0x003a,0x003b,0x003d` were not present as byte
patterns. Treat the tuple/template identity as static, but the row-object list
and selected source-record rows as runtime-generated material. The next useful
target is the code/data path that instantiates the `0x730090` tuple template
into table `0x8036b5d0` and decides the source-record list, not another
Stage20 response-key carrier.

There is also an early non-split parameterized carrier for the same
`cc635276` field3 body:

```text
direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-plus-key:<hex>-childclass0-field3-stage20-request-sibling-values-01705-both-apply
```

Unlike the delayed `-then-key:<hex>-...` form, this mode sends the keyhi
class0-min bootstrap and the keyed field3 body together at the selected push
trigger. Use it only as a timing diagnostic; it does not supersede the delayed
mode.

Two early timing probes are now negative. The intermediate replacement route
`20260519-150109-stage20-early-keycc-field3-classifier-entry`, which used
`cc635276` as the early parent instead of the proven keyhi parent, never
entered the classifier path (`matched_stage20_classifier_entry=0`). The
corrected early-plus route
`20260519-150430-stage20-earlyplus-keycc-field3-classifier-entry` did enter
Stage20 and sent the keyhi min pair plus the `cc635276` field3 pair in the same
`post-generated-ack` burst. It still selected the same classifier table
`0x8036b5d0`, tuple `0x8036b8c0`, tuple head
`701cfa3e 7f9b89af ecbabae3 40fb9d24`, source count `0x13`, and source rows
`0000,001c,001e,0029,002c,002f,0030,0031,0032,0033,0034,0035,0036,0037,0038,0039,003a,003b,003d`.
`source_has_003c=0` and `source_has_003d=1` remained unchanged. So the missing
row `0x003c` is not caused by sending the `cc635276` field3 body too late.

Ghidra static follow-up on the static tuple head found that `0x7300a0` copies
the inline constant at VA `0x730090` into globals `0x01998180/0x01998188`.
Helper `0x7300c8` builds a four-key query consumed by the classifier/query
path, while `0x00739a9c` reads the tuple-head globals as part of a default
string/key lookup around `DAT_00f12f70`; it is not currently evidence for the
row `0x003c` source-list generator. The next useful trace should decode the
iterator/section arrays hanging off table `0x8036b5d0`, or find the builder
that materializes the runtime source rows from the static tuple identity.

The iterator decode is now done and is negative for source-row selection.
`tools/rsp_trace_summary.py --stage20-classifier-entry` emits
`iterator_values` for the seven section arrays described by `table+0x2c`.
On `20260519-150430-stage20-earlyplus-keycc-field3-classifier-entry`, the
decoded sections are constants/query data: scalar words, float words, hash
words, pointer words, and halfwords `0032,0019,001b,0006`. They do not contain
row `0x003c` and do not match the tuple source rows. Static Ghidra confirms
the same shape: `0x00738c84` builds iterator begin/end pairs, builds a query
tuple, searches tuple records, and then calls `0x00738b48`; `0x00738b48` only
walks the chosen tuple source-record list. `0x00738e4c` has already
materialized the descriptor table before that classifier call.

The existing row-object installer trace proves the omitted row object itself is
present. Row `0x003c` installs from `0x8036b770` with source low `cc635276`,
descriptor `0x017a6638`, `obj40=0000ffff`, `obj50=00800000`, and
`current60=0`. Row `0x003d` installs from `0x8036b780` with source low
`efcc9d19`, the same descriptor and `obj40/current60`, but `obj50=00d00000`.
The remaining gap is the runtime source-record list builder for table
`0x8036b5d0`/source base `0x8036b910`; payload timing, iterator constants, and
row-object installation are no longer the active suspects.

There is now a multi-key split probe for the row-`0x003c` pairing hypothesis:

```text
direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-keys:<hex>,<hex>[,...]-childclass0-field3-stage20-request-sibling-values-01705-both-apply
```

The specific next candidate is:

```text
direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-then-keys:cc635276,efcc9d19-childclass0-field3-stage20-request-sibling-values-01705-both-apply
```

This mode sends the normal keyhi bootstrap at `post-generated-ack`, then emits
the full keyed field3 Stage20 follow-up pair for each key after the configured
Stage20 generated-request trigger. It exists because row `0x003c`'s installed
source entry spans the same `cc635276/efcc9d19` runtime source lows that single
key probes tested separately or incompletely. Use the classifier-entry
`r8=0x3e` trace to judge it; the meaningful signal is whether the selected
tuple source list gains row `0x003c`, not merely whether keepalives continue.

Runtime `20260519-152542-stage20-dualkey-cc-ef-classifier-entry` tested that
exact mode with a rebuilt `.d1/d1-server-test`. The server sent parent/body
pairs for both `cc635276` and `efcc9d19` after the first large Stage20
generated request. The client accepted the pushes, reached keepalives, and
later emitted another large Stage20 request, so the shape is operationally
accepted but negative.

The classifier trace remained identical: table `0x8036b5d0`, tuple
`0x8036b8c0`, source count `0x13`, source rows
`0000,001c,001e,0029,002c,002f,0030,0031,0032,0033,0034,0035,0036,0037,0038,0039,003a,003b,003d`,
`source_has_003c=0`, `source_has_003d=1`, and row-object entries for both
`cc635276` and `efcc9d19`. Treat paired runtime key material as ruled out for
the current table/source-list gap.

Runtime `20260519-153900-stage20-row-cleanup-dualkey` traced the cleanup helper
between row-object installation and the classifier. Static disassembly shows
`0x00739054` merges paired scratch row-object slots or deletes the high-row
slot when the low-row slot is missing. In the dual-key run, the delete path
never fired (`0x00739114/0x00739130` both zero hits). The relevant
`0x80822010` descriptor row list includes leaf rows `0x003c` and `0x003d`, but
their scratch slots are zero at cleanup exit. This makes cleanup a ruled-out
pruning point; focus should move one step earlier to the row-object
installer/admission path or the source-record materializer.

Correction from the caller-boundary row-object installer trace: `0x80822010`
was the wrong owner for the row-`0x003c` admission question. The
`20260519-160912-stage20-installer-call-80822010-r30return-dualkey` trace
captured three calls for `r30=0x8035dd50`, but neither decoded descriptor row
list contained rows `0x003c` or `0x003d`.

The owner whose row lists contain both rows is `0x8082200e`. Runtime
`20260519-161406-stage20-installer-call-8082200e-r30return-dualkey` captured
seven call/return pairs for `r30=0x8035db50`, `row_count=0x4f`, and event/key
`r4=0x80822007`. Its full-install call uses `r31_selector=0` and no `r6`
bitset, so all rows are admitted and the output counter advances to `0x4f`.
The filtered calls use `r31_selector=0x2e` and pass a stack bitset whose first
words are `00000000 00004ffc 00000000 ...`; in those calls
`bitset003c=0` and `bitset003d=0`.

Static disassembly of `FUN_007393c0` explains the split. Selector zero passes
`r6=0` to the row-object installer. A nonzero selector clears a stack bitset,
walks edge records matching that selector, ORs their row bits into the stack
mask, and passes the mask as `r6` at the `0x007395c0` call to `0x00739148`.
Therefore rows `0x003c/0x003d` are present in the descriptor but excluded by
the selector-`0x2e` bitset before installation. The next protocol target is
the caller/recursive descriptor route that chooses selector `0x2e` for owner
`0x8082200e`, not additional field3 timing or row-cleanup variants.

The selector source has now been traced one step earlier. Static disassembly of
the caller loop at `0x0074a32c` shows that the path takes selector `r30` from
`lhz r30,0x14(r28)` at `0x0074a744`, where `r28` is the previous accepted child
object from the descriptor child loop. The callback chain is:

```text
0x0074a744 source selector halfword from prior child
0x0074a788 call 0x0073a0f8
0x0073a0f8 call 0x00739880
0x00739880 call FUN_007393c0
```

Runtime `20260519-165610-stage20-selector-accepted-narrow-prearm-dualkey`
prearmed a narrow trace at the accepted-prior-child gate `0x0074a738`. It
captured eight accepted prior children before the Stage20 `payload_len=1080`
checkpoint. Every accepted prior child is row `0x002e`; none are row `0x003c`.
Six hits are under owner `80822007/002d0000` and two are under owner
`80822009/002d0000`, all with prior child `*/002e0000`, prior mode `0x02`, and
prior flags `0x00002406`.

This corrects the active protocol hypothesis again: selector `0x2e` is already
fixed by the descriptor child loop before the callback reaches the
row-installer filter. The next useful target is the producer/admission path for
the row-`0x002d` child list, especially why only prior child `0x002e` reaches
the accepted gate. Treat more `cc635276/efcc9d19` field3 timing or key-pair
variants as ruled out unless a new trace points back to payload content.

A direct child-advance sample at `0x0074aad8` agrees with that direction but
does not fully enumerate the list. Runtime
`20260519-170059-stage20-selector-child-advance-narrow-prearm-dualkey` captured
`0x0074aad8=2406` hits and dumped the last 160; all decoded tail hits are
owner `80822009/002d0000` advancing child `80822009/002e0000`. Full-ring dump
attempts with 24-byte headers (`20260519-170323...`) and then 8-byte row-id
offset captures (`20260519-170807...`) both reached `payload_len=1080` but
failed in the RSP trace dump path. The current trace API is therefore too
high-volume for full child-list enumeration at this point. Use the accepted
gate result as the reliable selector evidence, and move the next probe to the
producer/admission path for the `0x002d` child list or to a lower-level trace
filter that can count/dump only selected child rows.

The child-list producer/admission path has now been isolated. Static
disassembly shows `0x0074a094` links a child into the owner's `+0x164`
intrusive list. At the write point `0x0074a144`, `r30` is the owner base and
`r31` is `child+0x28`, so the child row header must be captured from
`r31-0x18`.

Tooling notes from this step: `tools/rpcs3_rsp_probe.py` accepts wrapped
32-bit trace-memory offsets so `--trace-memory-rule=...:r31:-0x18:0x8`
captures the child event/ident pair, and `tools/rsp_trace_summary.py` decodes
Stage20 selector objects from explicit offset captures instead of treating a
`+0x10` capture as a full object.

Runtime `20260519-172648-stage20-selector-child-insert-link-childbase-prearm-dualkey`
prearmed a non-stopping trace at `0x0074a144`, reached `payload_len=1080`,
dumped all ten insertion hits, and stopped RPCS3. All ten insertions are
`0x002d -> 0x002e`: seven `80822007/002d0000` owners insert
`80822007/002e0000` children, and three `80822009/002d0000` owners insert
`80822009/002e0000` children. No insertion in this producer trace creates a
row-`0x003c` or row-`0x003d` child.

Active interpretation: the row-`0x002d` child list consumed by the selector
callback is built with only row-`0x002e` children. This explains why the later
callback always uses selector `0x2e` and why the `0x8082200e` filtered
row-installer calls exclude descriptor rows `0x003c/0x003d`. The next protocol
target is upstream of `0x0074a094`: the caller/candidate path that decides
which children are eligible for insertion into the `0x002d` list.

The insertion caller has also been identified. Runtime
`20260519-173539-stage20-selector-child-insert-callerlr-prearm-dualkey`
captured `r1+0xc0` at `0x0074a144`; all ten insertion hits carry saved caller
return address `0x006a0100`. The live `lr=0x0074a0d4` is only the internal
return address inside `0x0074a094`.

Static disassembly shows `0x006a00ac` is a generic list helper. It sets
`r31 = child+0x28`, dispatches the owner vtable slot at `+8` to the
`0x0074a094` producer, returns at `0x006a0100`, and writes the child link into
the caller cursor. The relevant xref into this helper is `0x0074a7a4`, directly
after the selector loop obtains a child object:

```text
0x0074a788 bl 0x0073a0f8
0x0074a78c r31 = r3
0x0074a798 r5 = r31
0x0074a79c r3 = r1+0x8c
0x0074a7a0 r4 = r25
0x0074a7a4 bl 0x006a00ac
```

Inside the callee chain, `0x0073a0f8` calls `0x00739880`; that function keeps
the selector in `r30`, calls `0x007393c0` with the selector, then builds and
returns the row object. With selector `0x002e`, the insertion path should be
expected to return and link row `0x002e`. The next server/payload target is not
the insert helper but the prior selector source that fixes the loop on
`0x002e`.

A final low-volume check at the direct factory call agrees with this. Runtime
`20260519-174627-stage20-selector-call-r4-prearm-dualkey` traced only
`0x0074a788` with default memory disabled. The dual-key Stage20 field3 run
again reached the large Stage20 request and keepalives. All eight factory calls
used `r4=0x002e`/`r30=0x002e`: six under owner `0x80822007` and two under
owner `0x80822009`. No call used selector `0x003c` or `0x003d`.

So the active protocol question is now before `0x0074a788`: how the
`0x0074a32c` selector loop's child list is built, and why the `0x0074e2a0`
list-builder calls leave only row `0x002e` available for this path.

Follow-up `20260519-175450-stage20-selector-list-builder-prearm-dualkey`
sampled the visible `0x0074a32c -> 0x0074e2a0` list-builder call sites. The
helper entry was hot (`0x0074e2a0=31911`), but its materialize/store path stayed
cold (`0x0074e384=0`, `0x0074e3a0=0`). This helper therefore appears to refresh
already-equal slots in the Stage20 window rather than create the `0x002d`
child list. The row-`0x002e` selector state is established earlier.
