# Client Patches

## Bind Breakpoints

RPCS3 can break on the game-side bind path, but PINE does not expose breakpoint control. Use the RPCS3 debugger for interactive breakpoints. The useful targets for this bind are:

- `0x00f0fcb4`: the EBOOT import stub for `sys_net` `bind`.
- `0x01dd10a4`: the `libnet` HLE implementation PC that RPCS3 logs for `sys_net_bnet_bind`.

The log line's module address is inside `libnet`, not the game caller. Static xref scanning found two direct EBOOT calls to the `bind` import:

- `0x00a4cafc`: a small wrapper that builds a `sockaddr_in`, calls `bind`, and closes the socket on failure.
- `0x00b1a458`: a thinner wrapper that converts an address object and calls `bind` directly.

## Demonware Local UDP Port

The first low local bind path is Demonware game socket setup. Its caller chain is:

```text
0x00a45708 -> 0x00a44704 -> 0x00c6afac -> 0x00a4cafc -> 0x00f0fcb4
```

`0x00a44704` is Demonware socket setup. It extracts the requested local port from an address object, tries to bind it, and has retry/error logging nearby for socket create/bind failure. Strings in the same pointer table include `Create socket failed`, `Socket bind failed, but subsequent close succeeded!`, and `Game socket failed to close with an error`.

For local private-server work, force this Demonware game socket onto an unprivileged loopback port:

```text
VA 0x00a44748:
  7c7d1b78  or r29,r3,r3
  3ba02711  li r29,10001
```

For the decrypted EBOOT ELF layout, the file offset is `0x00a34748` because the first load segment is mapped at `0x10000`.

## Voice-Adjacent UDP Port

After the Demonware path is moved to `10001`, a separate bind still tries `127.0.0.1:1001` immediately before `cellVoiceInit`. That bind goes through the second direct wrapper:

```text
0x007a1330 / 0x007a147c -> 0x001143c0 -> 0x001158fc -> 0x00b1a458 -> 0x00f0fcb4
```

The relevant source constant is not one of the unrelated `1001` thread-priority literals. The client initializes a small global network config at `0x00116f18`:

```text
VA 0x00116f18:
  386003e8  li r3,1000
  388003e9  li r4,1001
  907e0188  stw r3,0x188(r30)
  909e018c  stw r4,0x18c(r30)
```

The getter at `0x00117230` returns the second value. The call sites at `0x007a1330` and `0x007a147c` use that value while creating a socket/address object that later reaches the `0x001158fc` bind path. Runtime ordering places this socket setup immediately before the `cellVoice` API calls, so this is best treated as voice-adjacent local socket setup rather than a Demonware game socket.

Patch the initialized second port to an unprivileged loopback port:

```text
VA 0x00116f1c:
  388003e9  li r4,1001
  38802712  li r4,10002
```

The file offset is `0x00106f1c`.

## Usage

Use the helper to create a patched copy without modifying `EBOOT.BIN` or the original decrypted `EBOOT.elf`:

```sh
python3 tools/patch_eboot.py
python3 tools/rpcs3ctl.py start --boot-path "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.d1patch.elf"
```

Default replacement ports:

- Demonware game socket: UDP `10001`.
- Voice-adjacent socket: UDP `10002`.

Verification:

- `python3 -m py_compile tools/patch_eboot.py` passes.
- `python3 tools/patch_eboot.py --dry-run` shows both expected byte replacements.
- Booting `EBOOT.d1patch.elf` logs two Demonware binds to `127.0.0.1:10001`.
- The later voice-adjacent bind logs `127.0.0.1:10002` and no longer fails with `SYS_NET_EACCES` before `cellVoiceInit`.

## Current Clean Bootflow Baseline

The clean private-server baseline should use only structural patches that make
local infrastructure possible, not patches that force bootflow stages to
succeed:

```sh
python3 tools/patch_eboot.py \
  --ca-cert .d1/certs/d1-local.crt \
  --patch-demonware-auth \
  --patch-content-manifest-signature \
  --patch-content-manifest-defaults
```

Current rationale:

- `--ca-cert` makes the redirected local HTTPS server trusted by the client.
- `--patch-demonware-auth` bypasses/satisfies the local bdAuth ticket validation
  checks that cannot be completed with real Sony/Demonware material.
- `--patch-content-manifest-signature` accepts the local raw content manifest
  envelope.
- `--patch-content-manifest-defaults` seeds the engine-config default manifest
  URL and token slots so the client naturally requests
  `https://www1.signon.deadorbit.net/m` without runtime memory writes.
- `--local-https-port 8443` is optional for no-sudo iterations. It patches
  SignOn, bdAuth, and the seeded `/m` URL to use unprivileged HTTPS port 8443.
  The SignOn and `/m` patches add `:<port>` to their URL strings while
  preserving the original hostnames. bdAuth already passes its port separately
  to the request builder, so the patch changes only the `li r7,443` immediate
  at `0x0042cc08`; do not put `:<port>` in the Demonware auth host strings.

The current generated clean test EBOOT is
`EBOOT.d1stage8config.elf`. It clears SignOn, bdAuth, lobby auth, `/m`, and
stage 17 package registration with server data. It reaches the BAP/investment
region and then fails through cleanup; that remaining blocker should be fixed
by implementing the BAP/account/profile protocol, not by enabling the
diagnostic stage-skip patches below.

## Diagnostic Marker Patches

Older bring-up work used many optional force, marker, and probe patches to skip
or observe bootflow stages. Force/skip patches should stay archived. Small
marker-only patches are back in scope because RPCS3's macOS GDB stub has been
too brittle for live breakpoint work.

Current policy:

- Keep file-level patches limited to the clean baseline above.
- Add diagnostic patches only when they preserve the original behavior and
  write markers to a known memory window.
- Do not reintroduce bootflow force/skip patches as part of server progress.
- Treat older force-patch findings in `notes/progress-log.md` and
  `notes/bap-protocol.md` as historical evidence, not as commands to rerun.

The old executable-cave warning still matters for interpreting historical
results: the decrypted EBOOT's executable LOAD segment ends at virtual address
`0x01706078`, so prior code caves beyond that point could crash under RPCS3
even if bytes were present in the file.

The active diagnostic marker patch is:

```sh
python3 tools/patch_eboot.py \
  --output "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.d1bap0bsecondary.elf" \
  --ca-cert .d1/certs/d1-local.crt \
  --patch-demonware-auth \
  --patch-content-manifest-signature \
  --patch-content-manifest-defaults \
  --patch-bap0b-secondary-markers
```

It writes BAP `0x0b` primary-row retirement and secondary-queue markers to
`0x01a72f60` while preserving the original instructions via trampolines.
Decode the marker window with:

```sh
python3 tools/read_bap0b_markers.py
python3 tools/read_bap0b_markers.py --watch 0.5
```

Runtime caveat: the current marker sites are intentionally broad. The first
restored-marker run showed a primary-row retire/mirror marker before the server
had sent generated BAP id `0x0b`, so the retire marker can be unrelated queue
traffic. The next refinement should add row identity fields or predicate on the
generated row before treating these markers as BAP `0x0b` evidence.

2026-05-10 update: row identity and parser-wrapper markers are now included.
The active marker patch also records:

```text
0x00418914  primary retire row pointer and row words +0/+4/+8
0x0041502c  BAP parser-table lookup index/base/result/LR
0x00418cf4  primary drain parser slot-0 target/row/return
0x00418b58  primary retire epilogue saved caller LR
0x007c4950  caller state after primary retire
0x007c4aa0  caller cleanup entry
0x007c4b94  caller epilogue
0x007c4e24  outer caller virtual target/return
0x007c4e94  outer caller epilogue
0x007c53c8  high caller state after outer BAP pump
0x007c53d8  high caller call/return for 0x007c42c0
0x007c5580  high caller epilogue
0x007c5e2c  state-machine tick epilogue
0x0041831c  generated-completion call target 0
0x0041837c  generated-completion schema decode call target
0x004183b4  generated-completion handler target
0x0041844c  generated selected callback target
0x00418480  generated fallback callback target
0x0041a00c  BAP 0x0b parser-wrapper entry
0x0041a038  BAP 0x0b parser-wrapper return
```

The dispatcher/parser cave is separate from the secondary-queue cave:

```text
0x01271510  secondary-queue marker cave, 0x250 bytes
0x0120ebf0  generated-dispatch/parser/caller marker cave, 0x400 bytes
0x012133f0  outer/high-caller marker cave, 0x300 bytes
```

All caves dry-run against zero bytes in the clean EBOOT. The generated
`id0b-token1f7-msg0-handle1-term` response still causes the null-PC fault, but
the new markers show the fault happens before `0x0041a00c` or `0x004182c8`.
The primary retire row captured in the marker window is the outgoing client
`0x0a` request row, not proof that the generated `0x0b` response queued.

2026-05-11 update: the parser-table lookup marker hit for id `0x0b`:

```text
parser_lookup_shifted_index = 0x2c
parser_lookup_table_base    = 0x0175fba8
parser_lookup_result        = 0x01906794
parser_lookup_lr            = 0x00418ce4
```

The table entry and slot-0 OPD are non-null; slot `+0` reaches code
`0x000614a0`, while the currently marked `0x0041a00c` wrapper is behind a
different vtable slot. Keep this as a diagnostic/discoverability patch only.
The later 2026-05-11 post-retire marker run recorded normal returns through
`0x00418cf4`, `0x007c47d8`, `0x007c4c7c`, `0x007c5318`, and the
`0x007c5cf4` state-machine tick. The current crash boundary is after return
address `0x00414a70`.

## BAP 0x0b Queue Correction

Older pause handoff from the now-removed broad BAP `0x0b` marker patch:

```text
historical/ambiguous proof:
  generated id0b-token1f7-msg0-handle1-term response parses, enqueues,
  drains from the primary queue, and mirrors into the secondary queue.

still not solved:
  queued completion 0x004182c8 and investment promotion 0x00295794 are not
  reached, and the latest runtime pauses with a null-PC PPU fault.

corrected secondary targets:
  0x004192c8  real queue processing/cleanup entry
  0x00419544  secondary-row class/message id load
  0x00419550  class handler lookup result
  0x00419590  callback target before bctrl
  0x00419598  callback return value
```

This older interpretation is superseded by the row-identity/parser-marker run
above. Do not treat the generated `0x0b` response as proven parsed until the
parser-wrapper or response-path markers fire for that row. Older notes that
point the next marker work at `0x00418d80` or `0x0041912c -> 0x008248cc` should
also be treated as superseded. The parser table lookup itself has now been
checked and is non-null for id `0x0b`; `0x00418cf4` and the next two caller
returns are also no longer the direct null target. The high caller and
state-machine tick returns are also clean. The next marker target is the
caller loop around `0x00414a70`.

2026-05-11 later update: the marker-only patch now also records the
`0x00414940` loop and its caller epilogue. The loop exits normally and returns
to `0x0079740c`; stage 19 still remains at local state `+0x30=7` and
`+0x34=2`. Because the latest tick wrapper calls `0x007c5cf4` from inside the
cave, `state_machine_epilogue_saved_lr` may show the cave return address
`0x0121374c`; use the `bootflow_caller_epilogue_saved_lr` field for the real
outer boundary. The current marker set is still observational only and does
not prove the server response is semantically valid.

2026-05-11 scheduler update: the same marker flag now also records the first
scheduler callbacks reached after the bootflow caller returns to `0x0079740c`:

```text
0x0010ba08  scheduler optional/global callback marker
0x0010ba70  scheduler event callback marker
0x001220e0  first inner callback inside scheduler event callback 0x00122090
```

Latest runtime values:

```text
scheduler_global_target = 0x00693a6c
scheduler_event_target  = 0x00122090
scheduler_inner_target  = 0x002fef8c
scheduler_inner_ret     = 1
```

These are still diagnostic/discoverability markers only. They rule out a null
target for the first scheduler event callback and its first inner callback, but
they do not advance stage 19 or force any character-list state.

2026-05-11 follow-up: `--patch-bap0b-secondary-markers` now also records later
state inside `0x00122090`:

```text
0x001220e8  post-inner state marker before `lwz r3,8(r30)`
0x0012210c  completion block entry marker before `lwz r4,0x10(r29)`
0x00122174  completion queue lookup wrapper around `bl 0x00121e40`
```

Runtime with `id0b-token1f7-msg0-handle1-term` showed those markers can fire,
but the final crash boundary is still the inner scheduler callback:

```text
last_tag                = 0x0bf2
scheduler_inner_target = 0x002fef8c
scheduler_lookup_ret   = 0
```

`0x00121e40` disassembles as a ring/queue pop helper. A zero return follows the
normal `beq 0x00122100` exit, so this should not be treated as the null-PC
source. The next temporary diagnostic patch should add step markers inside
`0x002fef8c` or wrap its direct subcalls.

The optional `--patch-scheduler-inner-markers` attempt wraps many direct calls
inside `0x002fef8c`. It is currently too broad for normal bootflow work. A
first version using cave `0x01706080` executed zeroes at runtime; a retargeted
version using `0x0127xxxx` loaded code correctly but paused before SignOn with
SPU STOP `0x8c`. Do not use this option for baseline trials. Future work should
replace it with a much narrower marker at one or two specific call sites.

## Type4/Class2 Runtime Addressing

For BAP `0x7b` child-record diagnostics, the row base for type4/class2 includes
the table data-base bias:

```text
table = *(u32*)0x019068c4
desc  = table + 0x2a4e0
rows  = table + 0x2298 + *(u32*)(desc + 0x00)
```

The latest runtime values were `table=0x700c7400`, `desc=0x700f18e0`,
`offset=0x1cc60`, and `rows=0x700e62f8`. Older notes or scripts that inspect
`table + offset` are reading the wrong address for this row class.

The type4/class2 descriptor handle is `0x80801732`, but that is not the child
header token for BAP `0x7b`. Resolving the handle through the schema registry
produces object `0x00f89c08`, whose token at `+0x04` is `0x264e4bef`. Use that
token for type4/class2 child records. With a minimal schema bitstream for key
`1`, runtime markers reached schema decode and row0 became
`0x0000000000000001`.

2026-05-11: The latest narrow scheduler diagnostic moved the crash boundary inside `0x0079666c`. With `EBOOT.d179666csteps2.elf`, the client reached `last_tag=0x0c1a` at `0x0079671c` and then null-PC crashed before `0x00796798`. This means the crash is inside the large init direct-call group beginning at `0x00796724`, after the first init call returned. The broad cave range `0x01272c00+` caused an SPU illegal-instruction pause before SignOn; keep diagnostics on the known-good `0x01270d10`/`0x01272430` caves and make such probes mutually exclusive.

2026-05-11 correction: marker-free `EBOOT.d1serverbase.elf` with only necessary server patches no longer null-PC crashes. It reaches the same SignOn/bdAuth/lobby/manifest/BAP flow, sends generated encrypted BAP `0x0b`, then the client closes BAP/lobby and displays in-game `centipede`. Treat null-PC boundaries from scheduler marker EBOOTs as diagnostic side effects unless reproduced by the marker-free baseline.

## 2026-05-11 Stage19 Argument Marker Flag

`tools/patch_eboot.py` now has `--patch-bap0b-stage19-arg-markers`, which wraps two suspected stage19 generated-completion sites and writes labels consumed by `tools/read_bap0b_markers.py`:

```text
0x00bb8aac -> 0x0028d1d0
0x00bb8b04 -> 0x00295794
marker cave: 0x01271510
```

The flag is mutually exclusive with `--patch-bap0b-secondary-markers` and `--patch-scheduler-79666c-bulk-call-markers` because they reuse the same BAP marker cave. Runtime result: the marker did not fire in a clean centipede run after generated `0x0b`, so keep it as a negative diagnostic and do not treat it as evidence that the live path reaches `0x00bb8a40`.

## 2026-05-11 BAP Dispatch Marker Flag

`tools/patch_eboot.py` now also has `--patch-bap0b-dispatch-markers`, a
narrower marker set using cave `0x0120ebf0`. It records entry/call targets for
the generated-completion dispatcher at `0x004182c8` and the BAP `0x0b`
parser-wrapper at `0x0041a00c`.

Build command:

```sh
python3 tools/patch_eboot.py \
  --output "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.d1bap0bdispatch.elf" \
  --ca-cert .d1/certs/d1-local.crt \
  --patch-demonware-auth \
  --patch-content-manifest-signature \
  --patch-content-manifest-defaults \
  --patch-bap0b-dispatch-markers
```

It is mutually exclusive with `--patch-bap0b-secondary-markers` and
`--patch-scheduler-79666c-bulk-call-markers`.

Runtime result: the diagnostic reached the same clean `centipede` screen after
the server sent generated encrypted BAP id `0x0b`, but `last_tag` stayed zero.
None of the `0x0041a00c` or `0x004182c8` markers fired. Treat this as evidence
that the current response does not reach the generated-completion consumer. Do
not jump all the way back to socket/decrypt: older ingress markers showed
`0x004181cc` could parse/apply this frame. The next patch should instrument the
handoff from `0x004181cc`/`0x00417740` event apply into the later queued
consumer/scheduler path.

## 2026-05-11 BAP Ingress Marker Flag

`tools/patch_eboot.py` now has `--patch-bap0b-ingress-markers`, using cave
`0x01271510`, for the inbound response parser/event-apply boundary:

```text
0x004181cc  entry
0x004181e8  manager-state gate
0x00418270  parser return / consumed length
0x004182b4  event-apply call to 0x00417740
```

It can be combined with `--patch-bap0b-dispatch-markers`, and is mutually
exclusive with the broad secondary/bulk/stage19 cave users.

Runtime with combined ingress+dispatch markers reached `centipede` and ended at
`last_tag=0x0b13`. The response parsed (`ret=1`, consumed `0x40`) and
event-applied (`apply_ret=0x43db1500`), but `0x004182c8`/`0x0041a00c` markers
remained zero. This makes the next patch target `0x00417740` internals and queue
eligibility predicates.

## 2026-05-11 BAP Event-Apply Marker Flag

`tools/patch_eboot.py` now has `--patch-bap-event-apply-markers`, using cave
`0x012133f0`, for the internal queue-admission path in `0x00417740`:

```text
0x004179dc  validator result and queue counters
0x00417a18  parser-manager commit gate before queue allocation
0x00417a68  queue row allocation result
0x00417aa8  queue row insert, row pointer, slot index, count/cursor
0x00417ef0  final parser-manager callback result, if reached
```

It can be combined with `--patch-bap0b-ingress-markers` and
`--patch-bap0b-dispatch-markers`. It is mutually exclusive with broad marker
sets that reuse the outer-caller cave.

Runtime artifact:

```text
EBOOT:      EBOOT.d1bapapply.elf
server log: .d1/runlogs/server-bapapply-20260511-032502.log
screenshot: .d1/screenshots/rpcs3-20260511-032652.png
```

Result: the generated encrypted BAP id `0x0b` response still reached visible
`centipede`, but the marker window ended at `last_tag=0x0b24`. The response was
accepted further than the previous boundary:

```text
response_parser_ret             = 1
response_consumed_len           = 0x40
apply_validator_ret             = 1
apply_queue_capacity_at_validation = 0x800
apply_alloc_ret                 = 0x43db1500
apply_row_ptr                   = 0x43db1500
apply_process_count             = 1
apply_loop_type                 = 1
apply_loop_index                = 0
```

All generated-dispatch markers stayed zero. Current corrected boundary: the
server's generated `0x0b` is structurally parsed and inserted into the
`0x00417740` queue, but that queued row is not drained into `0x004182c8` before
the client closes BAP/lobby. The next diagnostic target is the drain/readiness
path around `0x004185b8` and `0x0041865c`, plus server response ordering and
semantic fields. Do not treat this as a socket/decrypt failure.

## 2026-05-11 BAP Secondary Router Marker Flag

`tools/patch_eboot.py` now has `--patch-bap-secondary-router-markers`, using
the generated-dispatch cave at `0x0120ebf0`, for the narrow secondary queue
processor path:

```text
0x00419ddc  outer router entry after prologue
0x00419de4  first router gate return
0x00419df0  second router gate return
0x00419dfc  route to 0x00418530
0x00419e20  route to 0x0041849c
0x004192d8  secondary queue processor entry after prologue
0x00419510  secondary queue count check
0x00419544  secondary row before handler lookup
0x00419550  handler lookup result
0x00419590  callback target before bdnzctrl
0x00419598  callback return
```

This flag is mutually exclusive with `--patch-bap0b-dispatch-markers`,
`--patch-bap0b-secondary-markers`, and the scheduler bulk-call marker set
because they share the same cave.

Runtime artifact:

```text
EBOOT:      EBOOT.d1router.elf
server log: .d1/runlogs/server-router-20260511-035124.log
screenshot: .d1/screenshots/rpcs3-20260511-035335.png
```

Result: the generated response reaches the secondary queue processor. Handler
lookup returns `0x0190ad84`, callback target is `0x0007de30`, and callback
return is `0`, after which the client shows `centipede`. This supersedes the
older "not drained" interpretation: the row drains, but the table-index-1
handler rejects or declines it.

## 2026-05-11 Type-0x11 Insert/Gate Marker Refinement

`--patch-bap-sim-event-markers` was narrowed after the first type-`0x11`
copy-gate run produced contradictory adjacent-marker evidence. It now patches
only `0x00824b84` for the insert-return/gate check, replays both original
instructions in one cave:

```text
0x00824b84  lwz r4,0x118(r1)
0x00824b88  cmpwi r4,0
```

and returns to the original `bne` at `0x00824b8c`. The separate `0x00824b88`
marker is retired.

Read these labels with `tools/read_bap0b_markers.py` after the next run:

```text
sim_serialize_insert_ret_r3
sim_serialize_insert_handle
type11_insert_gate_marker_hit
type11_insert_gate_loaded_r4
type11_insert_gate_stack_handle
type11_copy_handle_ptr
type11_submit_ptr
```

Runtime result for `EBOOT.d1type11insertgate.elf`: the consolidated marker
confirmed the insert handle remained nonzero through load, copy, submit, replay
decode, and router entry. The old adjacent-marker contradiction was
self-interference. Current boundary is not the insert/copy path; it is the
`0x00419dcc` router selecting fallback because `router_gate2_ret == 0`.

## 2026-05-11 BAP Route-State Marker Flag

`tools/patch_eboot.py` now has `--patch-bap-route-state-markers`, using cave
`0x01270d10`, for the route-enable state that gates generated-completion replay:

```text
0x008187b8  profile/account callback mode read from FUN_007988f8()+4
0x0066c31c  setter that writes *DAT_0197ede4
0x0066c2d4  broad gate-input snapshot
```

Build the current combined route-state probe with:

```sh
python3 tools/patch_eboot.py \
  --output "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.d1routestate.elf" \
  --ca-cert .d1/certs/d1-local.crt \
  --patch-demonware-auth \
  --patch-content-manifest-signature \
  --patch-content-manifest-defaults \
  --patch-bap0b-ingress-markers \
  --patch-bap-secondary-router-markers \
  --patch-bap-sim-event-markers \
  --patch-bap-type11-builder-markers \
  --patch-bap-route-state-markers
```

Runtime result: the status-prefixed `0x0b` response reaches replay/router, but
the route setter did not fire and the router still selected fallback:

```text
route_setter_* = 0
router_gate1_ret = 1
router_gate2_ret = 0
```

The `0x0066c2d4` gate snapshot has many callers and can be overwritten after
the router decision. The authoritative route decision remains
`router_gate1_ret/router_gate2_ret` from the secondary-router marker sites.
Keep this marker as diagnostic/discoverability only; do not patch the router to
force `0x00418530` as a server-progress strategy.

## 2026-05-11 Disabled World-Goal Marker Attempt

An experimental `--patch-bap-world-goal-markers` set was added to instrument
the `world-controller-goal-data` decode/apply callback path around
`0x008129e0`, `0x00812a70`, and `0x00812ae0`. The generated
`EBOOT.d1worldgoal.elf` crashed at the title screen before any SignOn/BAP
traffic, so the trampoline is currently unsafe.

`tools/patch_eboot.py` now rejects `--patch-bap-world-goal-markers` with an
explicit error. Rework and verify this marker set before using it again. Do not
use `EBOOT.d1worldgoal.elf` as a baseline or diagnostic build.

The known-good diagnostic build for the current generated-completion route
question remains `EBOOT.d1routestate.elf`, built with route-state markers plus
the existing BAP ingress/router/type-`0x11` markers.

## 2026-05-11 Route-State Marker Extension

`--patch-bap-route-state-markers` now also instruments:

```text
0x0082a6d4  route object initializer in FUN_0082a698
0x0066c254  game-instance activation write in FUN_0066c23c
```

`tools/read_bap0b_markers.py` reads the larger marker window by default and
labels the new `route_init_*` and `route_activate_*` fields. Runtime confirmed
that activation fires, but route initialization receives mode arg `0`, and the
route setter remains unhit:

```text
route_init_mode_arg   = 0
route_activate_value  = 1
route_setter_*        = 0
router_gate2_ret      = 0
```

Keep these as diagnostic markers only. They are intended to identify the
missing lifecycle/server message path, not to force `*DAT_0197ede4`.

Static follow-up mapped the lifecycle phase whose index `8` is the route
callback:

```text
0x01764684 -> OPD 0x01743a68 -> target 0x00818794
```

A follow-up phase-entry hook at `0x0068c4c0` (`tag 0x0d95`) was tried using
the `0x01273cb0` cave. The trial stalled after `/m` and never opened BAP,
while the hook itself did not fire. Treat `0x01273cb0` as unsafe for normal
route-state diagnostics. `--patch-bap-route-state-markers` no longer includes
that lifecycle hook; relocate it to a proven cave before trying it again.

Validation after rollback: the rebuilt `EBOOT.d1routestate.elf` again reaches
the known BAP/centipede boundary. The server run
`.d1/runlogs/server-route-validate-20260511-103227.log` shows BAP connect,
bootstrap pushes, and generated encrypted `0x0b`; marker run
`.d1/runlogs/markers-route-validate-20260511-103227.txt` shows
`response_parser_ret=1`, `apply_ret=0x43db1500`, type-`0x11` submit, and
`router_gate1_ret=1` / `router_gate2_ret=0`.

## 2026-05-11 Route-Build Marker Flag

`tools/patch_eboot.py` now has `--patch-bap-route-build-markers` to instrument
the stack-object builder feeding the route-state copy:

```text
0x003029f4  tag 0x0daa, after 0x0066be30 and before the original byte clear
0x00302ba8  tag 0x0dab, before 0x004282d4 snapshots the stack object globally
```

The marker records the stack route block, source object pointer, and source
flags around `+0x1581`, `+0x0a51`, `+0x0a50`, `+0x0a68`, `+0x0a5c`, and
`+0x0a58`. `tools/read_bap0b_markers.py` uses tag-specific labels for these
slots because they intentionally share the compact route marker window with
`--patch-bap-route-copy-markers`.

Do not combine route-build and route-copy markers in one EBOOT; the patcher now
rejects that combination. The first route-build runtime crashed before a full
BAP run, but it still showed the important source-object state:

```text
source word0 = 0x1590
source +0x1581 = 0
source +0x0a51 = 0
source +0x0a50 = 0
route block +0x2730..+0x273c = all zero
```

Use this as a diagnostic/discoverability patch only. Its value is to locate the
missing protocol-owned source-object fields; it should not be turned into a
client-side force patch.

## 2026-05-11 Route-Source Marker Flag

`tools/patch_eboot.py` now has `--patch-bap-route-source-markers` for the
alternate route-enabled builder path:

```text
0x00302f28  tag 0x0db0, records the `0x0066c1fc` gate result and route globals
0x003030c4  tag 0x0db1, records source setup values before flags are written
0x003030fc  tag 0x0db2, records the source object passed into `0x00302728`
```

The marker uses the same cave as `--patch-bap-route-copy-markers`, so the
patcher rejects combining those two marker sets. It can be combined with
`--patch-bap-route-state-markers`.

Runtime validation:

```text
EBOOT.d1routesource2.elf
server-routesource2-20260511-01.log
routesource2-final.png
```

This narrowed marker set reached the normal centipede boundary and did not hit
the `0x00302f14` route-enabled builder markers. A wider temporary variant that
also hooked the generic constructor `0x00d24a4c` crashed before the first BAP
`0xfa` keepalive; do not reintroduce that constructor hook without moving it to
a safer, more selective probe.

## 2026-05-11 Route-Dispatch Marker Flag

`tools/patch_eboot.py` now has `--patch-bap-route-dispatch-markers` for the
18-slot route/profile handler registry used by the builder family:

```text
0x0011f92c  tag 0x0db4, records `FUN_0011f91c` slot materialization args
0x0011fa88  tag 0x0db7, records slot readiness checks
0x0011fb8c  tag 0x0db5, records dispatcher pre-call slot id/state/OPD/target
0x0011fba0  tag 0x0db6, records dispatcher post-call slot id/return/count
```

This is marker-only and is intended to answer whether handler id `0x0a`
(`OPD 0x01724bb8 -> 0x00302f14`) is never materialized, never ready, or skipped
by dispatcher `0x0011faf0`. An initial version used the route-build cave at
`0x01272c00`; the runtime reached BAP but failed with the disc-read dialog
before generated `0x0b`, so the marker was moved to the type-`0x11` builder
cave at `0x01273440`. It cannot be combined with
`--patch-bap-type11-builder-markers`, but it can be combined with
`--patch-bap-route-state-markers` and `--patch-bap-route-source-markers`.

Do not use the generated `EBOOT.d1routedispatch.elf` or
`EBOOT.d1routedispatch2.elf` artifacts as evidence. They were built before a
trampoline branch-back bug was fixed; the availability hook returned too far
into `FUN_0011fa88` and skipped part of the original readiness check.

The corrected artifact is `EBOOT.d1routedispatch3.elf`. It reached the normal
generated-`0x0b`/centipede boundary and showed dispatcher slot id `3`
(`0x01724b90 -> 0x00302728`) ran five times. It did not show id `0x0a` or
`0x00302f14`.

2026-05-11 follow-up: the same marker flag now also records the id `0x0b`
scheduler/materializer path:

```text
0x00302410  tag 0x0db8, records scheduler wrapper arg/LR/threshold/count
0x00302424  tag 0x0db9, records calls into id0b materializer 0x00301af0
0x00303118  tag 0x0dba, records entry to id0b registry handler 0x00303108
```

Use `EBOOT.d1routedispatch4.elf` as the corrected artifact for these extra
markers. It reached the normal generated-`0x0b`/`centipede` boundary. The live
marker read showed wrapper `0x00302400` ran `0xa2` times from LR `0x0030162c`
with arg `0xa0`, but `DAT_0175ea28` was `0xffffffff`; because the wrapper skips
materialization when the threshold is negative or greater than the arg,
`route_id0b_materialize_count` and `route_id0b_handler_count` both stayed zero.
The marker dump file
`.d1/runlogs/markers-routedispatch4-after-cross-20260511.txt` is invalid and
zero-byte due to a shutdown race.

`tools/patch_eboot.py` also has `--patch-bap-id0b-direct-gate-markers` for the
alternate direct materializer path around `0x0029e710..0x0029e728`:

```text
0x0029e710  tag 0x0dbb, records r31/local flag/LR/count and 0x000cb628 ret
0x0029e71c  tag 0x0dbc, records r31/local flag/LR/count and 0x00302438 ret
```

The first generated artifact was `EBOOT.d1id0bgate.elf`. It used cave
`0x01273cb0`, and the runtime trial was invalid: it remained at title after
Cross, server logs only showed NAT traffic, RPCS3 paused with an SPU
`Unknown STOP code: 0x4d`, and both direct-gate counts stayed zero. Do not use
that artifact as protocol evidence.

The flag now uses the safer fixed-point marker cave at `0x01270d10`, so test it
alone with only the structural auth/manifest patches. It must not be combined
with event-apply, route-state, route-progress, slice-dispatch, activity-state,
direct-`0x12d`, or scheduler marker sets.

Runtime artifact `EBOOT.d1id0bgate2.elf` is valid. It reached the normal BAP
boundary and showed the direct pre-gate firing five times with `r31 == 1`,
local materialize flag `0`, and `0x000cb628` returning a nonzero pointer. The
done-gate hook never fired, so this path is blocked before the `0x00302438`
check and before `0x00301af0`.

Static follow-up: the local flag comes from bit 1 of the mode word built at
`0x0029e4c4..0x0029e51c`. That bit is set only if `*(u32 *)0x018daa9c` is
nonzero or `0x00302438()` already returns true. Ghidra xrefs show
`0x018daa9c` is cleared during initialization at `0x0029ef30` and otherwise
only read by this mode builder, so the direct materializer gate is currently a
negative diagnostic rather than a route to force.

`tools/patch_eboot.py` now also has
`--patch-bap-route-progress-callback-markers`, a smaller wrapper-entry marker
for the callback table slot that writes `DAT_018daa30 + 0x0c`:

```text
0x002d2898  tag 0x0dbd, records r3, r4, LR, call count, DAT_018daa30,
            active byte, and previous value at +0x0c
```

This uses cave `0x01270d10` and should be run by itself or with non-conflicting
route-source/dispatch markers. It intentionally avoids the unstable
`0x01273cb0` direct-gate cave.

Runtime note: the corrected `EBOOT.d1routeprogress.elf` must include
`--patch-content-manifest-defaults`. With those defaults present it reproduced
the normal BAP boundary, but `last_tag` stayed zero, so wrapper `0x002d2898` did
not execute. Static follow-up found the live progress counter is incremented
directly by `0x0029c5ec`, called from `0x002ff270`; this marker is therefore not
the right hook for the id0b threshold blocker.

`tools/patch_eboot.py` now also has
`--patch-bap-route-progress-tick-markers` for that direct increment path:

```text
0x0029c5ec  tag 0x0dbe, records the tick input, DAT_018daa30, the
            +0x0c progress counter before/after increment, and
            threshold DAT_0175ea28.
```

It uses cave `0x01270d10`, so run it by itself with only structural
auth/manifest patches. The first runtime artifact was
`EBOOT.d1progresstick.elf`; it reached the normal generated-`0x0b`/centipede
boundary. Marker file:

```text
.d1/runlogs/markers-progresstick-20260511-153540.txt
```

Key result:

```text
route_progress_tick_lr                 = 0x002ff274
route_progress_tick_count              = 0x000000a1
route_progress_tick_state_active       = 1
route_progress_tick_state_value_before = 0x000000a0
route_progress_tick_threshold          = 0xffffffff
route_progress_tick_state_value_after  = 0x000000a1
```

So the progress counter feeding `0x00302400` is live. The id0b scheduler is
blocked by the disabled threshold table entry, not by a missing tick.

`tools/patch_eboot.py` also has threshold-force diagnostics:

```text
--patch-bap-id0b-threshold-zero
--patch-bap-id0b-threshold <u32>
```

These patch `DAT_0175ea28` directly. They are intentionally diagnostic only.
Runtime trials with threshold `0` and `0xa0` both made the client/RPCS3 crash:
`0` fired id0b before the normal client `0x0a`, while `0xa0` preserved the
normal BAP order but still crashed after generated encrypted `0x0b`. This
confirms the threshold is involved, but direct forcing skips some required
client/server preparation.

## 2026-05-11 Route-State Follow-up Trials

The current route-state diagnostic build remains marker-only: structural
auth/manifest patches plus BAP ingress, secondary-router, sim-event,
type-`0x11`, and route-state markers. Two additional runtime variants are
negative and should not be rerun as open leads:

```text
EBOOT.d1routestate-mode16.elf
server-mode16-routestate-20260511-150347.log
markers-mode16-routestate-20260511.txt
```

`direct-bootstrap-valid16-14-zero` reached generated `0x0b` parsing,
type-`0x11` replay, and router gate 1, but did not set route mode:

```text
type11_builder_status_halfword = 0x00c8
router_gate1_ret               = 1
route_init_mode_arg            = 0
route_setter_*                 = 0 / unhit
```

The existing mode-16 `0x12d` payload is therefore not enough to enable the
route path.

```text
server-delay2-routestate-20260511-151139.log
markers-delay2-routestate-20260511.txt
opts: -bap-0a-first-keepalive-order after-pushes -bap-0a-delay 2s
```

Delaying the queued generated completion until two seconds after the bootstrap
push burst caused the lobby to close before type-`0x11` replay. The delayed
payload still parsed/applied, but `sim_replay_dispatch_*` and
`type11_builder_*` stayed zero. Treat this as evidence against a simple
timing/order fix, not as a client patch candidate.
