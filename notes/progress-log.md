# Progress Log

This is a running experiment log for the Destiny 1 PS3 private-server bring-up. Keep entries concrete: what changed, what was observed, and what the next blocker appears to be.

## 2026-05-12 05:45 PDT - Selected-Account Payload Needs Explicit Empty Blob

Static inspection of the shared `0x09` / `0x64` parser at `0x00416064` showed
the selected-account payload is not the 13-byte prefix alone. After variant
byte `1`, a u64 at `+1`, and a u32 at `+9`, the parser reads a signed blob
length at offset `0x0d`; if nonnegative, it copies that many bytes from offset
`0x11`. A valid empty-blob payload is therefore 17 bytes:

```text
01 0000000000000001 00000001 00000000
```

Updated `selectedAccountPayload()` to allocate `0x11` bytes and left the ID
writer unchanged. `go test ./cmd/d1-server ./internal/bap ./internal/signon
./internal/http` passed.

Runtime with the push-dispatch marker EBOOT and the counted profile bootstrap:

```text
.d1/runlogs/server-selected17-bootstrap-pushdispatch-20260512-053849.log
.d1/runlogs/markers-selected17-bootstrap-pushdispatch-20260512-053849.txt
```

sent all five pushes:

```text
#1 0x1b len=256
#2 0x09 len=17
#3 0x7b len=25
#4 0x12d len=116
#5 0x14 len=9
```

The marker moved past the previous parser-return-zero boundary:

```text
handler: count=1 last_id=0x09 ret=0
conclusion: blocked: state handler returned zero
```

An ad hoc variant with the parsed u32 changed from `1` to `4` produced the same
handler-return-zero result:

```text
.d1/runlogs/server-selected17-type4-bootstrap-pushdispatch-20260512-054319.log
.d1/runlogs/markers-selected17-type4-bootstrap-pushdispatch-20260512-054319.txt
```

So the immediate blocker is no longer selected-account parser shape. The next
boundary is `0x00305484`: it iterates up to three account/profile slots and
returns `-1` unless the parsed tuple matches live slot state before calling
`0x0042a498` on `account_mgr+0x8a0+...+0xd0`.

## 2026-05-12 05:20 PDT - Corrected `0x1b` Helper Markers Show Counted Payload Applies

Fixed an overlap in `--patch-bap-1b-parser-markers`: the helper-entry chunk at
offset `0x150` was overlapping the account-lookup chunk, corrupting the earlier
conclusion that `r31` changed to static/global `0x0190ae18`. The corrected
marker layout moves the account/profile/copy chunks later in the cave and adds
a raw helper-entry marker.

Reran the single counted `0x1b` push:

```text
.d1/runlogs/server-1bfixedmarkers-counted-20260512-051644.log
.d1/runlogs/markers-1bfixedmarkers-counted-20260512-051644.txt
```

The corrected markers show the counted parser buffer is preserved through the
helper and notification path:

```text
raw_arg=0x40130300 raw_byte=0x10
account_lookup_r31=0x40130300
profile_lookup_r31=0x40130300
copy_source=0x40130301
notify_target=0x40739460
callsite_target=0x40739460 callsite_parsed=0x40130300
len=0x10 copied_bytes=0x64 0x31 0x2d 0x6c 0x6f
```

This invalidates the older `parsed=0x0190ae18`, `len=1`, and copied byte
`0x2b` interpretation below; that was a marker-overlap artifact. The counted
`0x1b` payload is accepted, copied into the account buffer from `parsed+1`, and
applied to the profile-notification target.

## 2026-05-12 03:19 PDT - Direct `0x1b` Parser and Handler Both Return

Reworked the narrow `--patch-bap-1b-parser-markers` diagnostic after the queued
`bdnzctrl` callsite wrappers proved too invasive. The patch now keeps the proven
parser-entry hook at `0x00416288`, and records the `0x1b` state handler from
inside its own body:

```text
0x00416288  direct 0x1b parser entry, payload pointer/first words
0x0051c560  0x1b state-handler entry, parsed pointer/first words
0x0051c568  return from the profile-apply helper before handler returns 1
```

Do not treat the older queued-callsite "handler entered but did not return"
result as protocol evidence. That wrapper changed the callee's observed return
address. The handler-body markers preserve the natural virtual-call path.

Runtime with the original ASCII profile payload:

```text
.d1/runlogs/server-pushdispatch-1bhandler-direct1b-20260512-030754.log
.d1/runlogs/markers-pushdispatch-1bhandler-direct1b-20260512-030754.txt
```

showed the direct `0x1b` push reached the parser and handler, but the parsed
first byte was ASCII `d` (`0x64`). Static inspection of `0x00305510` /
`0x00313c70` suggested byte 0 is used as a length and bytes from `+1` are the
profile buffer/string. Added a separate server probe mode rather than changing
the historical mode:

```text
-bap-push-mode direct-1b-counted-profile
```

After rebuilding `.d1/d1-server-test`, the counted-profile run:

```text
.d1/runlogs/server-pushdispatch-1bhandler-counted-20260512-031809.log
.d1/runlogs/markers-pushdispatch-1bhandler-counted-20260512-031809.txt
```

confirmed the fixed payload shape reaches the same path:

```text
pushes_sent="#1:bap=0x1b(profile-buffer)/len=256"
direct_1b_parser entry_count=1 words=0x1064312d 0x6c6f6361 0x6c2d7072 0x6f66696c
direct_1b_handler entry_count=1 return_count=1 parsed_ptr=0x40130300 first_byte=0x10
```

The client still disconnected after the first keepalive/push window, so `0x1b`
is no longer the immediate parser/handler blocker. The next useful probe should
look downstream of `0x00305510`: account-manager/profile state written at
`+0x640`, the `0x00313c70` notification target, or the next bootflow consumer
that should react after profile data is applied.

Follow-up sequencing probes with the counted payload:

```text
.d1/runlogs/server-counted-bootstrap-20260512-032250.log
.d1/runlogs/markers-counted-bootstrap-20260512-032250.txt
.d1/runlogs/server-counted-1b9-pertrigger-20260512-032805.log
.d1/runlogs/markers-counted-1b9-pertrigger-20260512-032805.txt
.d1/runlogs/server-counted-1b9-pertrigger-0b-20260512-033103.log
.d1/runlogs/markers-counted-1b9-pertrigger-0b-20260512-033103.txt
```

Bursting counted `0x1b`, `0x09`, `0x7b`, and `0x12d` sent all four pushes, but
the next generic push marker reported `0x09` parser return zero. Pacing counted
`0x1b -> 0x09` one push per keepalive sent only the first push: the client
closed before another keepalive arrived. Releasing the generated `0x0b` response
on that first keepalive also sent only counted `0x1b` plus `0x0b`, and still did
not keep BAP alive to send `0x09`. That makes the current boundary "after
`0x1b` helper return and before the next keepalive", not a raw `0x09` payload
shape problem.

Added internal markers for the `0x00305510` helper and `0x00313c70` profile
notification path, then reran the single counted `0x1b` push:

```text
.d1/runlogs/server-1bhelper-counted-20260512-034128.log
.d1/runlogs/markers-1bhelper-counted-20260512-034128.txt
.d1/runlogs/server-1bnotify-callsite-counted-20260512-041948.log
.d1/runlogs/markers-1bnotify-callsite-counted-20260512-041948.txt
.d1/runlogs/server-1bcopyfields-counted-20260512-043911.log
.d1/runlogs/markers-1bcopyfields-counted-20260512-043911.txt
```

The helper reached both downstream operations in one pass:

```text
direct_1b_helper entry_count=1 ... copy_count=1 notify_count=1 ...
```

The notification callsite and `0x00313c70` body also ran and returned:

```text
direct_1b_notify: callsite_count=1 entry_count=1 flag_store_count=1 copy_return_count=1
callsite_target=0x40130300 callsite_parsed=0x0190ae18 len=1 flag_after=1 copied_bytes=0x2b ...
```

This is not a clean "counted payload was applied" result: by the direct call,
`r31` is `0x0190ae18`, not the counted parser buffer `0x40130300`, and
`0x00313c70` copies length `1` from that pointer. The next discriminator should
explain how `0x00305510` replaces or repurposes the apparent parsed pointer.
The post-copy marker made that sharper:

```text
profile_lookup_r31=0x0190ae18
copy_source=0x0190ae19
copy_profile_target=0x40130300
copy_ret=0x40130940
copy_r30=0x40130300
copy_r31=0x0190ae18
copy_dest_byte=0x2b
```

`0x0030ff48` returns the profile target, but the source copied to
`account_mgr+0x640` is the static/global `0x0190ae19`, not the counted push
buffer. Before guessing more `0x1b` payload bytes, inspect why the helper's
saved `r31` points at that static object after the profile-target lookup, and
whether the real missing profile data is expected to live in that object before
the direct `0x1b` notification runs.

## 2026-05-11 23:00 PDT - Stage-11 Transition Hook Was Too Invasive

Cleaned the current SignOn auth-machine diagnostic flag after the state-1
auth-start entry/copy markers proved unhelpful. The active
`--patch-signon-auth-machine-markers` build now only uses the known
`0x01270d10` cave again and records:

```text
stage-11 tick helper
stage-11 auth-ready gate at 0x0042ab04
stage-11 auth-complete gate at 0x0042ab20
bdAuth state-machine tick/state0/construct/state2/state3 markers
```

Runtime attempts to instrument the likely stage-11 transition method
`0x0032c720` were invalid. Both the larger v6 marker and the compact v7 marker
failed before SignOn traffic; PINE stayed `shutdown`, the server saw no request,
and RPCS3 logged a PPU null-PC fatal error. Do not reuse the direct
`0x0032c73c` / `0x0032c75c` method-body hooks without reworking the trampoline
strategy. Ghidra xrefs show `0x0032c720` is only referenced through the stage-11
vtable descriptor path, so the next safer probe should target the scheduler or
virtual-call caller that dispatches that vtable slot, not the method body.

Logs:

```text
.d1/runlogs/server-authmachine8443v6-20260511-225048.log
.d1/runlogs/signon-authmachine8443v6-20260511-225048.txt
.d1/runlogs/server-authmachine8443v7-20260511-225356.log
.d1/runlogs/signon-authmachine8443v7-20260511-225356.txt
```

## 2026-05-11 18:54 PDT - Forced SignOn Stage 6 Is Not bdAuth Kickoff

Added an opt-in bootflow transition marker set:

```text
--patch-bootflow-transition-markers
```

It records calls through `FUN_00322480` / `FUN_003221e4`, including requested
stage, current stage, mapped group, and final progress code. It uses the
fixed-point cave at `0x01270d10`, so it is mutually exclusive with the other
marker sets that own that cave, but can be combined with
`--patch-signon-pump-markers`.

The combined diagnostic build:

```text
EBOOT.d1bootflow.elf
--patch-signon-pump-markers
--patch-signon-direct-auth-gate
--patch-bootflow-transition-markers
```

confirms the SignOn public-state callback reaches the direct auth gate once
with public state `3`, but its local readiness byte remains clear:

```text
.d1/runlogs/signon-bootflow-stage6-long-20260511-185347.txt
marker_direct_auth_gate_count    1
marker_direct_auth_gate_public   3
marker_direct_auth_gate_flag_81  0
```

Forcing past that byte does request stage `6`. Sticky stage-6 markers show the
transition helper processed it once from previous stage `5`, mapped it to group
`1`, stored stage-after `6`, and published progress code `0x15`:

```text
marker_bootflow_stage6_map_requested       6
marker_bootflow_stage6_map_group           1
marker_bootflow_stage6_map_previous_stage  5
marker_bootflow_stage6_final_progress_code 0x15
marker_bootflow_stage6_final_stage_after   6
```

No Demonware auth DNS query or `/auth` request followed. The server log only
contains STUN/NAT and one SignOn POST:

```text
.d1/runlogs/server-bootflow-stage6-long-20260511-185347.log
.d1/runlogs/dns-bootflow-stage6-long-20260511-185347.txt
```

Conclusion: the direct SignOn callback branch is real, but forcing its stage-6
transition is not sufficient to kick off bdAuth. The next useful probe should
identify the actual consumer that observes SignOn public state `3` and starts
Demonware auth, rather than continuing to force stage `6`.

## 2026-05-11 18:08 PDT - SignOn Pump Publishes State 3

Returned to small marker-only EBOOT diagnostics after GDB proved too slow for
iteration. Two narrow SignOn probes were added:

```text
--patch-signon-success-markers  copies SignOn parser payload/status fields
--patch-signon-pump-markers     records the SignOn result-code pump
tools/read_signon_state.py      reads the labeled SignOn globals/markers
```

The success-copy marker and a marker-free no-sudo run agree that the SignOn
response is parsed correctly: the client copies a 64-byte session blob, BAP IP
`127.0.0.1`, BAP port `10000`, silo id `0xd001`, expiry, tokens, and content
version `d1-local`.

The pump marker narrowed the next boundary. In
`.d1/runlogs/signon-signonpump-publish-nosudo-20260511-180458.txt`, the SignOn
pump sees `DAT_01a72668 == 3`, enters the authenticated case, writes
`DAT_01a727e8 == 3`, and reaches the common post-switch path with manager
status still `3`. No bdAuth DNS query or `/auth` request follows during the
bounded run. The next useful probe should stay just after this publish point:
callback/listener dispatch from `FUN_00b6b8a4`, or whichever consumer is
supposed to observe public SignOn state `3` and start bdAuth.

Raw event queue markers remain rejected as a baseline: the broad
`EBOOT.d1rawqueue.elf` marker build crashed before network traffic with a
null-PC after raw queue tag `0x0dd0`, so keep generic queue markers diagnostic
only until a less invasive trampoline is proven.

## 2026-05-11 17:09 PDT - No-Sudo HTTPS Port Patch

Added an opt-in `tools/patch_eboot.py --local-https-port <port>` patch for
runtime iterations when sudo is not cached. The server already defaults to
unprivileged HTTPS `127.0.0.1:8443`, but the client normally connects to
redirected SignOn and bdAuth hosts on TCP 443. The current EBOOT patch keeps
the retail-style `www%d.signon.*` hostnames under the existing certificate SANs
while adding the local port:

```text
SignOn primary:   wwwN.signon.deadorbit.net:<port>
SignOn fallback:  wwwN.signon.gravityshavings.net:<port>
bdAuth HTTPS:     auth.demonware.net:<port>
/m default URL:   https://www1.signon.deadorbit.net:<port>/m
```

The fixed SignOn patch is exact-fit: it changes the URL format from
`https://www%d.%s/%s` to `https://www%d.%s:<port>%s`, then changes the path
format from `SignOn?...` to `/SignOn?...`. This avoids shortening
`signon.deadorbit.net` or mismatching the original varargs. Demonware auth host
strings are patched to the shorter `auth.demonware.net:<port>`, which fits every
dev/cert/prod auth and auth3 slot and keeps the existing HTTP router's
`demonware.net` `/auth` match.

Dry-run validation passed for:

```text
python3 tools/patch_eboot.py --dry-run \
  --local-https-port 8443 \
  --patch-content-manifest-defaults
```

## 2026-05-11 17:03 PDT - Push Parser/Handler Return Markers

Extended `--patch-bap-push-dispatch-markers` so the same focused BAP-push
probe now records more than entry and state-table lookup:

```text
0x0051be18  push id/header/payload descriptor
0x0051be24  push-state table lookup result
0x0051bf44  parser vslot +0x0c return, raw stack70 word, parsed object words
0x0051bf70  state-handler vslot +0x0c return after a successful parse
```

This keeps the next runtime trial small but removes a blind spot. A direct
`0x7b`/`0x12d`/`0xa1` push can now be classified as state-table miss, parser
failure, parser success with handler skip, or handler return. The marker reader
default window was also extended through `0xe9c` so the raw submit marker slots
are visible without passing a larger `--words` value.

## 2026-05-11 16:48 PDT - App-Wrapper Hex Push Escape Hatch

Added a small server-side probe helper for the next raw-queue trial:

```text
-bap-push-mode hex -bap-push-hex app:<app-id>:<payload-hex>
```

This builds the same encrypted BAP `0x11` application wrapper used by the
hard-coded app-wrapper modes, but without adding a new Go mode for every app id
or payload body. Example:

```text
-bap-push-mode hex -bap-push-hex app:0x24:0xaabb
```

The same hex mode now also accepts comma-separated entries and
`mode:<built-in>` expansion, so a single trial can prepend a known bootstrap
sequence before an arbitrary probe:

```text
-bap-push-mode hex \
-bap-push-hex mode:direct-bootstrap-valid,app:0x24:0xaabb
```

This is meant to pair with `EBOOT.d1rawqueue.elf` and
`--patch-bap-push-dispatch-markers`: the marker read should show whether BAP
id `0x11` dies at the push state lookup, reaches generic event submit, or ever
materializes as a queued raw registered message.

## 2026-05-11 16:43 PDT - Raw Queue Submit Marker Added

Tightened `--patch-raw-event-queue-markers` with one additional hook at
`0x001e3510`, the generic simulation-event submit helper. The raw probe now
distinguishes:

```text
0x001e3200  event allocation requested
0x001e3510  allocated event submitted to the queue
0x001e3054  queued raw-message consumer reached
0x001e30ec  raw-message switch accepted the id
0x00262ab0  registered-message handler lookup result
```

`tools/read_bap0b_markers.py --all` labels the new tag `0x0dd4` and offsets
`0xe80..0xe9c`. This should make the next runtime trial clearer: a candidate
push that increments allocation/submit but not dispatch is stuck in queue
processing, while a candidate that never increments submit is not producing a
real simulation event.

Ghidra xrefs for the queue producer path:

```text
0x008244d0 type-0x10 event producer <- 0x00417f30
0x008248cc type-0x11 event producer <- 0x0041912c
0x00824d18 type-0x12 BAP push event producer <- 0x0051c030
0x001e3510 submit helper <- type-0x10/type-0x11/type-0x12 producers
```

The BAP push handler at `0x0051bdf4` first does both
`0x0051c174(push_id)` and `0x0041501c(push_id)`, then parses/dispatches only
when the state-handler object passes its readiness checks. That keeps the next
runtime question focused: does an app-wrapper `0x11` candidate die at the BAP
push state lookup, or does some other push id produce a submitted event that
later becomes a raw registered message?

## 2026-05-11 16:35 PDT - Raw Event Queue Markers Added

Static follow-up on the post-auth lobby push path reinforced that outer Demonware
push ids are not the same thing as the raw registered-message ids. In
`0x00a33b50`, outer event `0x1d` calls `0x00a2f7cc` after typed payload reads,
and outer event `0x1e` calls `0x00a30698`. Those handlers enter manager vtable
slots; they do not directly call the raw `0x1d`/`0x1e` registered-message
dispatcher.

Added `tools/patch_eboot.py --patch-raw-event-queue-markers` to probe the real
boundary without GDB. It records:

```text
0x001e3200  generic simulation-event queue allocation args
0x001e3054  queued raw-message bytes before switch dispatch
0x001e30ec  raw-message ids accepted by the switch for registered dispatch
0x00262ab0  registered-message handler lookup result
```

`tools/read_bap0b_markers.py --all` now reads through offset `0xe7c` and labels
the new tags `0x0dd0` through `0x0dd3`. The raw marker cave is separate from the
BAP push-dispatch cave, so it can be combined with
`--patch-bap-push-dispatch-markers`. It intentionally conflicts with the older
event-queue/world-goal/broad-scheduler cave users.

Built the next diagnostic EBOOT:

```text
$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.d1rawqueue.elf
```

Validation:

```text
python3 -m py_compile tools/patch_eboot.py tools/read_bap0b_markers.py
python3 tools/patch_eboot.py --dry-run --patch-raw-event-queue-markers
python3 tools/patch_eboot.py --dry-run --patch-bap-push-dispatch-markers --patch-raw-event-queue-markers
python3 tools/patch_eboot.py --dry-run --patch-bap-event-queue-markers --patch-raw-event-queue-markers
```

The first two dry-runs patched the expected original words. The mixed
event-queue dry-run correctly rejected the shared-cave combination.

## 2026-05-11 16:25 PDT - Push-Dispatch Marker Added for BAP 0x11 Boundary

Static recheck of the BAP push path confirmed why the previous raw app-wrapper
probe was inconclusive. `0x0051bdf4` reads `lhz header+0`, calls
`0x0051c174(id)` for the 12-entry push-state table, and separately calls
`0x0041501c(id)` for the parser table. The parser table has BAP id `0x11`, but
the push-state table currently lists only:

```text
6, 8, 9, 0x14, 0x1b, 0x1c, 0x64, 0x7b, 0x7c, 0xa0, 0xa1, 0x12d
```

Added `tools/patch_eboot.py --patch-bap-push-dispatch-markers`. It wraps two
instructions in the live network push handler:

```text
0x0051be18  records push id, payload descriptor, payload first words, and
            special BAP 0x11 app-wrapper first words
0x0051be24  records the state-table lookup result returned by 0x0051c174(id),
            plus a BAP 0x11-specific state pointer slot
```

`tools/read_bap0b_markers.py --all` now labels these slots under tags
`0x0dc0` and `0x0dc1`. The marker set uses the same fixed-point cave family as
the route/direct-0x12d/activity probes and is intentionally mutually exclusive
with those sets.

Validation:

```text
python3 -m py_compile tools/patch_eboot.py tools/read_bap0b_markers.py
python3 tools/patch_eboot.py --dry-run --patch-bap-push-dispatch-markers
python3 tools/patch_eboot.py --dry-run --patch-bap-push-dispatch-markers --patch-bap-direct12d-markers
python3 tools/patch_eboot.py --dry-run --patch-bap-push-dispatch-markers --patch-bap-event-apply-markers
go test ./internal/bap
git diff --check
```

The positive dry-run patched the expected original words at `0x0051be18` and
`0x0051be24`; the two mixed dry-runs correctly rejected cave conflicts.

One runtime attempt with `EBOOT.d1pushdispatch.elf` was not useful evidence:
RPCS3 crashed at the title screen before SignOn/BAP. The server saw only
Demonware NAT packets, the marker read command used the wrong local flag
(`--include-zero` instead of `--all`), and `.d1/rpcs3.log` ended with a
`sys_fs_open` failure reporting `errno=24` / too many open files. Treat this as
an emulator/tooling failure and rerun the new marker only after the process/file
descriptor situation is clean.

## 2026-05-11 16:10 PDT - Raw App 0x1d/0x1e Probe Does Not Hit Activity-State Path

Static follow-up on the source-object flags that gate route construction found
one concrete structured copier at `0x00312004`. It copies rows from an input
profile/activity object into the destination object fields used later by
`0x00302728`:

```text
0x0a50/+0x0a54  type-1 row
+0x0a58/+0x0a5c  type-5 row
+0x0a60/+0x0a64  type-4 row
+0x0a68/+0x0a70  type-3 row
```

The wrapper at `0x003121c8` calls this copier in two cases: mode `0` copies
from `r30+0x1b0`, and mode `2` copies from the selected
`0x29c8 + index*0x720` object. Separately, constructor `0x00d24a4c` initializes
the same source-object flags from its arguments, and the route-enabled builder
`0x00302f14` creates a local source object with `+0x0a51 = 1` before calling
`0x00302728`.

This made the old raw-message note worth testing correctly. The earlier
`direct-raw-auth-trampoline` mode sent raw-message-shaped payloads as direct
BAP ids `0x14` and `0x12d`, which is not the registered raw-message path. The
server now has two app-wrapper diagnostic modes:

```text
app-raw-auth-trampoline
direct-bootstrap-valid-app1d1e-14-zero
```

They send app-wrapper BAP `0x11` pushes for app ids `0x1d` and `0x1e`, using
the existing raw `0x1d` selector payload and raw `0x1e` activity-carrier
payload, before continuing with the known direct bootstrap sequence.

Runtime artifact:

```text
EBOOT:      EBOOT.d1activity-app1d1e.elf
mode:       direct-bootstrap-valid-app1d1e-14-zero
screen:     .d1/screenshots/app1d1e-activity-after.png
marker:     --patch-bap-activity-state-markers
```

The run reached the normal BAP boundary and the server sent all seven pushes:

```text
SignOn -> bdAuth -> lobby -> /m -> BAP 0x19/0x1a
-> 0x79/0x7a -> 0x12e/0x12f -> 0x0a queued
-> first 0xfa -> 0x1b, 0x09, app 0x1d, app 0x1e, 0x7b, 0x12d, 0x14
-> generated encrypted BAP id 0x0b -> BAP/lobby disconnect
```

Marker result:

```text
last_tag = 0
activity_state_* = 0 / unhit
```

Conclusion: this raw app `0x1d/0x1e` shape does not reach the
`0x00828974 -> 0x003052cc -> 0x003050dc` activity-state path in the current
flow. Either the app-wrapper payload is still not the correct carrier for the
registered raw-message dispatcher, the raw `0x1e` body shape is too synthetic,
or the relevant path is scheduled by a different profile/activity transition.
Do not rerun this exact variant as an open lead without adding a marker around
the app-wrapper/raw-message dispatch boundary.

## 2026-05-11 15:36 PDT - Direct Progress Tick vs id0b Threshold

Added `--patch-bap-route-progress-tick-markers`, a marker-only hook at
`0x0029c5ec`. This is the tiny leaf function called from `0x002ff270` that
copies tick data into `DAT_018daa30 + 0x10/+0x14` and increments
`DAT_018daa30 + 0x0c`; `0x0030163c` then reaches the id `0x0b` scheduler
wrapper. The marker records the tick input, the state pointer, the counter
before/after increment, and scheduler threshold `DAT_0175ea28`.

Runtime artifact:

```text
EBOOT:      EBOOT.d1progresstick.elf
markers:    .d1/runlogs/markers-progresstick-20260511-153540.txt
screens:    .d1/screenshots/progresstick-before-cross.png
            .d1/screenshots/progresstick-after-cross.png
```

The run followed the normal clean boundary: SignOn, bdAuth, lobby, `/m`, BAP
handshake, client encrypted `0x0a`, first `0xfa`, five bootstrap pushes,
generated encrypted BAP id `0x0b`, then BAP/lobby disconnect and visible
centipede. The server log for this run was only in the interactive session, not
persisted to a file.

Marker result:

```text
last_tag                              = 0x0dbe
route_progress_tick_lr                = 0x002ff274
route_progress_tick_count             = 0x000000a1
route_progress_tick_arg_flags         = 0x0000000b
route_progress_tick_arg_word_0c       = 0x00000001
route_progress_tick_state_ptr         = 0x70005c50
route_progress_tick_state_active      = 1
route_progress_tick_state_value_before = 0x000000a0
route_progress_tick_threshold         = 0xffffffff
route_progress_tick_state_value_after = 0x000000a1
```

Conclusion: the progress source feeding `0x00302400` is live and active. The
counter reaches and passes the observed scheduler argument range, but the
threshold table value is still `-1`, so id `0x0b` materialization stays
disabled. The current RE target is what initializes or selects the table entry
at `0x0175ea28`; this is no longer likely to be solved by waiting for more
ticks.

## 2026-05-11 15:52 PDT - id0b Threshold Force Is Unsafe

Added diagnostic data patch flags:

```text
--patch-bap-id0b-threshold-zero
--patch-bap-id0b-threshold <u32>
```

These patch the static scheduler threshold word at `DAT_0175ea28` from
`0xffffffff` to a selected value. They are diagnostic only and should not be
treated as a server fix.

Ghidra context:

```text
0x00302400: if DAT_0175ea28 >= 0 && DAT_0175ea28 <= progress_arg:
              call 0x00301af0 to materialize registry id 0x0b
Ghidra xrefs to 0x0175ea28: only the scheduler read at 0x00302410
table bytes at 0x0175ea28: ffffffff
```

Runtime results:

```text
EBOOT.d1id0bthreshold.elf      threshold = 0
EBOOT.d1id0bthreshold-a0.elf   threshold = 0xa0
```

Threshold `0` enables id0b too early: the client reaches encrypted BAP
`0x12e/0x12f`, then BAP/lobby closes before the normal client `0x0a` and RPCS3
crashes with SPU segfaults.

Threshold `0xa0` preserves the normal server-visible sequence through client
`0x0a`, first `0xfa`, the five bootstrap pushes, generated encrypted `0x0b`,
then BAP/lobby disconnects and RPCS3 crashes. A live marker sampler captured
only the early route/profile registry state before PINE started timing out:

```text
.d1/runlogs/markers-id0bthreshold-a0-live-20260511-155040.txt
last_tag                         = 0x0db7
route_dispatch_pre_slot_id       = 3
route_dispatch_pre_target        = 0x0030247c
route_dispatch_post_count        = 1
route_dispatch_availability_registry_ptr = 0x4075e8d0
route_dispatch_init_count_id00   = 1
```

Takeaway: the disabled threshold is a real blocker, but forcing it directly is
unsafe. It likely bypasses a required server/client state transition that
selects or prepares the id0b flow before materialization. The next target is
the legitimate config/event path that should set up the normal-flow threshold
or equivalent route/profile state, not another unconditional threshold patch.

## 2026-05-11 15:22 PDT - Route-Dispatch Caller LR Correction

`--patch-bap-route-dispatch-markers` was corrected to record the caller LR that
`FUN_0011f91c` saved in its prologue (`lwz r12,0xa4(r1)`) instead of the
trampoline LR. It also now has per-slot materialization counters in the marker
window.

Runtime artifact:

```text
EBOOT:      EBOOT.d1routedispatch-lr.elf
server log: .d1/runlogs/server-routedispatch-lr-20260511-152208.log
markers:    .d1/runlogs/markers-routedispatch-lr-20260511-152208.txt
screens:    .d1/screenshots/routedispatch-lr-title.png
            .d1/screenshots/routedispatch-lr-after.png
```

This reproduced the normal generated-`0x0b`/centipede boundary. The corrected
LR marker showed the last id `3` materialization came from return address
`0x00301b5c`:

```text
route_dispatch_init_slot_id   = 3
route_dispatch_init_source_ptr = 0
route_dispatch_init_caller_lr  = 0x00301b5c
route_dispatch_pre_slot_id     = 3
route_dispatch_pre_target      = 0x00302728
route_dispatch_post_count      = 5
route_id0b_scheduler_arg       = 0x000000a0
route_id0b_scheduler_threshold = 0xffffffff
route_id0b_materialize_count   = 0
route_id0b_handler_count       = 0
```

Static context for `0x00301b20`:

```text
0x00301b34  registry = FUN_0011f690()
0x00301b3c  r4 = 0x0b
0x00301b40  FUN_0011fa88(registry, 0x0b)
0x00301b48  if id0b is available, skip fallback
0x00301b50  r4 = 3
0x00301b58  FUN_0011f91c(registry, 3, 0)
0x00301b5c  fallback scheduled
```

Conclusion: the repeated generic id `3` builder is a fallback taken because id
`0x0b` is not available. That makes the id0b threshold/availability path the
primary blocker for route/profile registry progress, ahead of the route-enabled
id `0x0a` builder.

## 2026-05-11 15:16 PDT - Route-state mode16 and delayed-completion checks

Two focused route-state trials tested the remaining easy ordering/activity
hypotheses without forcing any client stage.

First trial:

```text
EBOOT:      EBOOT.d1routestate-mode16.elf
server log: .d1/runlogs/server-mode16-routestate-20260511-150347.log
markers:    .d1/runlogs/markers-mode16-routestate-20260511.txt
screen:     .d1/screenshots/mode16-routestate-after-cross.png
mode:       direct-bootstrap-valid16-14-zero
```

This used the existing mode-16 `0x12d` activity payload in the normal
bootstrap burst. It still reached the status-prefixed generated `0x0b`
type-`0x11` replay path and then the same route gate failure:

```text
response_parser_ret          = 1
apply_ret                    = 0x43db1500
type11_builder_route_id      = 0x0b
type11_builder_status        = 0x00c8
sim_replay_dispatch_arg_r3   = 0x40110200
router_gate1_ret             = 1
route_init_mode_arg          = 0
route_activate_value         = 1
route_setter_*               = 0 / unhit
```

So the current `mode16ActivityPayload()` is not the missing route enablement
state.

Second trial:

```text
server log: .d1/runlogs/server-delay2-routestate-20260511-151139.log
markers:    .d1/runlogs/markers-delay2-routestate-20260511.txt
screen:     .d1/screenshots/delay2-after-cross.png
mode:       direct-bootstrap-valid-14-zero
opts:       -bap-0a-first-keepalive-order after-pushes -bap-0a-delay 2s
```

This sent the five bootstrap pushes first, then held the queued generated
completion for two seconds. The client closed the Demonware lobby before the
delayed generated `0x0b` could usefully replay. The marker window shows the
generated response parsed/applied, but the type-`0x11` replay path did not run:

```text
response_parser_ret       = 1
apply_ret                 = 0x43db1500
router_gate1_ret          = 0
router_gate2_ret          = 0
sim_replay_dispatch_*     = 0
type11_builder_*          = 0
route_init_mode_arg       = 0
route_activate_value      = 1
route_gate_state_byte_00  = 0
route_gate_state_byte_01  = 0
route_gate_state_byte_2740 = 0
route_gate_global_value   = 0
```

Conclusion: timing alone does not let the bootstrap pushes populate route
state, and delaying the generated completion actually loses the replay path.
The current target stays server-side message/body semantics: find the profile,
activity, or generated-completion data that makes the route/profile registry
select id `0x0a`/`0x00302f14` or otherwise sets the source object's
`+0x0a51` route flag before the fallback builder runs.

## 2026-05-11 16:55 PDT - Direct id0b Gate Probe Cave Reset

The original `--patch-bap-id0b-direct-gate-markers` build used cave
`0x01273cb0`, and the only runtime trial with that artifact was invalid: it
never reached SignOn/BAP and RPCS3 stopped with an SPU `Unknown STOP code:
0x4d`. The patcher now places this probe at `0x01270d10`, the fixed-point cave
that survived the route-progress-only trial. It should be run by itself with
only the structural auth/manifest patches so it answers one question: does the
alternate direct path at `0x0029e710..0x0029e728` ever reach the local
`0x000cb628`/`0x00302438` gates during the clean BAP boundary?

Static follow-up on the threshold global also makes it less likely that the
server should directly drive `DAT_0175ea28`. The surrounding table at
`0x0175ea00` contains static-looking defaults and labels:

```text
0x0175ea08 = 0xffffffff
0x0175ea14 -> "fireteam"
0x0175ea18 -> "group"
0x0175ea28 = 0xffffffff
0x0175ea3c -> "normal_flow"
0x0175ea44 -> "exiting_game"
```

So the immediate target remains the alternate direct materializer gate rather
than trying to patch or synthesize the scheduler threshold.

Runtime with the relocated artifact was valid:

```text
EBOOT:      EBOOT.d1id0bgate2.elf
markers:    .d1/runlogs/markers-id0bgate2-after-cross-20260511.txt
screen:     .d1/screenshots/id0bgate2-after-cross.png
```

It reached the normal generated-`0x0b`/`centipede` boundary. The direct gate
pre-hook fired, but the post-hook did not:

```text
route_id0b_direct_pre_r31      = 1
route_id0b_direct_pre_flag     = 0
route_id0b_direct_pre_lr       = 0x0029e6b0
route_id0b_direct_pre_count    = 5
route_id0b_direct_cb628_ret    = 0x017d2314
route_id0b_direct_done_count   = 0
```

Static follow-up on the caller at `0x0029e488` explains this. The mode word
stored in `r31` is built from local registry state:

```text
bit 0: FUN_00301d7c() -> any route/profile registry slot ready
bit 1: *(u32 *)0x018daa9c != 0 || FUN_00302438() != 0
bit 2: FUN_0007de30() != 0
```

Our run had mode `1`, so the block at `0x0029e700..0x0029e728` executed but
left the local materialize flag `r29` as zero. That skips the
`0x00302438`/`0x00301af0` side entirely. Ghidra xrefs for `0x018daa9c` show
only the initialization clear at `0x0029ef30` and the mode read at
`0x0029e4e0`, so the direct id0b materializer is not currently a server-driven
path in this bootflow. Treat this as a useful negative result, not a candidate
client patch.

## 2026-05-11 14:10 PDT - Route/Profile Registry Dispatch Probe

Static inspection of the table setup around `0x00302100` shows a small
18-entry registry:

```text
0x00302110 -> FUN_0011f690() returns registry DAT_018a4328
0x00302134..0x00302350 -> repeated FUN_0011f80c(registry, id, opd, formatter, r7, r8)
```

`FUN_0011f80c` writes the OPD pointer at `registry + id*4 + 0x80`, writes a
formatter/helper pointer at `+0xc8`, toggles a readiness bit, and clears a
per-id slot object at `registry + id*0x1804 + 0x15c`. The route-enabled builder
is registered as:

```text
id 0x0a -> OPD 0x01724bb8 -> 0x00302f14
formatter/helper -> OPD 0x01724c28 -> 0x00303560
```

`FUN_0011faf0` is the dispatcher: it scans the 18 registry slots, and for every
slot with a nonzero OPD pointer and state `2`, it transitions state to `3`,
calls `slot_handler(slot_data + 0x15c)`, then clears the state.

`tools/patch_eboot.py --patch-bap-route-dispatch-markers` is a marker-only
diagnostic added to record:

```text
0x0011f92c  slot materialization through FUN_0011f91c
0x0011fa88  slot readiness checks through FUN_0011fa88
0x0011fb8c  dispatcher pre-call slot id, state, OPD pointer, and target
0x0011fba0  dispatcher post-call slot id, return value, and call count
```

Use it with `--patch-bap-route-state-markers` and
`--patch-bap-route-source-markers` in the next runtime trial. An initial build
placed it in the route-build cave at `0x01272c00`; that runtime reached BAP but
failed with the disc-read dialog before generated `0x0b`, so the marker cave was
moved to the type-`0x11` builder cave at `0x01273440`. Do not combine it with
`--patch-bap-type11-builder-markers`.

Implementation note: the first two route-dispatch EBOOTs
(`EBOOT.d1routedispatch.elf` and `EBOOT.d1routedispatch2.elf`) are invalid
diagnostics. The marker generator computed branch-back source addresses before
appending the copied original instructions. In the availability hook, that made
the trampoline return to `0x0011faa4` instead of `0x0011fa94`, skipping part of
the original readiness check. Both runs failed with the disc-read dialog after
the first bootstrap push burst because of the broken marker, not because the
server state changed.

Corrected runtime:

```text
EBOOT:      EBOOT.d1routedispatch3.elf
server log: .d1/runlogs/server-routedispatch3-20260511.log
markers:    .d1/runlogs/markers-routedispatch3-after-cross-20260511.txt
screen:     .d1/screenshots/routedispatch3-after-cross.png
```

This reached the normal generated encrypted BAP `0x0b` send and visible
`centipede` boundary. The registry dispatcher did run, but only for slot id
`3`:

```text
route_dispatch_pre_slot_id    = 3
route_dispatch_pre_slot_state = 3
route_dispatch_pre_opd_ptr    = 0x01724b90
route_dispatch_pre_target     = 0x00302728
route_dispatch_post_count     = 5
```

No `0x00302f14`/id `0x0a` source-builder marker fired, and the last readiness
check seen by the snapshot was slot `0x0d`. Current conclusion: the server flow
is repeatedly scheduling/running the generic builder id `3`, not the
route-enabled builder id `0x0a`. The next target is the caller that materializes
slot `3` via `FUN_0011f91c`; identify what server/profile state would cause the
client to materialize slot `0x0a` instead.

## 2026-05-11 - id0b Scheduler Threshold Probe

`--patch-bap-route-dispatch-markers` was extended with three marker-only hooks
to determine whether the id `0x0b` route/profile registry path is being
scheduled at all:

```text
0x00302410  tag 0x0db8, records scheduler wrapper arg/LR/threshold/count
0x00302424  tag 0x0db9, records calls into id0b materializer 0x00301af0
0x00303118  tag 0x0dba, records entry to id0b registry handler 0x00303108
```

The first implementation of these added hooks encoded the in-cave `bl` targets
too early. The corrected artifact is:

```text
EBOOT:  EBOOT.d1routedispatch4.elf
screen: .d1/screenshots/routedispatch4-titlecheck.png
screen: .d1/screenshots/routedispatch4-after-cross.png
```

The run followed the normal baseline path: SignOn, bdAuth, lobby, manifest/BAP,
first `0xfa`, five bootstrap pushes, generated encrypted BAP id `0x0b`, then
BAP/lobby disconnect and visible `centipede`. The marker save attempt at
`.d1/runlogs/markers-routedispatch4-after-cross-20260511.txt` raced with RPCS3
shutdown and produced a zero-byte file; do not use that file as evidence. The
live marker read before shutdown showed:

```text
route_id0b_scheduler_arg       = 0x000000a0
route_id0b_scheduler_lr        = 0x0030162c
route_id0b_scheduler_threshold = 0xffffffff
route_id0b_scheduler_count     = 0x000000a2
route_id0b_materialize_count   = 0
route_id0b_handler_count       = 0
```

Static context for the wrapper:

```text
0x0030240c  load DAT_0175ea28
0x00302414  compare threshold with wrapper arg
0x00302420  skip if threshold < 0 or threshold > arg
0x00302424  otherwise call 0x00301af0
```

Conclusion: the wrapper at `0x00302400` is reached repeatedly from
`0x0030162c`, and the caller-provided arg is already `0xa0`, but the runtime
threshold is `-1`. That disables id `0x0b` materialization, so neither
`0x00301af0` nor handler `0x00303108` runs in the current server flow. The next
RE target is why `DAT_0175ea28` remains `-1`, or why the alternate direct
materializer path around `0x0029e728` does not satisfy its conditions. Do not
treat the generated encrypted `0x0b` parser as the current primary blocker.

Ghidra follow-up:

```text
0x0029be80  returns DAT_018daa30 != null && DAT_018daa30[0] != 0
0x0029bf20  returns *(u32 *)(DAT_018daa30 + 0x0c)
0x0029bf34  writes  *(u32 *)(DAT_018daa30 + 0x0c)
```

The wrapper caller at `0x0030154c` is therefore not inventing the observed
`0xa0`; it is reading a runtime field in the `DAT_018daa30` structure. The
direct id `0x0b` materializer call at `0x0029e728` is gated separately:

```text
0x0029e710  call 0x000cb628
0x0029e714  skip if the local materialize flag is zero
0x0029e71c  call 0x00302438
0x0029e724  skip if 0x00302438 says id0b is already done
0x0029e728  call 0x00301af0
```

Next narrow diagnostic, if another patch is needed: record the local flag and
`0x00302438` return around `0x0029e710..0x0029e728`, plus the callers of setter
`0x0029bf34`, rather than broad scheduler/event patches.

Implemented that direct-gate diagnostic as
`--patch-bap-id0b-direct-gate-markers`:

```text
0x0029e710  tag 0x0dbb, records r31, local materialize flag, LR, count,
            and 0x000cb628 return
0x0029e71c  tag 0x0dbc, records r31, local materialize flag, LR, count,
            and 0x00302438 return
```

It uses cave `0x01273cb0`, so it can be combined with the route state/source/
dispatch marker set but not with `--patch-bap-event-queue-markers`, disabled
world-goal markers, or broad scheduler-inner markers. Validation:

```text
python3 -m py_compile tools/patch_eboot.py tools/read_bap0b_markers.py
python3 tools/patch_eboot.py --dry-run ... --patch-bap-id0b-direct-gate-markers
EBOOT: /Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.d1id0bgate.elf
```

Disassembly check:

```text
0x0029e710 -> b 0x01273cb0 -> bl 0x000cb628 -> b 0x0029e714
0x0029e71c -> b 0x01273d30 -> bl 0x00302438 -> b 0x0029e720
```

Runtime trial with `EBOOT.d1id0bgate.elf` was invalid. The game reached the
title screen, but pressing Cross did not advance into SignOn; server logs only
showed NAT discovery/keepalive traffic. RPCS3 then paused with the in-window
message `The PS3 application has likely crashed`; the log tail ended with an
SPU fatal error:

```text
SPU[0x2000100] ... Unknown STOP code: 0x4d (op=0x17004d)
```

Screenshots:

```text
.d1/screenshots/id0bgate-titlecheck.png
.d1/screenshots/id0bgate-after-cross-early.png
.d1/screenshots/id0bgate-after-cross2.png
```

The marker reader showed `last_tag=0x0d92`, `route_id0b_direct_pre_count=0`,
and `route_id0b_direct_done_count=0`; ignore the remaining direct-gate fields
from this run because the new direct-gate hooks did not execute. If this
diagnostic is needed again, move it to a different cave or run it without the
full route marker stack before treating the artifact as runtime-safe.

Additional static findings:

```text
0x00302438  returns byte DAT_018ea488, the "id0b already done" flag
0x00301dac  is a wrapper around 0x00302438
0x0029bf34  is the only direct code xref that writes DAT_018daa30 + 0x0c
0x002d2898  OPD 0x01723b28, wrapper: r3 = r4; call 0x0029bf34
```

The surrounding OPD table at `0x01723b10` also contains wrappers for the route
gate (`0x002d2858 -> 0x0066c2d4`) and active check
(`0x002d2878 -> 0x0029be80`). That suggests the `DAT_018daa30 + 0x0c` value
observed as `0xa0` is supplied through a callback/interface table, not directly
by the BAP parser path. A better next diagnostic than the invalid direct-gate
cave is to locate or mark the table caller that invokes OPD `0x01723b28` and
record its `r4` argument.

Concrete table anchor from the last static pass:

```text
0x012b791c  contains OPD pointer 0x01723b28
0x012b7900  table slice:
            0x00000000, 0x00000000, 0x01723b00, 0x01723b08
            0x01723b10, 0x01723b18, 0x01723b20, 0x01723b28
            0x01723b30, 0x01723b38, 0x01723b40, 0x01723b48
```

The next targeted Ghidra query should find references to `0x012b7900`,
`0x012b791c`, and nearby constructor constants `0x012b5d60`/`0x012b5d70`,
then inspect the caller that loads slot `+0x1c` before adding another runtime
marker.

Follow-up Ghidra/r2 pass:

```text
0x012b5d60/0x012b5d70 references are vector constant loads, not this table.
0x012b791c still has no direct Ghidra/r2 xrefs; the setter is probably reached
through an object/interface dispatch.
```

Added a smaller diagnostic instead of reusing the invalid direct-gate cave:

```text
--patch-bap-route-progress-callback-markers
0x002d2898  tag 0x0dbd, records r3, r4, LR, count, DAT_018daa30, active byte,
            and the previous DAT_018daa30+0x0c value before the wrapper calls
            0x0029bf34.
```

This should answer whether the server flow ever asks the callback to set a
progress value below/above the observed `0xa0`, and which LR path made the last
write. It uses the known fixed cave at `0x01270d10`, so run it separately from
route-state/slice/0x12d markers.

Runtime with corrected artifact:

```text
EBOOT:   EBOOT.d1routeprogress.elf
screen:  .d1/screenshots/routeprogress2-after-cross.png
server:  SignOn -> bdAuth -> lobby -> /m -> BAP handshake -> 0xfa ->
         five bootstrap pushes -> generated id 0x0b -> disconnect/centipede
marker:  last_tag stayed 0; the 0x002d2898 callback wrapper did not run
```

The first `EBOOT.d1routeprogress.elf` run without
`--patch-content-manifest-defaults` is invalid and only reached lobby/NAT; the
second generated artifact included the manifest defaults and returned to the
normal BAP boundary.

Important correction: `0x0030240c` is `lis r4,0x176; lwz r4,-0x15d8(r4)`, so
the actual threshold global is `0x0175ea28`, not `0x0176ea28`. Live memory after
the corrected run showed:

```text
DAT_0175ea28 = 0xffffffff
DAT_018daa30 = 0x70005c50
*(u8  *)(DAT_018daa30 + 0x00) = 0
*(u32 *)(DAT_018daa30 + 0x0c) = 0x000000a2
```

Static follow-up explains why the route-progress callback marker did not fire:
`0x0029c5ec` directly increments `DAT_018daa30 + 0x0c` and copies fields from
its argument into `+0x10/+0x14`; its only direct xref is `0x002ff270`.
`0x002ff290` then calls `0x0030163c`, which reaches the scheduler wrapper at
`0x00302400`. This makes the observed scheduler arg a tick/progress counter,
not a server-selected route value. The id0b blocker remains the negative
threshold `DAT_0175ea28`.

## 2026-05-11 - Route-State Marker Probe

The current generated encrypted BAP `0x0b` response mode is:

```text
id0b-statusc8-token1f7-msg0-handle1-term
```

It sends BAP id `0x0b`, context `3`, with this status-prefixed generated-completion body:

```text
00 c8 01 f7 0000000000000001 00000000 00000000 00
```

This is the strongest server-side shape found so far. Runtime markers show the
response parses successfully, passes the type-`0x11` builder status gate,
serializes a simulation event, inserts/copies/submits it, replays it, and enters
router `0x00419dcc`.

The current blocker is the router's second state gate, not the BAP parser or
event queue:

```text
router_gate1_ret = 1
router_gate2_ret = 0
```

The router chooses fallback `0x0041849c` instead of generated-completion route
`0x00418530`. Static RE shows the second gate includes `*DAT_0197ede4 != 0`.
The known setter is `0x0066c31c(arg)`, which writes `*DAT_0197ede4 = arg`.
The only direct setter callsites found so far are inside the callback around
`0x00818794`; it sets the flag to `1` when `*(FUN_007988f8() + 4) == 1`, and
sets it to `0` when that word is `2`.

`tools/patch_eboot.py --patch-bap-route-state-markers` was added as a
marker-only diagnostic. It records:

```text
0x008187b8  route callback mode decision
0x0066c31c  route-enable setter
0x0066c2d4  route gate inputs
```

Runtime result for `EBOOT.d1routestate.elf`: the setter marker stayed zero,
while the router still reached gate1/pass and gate2/fail. The `0x0066c2d4`
gate marker has many callers and can be overwritten by later non-router calls,
so use `router_gate1_ret` and `router_gate2_ret` as the authoritative route
decision for a run.

A combined bootstrap-push trial was attempted too early after boot and produced
only NAT keepalives, no SignOn/BAP traffic. Treat that run as invalid. The next
clean experiment should rerun the existing server-side bootstrap pushes with a
proper wait for the title screen before pressing Cross, then check whether they
naturally trigger the route setter before generated `0x0b` replay.

Follow-up valid bootstrap run:

```text
server log: .d1/runlogs/server-routestate-bootstrap2-20260511.log
markers:    .d1/runlogs/markers-routestate-bootstrap2-20260511.json
screens:    .d1/screenshots/routestate-bootstrap2-before-cross.png
            .d1/screenshots/routestate-bootstrap2-after-cross.png
```

This time SignOn, bdAuth, lobby auth, `/m`, BAP handshake, NAT keepalive, five
bootstrap pushes, and generated encrypted BAP `0x0b` all happened. The pushes
were:

```text
bap_id=27  payload_len=256
bap_id=9   payload_len=13
bap_id=123 payload_len=25
bap_id=301 payload_len=116
bap_id=20  payload_len=9
```

The route-state blocker did not change:

```text
response_parser_ret             = 1
response_consumed_len           = 0x40
type11_builder_status_halfword  = 0x00c8
sim_serialize_insert_handle     = nonzero
sim_replay_dispatch_arg_r3      = 0x40110200
router_entry_arg_r3             = 0x40110200
route_setter_*                  = 0
router_gate1_ret                = 1
router_gate2_ret                = 0
```

Conclusion: the current `direct-bootstrap-valid-14-zero` push set does not
naturally trigger the missing route-enable lifecycle state before generated
`0x0b` replay. Continue by identifying what owns `FUN_007988f8()+4` and what
server/profile/account message should transition it to mode `1`.

Follow-up `0x12d` direct-handler probe:

```text
EBOOT:      EBOOT.d1direct12d.elf
server log: .d1/runlogs/server-direct12d-20260511.log
markers:    .d1/runlogs/markers-direct12d-20260511.txt
screen:     .d1/screenshots/direct12d-after.png
```

The direct mode-4 `0x12d` activity packet from
`direct-bootstrap-valid-14-zero` is accepted by the client-side direct handler:

```text
direct12d_payload_ptr             = 0x40130300
direct12d_entry_lr                = 0x0051ca80
direct12d_record_update_ret       = 1
direct12d_stack_word_94           = 4
direct12d_stack_word_a8           = 0x0000fffe
direct12d_final_success_flag      = 1
direct12d_final_registration_ret  = 1
```

Conclusion: the route failure is not simply rejection of the direct `0x12d`
push.

A generated-`0x0b` delay trial waited three seconds after the first `0xfa`
keepalive before sending the queued generated response:

```text
server log: .d1/runlogs/server-route-delay3-20260511.log
markers:    .d1/runlogs/markers-route-delay3-20260511.txt
screen:     .d1/screenshots/route-delay3-after.png
```

The client still reached visible `centipede` and kept the same route-state
shape:

```text
route_init_object_ptr       = 0x40608f80
route_init_mode_arg         = 0
route_activate_state_ptr    = 0x700000a0
route_activate_value        = 1
route_setter_*              = 0
router_gate2_ret            = 0
route_gate_global_value     = 0
```

Conclusion: a short delay between bootstrap pushes and generated `0x0b` replay
does not let the route-enable lifecycle state appear on its own.

A per-trigger push-order diagnostic tried deferring the generated `0x0b`
response until all bootstrap pushes were delivered by future `0xfa` keepalives:

```text
server log: .d1/runlogs/server-afterpushes-20260511.log
markers:    .d1/runlogs/markers-afterpushes-20260511.txt
screen:     .d1/screenshots/afterpushes-after.png
server opts: -bap-push-cadence per-trigger -bap-0a-first-keepalive-order after-pushes
```

That changed the visible error to `chicken` / character servers. The client
sent only one `0xfa` keepalive after `0x0a`, received only the first profile
push (`bap_id=27`), then disconnected. The generated `0x0b` response was never
sent. Treat this as a negative timing diagnostic: the current flow still needs
the burst push cadence.

Static follow-up clarified the route-enable owner:

```text
FUN_0066c2c0() returns *DAT_0197ede4
FUN_0066c2d4() gates on DAT_0197ede0 bytes and *DAT_0197ede4 != 0
FUN_0066c31c(arg) writes *DAT_0197ede4 = arg
FUN_007988f8() returns DAT_019b7224
FUN_007985d8() returns DAT_019b7220
```

The lifecycle callback around `0x00818794` reads `FUN_007988f8()`, checks the
word at offset `+4`, and only calls `FUN_0066c31c(1)` when that word is `1`.
If it is `2`, it calls `FUN_0066c31c(0)`. Runtime route-state markers show the
object exists by the time route activation runs, but the initializer receives
mode `0`, so the setter never fires. The next RE target is the writer that
assigns `DAT_019b7224` and/or transitions `*(DAT_019b7224 + 4)` to `1`.

## 2026-05-09 - SignOn Through BAP Reset

### Baseline That Works

- RPCS3 DNS/IP swaps route `*.deadorbit.net`, `*.demonware.net`, `*.bungie.net`, `*.d.net`, and `*.gravityshavings.net` to the local server. `dev-stun.demonware.net` routes to `127.0.0.2`.
- RPCS3 can boot the patched decrypted EBOOT and reach the title screen.
- Runtime config pointer patch is still needed after boot:
  - engine/config pointer from `0x018a449c`;
  - write manifest URL `https://www1.signon.deadorbit.net/m` to `engine_ptr + 0x1004`;
  - write content token `d1-local-config` to `engine_ptr + 0x1104`;
  - write config state `3` to `0x01a727e8`.
- The Go server answers the first playable login sequence:
  - `POST /SignOn` on `wwwN.signon.deadorbit.net`;
  - `POST /auth/` on `panther-ps3-auth3.prod.demonware.net`;
  - Demonware lobby TCP 210 header/client-auth/auth-done;
  - `GET /m` content manifest.

### Current EBOOT Diagnostic Patches

`tools/patch_eboot.py` can generate `EBOOT.d1patch.elf` with these relevant flags:

```sh
python3 tools/patch_eboot.py \
  --ca-cert .d1/certs/d1-local.crt \
  --patch-demonware-auth \
  --patch-content-manifest-signature \
  --patch-content-checks \
  --patch-disc-read-dialog \
  --patch-content-package-gate \
  --patch-content-load-errors \
  --patch-netctl-state \
  --patch-bap-resource-waits
```

Live memory verification in the latest clean run:

```text
0x0032a918 = 3860000d
0x0032ac40 = 60000000
0x004b2168 = 38600000
0x004b2174 = 38600000
0x008bcf80 = 38800003
```

### Manifest Field 3 Experiment

Returning package header offset `0x18` (`0x0000a181` / `41345`) as manifest field 3 caused the client to stay in `bootflow:package_registration` with UI text `CHECKING STORAGE SPACE`. Reverting field 3 to the package ID lets the client advance to `bootflow:bap_signin`.

Do not switch field 3 back to the header value unless testing package-install/storage behavior specifically.

### BAP Sign-In Findings

Before BAP resource patches, the client reached `bootflow:bap_signin` substate `0x0c` and waited on async resource slot 3:

```text
base 0x0190a1b0, slot3 = 00000005 ffffffff ffffffff
stage18 substate = 0x0c
```

`FUN_004b1fd0(base, idx)` starts/checks async resource slots. For slot 3, the resource ID table entry is `0x0c0c0c0c`; lookup through `FUN_000e1544` fails, causing state `5`. The current diagnostic patch treats missing/scheduling-failed optional resources as state `0` and changes the slot-3 start substate from `0x0c` to `0x0d`.

After adding those BAP resource patches, the client advanced farther into stage 18 but later reset to black screen. A follow-up patch at `0x0032ac40` NOPs the branch that waits for `FUN_00414540(0) == 3`, so BAP aux state 2 is treated as established.

Initial one-second clean run after the `0x0032ac40` NOP:

```text
t+000 cur=4  bootflow:start
t+001 cur=8  bootflow:account_signin
t+002 cur=12 bootflow:content_check
t+003 cur=17 bootflow:package_registration sub=1
t+004 cur=18 bootflow:bap_signin sub=5
t+006 cur=18 bootflow:bap_signin sub=6
t+010 cur=18 bootflow:bap_signin sub=10
t+011 cur=24 cleanup
t+012 cur=4  bootflow:start
```

Server-side logs for the same run show SignOn, bdAuth, lobby auth, and `/m` all succeeded before the lobby closed about 9.4 seconds after `/m`.

The one-second poll missed most of stage 18. A follow-up 50 ms poll showed the client advancing past substate `0x0a`:

```text
t+015.26 cur=18 bootflow:bap_signin sub=0a slots[2]=3
t+015.98 cur=18 bootflow:bap_signin sub=0a slots[2]=0
t+016.26 cur=18 bootflow:bap_signin sub=0d
t+016.31 cur=18 bootflow:bap_signin sub=0e
t+016.36 cur=18 bootflow:bap_signin sub=10
t+016.48 cur=18 bootflow:bap_signin sub=11
t+016.53 cur=18 bootflow:bap_signin sub=12
t+016.59 cur=18 bootflow:bap_signin sub=13
t+016.64 cur=18 bootflow:bap_signin sub=14
```

Immediately after substate `0x14`, PINE timed out and the RPCS3 screenshot was black. The likely handoff is substate `0x15`, where stage 18 leaves the internal substate machine and enters the BAP connection workflow in `0x0032ab70`.

New diagnostic patch added after that run:

```text
VA 0x0032ab8c:
  41820010  beq 0x0032ab9c   ; enter BAP connection-state workflow
  4182013c  beq 0x0032acc8   ; advance directly to stage 19
```

This should skip the whole stage-18 BAP outbound-connection wait once the internal BAP substates finish.

The first run with this branch patch still went to cleanup with stage 18's stored substate at `0x15`. The poll interval was 100 ms, so it likely missed a very short stage-19 visit. Stage 19 (`bootflow:investment_signin`) has this tick behavior at `0x0032ca50`:

```text
if byte[state + 0x34] == 0:
    wait
else if byte[state + 0x35] == 0:
    cleanup with error 0x97
else:
    transition to stage 8
```

New diagnostic patch added after that run:

```text
VA 0x0032ca70:
  41820010  beq investment-failure cleanup
  60000000  nop; fall through to the original success transition
```

This is intended to confirm whether stage 19 is the immediate cleanup source.

A higher-frequency poll after adding the investment branch patch still showed cleanup directly from `cur=18` with stage 18's substate at `0x15`; stage 19 bytes remained `0/0`. That points back to the BAP tick at `0x0032c9a8`, which has a separate global-success check:

```text
0x0032c9b4  bl FUN_0042b48c
0x0032c9bc  bne wait
0x0032c9c0  bl FUN_0042bbcc
0x0032c9c8  beq cleanup with error 0x8d
0x0032c9cc  li r3,8
0x0032c9d0  bl FUN_00320ba8
```

New diagnostic patch added after that run:

```text
VA 0x0032c9c8:
  41820010  beq BAP-failure cleanup
  60000000  nop; fall through to the original success transition
```

This is now the leading candidate for the observed cleanup.

Follow-up static RE found another stage-18 child tick at `0x0032cf44`. This better matches the observed cleanup: once its local state reaches `7`, it enters a connection/readiness workflow and has cleanup exits at:

```text
0x0032d024 -> FUN_00320bd0(0x18, dynamic_error)
0x0032d06c -> FUN_00320bd0(0x18, 0xa1)
0x0032d08c -> FUN_00320bd0(0x18, 0xa7)
```

Its original success path starts at `0x0032d0dc` and transitions to either stage `0x14` (`bootflow:profile_setup`) or stage `0x15` (`bootflow:prepare_for_orbit`) depending on `FUN_00424a64()`.

New diagnostic patch added after that RE pass:

```text
VA 0x0032cf78:
  41820164  beq 0x0032d0dc   ; only if child aux state is 3
  48000164  b   0x0032d0dc   ; force the original success path
```

This is now the leading candidate patch for getting past the black-screen cleanup.

The first run with the `0x0032cf78` child-success patch did not change the observed bootflow. Runtime memory verified the patch was present:

```text
0x0032ab8c = 4182013c
0x0032c9c8 = 60000000
0x0032ca70 = 60000000
0x0032cf78 = 48000164
```

The client still advanced stage 18 through substate `0x14`, then immediately entered cleanup with stage 18's stored substate at `0x15` and stage 19 never active:

```text
t+016.72 cur=18 next=18 sub=00000013 s18=13/00 s19b=00/00
t+016.77 cur=18 next=18 sub=00000014 s18=14/00 s19b=00/00
t+016.83 cur=24 next=24 sub=012b8864 s18=15/00 s19b=00/00
t+017.15 cur=04 next=04 sub=012b86d8 s18=15/00 s19b=00/00
```

Server logs for this run again showed no post-`/m` HTTP route and the same successful sequence through `POST /SignOn`, `POST /auth/`, lobby auth, and `GET /m`; the lobby closed after the client reset. This makes the `0x0032cf44` child-readiness branch less likely to be the first failing path. The next focus should be the substate-`0x14` helper chain in `0x0032a6d0` and the transition at substate `0x15`.

Static disassembly of `0x0032ab70` confirms the `0x0032ab8c` patch jumps to `0x0032acc8`, which calls `FUN_00320ba8(0x13)` (decimal stage 19 / investment sign-in). Therefore the client may be visiting stage 19 and possibly stage 8 too quickly for the 50 ms poll to catch.

To stop guessing, `tools/patch_eboot.py` now has `--patch-cleanup-probe`. The first implementation intercepted every `FUN_00320bd0` call and immediately showed that this helper is also used for benign state unwinds: it recorded caller LR `0x0032f00c`, source state `5`, error `0` while still at stage 4. That broad probe blocks normal bootflow.

The probe was refined to intercept only cleanup calls where `r3 == 0x18` (BAP/auth source state). Non-18 calls tail-called the original helper. That still black-screened before a marker could be read, which suggests the fatal transition may be a non-18 cleanup after the forced stage-19/stage-8 hop.

The current `--patch-cleanup-probe` is non-interfering instead: it records every cleanup caller LR, source state, and error at `0x01a72b00`, `0x01a72b04`, and `0x01a72b08`, then tail-calls the original `FUN_003204a8` helper with `r5 = 0`. Dry-run verification passed. Run with this version and poll the marker continuously; the last marker before black-screen should identify the real cleanup source without changing behavior.

The non-interfering cleanup probe showed that the `cur=24` reset after BAP is not coming through `FUN_00320bd0`: the marker stayed at the earlier benign state-5 cleanup (`LR 0x0032f00c`, state `5`, error `0`) while current state changed to `24`.

Rerunning with `--keep-bap-substate-workflow` restored the original `0x0032ab8c` branch into the BAP connection workflow. In that run, stage 18 reached substate `0x15`, aux advanced from `0` to `2` to `3`, and then state `24` appeared with manager request/error `0xa0`:

```text
t+021.81 cur=18 next=18 req=00000000 s18=15/00
t+021.85 cur=18 next=18 req=00000000 s18=15/02
t+021.88 cur=18 next=18 req=00000000 s18=15/03
t+021.92 cur=24 next=24 req=000000a0 s18=15/03
```

Static disassembly explains this: the BAP workflow has a direct `FUN_003204a8(0x18, 0xa0, msg)` call at `0x0032ac00`, not a `FUN_00320bd0` call. That path is reached when the setup helper at `0x0041481c` returns zero. New patch added:

```text
VA 0x0032abec:
  4082001c  bne 0x0032ac08   ; skip 0xa0 cleanup only on nonzero result
  4800001c  b   0x0032ac08   ; always continue into aux/timer setup
```

Dry-run verification passed with `--keep-bap-substate-workflow`.

Follow-up patch added for the second direct `0xa0` cleanup path:

```text
VA 0x0032acb4:
  38600018  li r3,0x18   ; start timeout cleanup call sequence
  48000014  b 0x0032acc8 ; jump to original stage-19 success transition
```

The first run with this timeout patch crashed earlier at the package/storage screen. RPCS3 logged `sys_fs_open` failure with `errno=24` (`Too many open files`) on a FIOS media thread, so that run is inconclusive for the BAP patch. Rerun with a higher file-descriptor limit before interpreting behavior.

Rerunning without the cleanup probe avoids touching shared transition code, but the game still black-screens after the usual `/m` sequence. A diagnostic `--patch-bap-to-profile-setup` was added to change the BAP success transition at `0x0032acc8` from stage `0x13` (investment sign-in) to stage `0x14` (profile setup). With that patch:

- RPCS3 stays alive and PINE remains available after the black screen.
- The bootflow manager is back at current stage `4` with next stage `4` and request/error `0`.
- Stage 18 is left at substate `0x15`, aux `3`.
- Server traffic is still only SignOn, bdAuth, lobby auth, and `/m`; there is no post-manifest HTTP route.

So the BAP-to-profile shortcut changes the failure from a hard PINE timeout into a black-screen reset, but it still does not reach character select. The next likely work is either implementing the post-auth Demonware/profile services the client expects, or finding the profile/setup reset path and patching/logging that state machine directly.

### Static Stage 18 Map

Stage 18 object vtable is `0x012b8148`:

```text
init/start-like: 0x0032a674
reset-like:      0x0032a698
tick:            0x0032ab70
substate tick:   0x0032a6d0
```

Substate highlights in `0x0032a6d0`:

- `0x0a`: calls `0x003229f4`, gets async base with `0x004b2aac`, then calls `0x004b2278(base, 2)`.
- `0x0b`: calls `0x004b29ec` and checks result bits from stack halfwords before calling `0x00322a48`.
- `0x0c`: starts async slot 3 via `0x004b1fd0(base, 3)`. This is patched to advance to `0x0d` instead of staying at `0x0c`.
- `0x0d`: calls `0x004b29ec` and checks a different result bit, then can advance through `0x0e`/`0x0f`.
- `0x15`: leaves the substate machine and lets the stage-18 tick handle the BAP connection state and advance to stage `0x13`.

### Next Steps

- Continue static mapping of the profile/setup stages before another long emulator run. The latest run with `--patch-bap-to-profile-setup` proved that forcing stage 18 success to stage `0x14` does not reach character select; it black-screens while RPCS3/PINE stays alive and the bootflow manager returns to stage `4`.
- Map stage `0x14` (`0x0032d14c` start, `0x0032d2cc` tick) and stage `0x15` (`0x0032d450` and nearby) well enough to understand why stage `0x14` transitions to stage `2` and whether stage `0x15` is a better next target than the stage-`0x14` shortcut.
- Inspect stage `2` next. The profile setup tick at `0x0032d330` calls `FUN_00320ba8(2)`, and the last runtime trial ended with the manager back at stage `4`; stage `2` may be an early frontend/reset state that explains the black-screen loop.
- Only rerun RPCS3 after a new hypothesis is testable, e.g. a narrower patch to prevent the stage-`0x14` -> stage-`2` reset, a direct transition to stage `0x15`, or an implemented server response confirmed by static analysis.

### 2026-05-09 04:30 PDT Checkpoint

The current blocker is no longer the first BAP `0xa0` cleanup path. With the original stage-18 substate workflow preserved, the client reaches BAP substate `0x15` with aux `3`. Patching the BAP setup-failure and timeout branches lets execution proceed beyond those direct `FUN_003204a8(0x18, 0xa0, ...)` calls, but it still does not reach character select.

Changing the BAP success stage at `0x0032acc8` from stage `0x13` to stage `0x14` turns the failure into a black-screen reset with PINE still responsive. Static work so far shows stage `0x14` start/tick around `0x0032d14c`/`0x0032d2cc`; the tick can transition to stage `2` at `0x0032d330`. That stage-`2` transition is the next concrete path to map.

### 2026-05-09 04:45 PDT Static Profile/Orbit Mapping

Static RE of the `0x0032d0dc` BAP child success path initially appeared to point at functions near `0x0032d14c`, but a runtime stage-table read corrected that interpretation:

- The bootflow manager pointer is at `0x018ea5f4`. Its stage object table is `manager + 0x80`.
- The earlier `0x0032d14c`/`0x0032d2cc` functions are manager decimal stage `1`, not the BAP post-success target.
- The real BAP child success targets are decimal stage `20` (`0x14`) and decimal stage `21` (`0x15`).
- Decimal stage `20` has start/tick `0x0032e678`/`0x0032e6a4`.
- Decimal stage `21` has start/tick `0x0032e21c`/`0x0032e608`.
- Decimal stage `17` is the package-registration state that runs `0x0032d450`/`0x0032d6b8` and then transitions to decimal stage `18` (BAP).

This correction changes the immediate next step: stop treating stage `2` as the likely profile-setup reset from BAP. The next runtime probe should poll stages `17`, `18`, `19`, `20`, `21`, `22`, and `24`, plus key local fields on the decimal-20 and decimal-21 objects.

### 2026-05-09 04:43 PDT Corrected Runtime Trial

Regenerated `EBOOT.d1patch.elf` with `--patch-bap-to-profile-setup`, which changes the BAP tick at `0x0032acc8` from decimal stage `19` to decimal stage `20`. With the corrected runtime table, that means this diagnostic skips the BAP child/readiness stage rather than skipping to the profile setup function previously assumed.

The local server log for this run confirms the full network sequence:

```text
POST /SignOn
POST /auth/
Demonware lobby 210 header/client_auth/auth_done
GET /m
```

The poll saw the normal early stage progression:

```text
4 -> 6 -> 7 -> 8 -> 12 -> 17 -> 18
stage 17 state+0x30: 1 -> 2
stage 18 state+0x30: 4 -> 5 -> 6
```

Then PINE timed out while the screen went black. Because this run used a high-frequency multi-field poll and skipped decimal stage `19`, it is not good evidence about the real post-BAP path. The next trial should restore the original decimal stage `19` target, keep the BAP child-success patch, and poll less aggressively.

### 2026-05-09 04:55 PDT Original Stage-19 Target Retest

Regenerated `EBOOT.d1patch.elf` without `--patch-bap-to-profile-setup`, with the original BAP success instruction present at `0x0032acc8`:

```text
0x0032acc8 = 38600013 ; li r3,0x13, manager decimal stage 19
```

This run kept `--keep-bap-substate-workflow` and the current BAP resource/connection diagnostic patches. The server again saw the full known network sequence and no later route:

```text
POST /SignOn
POST /auth/
Demonware lobby 210 header/client_auth/auth_done
GET /m
```

A lighter 100 ms-ish poll showed the client did not reach manager decimal stage `19` at all. It moved through decimal stage `18` BAP substate `0x15`, aux `3`, then directly entered cleanup:

```text
t+021.54 cur=18 s18_30=14
t+021.64 cur=18 s18_30=15 s18_34=3
t+021.75 cur=24 next=24 req=000000a0 s24_48c=2 s24_498=4 s24_49c=0
t+022.05 cur=04 next=04 req=0 s24_48c=3
```

The current blocker is therefore still inside the decimal-stage-18 BAP connection workflow, not a missing stage-19/20 server route. The immediate next static task is to disassemble the patched `0x0032ab70..0x0032acd0` region and identify the remaining path that can call `FUN_003204a8(0x18, 0xa0, ...)` or otherwise request cleanup `0xa0` after substate `0x15`.

### 2026-05-09 05:05 PDT Transition-Probe Patch

Disassembly of the patched stage-18 tick shows the direct `0xa0` cleanup paths are both bypassed on disk:

```text
0x0032abec = 4800001c ; always skip setup failure cleanup
0x0032ac40 = 60000000 ; accept connection state
0x0032acb4 = 48000014 ; skip timeout cleanup and jump to success transition
0x0032acc8 = 38600013 ; transition to manager decimal stage 19
```

When `stage18+0x34 == 3`, the next tick should call `FUN_00320ba8(0x13)`. Since the last runtime poll still saw cleanup with error/request `0xa0`, the most likely explanations are now:

- the 100 ms poll missed a very short decimal-stage-19 visit;
- a helper called before the transition schedules cleanup outside the patched branch sites;
- or `FUN_003204a8` rejects/redirects the transition based on manager/global state.

Added `--patch-transition-probe` to `tools/patch_eboot.py`. It replaces the `FUN_00320ba8(stage)` wrapper with a marker write plus tail-call, recording:

```text
0x01a72b20 = caller LR
0x01a72b24 = requested success stage
```

This can be combined with `--patch-cleanup-probe`, which records cleanup wrapper calls at `0x01a72b00..0x01a72b08`. The next runtime trial should use both probes and poll only the manager current/error fields plus these markers to avoid overloading PINE.

### 2026-05-09 05:20 PDT Direct Cleanup Caller Found

The wrapper probes confirmed stage 18 does request the expected success transition:

```text
t+014.79 cur=18 next=18 err=000000a0 s18=15/03 cleanup=0032f00c/05/00000000 trans=0032acd0/13
```

The `trans=0032acd0/13` marker means `0x0032acc8..0x0032accc` called `FUN_00320ba8(0x13)`. The cleanup wrapper marker did not move, so the `0x18/0xa0` reset is a direct call to `FUN_003204a8`.

Added `--patch-transition-helper-probe`, which instruments `FUN_003204a8` itself and records:

```text
0x01a72b40 = caller LR
0x01a72b44 = r3 stage/source argument
0x01a72b48 = r4 error argument
```

That probe identified the direct cleanup exactly:

```text
t+014.73 cur=18 next=18 err=000000a0 s18=15/03 helper=00327e44/18/000000a0
```

Static disassembly shows `0x00327d90` is a stage-18/BAP task-error aggregator. It walks active task bits in a context mask, calls `0x00326fe4(ctx, bit, message_buf, error_out)`, and if a task reports a terminal error it calls:

```text
0x00327e34  extsw r4,r28  ; task error
0x00327e38  li r3,0x18
0x00327e3c  ori r5,r31,0  ; message buffer
0x00327e40  bl FUN_003204a8
```

For the current run that task error is `0xa0`. Added diagnostic flag `--patch-bap-task-error-cleanup`, which changes `0x00327e38` from `li r3,0x18` to `b 0x00327e4c`, skipping the direct cleanup and continuing the task scan. This is intentionally broad for the BAP task aggregator; it is meant to test the next blocker, not to be a final auth implementation.

### 2026-05-09 05:35 PDT Past Stage 18, Stuck In Stage 19

With `--patch-bap-task-error-cleanup` enabled, the client finally reaches manager decimal stage `19` instead of immediately entering cleanup:

```text
t+015.62 cur=12 err=00000000 s18=15/03
t+015.67 cur=13 err=00000000 s19=03/00 helper=0032acd0/13/00000000
t+015.72 cur=13 err=00000000 s19=04/00
t+015.78 cur=13 err=00000000 s19=05/00
```

After substate `5`, PINE stops responding and the screenshot is black. The server still sees no post-`/m` HTTP route; the latest network sequence remains SignOn, bdAuth, lobby auth, and content manifest. This points to another local BAP/investment readiness wait rather than a newly missing HTTP endpoint.

Static stage-19 worker `0x0032cca4` handles substate `5` at `0x0032cdfc`. It calls local helpers around `0x1f46f8`, `0x3039d0`, `0x1f47a0`, `0x1f4764`, `0x897cdc`, and `0x1f4cdc`; the original advance to substate `6` is at `0x0032ce44`. The next diagnostic patch should force substate `5` to advance to `6` so we can see whether substate `6/7` or the stage-19 tick at `0x0032cf44` becomes the next blocker.

### 2026-05-09 05:50 PDT Stage-19 Substate 6

With `--patch-bap-child-state5-advance`, stage 19 gets past substate `5`:

```text
t+016.10 cur=13 err=00000000 s19=02/00 helper=0032acd0/13/00000000
t+016.14 cur=13 err=00000000 s19=03/00
t+016.18 cur=13 err=00000000 s19=04/00
t+016.22 cur=13 err=00000000 s19=06/00
```

It then remains in substate `6` until the screen goes black and PINE times out. No post-`/m` HTTP traffic appears. The next patch should force substate `6` to set substate `7`, which should trigger the already-patched stage-19 tick success path at `0x0032cf78 -> 0x0032d0dc`.

Correction while testing: the first draft of `--patch-bap-child-state6-advance` targeted `0x0032ce8c`, but the actual substate-`6` dispatch reaches `0x0032cf24`. The corrected patch is:

```text
0x0032cf24  4bec77d5 -> 48000010  ; jump to the original substate-7 assignment at 0x0032cf34
```

### 2026-05-09 06:05 PDT Stage 20 Wait

The corrected stage-19 substate-6 patch reaches the post-BAP success target:

```text
t+014.93 cur=13 err=00000000 s19=07/00
t+014.98 cur=14 err=00000000 s20_34=01 helper=0032d110/14/00000000
```

Manager decimal stage `20` then waits in local substate `1` until black/PINE timeout. Static disassembly of stage 20 (`0x0032e6a4`) shows a local wait/event sequencer:

- substate `0` sends action `0x16`, then sets local state `1`;
- an event handler near `0x0032e810` normally bumps `1 -> 2`;
- substate `2` sends action `0x15`, then waits in `3`;
- substate `4` sends action `0x17`, then waits in `5`;
- substate `6` sets `7`, and the `7` path transitions to decimal stage `21` at `0x0032e800`.

Added `--patch-post-bap-ui-waits` to change the assignments `1/3/5` to `2/4/6`, skipping those local waits while preserving the original actions.

### 2026-05-09 06:15 PDT Stage 22 Wait

With `--patch-post-bap-ui-waits`, the client gets through decimal stages `20` and `21`:

```text
t+016.37 cur=14 err=00000000 s20_34=02 helper=0032d110/14/00000000
t+016.41 cur=14 err=00000000 s20_34=04
t+016.50 cur=14 err=00000000 s20_34=06
t+016.55 cur=14 err=00000000 s20_34=07
t+016.59 cur=15 err=00000000 s21=02/00 helper=0032e808/15/00000000
t+016.64 cur=15 err=00000000 s21=03/00
t+016.68 cur=16 err=00000000 s21=04/05 helper=0032e660/16/00000000
```

It then waits in manager decimal stage `22` and eventually black-screens/PINE times out. No new HTTP endpoint is hit. Static stage-22 tick `0x0032f748` waits for `FUN_00325350(0) == 6`, calls `FUN_004b2d00(state+0x40)`, then only transitions to decimal stage `23` if `state+0x140` is `5` or `6`.

Added `--patch-stage22-readiness`, which NOPs:

```text
0x0032f788  bne return-while-external-gate-busy
0x0032f830  bne wait-readiness
0x0032f854  bne return-before-stage23
```

This should force the original decimal-stage-23 transition at `0x0032f858`.

The first implementation only patched `0x0032f830` and `0x0032f854`; runtime stayed at `state22+0x3c == 1`, showing the earlier `0x0032f788` gate was returning before the local state machine. The branch at `0x0032f788` is now included in `--patch-stage22-readiness`.

### 2026-05-09 Stage 23 Immediate Cleanup

After adding the early stage-22 gate patch, the client no longer stalls in decimal stage `22`. It reaches stage `23` briefly and immediately requests decimal stage `24`/cleanup with no transition error:

```text
t+017.39 cur=16 next=16 err=00000000 s22=00000001/00000003/00000005 helper=0032e660/16/00000000
t+017.44 cur=16 next=16 err=00000000 s22=00000003/00000003/00000005 helper=0032e660/16/00000000
t+017.48 cur=17 next=18 err=00000000 s22=00000003/00000004/00000005 helper=0032f67c/18/00000000
t+017.57 cur=18 next=18 err=00000000 s24_48c=02 helper=0032f67c/18/00000000
```

Static disassembly around `0x0032f540..0x0032f67c` shows both exits at the end of that stage-23 function call `FUN_00320ba8(0x18)`, so the cleanup request is not currently tagged as an error path by `FUN_003204a8`. The next task is to map the full stage-23 function/object and determine whether it is an intended handoff/cleanup state or whether an earlier condition should route to a later character-list stage.

### 2026-05-09 Runtime Probe Crash

After switching to the PPU/SPU interpreters, a fresh runtime probe crashed while still on/near the title login flow. RPCS3 showed "The PS3 application has likely crashed" and `.d1/rpcs3.log` recorded:

```text
sys_fs_opendir ... errno=24=Too many open files
SPU ... Segfault executing location ...
```

The PINE dump before pressing Cross did confirm the current stage-object table for this run:

```text
manager=0x4074b6a0
stageptr[22]=018eb670
stageptr[23]=018eb7b8
stageptr[24]=018eb030
```

This means stage `23` can be read at `manager+0x80+23*4` instead of relying on a hard-coded address. Next runtime attempt should restart RPCS3 with a larger `ulimit -n` before booting, then poll fewer fields so the probe itself does not contribute noise.

### 2026-05-09 Stage 23 Reinterpretation

A transition-call scan of the unpatched EBOOT found that the stage-23 tick only transitions to decimal stage `24`:

```text
0x0032f66c  FUN_00320ba8(0x18)
0x0032f678  FUN_00320ba8(0x18)
```

The previous "stage 23 immediate cleanup" label is probably too strong. Stage `23` appears to be a short handoff/preparation state whose normal output is stage `24`; its initializer may start in local state `5` when `FUN_0028cfc8(4)` fails, but that still feeds the same stage-24 transition. The current live blocker should be treated as "stage 24 reached with `state+0x48c == 2`, then black screen/PINE timeout" until stage-24 local states are mapped.

### 2026-05-09 Stage 24 UI Wait Bypass

A light runtime probe of stage `24` showed the stage-24 object at `0x018eb030` with:

```text
state+0x488 = 0x00010000
state+0x48c = 0x00000002
state+0x490 = 0xffffffff
state+0x494 = 0x00000000
state+0x498 = 0x00000019
state+0x49c = 0x00000000
state+0x470 = 0x000018002c7de7e7
state+0x480 = 0x0000010000c7de787
```

The helper probe still showed the previous stage-23 transition marker:

```text
helper = 0x0032f67c / 0x18 / 0x00000000
```

Live data pokes did not advance it:

- writing `state24+0x480 = state24+0x470` did not move the stage manager;
- writing manager `+0x128 = 0x19` did not move the stage manager.

That suggests the client was not merely waiting for a data compare; it was stuck in or behind the stage-24 UI synchronizer call.

Added `--patch-stage24-ui-wait`:

```text
0x00330c3c  489f5e05 -> 60000000  ; skip call to 0xd26a40
0x00330c4c  41820010 -> 48000010  ; force original state+0x498 transition path
```

With that patch and the current diagnostic patch set, the client advances to manager decimal stage `26`:

```text
t+00.00 cur=1a next=1a err=00000000 helper=003360ac/1a/00000000
24=018eb030/488=00000000/48c=00000003/494=ffffffff/498=ffffffff
25=018eb500/30=00000000/34=00000000/38=00000000/3c=01725db8
```

The screenshot is still black (`.d1/screenshots/rpcs3-20260509-053153.png`). The private server still sees only the existing SignOn/Demonware/lobby/content-manifest traffic plus periodic small lobby packets; no new post-`/m` HTTP route is being requested. Current blocker is stage `26` with helper marker `0x003360ac / 0x1a / 0`.

### 2026-05-09 Stage 26 Mapping

RPCS3 is still alive in the interpreter run:

```text
manager = 0x4074b6a0
cur     = 0x1a
next    = 0x1a
err     = 0x00000000
helper  = 0x003360ac / 0x1a / 0x00000000
```

The `0x003360ac` marker is not from stage 26. Vtable decoding shows it belongs to decimal stage `25`, whose tick function is `0x00336068`; that stage successfully requested decimal stage `26`. The marker stayed there because stage 26 has not yet called a transition helper.

Relevant runtime vtables:

```text
stage 25 vtable 0x012b8a38: init 0x00335f5c, start 0x00335ff0, tick 0x00336068
stage 26 vtable 0x012b89a8: init 0x00334c14, start 0x00334c4c, tick 0x003354e8
stage 27 vtable 0x012b88b8: init 0x00333240, start 0x00333374, tick 0x003333f4
stage 30 vtable 0x012b8a98: init 0x00336194, start 0x00336220, tick 0x00336268
```

Stage 26 runtime object at `0x018eb7f0` is still in local state zero:

```text
+0x30 = 0x00000000
+0x38 = 0xffffffff
+0x3c = 0xffffffff
+0x40 = 0x00000000
+0x44 = 0xffff0000
+0x48 = 0x00000000
+0x4c = 0x00000000
+0x50 = 0x00000000
```

Static stage-26 tick `0x003354e8` starts with global/profile setup work, then has an early return:

```text
0x003355b4  bl 0x30b924
0x003355b8  cmpwi r3, 0
0x003355bc  bne 0x335de4
```

If it gets deeper, later transition paths include:

```text
0x00335678  FUN_00320bd0(0x18, 0x38)
0x00335694  FUN_00320bd0(0x18, 0x08)
0x00335980  FUN_00320bd0(0x18, 0x0e)
0x00335cf0  FUN_00320bd0(0x18, dynamic)
0x00335dcc  FUN_00320bd0(0x24, stage26+0x30)
0x00335de0  FUN_00320bd0(0x1b, stage26+0x30)
```

### 2026-05-09 07:50 PDT Resume Checkpoint

After resuming from compaction, RPCS3 was still running the patched Destiny EBOOT
and the local Go server was still bound to `127.0.0.1:80`, `127.0.0.1:443`,
`127.0.0.1:3074`, and the split-loopback STUN sockets. The server log showed
several complete retries of the known sequence:

```text
POST /SignOn
POST /auth/
Demonware lobby 210 header/client_auth/auth_done
GET /m
```

After each lobby auth, the only ongoing traffic was periodic 4-byte lobby
packets and Demonware NAT traversal keepalives. No new plain HTTP endpoint was
requested after `/m`. This keeps the leading hypothesis unchanged: the next real
server work is post-auth Demonware/lobby service data that populates account,
profile, character, and activity-selection state. More bootflow skip patches can
move the manager deeper, but the latest stage-35 handoff tests show missing
selected-character/activity data (`stage24+0x490/0x494/0x498 == 0xffffffff`) is
the substantive blocker.

### 2026-05-09 08:10 PDT Demonware 210 Framing Helpers

Implemented reusable Demonware 210 encrypted-record helpers in
`internal/demonware/record.go` and wired `internal/lobby/server.go` to decode
client-to-server encrypted 210 records after lobby auth. The implementation is
based on the Demonware client code path named `bdLobbyConnection::sendTask210`
and `process210ExpectedRecord`:

```text
wire frame:
  u32le frame_length_without_prefix
  0xab
  0x85
  u32le send/recv counter
  16-byte IV
  AES-CBC(cipher key, IV, inner_plaintext)
  HMAC-SHA1(frame_without_hmac)[0:8]

inner plaintext:
  u32le payload_length
  u8    payload/message type
  bytes payload
  zero padding to 16-byte AES block boundary
```

Key split from `hkdfExpand(..., "BDDATA", 72)` is now represented explicitly:

```text
0:20   client HMAC key    ; client -> server records
20:40  server HMAC key    ; server -> client records
40:56  client AES key     ; client -> server records
56:72  server AES key     ; server -> client records
```

The lobby server now logs decoded records as `demonware lobby 210 record` with
counter, message type, payload length, payload head, and the task service/task id
when the payload begins with the normal Demonware task buffer header. This does
not yet synthesize account/profile responses, but it makes the next RPCS3 run
more informative: if no decoded records appear after auth, the client is likely
waiting for server-originated account/profile push data rather than sending a
task request first.

Verification:

```text
go test ./...
```

passes for all current packages.

The likely intended no-character/current-profile path is the final transition to decimal stage `27` at `0x00335dd4..0x00335de0`. Next diagnostic trial should test whether the early `0x30b924` gate is the live blocker by NOPing `0x003355bc` in a disposable interpreter run or by adding a named patch flag.

### 2026-05-09 Stage 26 Profile-Gate Trial

Tried a disposable live PINE write first:

```text
0x003355bc  40820828 -> 60000000
```

PINE rejected the write with `PINE command failed`, even though reads from that address work. Treat live PINE code writes as unreliable/unavailable for text pages; file-backed EBOOT patches are still the reproducible path.

Added `--patch-stage26-profile-gate` to `tools/patch_eboot.py` and regenerated `EBOOT.d1patch.elf`. The new file patch dry-runs and applies cleanly:

```text
stage-26 profile gate branch: VA 0x3355bc 40820828 -> 60000000
```

Runtime result with the full diagnostic patch set plus `--patch-stage26-profile-gate`:

```text
manager=0x4074b6a0
cur=0x1a
next=0x1a
err=0x00000000
helper=0x003360ac/0x1a/0x00000000
stage26+0x30=0x00000000
stage26+0x38=0xffffffff
stage26+0x3c=0xffffffff
stage26+0x40=0x00000000
stage26+0x44=0xffff0000
stage26+0x48=0x00000000
stage26+0x4c=0x00000000
stage26+0x50=0x00000000
```

Those fields remained unchanged for about a minute and then PINE timed out while the RPCS3 process stayed alive. Screenshot stayed black (`.d1/screenshots/rpcs3-20260509-054019.png`). The server log again showed SignOn, bdAuth, lobby auth, `/m`, and then only Demonware keepalive/zero-length-ish lobby packets. No new DNS hosts or HTTP routes appeared.

Conclusion: the `0x003355bc` branch is not the only blocker, or the stage-26 tick is not getting as far as that branch in the live wait. The next cleaner diagnostic is to bypass stage 26 entirely by changing stage 25's successful handoff target from decimal `26` to decimal `27`, then observe whether stage 27 reaches a character-list-related state or immediately fails due missing stage-26 setup.

### 2026-05-09 Stage 25 Skip-Stage-26 Trial

Added `--patch-stage25-skip-stage26`:

```text
0x003360a0  3860001a -> 3860001b  ; stage 25 handoff target 26 -> 27
```

First input attempt after reboot stayed at title/start stage `4`; a second Cross tap advanced normally. With the full diagnostic set plus `--patch-stage25-skip-stage26` and without `--patch-stage26-profile-gate`, the manager reached decimal stage `27`:

```text
t+00.00 cur=12 helper=0032d6e0/12/00000000
t+02.79 cur=13 helper=0032acd0/13/00000000
t+03.05 cur=14 helper=0032d110/14/00000000
t+03.30 cur=16 helper=0032e660/16/00000000
t+03.55 cur=1b helper=003360ac/1b/00000000
stage27 obj=0x018eb848
stage27+0x30=0
stage27+0x3c=0x01725bf8
```

This confirms stage 25 can hand off directly to stage 27 and that stage 26 is not required just to enter the next manager state. Current blocker is now decimal stage `27`; no character list yet.

### 2026-05-09 Stage 27 Mask-Poke Trial

Stage 27's runtime object was waiting with a desired mask of `0x3f`, a current mask of `0x1a`, and local status `1`:

```text
0xc0/+0xc4 desired mask = 0x000000000000003f
+0xd0/+0xd4 current mask = 0x000000000000001a
+0xd8 next-stage parameter = 0xffffffff
+0xdc local status = 1
```

Static stage-27 tick (`0x003333f4`) calls a mask updater, compares `state+0xd0` against `state+0xc0`, and returns with `state+0xdc = 1` until the masks match. If the masks match, it eventually calls the cleanup/transition wrapper as `FUN_00320bd0(0x1c, state+0xd8)` and sets `state+0xdc = 3`.

As a diagnostic, I wrote the desired low mask into the current low mask and reset `+0xdc` to zero:

```text
before: c0=0x00000000 c4=0x0000003f d0=0x00000000 d4=0x0000001a d8=0xffffffff dc=0x00000001
after:  c0=0x00000000 c4=0x0000003f d0=0x00000000 d4=0x0000003f d8=0xffffffff dc=0x00000000
t+00.00 cur=0x1b next=0x1b err=0 helper=0x003360ac/0x1b/0 d4=0x3f dc=0
t+00.26 cur=0xffffffff next=0xffffffff err=0 helper=0x00330c70/0xffffffff/0 d4=0x3f dc=3
```

Conclusion: the stage-27 mask wait is real, but the skip-stage-26 diagnostic left `state+0xd8` as `0xffffffff`. Forcing the mask let stage 27 run its transition path, but it requested an invalid next manager parameter/state and zeroed the live manager pointer shortly afterward. The next trial should restart cleanly, re-enter stage 27 through `--patch-stage25-skip-stage26`, and force both `stage27+0xd8 = 0` and `current_mask = desired_mask` to test whether decimal stage `28` starts with a sane parameter.

### 2026-05-09 Correct Manager Pointer / Stage-24 Patch Poisoning

The correct bootflow manager publication address is `0x018ea5f4`, not the scratch/probe address `0x01a7b2a0`. The manager layout in `notes/auth-flow.md` is still correct:

```text
manager = *(u32*)0x018ea5f4
current stage = manager+0x114
requested stage = manager+0x128
stage object table = manager+0x80, indexed by decimal stage as u32 pointers
```

In the fresh skip-stage-26 run, the live manager was:

```text
manager = 0x4074b6a0
current = 0x1b
requested = 0x1b
stage27 object = *(manager+0x80+0x1b*4) = 0x018eb848
helper marker = 0x003360ac / 0x1b / 0
```

That means the previous 90-second poll that saw only `mgr=0` was looking at the wrong address. The server did receive SignOn, bdAuth, Demonware lobby auth, and `/m` for that run.

I then forced stage 27 again, this time with the correct manager/object pointer:

```text
before +c0=00000000 +c4=0000003f +d0=00000000 +d4=0000001a +d8=00000000 +dc=00000001
after  +c0=00000000 +c4=0000003f +d0=00000000 +d4=0000003f +d8=00000000 +dc=00000000
t+00.00 cur=0000001b next=0000001b manager+0x130=ffffffff helper=003360ac/0000001b/00000000
t+00.26 cur=ffffffff next=ffffffff manager+0x130=ffffffff helper=00330c70/ffffffff/00000000
```

This shows the stage-27 parameter was already sane (`+0xd8 = 0`) in the fresh run. The invalid transition is instead coming from the earlier `--patch-stage24-ui-wait` patch. That patch forces the stage-24 tick through the transition call at `0x00330c6c` every time:

```text
0x00330c5c lwz r3,0x498(r31)
0x00330c60 lwz r4,0x49c(r31)
0x00330c6c bl 0x320bd0
0x00330c70 li r3,3
```

Later in the flow, `state24+0x498` is `0xffffffff`, so the unconditional branch makes stage 24 request target `-1` and poisons the manager. Next step: replace the broad stage-24 unconditional branch with either a runtime one-shot poke while stage 24 is current, or a safer patch that only transitions when `state24+0x498` is not `-1`.

Added the safer guard to `--patch-stage24-ui-wait`:

```text
0x00330c64  7c6307b4 -> 2c03ffff  ; cmpwi r3,-1 after loading state24+0x498
0x00330c68  7c8407b4 -> 41820010  ; beq 0x00330c78, skipping FUN_00320bd0 when target is -1
```

`python3 -m py_compile tools/patch_eboot.py` passes, and the full diagnostic dry-run shows the two new stage-24 guard patches in addition to the existing wait bypass. This leaves a small diagnostic caveat: when the target is not `-1`, the patch no longer sign-extends `r3/r4` before the helper call. Observed valid targets/params in this path are small non-negative values (`0x19/0`), so that should be acceptable for this trial.

### 2026-05-09 Guarded Stage-24 / Stage-28 Final Gate

With the guarded stage-24 patch, the client no longer enters manager stage `0xffffffff`. The flow after retapping Cross was:

```text
t+12.80 cur=08 helper=0032c9d4/08/0
t+13.82 cur=0c helper=0032a50c/0c/0
t+14.84 cur=11 helper=0032bff0/11/0
t+16.37 cur=12 helper=0032d6e0/12/0
t+23.21 cur=13 helper=0032acd0/13/0
t+23.46 cur=14 helper=0032d110/14/0
t+23.72 cur=16 helper=0032e660/16/0
t+23.97 cur=1b helper=003360ac/1b/0
stage27 before: desired=0x3f current=0x1a param=0 status=1
stage27 after:  desired=0x3f current=0x3f param=0 status=0
t+24.23 cur=18 helper=00334b24/18/ffffffff
```

So stage 27 successfully reaches stage 28, but stage 28's tick immediately cleans up to decimal stage `24` with parameter `-1` from caller `0x00334b24`. Static mapping shows the final stage-28 check:

```text
0x00334b00  FUN_00320438(0) -> r29
0x00334b0c  FUN_00320c9c(0) -> cleanup parameter
0x00334b10  cmpwi r29,0x23
0x00334b14  beq 0x00334b28
0x00334b1c  FUN_00320bd0(0x18, parameter)
0x00334b28  cmpwi r30,0x23
0x00334b30  FUN_00320ba8(0x1d)
```

Added `--patch-stage28-final-gate`:

```text
0x00334b14  41820014 -> 4800001c  ; jump directly to the decimal stage-29 transition
```

This is diagnostic. It bypasses the client's expectation that two external/account contexts have reached state `0x23`; the more complete fix may be implementing the missing higher-level Demonware/profile service state that makes `FUN_00320438(0/1)` return `0x23`.

### 2026-05-09 Stage 29 Async Wait

With `--patch-stage28-final-gate`, the client reaches decimal stage `29`:

```text
t+24.25 cur=1d next=1d param=0 pending=ffffffff helper=00334b38/1d/0
stage29 obj=0x018eb978
initial state29+0x30=7
settled state29+0x30=2
```

The server still only sees the existing SignOn, bdAuth, lobby handshake, `/m`, and periodic NAT/lobby keepalives. No new HTTP route or obvious Demonware service frame appears when stage 29 is stuck.

Static stage-29 tick (`0x00332dec`) sets local state `2` at `0x00332f68` when `FUN_00318d88(4)` returns nonzero:

```text
0x00332f34  li r3,4
0x00332f38  bl 0x318d88
0x00332f3c  cmpwi r3,0
0x00332f40  beq 0x00332f74
0x00332f68  li r3,2
0x00332f6c  stw r3,0x30(r31)
```

Added `--patch-stage29-async-wait`:

```text
0x00332f40  41820034 -> 48000034  ; always continue past the local async/UI wait
```

This should show whether the next real blocker is the branch under `0x00332f74` or a later stage-30 handoff.

Runtime with that patch moved stage 29 from local state `2` to local state `4`, but the manager still stayed at decimal stage `29`:

```text
cur=0x1d next=0x1d param=0 pending=ffffffff helper=00334b38/1d/0
stage29+0x30 = 4
```

Added a stronger, mutually exclusive `--patch-stage29-force-stage30` on the same branch:

```text
0x00332f40  41820034 -> 4800023c  ; jump directly to 0x0033317c, which calls FUN_00320ba8(0x1e)
```

Use this instead of `--patch-stage29-async-wait` for the next trial. It should answer whether decimal stage `30` is reachable and whether it drives a new server request or a different local blocker.

### 2026-05-09 Stage 27 File Patch

The first `--patch-stage29-force-stage30` run did not get past stage 27 because the one-shot runtime mask poke raced the stage-27 updater. Immediately after the write, the stage object had already recomputed:

```text
stage27+0xc4 desired = 0x3f
stage27+0xd4 current = 0x1a
stage27+0xd8 param   = 0
stage27+0xdc status  = 1
```

Added `--patch-stage27-mask-wait` so this is no longer timing-dependent:

```text
0x00333410  489f3f39 -> 60000000  ; skip current-mask recomputation
0x00333420  41820010 -> 48000010  ; always take the existing transition path
```

Next trial should use `--patch-stage27-mask-wait` and no longer needs the live `stage27+0xd0/+0xd4` write.

### 2026-05-09 Stage 30 Loop With Error 0x36

With file patches through `--patch-stage27-mask-wait`, `--patch-stage28-final-gate`, and
`--patch-stage29-force-stage30`, the client now reaches decimal stage `30` without a
runtime poke. That proves the previous blockers at stages 27, 28, and 29 were local
readiness gates, not new server traffic gates.

The new behavior is a tight loop:

```text
stage 24 -> stage 25 -> stage 27 -> stage 28 -> stage 29 -> stage 30 -> stage 24
```

The transition-helper probe repeatedly records this marker while current stage is
`0x1e` / decimal 30:

```text
helper=00336610/00000018/00000036
```

So stage 30 is explicitly calling the transition helper from around `0x00336610`,
requesting decimal stage `24` with parameter/error code `0x36`.

Observed stage-30 object fields during the loop:

```text
stage1e_obj 0x018eb9b8
+30=00000000 +34=00000000 +38=01000000 +39=00000000 +3a=00000000
+3c=00000000 +40=012b8a68 +44=00000000 +48=00000000
```

The server still only logs the known SignOn, bdAuth, `/m`, lobby auth, NAT
keepalives, and small lobby keepalives. No new HTTP route or obvious richer
Demonware service frame appears before the stage-30 fallback. The next blocker is
therefore inside stage 30's local checks around `0x00336610`; map that block before
adding another force patch.

Static stage-30 tick layout around the fallback:

```text
0x003365e4  load local state
0x003365f0  if state == 3:
0x003365f4      FUN_00320ba8(0x1f)        ; decimal stage 31 success handoff
0x00336600  if r29 == 0:
0x00336610      return                    ; wait/stay in stage 30
0x00336604  else:
0x00336604      r3 = 0x18
0x00336608      r4 = 0x36
0x0033660c      FUN_00320bd0(0x18, 0x36)  ; loop back to stage 24
```

`r29` is the local "did work or failed" flag for the tick. Several subpaths set it,
so the next diagnostic patch should only change the final fallback branch:

```text
0x00336600  41860010 -> 48000010
```

This preserves the `state == 3` success transition to decimal stage 31 but suppresses
the immediate stage-24/error loop while stage 30 is still local-state `0`, `1`, or
`2`. The expected result is either new server traffic, or a stable stuck stage-30
substate that identifies the missing client-side condition.

### 2026-05-09 Stage 30 Patch Trial Hit Stage 24 Regression

Added `--patch-stage30-suppress-error-loop`:

```text
0x00336600  41860010 -> 48000010
```

The patched EBOOT built and booted, but the first trial did not reach stage 30.
The game sat at the title screen in stage 4 until pressing `cross`. After input,
it briefly advanced to stage 8, made the expected early network traffic, then
returned to title/stage 4:

```text
t+054.02 cur=00000008 helper=0032c9d4/00000008/00000000
t+055.04 cur=00000004 helper=00330c70/00000004/00000000
```

Server traffic from that run:

```text
06:18:19 POST www5.signon.gravityshavings.net /SignOn -> 200
06:18:19 POST panther-ps3-auth3.prod.demonware.net /auth/ -> 200
06:18:19 TCP lobby auth succeeded on 127.0.0.1:3074
```

No `/m` request appeared in this run before the return to title. The helper LR
`0x00330c70` is the forced stage-24 transition call added by
`--patch-stage24-ui-wait`, with requested stage `4` and param `0`. This indicates
the current stage-24 patch is too broad for this path: when `state24+0x498` is
`4`, it immediately returns to title instead of waiting for the UI/readiness
state that later paths need.

Next step: split or refine `--patch-stage24-ui-wait` so it does not force the
stage-24 helper when the target is decimal stage `4`. The stage30 suppression
patch itself was not exercised by this trial.

Refined `--patch-stage24-ui-wait` so the final forced helper call skips low
targets:

```text
0x00330c64  7c6307b4 -> 2c030004  ; cmpwi r3,4
0x00330c68  7c8407b4 -> 40810010  ; ble skip if target <= 4
```

This still suppresses the old `-1` invalid target case and now also avoids
forcing the title-stage target `4`. The next run should rebuild with the same
patch set and verify whether stage 24 waits/continues instead of returning to
the launch screen immediately after lobby auth.

### 2026-05-09 Refined Stage 24 Trial

The refined low-target guard did prevent the immediate title reset. After pressing
`cross`, the client advanced:

```text
t+025.43 cur=00000006 helper=0032dc28/00000006/00000000
t+025.69 cur=00000008 helper=0032c9d4/00000008/00000000
t+026.70 cur=00000018 helper=0032bcdc/00000018/0000007c
```

It then stayed at decimal stage `24` with parameter/error `0x7c` until PINE timed
out. Screen capture was black. Stage-24 object fields while stuck:

```text
stage24 obj = 0x018eb030
+470/64 desired mask = 0x000017ffcf7fe7df
+480/64 current mask = 0x0000000000000000
+488 flags-ish      = 0x00010000
+48c local state    = 0
+494 stored error   = 0x7c
+498 target stage   = 4
+49c target param   = 0
```

So the stage24 patch is no longer hiding the real error. The earlier stage calls
the transition helper from `0x0032bcdc` with target stage `0x18` and error `0x7c`.
Static mapping of that block:

```text
0x0032bc78  code = FUN_00b6eedc()
0x0032bc7c  if code == -1: wait
0x0032bc84  default stage error = 0x7b
0x0032bc8c  code 7 -> 0x7c
0x0032bcb4  code 8 -> 0x7d
0x0032bcbc  code 4 -> 0x7e
0x0032bcc4  code 6 -> 0x7f
0x0032bcd8  FUN_003204a8(0x18, mapped_error, detail_string)
```

`FUN_00b6eedc` is only a getter for global block `0x01a72ee0+0x48`; this run had
that status set to `7`. The next investigation target is the producer of that
status code and/or the meaning of the associated error string table, not stage30.

Follow-up static mapping corrected the immediate source: stage8 can produce local
code `7` before calling `FUN_00b6eedc`.

```text
0x0032bb74  FUN_00b6ca90(...)
0x0032bb78  if not complete: go to dirty-disc/content-error path
0x0032bbcc  if output byte != 0: start/request async path via FUN_00b6f254, local state 2
0x0032bbd8  if output byte == 0: call FUN_00301c24()
0x0032bbe4  if FUN_00301c24() != 0: local code 7 -> stage24 error 0x7c
0x0032bbec  else: set local state 3
```

`FUN_00301c24` is a small global predicate over `0x018fa450`, `0x018fa458`, and
`0x0176ea24`. For this diagnostic, added `--patch-stage8-error7-gate`:

```text
0x0032bbe0  4182000c -> 4800000c
```

This is more targeted than patching `FUN_00301c24` globally. It only changes the
stage8 branch so the client uses its existing local-state-3 path instead of
mapping code `7` to stage24 error `0x7c`.

### 2026-05-09 Stage 30 State-0 Blocker

With `--patch-stage8-error7-gate`, the refined stage-24 patch, stage-27/28
shortcuts, `--patch-stage29-force-stage30`, and
`--patch-stage30-suppress-error-loop`, the client now reaches decimal stage 30
instead of looping through stage 24:

```text
t+35.52 cur=00000007
t+35.78 cur=00000008
t+36.79 cur=0000000c
t+37.56 cur=00000012
t+44.67 cur=00000014
t+44.92 cur=00000016
t+45.17 cur=0000001e
```

It remains at stage 30 local state `0`. A targeted PINE dump of the globals used
by the stage-30 state-0 block showed the account/profile data is still empty:

```text
stage30 object = 0x018eb9b8
stage30 +0x30 = 0
stage30 +0x38 = 0x01000000  ; byte +0x38 is 1

0x018b4778+4 profile array = 0x7013ad10
profile array +0x000 = 0
profile array +0x148 = 0
profile array +0x290 = -1

account base    = 0x4074a930
index table     = 0x70138540
idx0            = 0
record0+0x8a0   = -1
record0+0x8e0   = -1
```

This explains why stage 30 never leaves local state `0`: `FUN_00305a2c()` checks
the active account record, requires `record+0x8a0 == 6`, then follows
`record+0x8e0` through `FUN_001c4994()` and expects a non-empty string at the
returned profile object's derived `+0x994` area. In this run, both the account
state and profile handle are `-1`, so the string lookup returns null and the
state-0 block sets its failure/work flag.

This also makes `--patch-stage8-error7-gate` suspect as a forward-progress
shortcut rather than a real fix. The stage-8 predicate that originally mapped to
stage-24 error `0x7c` may be detecting this missing account/profile state. Next
steps are to either find the real producer of `record+0x8a0/0x8e0`, or add a
temporary account/profile fixture patch to prove stage 30 can advance once those
fields exist.

A live PINE proof write to `stage30+0x30` confirmed a tooling/endian caveat but
did not advance the manager after the black screen:

```text
write32 0x018eb9e8 0x00000003  ; wrong for PPC word 3, writes bytes 03 00 00 00
write32 0x018eb9e8 0x03000000  ; correct PPC word 3, PINE reads back 0x03000000
```

Even after the corrected write, the current stage remained decimal `30`. This
suggests the stage-30 tick is not reliably re-entered once the black-screen stall
has happened. Added a file-level diagnostic patch,
`--patch-stage30-force-stage31-on-account-miss`, so the forced local state `3`
happens inside the original stage-30 tick when the account-string lookup first
falls into the shared failure block:

```text
0x00336328  3ba00001 807f0030 2c030001
          -> 38600003 907f0030 480002b4
```

This is intentionally a proof patch, not a fix: it skips the real account/profile
setup and should only be used to identify the next bootflow dependency after
stage 30.

### 2026-05-09 Stage 30 Proof Patch Reaches Stage 32 Error 9

The `--patch-stage30-force-stage31-on-account-miss` proof patch works. After
pressing `cross` late enough for the title screen, the client reached stage 30,
set stage30 local state `3`, and used the original success transition to decimal
stage `31`:

```text
cur=0000001e next=0000001f helper=003365fc/0000001f/00000000 s30+30=00000003
cur=0000001f next=00000020 helper=00336210/00000020/00000000
```

Decimal stage `31` then transitions to decimal stage `32`. Stage `32` immediately
calls cleanup to stage `24` with error/param `0x09`:

```text
cur=00000020 next=00000018 param=00000009 helper=00333d2c/00000018/00000009
```

Static read of stage-32 tick at `0x00333cf0`:

```text
0x00333d08  li r3,0
0x00333d0c  bl FUN_00320438
0x00333d10  cmpwi r3,0x23
0x00333d14  beq 0x00333d30
0x00333d20  li r3,0x18
0x00333d24  li r4,0x09
0x00333d28  bl FUN_00320bd0
```

`FUN_00320438(slot)` calls `FUN_003174c8(slot)` and then `FUN_00812af4(...)`;
stage 32 expects the returned local activity/state code to be `0x23`. Our
environment returns something else, so the client enters the stage24/error loop.
This is another local client-state gate, not an observed missing HTTP/DNS route.

Added a new proof patch, `--patch-stage32-force-stage33`, which changes
`0x00333d14` from `beq 0x00333d30` to `b 0x00333d98`, the function's existing
decimal stage-33 transition block:

```text
0x00333d14  4182001c -> 48000084
```

This should be used only to map the next dependency after stage 32; it bypasses
whatever real local activity-state setup should make `FUN_00320438(0)` return
`0x23`.

### 2026-05-09 Stage 32 Force-Stage33 Trial

Starting a clean runtime trial with `--patch-stage32-force-stage33` added to the
existing diagnostic patch stack. The local private server was not listening
after the prior run, so it needs to be started before booting RPCS3. This trial
is intended to answer only one question: after bypassing stage 32's
`FUN_00320438(0) == 0x23` gate, what is the next bootflow state, server request,
or local client gate?

Result: the private server was restarted with explicit package and TLS paths,
then RPCS3 booted the patched ELF and reached the title screen. After pressing
Cross, the client sent:

```text
DNS dev-stun.demonware.net -> 127.0.0.2
DNS www5.signon.deadorbit.net -> 127.0.0.1
POST /SignOn
DNS panther-ps3-auth3.prod.demonware.net -> 127.0.0.1
POST /auth/
DNS panther-ps3-lobby.prod.demonware.net -> 127.0.0.1
TCP lobby header/auth on 127.0.0.1:3074
```

No `/m` content-manifest request or new host appeared before the screen went
black. After the black screen, PINE stopped responding even for simple code reads
such as `0x00333d14`, so this trial did not produce a usable stage-manager
snapshot. RPCS3 was stopped cleanly from the control script.

The direct `--patch-stage32-force-stage33` branch is now suspect. It jumps from
`0x00333d14` to the stage-33 transition block, which proves the branch bytes are
present (`0x48000084`) but may skip additional stage-32 success-path setup needed
before entering decimal stage 33. Inspect stage 32 and stage 33 statically before
rerunning; a narrower patch that changes only the local activity-state return or
the compare outcome may be safer than jumping over the rest of stage 32.

Static inspection confirmed the skipped setup. Stage 32's original successful
tail is:

```text
0x00333d78  addic r3,r31,0xa08
0x00333d80  bl 0xd265fc          ; update/wait helper on stage32+0xa08
0x00333d84  ld r3,0xa30(r31)
0x00333d8c  ld r5,0xa20(r31)
0x00333d90  cmpd r3,r5
0x00333d94  bne 0x00333da4      ; stay in stage32 with +0xa00 = 1
0x00333d98  li r3,0x21
0x00333d9c  bl 0x00320ba8       ; transition to decimal stage 33
0x00333da0  li r4,2
0x00333da4  stw r4,0xa00(r31)
```

Stage-32 init at `0x00333c04` sets `+0xa20 = 1`, `+0xa28 = 0`, `+0xa30 = 0`,
and `+0xa00 = 0`, so jumping directly to `0x00333d98` bypasses the helper that
appears to advance `+0xa30` to the expected value. Added a safer diagnostic flag,
`--patch-stage32-force-success-wait`, which changes the same branch to
`0x48000064`: if slot 0 is not in activity state `0x23`, continue at the
original `0x00333d78` wait/finalization block rather than entering stage 33
immediately. Do not combine it with `--patch-stage32-force-stage33`.

Runtime with `--patch-stage32-force-success-wait` did not immediately hit the
stage-24/error loop or the direct-branch hard freeze, but it parked at stage 32:

```text
mgr=4074b6a0 cur=00000020 next=00000020 param=00000000
helper=00336210/00000020/00000000
stage32=018eba30 +0xa00=00000001
```

The server saw only SignOn, bdAuth, lobby auth, NAT keepalives, and 4-byte lobby
keepalives. No `/m` or new host appeared. Added `--patch-stage32-force-after-update`
for the next trial: it uses the safer `0x00333d14 -> 0x00333d78` branch but also
NOPs the `0x00333d94` final wait branch, forcing the existing stage-33 transition
after the updater/finalization helper has run once.

### 2026-05-09 Stage 32/33 Static Check

Concrete static finding: `--patch-stage32-force-stage33` is too wide. It changes
`0x00333d14` from `beq 0x00333d30` to `b 0x00333d98`, which jumps past the stage
32 tail update:

```text
0x00333d78  addic r3,r31,0xa08
0x00333d7c  ori   r4,r31,0
0x00333d80  bl    FUN_00d265fc
0x00333d84  ld    r3,0xa30(r31)
0x00333d8c  ld    r5,0xa20(r31)
0x00333d90  cmpd  r3,r5
0x00333d94  bne   0x00333da4
0x00333d98  li    r3,0x21
0x00333d9c  bl    FUN_00320ba8
0x00333da0  li    r4,2
0x00333da4  stw   r4,0xa00(r31)
```

That call updates the `+0xa20/+0xa30` pair used by the normal transition test,
so the current patch can enter decimal stage 33 with stale stage-32 bookkeeping.

Stage 32 vtable is `0x012b88e8`; key descriptors:

```text
init  0x00333a50
start 0x00333c04
tick  0x00333cf0
aux   0x00333db0
```

Stage 33 vtable appears to be `0x012b8918`; key descriptors:

```text
class/static init 0x003343f8
init              0x0033444c
start             0x003344b4
stop/event        0x003345ac
tick              0x00334894
```

Safer proof patch shape: keep the stage-32 tail update and force only the gates:

```text
0x00333d14  4182001c -> 4800001c   ; force slot0 state gate to normal success path
0x00333d3c  4182003c -> 4800003c   ; force slot1 state gate to normal success path
0x00333d94  40820010 -> 60000000   ; after FUN_00d265fc, always take stage 33 transition
```

This avoids the stage24/error calls and still executes `FUN_00d265fc` before
calling `FUN_00320ba8(0x21)`.

### 2026-05-09 Stage 32 After-Update Reaches Stage 33

Runtime with `--patch-stage32-force-after-update` reached decimal stage `33`
without the immediate hard freeze from the direct stage-33 branch:

```text
t+20.94 cur=00000015 helper=0032e808/00000015/00000000
t+21.20 cur=00000021 helper=00333da0/00000021/00000000
```

It stayed at stage `33` for the rest of the 120-second light poll:

```text
mgr=4074b6a0 cur=00000021 next=00000021 param=00000000
helper=00333da0/00000021/00000000 stage33=018ec470
stage33 +0x38=0, +0x39=0, +0x3a=0, +0x48=not yet decoded
```

The server again saw only SignOn, bdAuth, lobby auth, NAT keepalives, and 4-byte
lobby keepalives. No `/m` request or new host appeared. The earlier
`--patch-stage28-final-gate` bytes are present at `0x00334b14` (`0x4800001c`),
but stage 33 still did not transition, which means its real tick path is likely
returning before the final slot-state gate at `0x00334b00..0x00334b30`.

Static correction: the relevant stage-33 tick is `0x00334894`, not the setup
function near `0x00334004`. A blunt next diagnostic is to branch early in the
stage-33 tick to its existing `FUN_00320ba8(0x1d)` transition block at
`0x00334b30`. If that advances, stage 33's internal account/profile readiness
logic is the next client-side gate; if it does not, stage 33 may not be ticking.

The `0x00334894` probe was based on a static vtable guess and did not affect the
live manager stage `0x21` object. Runtime vtable for the live object:

```text
stage33 object=018ec470 vtable=012b7ff8
descriptor 017252b8 -> 0032816c
descriptor 017252c0 -> 003281d0
descriptor 017252c8 -> 00328214
```

The active wait path at `0x003281d0` calls `FUN_00d264dc(stage+0x30, stage)`,
then transitions to decimal stage `34` only when `stage+0x148 == stage+0x138`:

```text
0x003281f4  ld r3,0x148(r31)
0x003281f8  ld r4,0x138(r31)
0x003281fc  cmpd r3,r4
0x00328200  bne 0x0032820c
0x00328204  li r3,0x22
0x00328208  bl FUN_00320ba8
```

Runtime stayed stuck at:

```text
stage33 +0x138 = 0x00000000000007ff
stage33 +0x148 = 0x00000000000000db
```

Added `--patch-stage33-async-wait`, which NOPs `0x00328200` so this live
stage-33 wait falls through to its existing decimal stage-34 transition. The
older `--patch-stage33-force-stage29` probe should not be used for this live
stage; it targets a different stage-33-related class.

### 2026-05-09 Stage 33 Async-Wait Reaches Stage 35

Runtime with `--patch-stage33-async-wait` advanced beyond the live stage-33 wait:

```text
t+26.97 cur=00000008 helper=0032c9d4/00000008/00000000
t+27.98 cur=0000000c helper=0032a50c/0000000c/00000000
t+28.74 cur=00000011 helper=0032bff0/00000011/00000000
t+29.00 cur=00000012 helper=0032d6e0/00000012/00000000
t+35.84 cur=00000014 helper=0032d110/00000014/00000000
t+36.09 cur=00000015 helper=0032e808/00000015/00000000
t+36.35 cur=00000022 helper=0032820c/00000022/00000000
t+41.42 cur=00000023 helper=00329704/00000023/00000000
```

The client then parked at decimal stage `35` (`0x23`) on a black screen. PINE
remained responsive, so this is a local wait rather than the earlier hard freeze.
The live object dump:

```text
mgr=4074b6a0 cur=00000023 next=00000023 param=00000000
helper=00329704/00000023/00000000
obj=018ec600 vtbl=012b8028
+0x30=01000000
+0x38=ffffffff
+0x3c=ffffffff
+0x4c=01725360
+0x70=012b8090
+0x7c=003fffff
+0x80=01000000
```

Static inspection of the live vtable shows stage 34's tick at `0x00329660`,
which transitions to decimal stage `35` at `0x003296fc..0x00329704`. The stage
35 live vtable includes descriptors for `0x00329740`, `0x00329764`,
`0x003297d8`, and likely active tick `0x00329888`.

The current stage-35 local state appears to be `1` at byte/word `+0x30`. The
state-1 path in `0x00329888` reads the slot-0/account object through
`FUN_003174c8(0)` and checks a halfword at `slot0 + 0x7f8`; if it can resolve
that handle, it stores state `2` at `+0x30` and continues toward a later state-3
transition. Next focus: inspect the live slot-0/account object and determine
whether the stall is due to missing account/character data that the server
should provide, or just another readiness wait that can be narrowed with a
diagnostic patch.

Live data inspection while parked at stage 35:

```text
global account base 0x018ea68c -> 0x405cabf0
slot0 pre-record  = 0x405cac00
FUN_003174c8(0) would return 0x405d0fb0
return+0x7f8 object wrapper vtable = 0x012c3ae0
return+0x8d0 halfword = 0
```

So the first state-1 halfword check is not failing with `-1`; the stall is likely
at the following lookup through `FUN_002885b0` / `FUN_001f3a90`, where the stage
only advances if the stack result is not `-1`. A live PINE write setting the
stage-35 local state word at `0x018ec630` to PPC value `2` (`write32`
`0x02000000`) did not move the manager over 20 seconds:

```text
cur=00000023 next=00000023 obj=018ec600 +30=02000000
```

That suggests the black-screen stall may be inside the state-1 lookup path, or
that the stage tick is no longer re-entering after the stall. Added a file-level
diagnostic flag instead:

```text
--patch-stage35-force-state3-setup
0x00329908 38600000 -> 48000218
```

This branches from the start of the stage-35 state-1 lookup to the original
state-3 setup block at `0x00329b20`. It is only a proof patch; it skips the real
slot/account/character lookup.

Follow-up correction: the stage-35 object uses vtable `0x012b8028`, and the
bootflow manager calls the method at vtable offset `+0x1c`. For this object that
is `0x00328f64`, not the nested state machine at `0x00329888`. The
`--patch-stage35-force-state3-setup` bytes were present live but did not affect
the active wait.

The active stage-35 tick at `0x00328f64` parks after initializing local byte
`+0x30 = 1`. The current object fields:

```text
obj=018ec600 vtbl=012b8028
+0x30 byte = 1
+0x31 byte = 0
+0x32 byte = 0
+0x38/64   = -1
+0x58/64   = 0
+0x60/64   = 0
+0x68/64   = 0
```

This tick eventually checks `FUN_00320438(0) == 0x1a` before falling through to
its existing stage-24 handoff. A live PINE write to code at `0x003291f8` failed,
so a new file-level diagnostic flag was added:

```text
--patch-stage35-force-stage24-handoff
0x003291f8 4082001c -> 60000000
```

This targets the real active stage-35 tick and should be used in the next clean
trial to test whether the current blocker is only that slot-0 activity-state
handoff gate.

Runtime with `--patch-stage35-force-stage24-handoff` confirmed the patch hits
the active wait, but it does not reach character select. The run advanced through
the same late stages, then stage 34 counted down and the patched stage-35 check
fell through to its existing handoff:

```text
t+22.62 cur=00000013 helper=0032acd0/00000013/00000000
t+22.87 cur=00000014 helper=0032d110/00000014/00000000
t+23.12 cur=00000016 helper=0032e660/00000016/00000000
t+23.37 cur=00000022 helper=0032820c/00000022/00000000
t+28.46 cur=00000018 helper=00329214/00000018/ffffffff
```

The screen stayed black. Stage 24 received an invalid parameter/target:

```text
mgr=4074b6a0 cur=00000018 next=00000018 param=ffffffff
stage24=018eb030 vtbl=012b8830
+0x490=ffffffff
+0x494=ffffffff
+0x498=ffffffff
+0x49c=00000000
```

Conclusion: stage 35 is waiting for slot 0's activity/state to become `0x1a`,
and the value returned by `FUN_00320c9c(0)` is still invalid. Bypassing only the
wait proves the gate but cannot synthesize the missing destination/profile data.
This points back to the account/profile/character record producers, not another
simple bootflow wait.

Added one more stage-35 proof patch for the next trial:

```text
--patch-stage35-force-activity26
0x00329160 41820070 -> 48000050
```

Instead of only bypassing the final `FUN_00320438(0) == 0x1a` check, this routes
the active tick's not-ready branch to its existing `FUN_00320358(0, 0x1a, 5)`
setter block at `0x003291b0`. If `FUN_00320c9c(0)` becomes valid after that
setter, stage 24 may receive a meaningful target/param; if it still receives
`-1`, the missing data is deeper in the slot/account activity object.

Runtime with both `--patch-stage35-force-activity26` and
`--patch-stage35-force-stage24-handoff` still reached stage 24 with invalid
handoff data:

```text
t+27.70 cur=00000014 helper=0032d110/00000014/00000000
t+27.95 cur=00000015 helper=0032e808/00000015/00000000
t+28.21 cur=00000022 helper=0032820c/00000022/00000000
t+33.30 cur=00000018 helper=00329214/00000018/ffffffff
stage24 +0x490=ffffffff +0x494=ffffffff +0x498=ffffffff
```

So routing through the existing `FUN_00320358(0, 0x1a, 5)` setter is not enough
to make `FUN_00320c9c(0)` valid. The missing input is likely the selected
character/investment profile data that normally populates the slot wrapper and
activity-selection lookup.

Focused static pass result:

- The earlier `0x00329888` state machine is nested under the stage-35 object and
  its state-1 path resolves `FUN_003174c8(0)+0x7f8` through `FUN_00eb1cc8`.
  The live halfword is effectively at returned slot `+0x8d0` and was `0`, so it
  passes the first `!= -1` gate.
- `FUN_002885b0(out, investment_manager, halfword)` resolves that halfword to a
  record pointer. Stage 35 then reads `record+0x28` and looks it up through
  `FUN_001f3a90` in table/global `0x018b3278`.
- The likely failing gate is `0x0032995c..0x00329964`, where the lookup result
  at stack `+0x74` is compared against `-1`.
- The data looks like selected character/profile investment/activity selection,
  not bare account identity. Nearby static strings include activity/destination
  and character-selection terms.

Producer paths to investigate next:

- `0x00813d04 -> 0x0081357c -> 0x00317db8`: propagates selected wrapper data to
  the account context returned by `FUN_003174c8`, including the `+0x7f8` region.
- Existing account/profile event setup remains relevant:
  `0x00828938 -> 0x00303ef8` sets `record+0x8a0 = 6`, and
  `0x00828974 -> 0x003052cc -> 0x003050dc` stores the profile handle at
  `record+0x8e0`.
- A clean dynamic probe should log `0x00329918` selected halfword,
  `0x00329940` resolved record pointer, `record+0x28`, and the
  `0x0032995c` lookup result before attempting another bypass.

## 2026-05-09 08:25 PDT - 210 Framing Runtime Check

Added Demonware 210 record framing helpers and lobby logging for post-auth
records. A fresh run with the new decoder saw the expected NAT, SignOn,
bdAuth, lobby header, `client_auth`, and `auth_done` path, but no decoded
`ab85`/210 client task records after authentication.

After `auth_done`, the lobby TCP stream only produced 4-byte zero keepalive-ish
packets while NAT traversal continued. No `/m` HTTP request appeared in this
particular run either.

The client still progressed through stage 34, counted down there, and then the
current diagnostic patches forced the stage-35-to-stage-24 handoff with invalid
data:

```text
cur=00000018 next=00000018 param=ffffffff
helper=00329214/00000018/ffffffff
stage24 +0x490=ffffffff +0x494=ffffffff +0x498=ffffffff
```

Conclusion: the current blocker is probably not an unhandled encrypted client
task. The client appears to need server-originated account/profile/investment
push data, or the local producers for that data must be populated, before the
selected activity/character handoff can become valid.

## 2026-05-09 08:17 PDT - BAP Push Handler Mapping

Static pass on `c_investment_bap_message_push_handler::handle_message` found
that BAP push messages are keyed by the first halfword in an 0x84-byte message
header. The handler looks up two dispatch tables:

- `FUN_0051c174(id)`: BAP state object.
- `FUN_0041501c(id)`: BAP payload parser object.

Every push with payload length `<= 0x20000` is also wrapped in a generic
simulation event:

```text
0x0051bdf4  live push handler
  -> 0x00824d18  simulation_queue_bap_push_event_insert encode scratch
  -> event type 0x12
  -> 0x00824f60  simulation_queue_bap_push_event_apply
  -> 0x00417270
  -> 0x0051bc74 / 0x0051bb34
  -> parser slot +0x0c
  -> state-object slot +0x10 if parse failed, or +0x14 if parse succeeded
```

Known BAP state IDs in the push table:

```text
6, 8, 9, 0x14, 0x1b, 0x1c, 0x64, 0x7b, 0x7c, 0xa0, 0xa1, 0x12d
```

Critical parser slots seen so far:

```text
id 6    parser slot +0x0c = 0x00415a68  payload must be 0x0c1f bytes
id 8    parser slot +0x0c = 0x004164c8  variable blob, max 0x1dffd
id 9    parser slot +0x0c = 0x00416064  variant 1, u64 at +1, u32 at +9, blob length at +0x0d
id 0x1b parser slot +0x0c = 0x00416280  fixed 0x100-byte string-ish payload
id 0x64 parser slot +0x0c = 0x00416064  same shape as id 9
id 0x7b parser slot +0x0c = 0x004198d8  list/count payload with nested records
id 0x7c parser slot +0x0c = 0x004199f8  fixed 0x0e-byte payload
id 0xa0 parser slot +0x0c = 0x00416370  fixed 9-byte payload
id 0xa1 parser slot +0x0c = 0x004164c8  same shape as id 8
id 0x12d parser slot +0x0c = 0x00416b2c  bitstream payload, max 0x80 bytes
```

Interesting state-object handlers:

- ID `9` state slot `+0x14` is `0x0051c2e0`. It calls `0x00305484`
  when parsed payload byte 0 is `1`. `0x00305484` uses the u64 at parsed
  offset `+1`, the u32 at parsed offset `+9`, and then calls `0x0042a498`
  against the selected account record at `record+0x8a0+0xd0`.
- ID `0x1b` state slot `+0x14` is `0x0051c554`. It calls `0x00305510`,
  which copies a string/buffer into the account manager at `+0x640` and then
  notifies the profile subsystem through `0x00313c70`.
- ID `0x64` state slot `+0x14` is `0x0051c5a4`. It re-enters the parser table,
  derives a state through `0x00414540`, and sends a local update through
  `0x00414da4` if the state is `3`.
- ID `0x7b` state slot `+0x14` is `0x0051ca08`, forwarding to
  `0x0051c7ec`, which parses a list of activity/investment-style records and
  calls `0x0041b75c` / `0x0041b8c0`.
- ID `0x12d` state slot `+0x14` is `0x0051ca78`, which consumes the parsed
  0x80-byte structure and calls character/activity-selection helpers including
  `0x0028c838`, `0x00314d88`, and `0x00318780`.

Current inference: the missing selected activity/character state is probably
not a normal post-auth client task. The server needs to originate one or more
BAP pushes, most likely starting with IDs `9`, `0x1b`, `0x64`, `0x7b`, or
`0x12d`, but the exact payload bodies still need to be inferred from the parser
and state handlers.

Follow-up agent mapping corrected the earlier account producer assumption:
`0x01743c20` is the descriptor entry for message `0x19`, not the account-state
callback itself. The concrete dispatcher table around `0x01743c20` is:

```text
descriptor layout = {parser_fn, toc=0x0175a5e8, callback_fn, toc=0x0175a5e8}

0x01743c20 -> parser 0x00eb4c64, callback 0x00828844  // msg 0x19
0x01743c30 -> parser 0x00eb4cc4, callback 0x00828878  // msg 0x1a
0x01743c40 -> parser 0x00eb4d1c, callback 0x008288d0  // msg 0x1b
0x01743c50 -> parser 0x00eb4dc8, callback 0x00828908  // msg 0x1c
0x01743c60 -> parser 0x00eb4e20, callback 0x00828938  // msg 0x1d
0x01743c70 -> parser 0x00eb4e78, callback 0x00828974  // msg 0x1e
0x01743c80 -> parser 0x00eb4ed0, callback 0x008289b4  // msg 0x1f
```

Registration path:

```text
0x00828a74 initializes pointer table 0x01a059a0..0x01a059dc
0x00823bd8 registers message IDs
0x00262a64(id, handler_ptr) stores *(DAT_018cd744 + id * 4) = handler_ptr
```

Important effects:

- Message `0x1d` invokes `0x00828938`, which calls
  `0x00303ef8(msg[0], msg[1], msg[2])`. This sets
  `account_record[msg[0]]+0x8a0 = 6`, marks the index-table active byte, and
  calls `0x0030ad38(msg[1], msg[2])`.
- Message `0x1e` invokes `0x00828974`, which calls
  `0x003052cc(msg[0], msg[1], msg[2], msg+0x10)`. This eventually stores
  `account_record[msg[0]]+0x8e0 = profile_handle` and clears `+0x8e4`.
  The `msg+0x10` payload is needed; it is used while binding/initializing the
  profile object.
- Selected-character propagation still flows through
  `0x00813d04 -> 0x0081357c -> 0x00317db8`. The useful selected-wrapper
  values are a selected halfword/byte tuple, two associated u64 values, and an
  activity/destination u32.

Next concrete RE target: find how BAP/server-originated payloads reach the
`0x00262a64` dispatcher table. The server-side fix likely needs to trigger
dispatcher messages `0x1d` and `0x1e`, then selected-character data, rather
than only sending raw BAP push IDs from the `FUN_0051c174` table.

## 2026-05-09 09:04 PDT - Server-Originated Push Work

Resumed after switching RPCS3 PPU/SPU execution to interpreters. RPCS3 and the
local Go server were still running from the previous run. The server currently
decodes post-auth 210 records but does not send any encrypted records to the
client after `auth_done`.

Local static verification of `0x0051bdf4` confirms the BAP push handler takes:

```text
r4 = pointer to 0x84-byte BAP header
r5 = pointer to { u32 payload_len, u32 payload_ptr }
```

The handler reads the first halfword of the header as the BAP message ID, looks
up the state/parser tables, optionally parses the payload immediately, and then
queues a simulation event containing the same 0x84-byte header plus payload.

The remaining wire-format gap is one layer above this handler: how a Demonware
210 inner message type `2` push payload is decoded and dispatched into the BAP
handler object. I spawned a focused static RE subagent for that path while
locally adding reusable ByteBuffer/push construction helpers to the Go server.

Follow-up static pass found the first Demonware push dispatcher:

```text
0x00a356f8  post-auth lobby pump
  inner message type 2 -> logs BD_LOBBY_SERVICE_PUSH_MESSAGE
  -> 0x00a33b50
```

`0x00a33b50` calls `0x00a2102c` immediately. `0x00a2102c` is the typed
`bdByteBuffer::readUInt32` shape:

```text
wire: 0x08 + 4 little-endian integer bytes
```

The first value read by `0x00a33b50` is an outer bdLobby push event type. This
dispatcher has explicit cases for low event IDs such as `0x14`, `0x15`, `0x1d`,
`0x1e`, `0x21`, `0x26`, `0x28`, `0x29`, `0x2a`, and `0x2b`, and otherwise logs
an invalid push type. There is no direct `0xab` case in this dispatcher.

That corrects an earlier assumption: the BAP handler's `0x0041a078 -> 0xab`
return value is probably not the outer bdLobby push event type. It is more
likely a downstream BAP/message-handler ID that must be reached through one of
the valid outer event types, or through a different service/task-reply path.

Code added locally:

- `internal/demonware/bytebuffer.go` for typed Demonware ByteBuffer writes.
- `-lobby-push-mode` and `-lobby-push-hex` on `cmd/d1-server` for gated
  post-auth encrypted type-2 push experiments.
- The default remains no post-auth push, so normal runs are unchanged unless an
  experiment flag is supplied.

`go test ./...` passes after these additions.

Runtime check with:

```sh
-lobby-push-mode event-ab-empty
```

sent a server-to-client encrypted 210 record immediately after `auth_done`:

```text
message_type=0x02
payload=08ab000000
record_len=50
```

The client did not immediately close the TCP lobby session. It continued sending
NAT/lobby keepalives, but the bootflow still reached the known invalid stage-24
handoff:

```text
helper marker 0x01a72b40..48 = 00329214 / 0x18 / 0xffffffff
```

This experiment is consistent with the static correction: `0xab` is not the
outer bdLobby event that feeds `0x00a33b50`, so this record does not populate
the missing account/profile/selected-character state.

Subagent confirmation:

- `0x00a356f8` routes post-auth 210 inner message type `2` to `0x00a33b50`.
- The first payload field is `08 <u32le outer_push_event_type>`.
- Outer event IDs `0x1d` and `0x1e` are valid cases in `0x00a33b50`, but those
  are distinct from the registered raw-message table IDs `0x1d` and `0x1e`.
- The raw registered-message dispatcher path is
  `0x001e3054 -> 0x001e30f0 -> 0x00262a80`, which expects the first byte of the
  message buffer itself to be `0x1d` or `0x1e`.

Next target: trace the `0x001e3054` ingress back to its network or task-reply
source, and separately map the outer event `0x1d`/`0x1e` case handlers to see
whether any of them can indirectly feed the registered-message dispatcher.

Static follow-up on the raw registered-message path:

```text
0x001e3054  process one queued raw message
  if message is not flagged and first byte is in accepted range:
    -> 0x00262a80(raw_message)

0x001e311c  drains the raw-message queue
0x001e34ac / 0x001e3510  enqueue raw messages into the queue
```

The queue lives under the global at `0x018bed6c`; `0x001e3054` also consults
an optional override callback pointer at `0x018bed70`.

Important callers:

```text
0x008246f0 -> 0x001e3200(event_type=0x10) -> later 0x001e3510
0x00824b80 -> 0x001e3200(event_type=0x11) -> later 0x001e3510
0x00824efc -> 0x001e3200(event_type=0x12) -> later 0x001e3510
0x0082790c -> 0x001e3200(event_type=0x48) -> later 0x001e3510
```

So the raw registered-message table is fed by decoded simulation queue events,
not by bdLobby type-2 outer events directly. The BAP push handler's generic
queue path specifically builds simulation event type `0x12` through
`0x00824d18`; the apply side starts at `0x00824f60`.

This strengthens the current model:

```text
network BAP push -> 0x0051bdf4 -> 0x00824d18(event 0x12)
simulation apply -> 0x00824f60 -> BAP state/parser handlers
possibly later -> raw message queue -> 0x00262a80
```

The missing piece is still the network entry into `0x0051bdf4` or the equivalent
server-originated BAP payload format. Directly sending bdLobby event `0xab` was
the wrong outer layer.

## 2026-05-09 Resume Note - Progress Logging Discipline

The current RPCS3/server run is still using the experimental
`-lobby-push-mode event-ab-empty` path. That experiment already showed the
client tolerates an encrypted server-to-client 210 type-2 push, but `0xab` is
not the correct outer bdLobby push event. Future runtime tests should restart
the server without that mode unless deliberately testing post-auth push framing.

Per the latest instruction, keep this file updated during RE and runtime work.
Record attempted payloads, static control-flow discoveries, observed blockers,
and any code changes that affect repeatability.

## 2026-05-09 BAP Static Follow-Up After Resume

The `0x00824d18` / `0x00824f60` path is an internal simulation queue format,
not the server wire format. `0x0051bdf4` copies a decoded BAP push event into an
internal event buffer:

```text
event+0x00  u32 context/id
event+0x04  u32 context/id
event+0x08  0x84-byte decoded BAP header/message metadata from param2
event+0x8c  payload length
event+0x90  payload bytes
```

`0x00824d18` bit-serializes that struct as simulation event type `0x12`, and
`0x00824f60` deserializes it before applying it via `0x00417270`. A server
payload should therefore feed the upstream BAP socket/parser, not mimic this
simulation event shape.

`0x00417270` applies a decoded BAP push event. It either calls `0x0051bc74`
directly after a `0x66c1fc`/`0x66c2d4` check, or selects a BAP push handler
manager entry by the event context field and calls `0x0051bb34`.

BAP push handler manager notes:

```text
init:       0x00416fe4 / 0x00417010 ("bap push handler manager globals")
global:     0x01906884
size:       0x268
entries:    4 entries, 0x98 bytes each
entry ctor: 0x0051ba5c, vtable pointer 0x012bca48
entry setup 0x0051ba94 stores entry+0x8c resource/heap id and entry+0x88 index
methods:    0x0051bb34 response-ish handler
            0x0051bc74 push-ish handler
            0x0051bdf4 network push handler that queues simulation event 0x12
```

Relevant vtable words seen in the EBOOT:

```text
0x012bca48: 0172cc48 0172cc50 0172cc58 0172cc60 0172cc68 0172cc70 0172cc78 ...
0x0172cc40: 0041a078 0175a5e8 0051bd5c 0175a5e8
0x0172cc50: 0051bd90 0175a5e8 0051bdf4 0175a5e8
0x0172cc60: 0051c08c 0175a5e8 0051c098 0175a5e8
0x0172cc70: 0051c0f8 0175a5e8 0051c108 0175a5e8
```

BAP connection manager notes:

```text
init:       0x007c6110 / 0x007c613c ("bap connection manager globals")
global:     0x019e6e3c
size:       0x79e8
entries:    4 entries, 0x1e78 bytes each
ctor:       0x007c24d4
setup:      0x007c2720
```

`0x007c2720(entry, connection_id, context)` stores `entry+0x1114` as the
connection id and `entry+0x10ec` as the context, initializes endpoint state,
and clears `entry+0x10f0`. `0x007c2e04` is the state driver for states 1..6,
with state `8` as terminal/error/closed; `0x007c3050` updates `entry+0x10f0`
after a successful state transition. `0x007c3080` copies a context/envelope into
`entry+8` and transitions to state 1 when the first word is 0 or 1, or state 3
when the first word is 2.

The outgoing `send_message_via_bap` helper around `0x0042a34c` builds a payload
convention that is probably useful for server replies/pushes:

```text
+0   u8     0x01
+1   u32be  message id/type
+5   u32be  payload length
+9   u32be  request/sequence/context
+13  bytes  caller payload
```

Then it calls `0x00414da4(slot, 0x11, header_struct, payload, payload_len+13,
context_u64)`. This is outgoing client-to-server code, but it gives a concrete
application-message shape to compare against the inbound BAP parser.

Other BAP message generation hints:

```text
0x007c648c appears to generate BAP message id 0x19 (login/registration-ish)
0x007c668c creates class/type 2, BAP id 0xfa, sentinel 0xdeadbeef
0x007c6794 creates class/type 3, BAP id 0x79, sentinel 0xdeaddead
0x007c68c? creates class/type 4, BAP id 0x12e with a 0x28-byte payload
```

Current blocker: map the BAP socket wire frame and inbound parser around
`0x007c355c` / `0x007c3784` so the Go server can implement the next service
instead of sending incorrect bdLobby post-auth pushes.

Subagent confirmation on the encrypted bdLobby 210 type-2 dispatcher:

```text
0x00a356f8 routes inner message type 2 to 0x00a33b50 via call 0x00a35a0c.
0x00a33b50 first reads outer_push_id as 08 <u32le event_id>.
```

Valid explicit outer push IDs include:

```text
0x01..0x0d, 0x0f..0x15, 0x1d..0x2b, 0x3e9..0x3ec
```

Important cases:

```text
0x1d: parses typed u64 only; calls listener vslot +0x44 as (listener, 0)
0x1e: parses typed u64, typed u32, typed 0x09 8-byte value; calls listener
      vslot +0x4c as (listener, 0, 0, -1)
0x14: async/task result path
0x15: u64 + string + blob delivered to listener vslot +0x60
```

No static path was found from `0x00a33b50` into `0x001e3054`,
`0x001e34ac`, `0x001e3510`, `0x00262a80`, `0x0051bdf4`, or `0x00824d18`.
Conclusion: encrypted 210 type-2 bdLobby pushes are not the missing BAP/raw
registered-message transport.

Subagent confirmation from the BAP handler side:

```text
0x00416fe4 constructs four BAP handler objects under *(0x01906884), stride 0x98.
0x0051ba5c installs table/vtable 0x012bca48.
OPD 0x0172cc58 points to 0x0051bdf4.
OPD 0x0172cc40 points to 0x0041a078, which returns 0xab.
```

So `0xab` is the BAP handler/message registration id, not a bdLobby outer push
event id. Outer bdLobby event `0x2b` was checked as a nearby candidate, but it
only parses `0x0a <u64>` plus a small string/blob and calls a listener vslot
whose installed implementation is effectively default/no-op in this build.

`0x0051bdf4` ABI is now confirmed:

```text
r4 = pointer to 0x84-byte decoded BAP header/message metadata
r5 = pointer to { u32 payload_len, u32 payload_ptr }
```

It reads `lhz header+0` as the BAP message id, validates parser state, caps the
payload at `0x20000`, then queues simulation event type `0x12`. The concrete
server-facing target remains the generic BAP/task-reply dispatcher that invokes
registered handler id `0xab`.

## 2026-05-09 BAP Connection Parser Notes

The BAP socket/frame reader around `0x007c3784` reveals a small wire header:

```text
0x007c7218(header_bytes, available_len, out_header)
  requires available_len >= 6
  copies first 6 bytes
  treats bytes 0..1 as a big-endian halfword BAP message id
  accepts ids where id < 0x130
```

`0x007c3784` only parses a complete frame once its state field
`entry+0x1230 == 6` and the accumulated read count reaches `entry+0x1390`.
When the frame is complete it:

```text
copies first 6 bytes to entry+0x126c
parses header into entry+0x12f0
looks up a parser with 0x0041501c(message_id)
asks the parser for a decoded size, stored at entry+0x12ec
decodes the first entry+0x12ec bytes into entry+0x12f8
verifies the first 6 bytes of decoded output match entry+0x12f0
sets entry+0x137c = remaining payload length
sets entry+0x1380 = pointer to remaining payload bytes
sets entry+0x1230 = 7
```

After state `7`, the next reader (`0x007c3a84`) continues reading
`entry+0x137c` bytes from the socket into `entry+0x1380`. The function at
`0x007c355c` then dispatches the fully decoded message either to a tracked
request or to the registered consumer at `entry+0x10e8`.

State-driver jump table for `0x007c2e04` is at `0x0122af5c`:

```text
state 1 -> 0x007c2e44: reset/reinitialize connection entry
state 2 -> 0x007c3044: no-op/success
state 3 -> 0x007c2f34: socket connect/setup path
state 4 -> 0x007c2e50: enqueue BAP id 0x19 login/registration message
state 5 -> 0x007c2ec4: enqueue BAP id 0x79 keepalive-ish message
state 6 -> 0x007c2efc: enqueue BAP id 0x12e message
```

The state-3 path creates/configures the socket, sets nonblocking options, and
connects to the endpoint copied into `entry+8`. If it succeeds it formats the
endpoint into `entry+0x11f4` and marks `entry+0x11d0 = 1`. Failures set
`entry+0x17dc` to reason codes such as `0x21`, `0x22`, or `0x23` and transition
to state `8`.

This is important for runtime interpretation: the client will not send BAP id
`0x19` until the BAP connection state machine reaches state `4`. If the local
server only sees post-auth lobby pings, the connection manager may still be
stuck before or during state `3`, or the BAP endpoint is not the already-open
encrypted 210 lobby TCP session.

## 2026-05-09 Demonware 210 Lobby Ready Record

Static inspection of `0x00a356f8` and `0x00a30790` found another missing 210
message. `0x00a356f8` dispatches encrypted 210 inner message types `0..5`:

```text
type 2 -> 0x00a33b50 bdLobby outer push dispatcher
type 3 -> reads typed u32 (tag 0x08) and stores it at lobby+0x470
type 4 -> reads typed u64 (tag 0x0a), stores it at the lobby-side object +0x48,
          and sets byte lobby+0x3c8 = 1
type 5 -> pending task/list dispatcher around 0x00a41184
```

`0x00a30790` returns the underlying encrypted connection state from
`0x00a36bd0`, but deliberately downgrades state `2` to state `1` while
`lobby+0x3c8 == 0`:

```text
if lobby+0x3c4 exists:
  state = connection_state(lobby+0x3c4)
  if lobby+0x3c8 == 0 and state == 2:
    return 1
  return state
```

The previous server sent `auth_done` and then optional type-2 push experiments,
but never sent type 4. That means the game could keep the encrypted lobby TCP
alive while higher-level code still did not consider the lobby fully ready.

Code change:

```text
internal/demonware/bytebuffer.go: UInt64 tag corrected from 0x09 to 0x0a
internal/lobby/server.go: after auth_done, send encrypted 210 inner type 4
                         with payload 0a0100000000000000 by default
cmd/d1-server/main.go:  -lobby-ready-id controls the u64 value; default 1
```

`go test ./...` passes after this change.

Runtime trial on 2026-05-09:

```text
SignOn host: www5.signon.gravityshavings.net /SignOn
bdAuth host: panther-ps3-auth3.prod.demonware.net /auth/
lobby TCP: 127.0.0.1:3074
client_auth matched fixed/default/alt-extract session key
server sent auth_done
server sent type-4 lobby ready:
  ready_id=1
  payload=0a0100000000000000
  encrypted record length=50
```

After the ready record the client kept the lobby socket alive and sent only
4-byte lobby keepalives (`00000000`). The transition-helper probe still showed
the invalid stage-24 handoff marker:

```text
0x01a72b40 = 0x00329214
0x01a72b44 = 0x00000018
0x01a72b48 = 0x0000007c
```

Screenshot at `.d1/screenshots/rpcs3-20260509-085512.png` was black. This
means type-4 ready was probably necessary for correctness, but it is not
sufficient to synthesize the account/profile data needed by the later login
flow. Next target remains the post-auth BAP/task/profile path rather than more
bdLobby ready-state toggling.

## 2026-05-09 09:00 PDT - Cleaner Patch Baseline After Lobby Ready

Because the broad stage patches can create false late-stage failures, I rebuilt
two cleaner EBOOT variants that keep only local auth/content/BAP-entry
diagnostics plus the transition-helper probe.

First clean profile:

```text
EBOOT.d1clean.elf
--ca-cert .d1/certs/d1-local.crt
--patch-demonware-auth
--patch-content-manifest-signature
--patch-content-checks
--patch-disc-read-dialog
--patch-content-package-gate
--patch-content-load-errors
--patch-netctl-state
--patch-bap-resource-waits
--keep-bap-substate-workflow
--patch-transition-helper-probe
```

Result after pressing Cross:

```text
SignOn -> bdAuth -> lobby header/client_auth/auth_done -> type-4 ready
No /m manifest request
No encrypted client 210 task records
Lobby closed immediately after ready
Transition probe: 0x003204a8 / stage 0x18 / error 0x7c
Screen: "Failed to download configuration files" / termite
```

This confirms the early termite path is the known stage-8 error-7 gate.

Second clean profile added only:

```text
--patch-stage8-error7-gate
```

Result after pressing Cross:

```text
SignOn -> bdAuth -> lobby header/client_auth/auth_done -> type-4 ready
No /m manifest request
No encrypted client 210 task records
Lobby closed about 8 seconds after ready
Transition probe: 0x00330c70 / stage 0x04 / param 0
Screen returned to title without showing the termite dialog
```

So the stage-8 gate suppresses the visible termite failure, but the client still
does not proceed to manifest/config download or profile setup. The cleaner
baseline points back to a missing post-auth server-originated signal or BAP/task
completion that should occur after lobby ready and before `/m`.

## 2026-05-09 09:08 PDT - 210 Type-5 Is Pending Task Completion

Static pass on the encrypted 210 type-5 path:

```text
0x00a356f8 type 5 -> 0x00a35b38..0x00a35bb0
0x00a35bb0 calls 0x00a41184(lobby+4, &payload)
```

`0x00a41184` walks the pending task list at `lobby_task_mgr+0x4/+0x8/+0xc`.
For each task whose status vmethod returns `1`, it consumes one result record
from the type-5 payload. Each result starts with an untyped raw `u64le`
transaction id; the code reads it with `0x00a20be8`, byte-reverses it, then
`0x00a35d18` marks the pending task complete:

```text
task+0x14 = 2
task+0x18 = response ByteBuffer pointer
task+0x30 = transaction id
```

Later result consumers expect the ByteBuffer body after the raw transaction id.
A minimal successful empty list result appears to be:

```text
u64le(transaction_id) || 08 00 00 00 00
```

This is not a server-originated account/profile push path. It only completes
tasks the client has already queued. The relevant outgoing tasks use Demonware
service `0x8a` and typed u8 task ids:

```text
0x00a26de4 -> service 0x8a task 1
0x00a270f0 -> service 0x8a task 2
0x00a27714 -> service 0x8a task 3
0x00a27ca4 -> service 0x8a task 9
```

The post-ready task source is `0x00bb9728 -> 0x00bb8e68`, which iterates eight
profile/account slots from global pointer `0x01a83e7c`, stride `0x898`. It only
queues tasks when:

```text
FUN_00a30790() == 2
slot+0x878 has no active task
current/target slot ids are not both -1
```

This explains the runtime symptom: the server sees no encrypted client 210 task
records after ready, so type-5 has no pending task to complete. The likely
blocker is now upstream slot/profile state, probably the same missing raw
account/profile producers:

```text
0x00828938 -> 0x00303ef8 sets account_record+0x8a0 = 6
0x00828974 -> 0x003052cc/0x003050dc stores profile handle at account_record+0x8e0
```

I added a generic server experiment hook:

```text
cmd/d1-server: -lobby-post-auth-records type:hex[,type:hex...]
```

It sends encrypted 210 records after type-4 ready. `go test ./...` passes.

Runtime experiment with `-lobby-post-auth-records 3:0801000000` sent an
encrypted type-3 record after ready:

```text
type=0x03 payload=0801000000
```

This did not change behavior. The client still closed the lobby roughly eight
seconds later, sent no `/m`, sent no encrypted task requests, and returned to
the title screen with transition probe:

```text
0x01a72b40 = 0x00330c70
0x01a72b44 = 0x00000004
0x01a72b48 = 0x00000000
```

Next useful dynamic probe is the eight-slot structure behind `*(0x01a83e7c)`,
especially the fields checked by `0x00bb8e68`: current id, target id, readiness,
and `slot+0x878`.

Static details for that gate:

```text
0x00bb9728:
  base = *(u32*)0x01a83e7c
  for i in 0..7: 0x00bb8e68(base + i*0x898)

0x00bb8e68 slot fields:
  +0x000 current id
  +0x004 next/result id
  +0x008 target id
  +0x874 active task id/status key
  +0x878 active bdRemoteTask pointer
  +0x880 retry/readiness timer object
```

The retry/readiness helper `0x0042f8dc(slot+0x880)` returns ready when its
counter is zero, or once the elapsed time exceeds the delay table initialized by
`0x0042f8a0`:

```text
0, 1, 2, 4, 8, 15, 30, 60, 60, 60, 60, 60
```

Live slot table after returning to title:

```text
*(0x01a83e7c) = 0x405a9c40
all 8 slots:
  current = 0xffffffff
  next/result = 0xffffffff
  target = 0xffffffff
  active task id = 0
  active task pointer = 0
  retry counter = 0
```

Longer polling across a clean login attempt with only the stage-8 gate plus
type-3 experiment showed:

```text
t+46.5s marker=0x0032dc28 stage=0x06 err=0 slots=all_idle
t+47.0s marker=0x0032c9d4 stage=0x08 err=0 slots=all_idle
t+48.0s marker=0x0032a50c stage=0x0c err=0 slots=all_idle
t+48.5s marker=0x0032d6e0 stage=0x12 err=0 slots=all_idle
t+55.6s marker=0x00327e44 stage=0x18 err=0xa0 slots=all_idle
t+58.7s marker=0x00330c70 stage=0x04 err=0 slots=all_idle
```

So in this cleaner patch profile, the slot/profile task system never becomes
active. The client fails earlier in the BAP stage-18 path with error `0xa0`.
To study the slot task requests dynamically, the next profile needs the
previous diagnostic BAP task cleanup/child-state advances, but without the later
stage-24/25/27/35 bypasses that poison handoff state.

## 2026-05-09 09:27 PDT - BAP Advance Profile Reaches Stage 20 Wait

Generated and booted `EBOOT.d1bapadvance.elf` with the cleaner auth/content
patches plus:

```text
--patch-stage8-error7-gate
--patch-bap-task-error-cleanup
--patch-bap-child-state5-advance
--patch-bap-child-state6-advance
--patch-transition-helper-probe
```

This profile progresses past the cleaner `0xa0` BAP failure and reaches manager
decimal stage `20`, then waits there:

```text
t+24.4s marker=0x0032c9d4 stage=0x08 err=0
t+25.4s marker=0x0032a50c stage=0x0c err=0
t+26.4s marker=0x0032d6e0 stage=0x12 err=0
t+33.0s marker=0x0032acd0 stage=0x13 err=0
t+33.5s marker=0x0032d110 stage=0x14 err=0
```

At 09:26, the transition-helper marker was still:

```text
0x01a72b40 = 0x0032d110
0x01a72b44 = 0x00000014
0x01a72b48 = 0x00000000
```

The screenshot was black, but RPCS3 and PINE were still responsive. The server
kept seeing only Demonware NAT keepalives and 4-byte lobby TCP keepalives from
the client:

```text
lobby packet len=4 hex=00000000
```

The live profile/account slot table remained completely idle:

```text
*(0x01a83e7c) = 0x405a9c40
for all 8 slots:
  +0x000 current id = 0xffffffff
  +0x004 next/result id = 0xffffffff
  +0x008 target id = 0xffffffff
  +0x874 active task id = 0
  +0x878 active task pointer = 0
```

This reproduces the known stage-20 wait without the later broad stage patches.
The next profile should add only `--patch-post-bap-ui-waits` to this baseline,
then remeasure before adding stage-22 or later patches.

## 2026-05-09 09:30 PDT - Stage 20 Wait Skip Reaches Stage 22

Generated `EBOOT.d1stage20advance.elf` by adding only
`--patch-post-bap-ui-waits` to the `EBOOT.d1bapadvance.elf` baseline.

The first unattended run returned to the title screen with:

```text
0x01a72b40 = 0x0032cc18
0x01a72b44 = 0x00000004
0x01a72b48 = 0x00000000
```

A second run from the title screen with a live monitor showed the intended
stage-20 behavior:

```text
t+005.4s cur=0x08 helper=0x0032c9d4 stage=0x08 err=0 slots=all_idle
t+006.7s cur=0x0c helper=0x0032a50c stage=0x0c err=0 slots=all_idle
t+007.4s cur=0x12 helper=0x0032d6e0 stage=0x12 err=0 slots=all_idle
t+014.3s cur=0x13 helper=0x0032acd0 stage=0x13 err=0 slots=all_idle
t+014.6s cur=0x14 helper=0x0032d110 stage=0x14 err=0 stage20+0x34=6
t+014.8s cur=0x16 helper=0x0032e660 stage=0x16 err=0 slots=all_idle
```

The client then remained in manager decimal stage `22` on a black screen:

```text
0x01a72b40 = 0x0032e660
0x01a72b44 = 0x00000016
0x01a72b48 = 0x00000000
```

The Go server saw `POST /SignOn`, `POST /auth/`, lobby auth, and type-4 ready,
but still no `/m` manifest request and no encrypted 210 client task records.
The only post-ready lobby traffic was 4-byte keepalives.

Next incremental profile: add only `--patch-stage22-readiness` to confirm the
known stage-23/24 handoff behavior under this narrower baseline.

## 2026-05-09 09:33 PDT - Stage 22 Readiness Skip Reaches Stage 24

Generated `EBOOT.d1stage22advance.elf` by adding only
`--patch-stage22-readiness` to the stage-20-wait-skip baseline.

Live monitor after pressing from the title:

```text
t+007.4s cur=0x06 helper=0x0032dc28 stage=0x06 err=0 slots=all_idle
t+007.6s cur=0x08 helper=0x0032c9d4 stage=0x08 err=0 slots=all_idle
t+008.6s cur=0x0c helper=0x0032a50c stage=0x0c err=0 slots=all_idle
t+009.4s cur=0x12 helper=0x0032d6e0 stage=0x12 err=0 slots=all_idle
t+016.4s cur=0x13 helper=0x0032acd0 stage=0x13 err=0 slots=all_idle
t+016.6s cur=0x14 helper=0x0032d110 stage=0x14 err=0 stage20+0x34=6
t+016.8s cur=0x16 helper=0x0032e660 stage=0x16 err=0 stage22+0x3c=3
t+017.0s cur=0x18 helper=0x0032f67c stage=0x18 err=0
```

At stage 24, the live object fields were:

```text
stage24 object = 0x018eb030
+0x48c = 0x00000002
+0x490 = 0xffffffff
+0x494 = 0x00000000
+0x498 = 0x00000019
slots = all_idle
```

No `/m` request or encrypted 210 task requests occurred. PINE stopped
responding about 45 seconds into the run while the screenshot remained black.
The lobby closed after keepalives.

This matches the previous "stage 24 UI/mask wait" blocker, but under a much
narrower patch profile. Because `stage24+0x498` was a sane target (`0x19`) at
entry, the next incremental profile should add `--patch-stage24-ui-wait` and
watch for later poison values before assuming the forced handoff is valid.

## 2026-05-09 09:36 PDT - Guarded Stage 24 Patch Reaches Stage 26

Generated `EBOOT.d1stage24advance.elf` by adding only
`--patch-stage24-ui-wait` to the stage-22-readiness baseline.

Live monitor after pressing from the title:

```text
t+019.5s cur=0x14 helper=0x0032d110 stage=0x14 err=0 stage20+0x34=2
t+019.7s cur=0x14 helper=0x0032d110 stage=0x14 err=0 stage20+0x34=7
t+019.9s cur=0x16 helper=0x0032e660 stage=0x16 err=0 stage22+0x3c=3
t+020.1s cur=0x1a helper=0x003360ac stage=0x1a err=0 slots=all_idle
```

The stage-24 patch did not produce the invalid manager stage `0xffffffff` seen
in older broad runs. It jumped through the normal stage-25 handoff to decimal
stage `26`. Stage 26 then stayed active until PINE timed out, while the screen
remained black.

Server traffic was still limited to:

```text
POST /SignOn
POST /auth/
Demonware lobby header/client_auth/auth_done/type-4-ready
4-byte lobby keepalives
```

No `/m` manifest request, no encrypted 210 task request, and no profile/account
slot activation occurred in this narrower stage-24 trial.

Prior full-diagnostic notes showed `--patch-stage26-profile-gate` alone did not
get past this wait. The next cleaner test should bypass stage 26 at stage 25
with `--patch-stage25-skip-stage26`, then observe stage 27 without adding the
later stage-27/28/29 patches yet.

## 2026-05-09 09:37 PDT - Stage 25 Skip Reaches Stage 27 Mask Wait

Generated `EBOOT.d1stage25skip.elf` by adding only
`--patch-stage25-skip-stage26` to the guarded stage-24 baseline.

Live monitor after pressing from the title:

```text
t+021.6s cur=0x14 helper=0x0032d110 stage=0x14 err=0 stage20+0x34=2
t+021.8s cur=0x14 helper=0x0032d110 stage=0x14 err=0 stage20+0x34=7
t+022.0s cur=0x16 helper=0x0032e660 stage=0x16 err=0 stage22+0x3c=3
t+022.2s cur=0x1b helper=0x003360ac stage=0x1b err=0 slots=all_idle
```

Stage 27 fields at entry:

```text
stage27 object = 0x018eb848
+0xc0/+0xc4 desired mask = 0x000000000000003f
+0xd0/+0xd4 current mask = 0x000000000000001a
+0xd8 transition parameter = 0x00000000
+0xdc local status = 0x00000001
slots = all_idle
```

This exactly matches the previous stage-27 mask blocker, but now under a
narrower profile that has not added the later stage-27/28/29/30/32/33/35
bypasses. The stage-27 transition parameter is sane (`0`), so the next
incremental profile can add `--patch-stage27-mask-wait`.

## 2026-05-09 09:42 PDT - Stage 27 Mask Patch Reaches Stage 28 Failure

Generated `EBOOT.d1stage27advance.elf` by adding only
`--patch-stage27-mask-wait` to the stage-25-skip baseline.

The stage-27 wait was bypassed and the client immediately hit the known stage-28
final-gate failure. The monitor sampled this final state:

```text
t+021.0s cur=0x13 helper=0x0032acd0 stage=0x13 err=0
t+021.2s cur=0x14 helper=0x0032d110 stage=0x14 err=0
t+021.4s cur=0x15 helper=0x0032e808 stage=0x15 err=0
t+021.6s cur=0x17 next=0x18 helper=0x0032f67c stage=0x18 err=0
t+021.8s cur=0x18 helper=0x00334b24 stage=0x18 err=0xffffffff
```

At that final stage-24 object:

```text
+0x490 = 0xffffffff
+0x494 = 0xffffffff
+0x498 = 0xffffffff
slots = all_idle
```

The server still saw no `/m` and no encrypted client task records, only SignOn,
bdAuth, lobby ready, NAT keepalives, and 4-byte lobby keepalives. Next
incremental profile: add `--patch-stage28-final-gate`.

## 2026-05-09 09:45 PDT - Stage 28 Final-Gate Patch Reaches Stage 29 Wait

Generated `EBOOT.d1stage28advance.elf` by adding only
`--patch-stage28-final-gate` to the stage-27-mask baseline.

The client advanced past stage 28 and reached decimal stage `29`:

```text
t+019.7s cur=0x15 helper=0x0032e808 stage=0x15 err=0
t+019.9s cur=0x18 next=0x19 helper=0x0033349c stage=0x1d err=0
t+020.1s cur=0x1d helper=0x00334b38 stage=0x1d err=0 stage29+0x30=7
t+026.1s cur=0x1d helper=0x00334b38 stage=0x1d err=0 stage29+0x30=2
```

Stage 29 then stayed in local state `2` until PINE timed out. Slots remained
idle, and the server still saw only SignOn, bdAuth, lobby ready, NAT keepalives,
and 4-byte lobby keepalives. No `/m` or encrypted 210 task request appeared.

Next incremental profile: add `--patch-stage29-async-wait`.

## 2026-05-09 09:48 PDT - Stage 29 Async-Wait Patch Still Stalls

Generated `EBOOT.d1stage29advance.elf` by adding
`--patch-stage29-async-wait` to the stage-28-final-gate baseline.

The run reached stage 29, but did not transition to stage 30:

```text
t+023.6s cur=0x1d helper=0x00334b38 stage=0x1d err=0 stage29+0x30=7
t+029.6s cur=0x1d helper=0x00334b38 stage=0x1d err=0 stage29+0x30=4
```

It then remained in stage 29 until PINE timed out. Slots were still idle and no
new server route or encrypted task request appeared. The next comparison should
use the mutually exclusive `--patch-stage29-force-stage30` instead of
`--patch-stage29-async-wait`.

## 2026-05-09 09:52 PDT - Stage 29 Force Reproduces Stage 30 Error Loop

Generated `EBOOT.d1stage29force.elf` by replacing
`--patch-stage29-async-wait` with `--patch-stage29-force-stage30`.

This reached decimal stage `30` and reproduced the known account/profile loop:

```text
t+019.3s cur=0x1d next=0x1e helper=0x00333188 stage=0x1e err=0
t+020.2s cur=0x1e next=0x18 helper=0x00336610 stage=0x18 err=0x36
```

After that the bootflow looped through stage 24/25/27/28/29/30 repeatedly. A
later sample:

```text
t+038.7s cur=0x1e next=0x18 helper=0x00336610 stage=0x18 err=0x36
slots=all_idle
```

This confirms the narrow profile reaches the same stage-30 local account/profile
miss as the older full-diagnostic run. The server still saw no `/m` and no
encrypted 210 client task requests. The next proof profile should add
`--patch-stage30-force-stage31-on-account-miss`.

## 2026-05-09 09:56 PDT - Stage 30 Proof Patch Reaches Stage 32 Error 9

Generated `EBOOT.d1stage30proof.elf` by adding
`--patch-stage30-force-stage31-on-account-miss` to the stage-29-force baseline.

The proof patch succeeded under the narrower profile:

```text
t+020.8s cur=0x1e next=0x1f helper=0x003365fc stage=0x1f err=0 stage30+0x30=3
t+020.1s cur=0x1f next=0x20 helper=0x00336210 stage=0x20 err=0
t+021.4s cur=0x20 next=0x18 helper=0x00333d2c stage=0x18 err=0x09
```

The run then looped through the same forced post-profile states and repeatedly
hit stage-32 cleanup with error `0x09`. Slots remained idle. Server traffic still
did not include `/m` or any encrypted 210 task request.

Next incremental proof profile: use the refined
`--patch-stage32-force-after-update` variant. Avoid the older broad
`--patch-stage32-force-stage33`, which previously skipped finalization too
aggressively.

## 2026-05-09 10:00 PDT - Stage 32 After-Update Patch Reaches Stage 33

Generated `EBOOT.d1stage32after.elf` by adding
`--patch-stage32-force-after-update` to the stage-30-proof baseline.

The refined stage-32 patch reached decimal stage `33`:

```text
t+022.8s cur=0x16 helper=0x0032e660 stage=0x16 err=0
t+023.0s cur=0x21 helper=0x00333da0 stage=0x21 err=0
```

Stage 33 object sample:

```text
stage33 object = 0x018ec470
+0x3c = 0x01725310
+0xc4 = 0x00000010
+0xdc = 0x00000010
+0xa20 = 0x4089999a
+0xa30 = 0xad1166cb
slots = all_idle
```

Stage 33 then stalled until PINE timed out. Server traffic still did not include
`/m` or encrypted 210 task requests. Next incremental proof profile:
`--patch-stage33-async-wait`.

## 2026-05-09 10:05 PDT - Stage 33 Async Patch Reaches Stage 35

Generated `EBOOT.d1stage33advance.elf` by adding
`--patch-stage33-async-wait` to the stage-32-after-update baseline.

The run reached decimal stage `34`, counted down, and then reached decimal stage
`35`:

```text
t+021.0s cur=0x16 helper=0x0032e660 stage=0x16 err=0
t+021.2s cur=0x22 helper=0x0032820c stage=0x22 err=0 stage34+0x30=0x93
...
t+026.0s cur=0x22 helper=0x0032820c stage=0x22 err=0 stage34+0x30=0x05
t+026.2s cur=0x23 helper=0x00329704 stage=0x23 err=0
```

Stage 35 object sample:

```text
stage35 object = 0x018ec600
+0x30 = 0x01000000
+0x38 = 0xffffffff
+0x3c = 0xffffffff
slots = all_idle
```

The run then stalled until PINE timed out. This matches the older stage-35
blocker: the bootflow is now waiting on missing selected character/profile or
activity-selection data, not on a client-originated Demonware task. The next
productive direction is to inspect the producer paths around `0x00813d04`,
`0x00828938`, `0x00828974`, and the stage-35 lookup at `0x00329918..0x00329964`
instead of adding the already-known stage-35 handoff bypasses.

## 2026-05-09 10:20 PDT - Stage 35 Producer Confirmation

A read-only static pass on the late-stage account/profile paths confirms the
stage-35 wait is not checking a broad "logged in" bit. The lookup at
`0x00329918..0x00329964` consumes selected character/investment state:

```text
FUN_003174c8(0) + 0x7f8 -> FUN_00eb1cc8() -> lhz +0
0x00329928 FUN_00287f18()
0x00329938 FUN_002885b0(out, investment_mgr, selected_halfword)
0x00329950 reads record+0x28
0x00329958 FUN_001f3a90(out, FUN_001f3a84(), &record+0x28)
0x0032995c..64 require the lookup result to be != -1
```

The account/profile producer handlers are the raw registered-message callbacks,
not encrypted bdLobby 210 type-2 outer pushes:

```text
raw msg 0x1d -> 0x00828938 -> 0x00303ef8(msg[0], msg[1], msg[2])
  writes account_record+0x8a0 = 6, marks the selected account active,
  then calls 0x0030ad38(selector1, selector2)

raw msg 0x1e -> 0x00828974 -> 0x003052cc(msg[0], msg[1], msg[2], msg+0x10)
  allocates/binds a live profile object via 0x003050dc,
  stores the handle at account_record+0x8e0, then clears account_record+0x8e4
```

The selected-wrapper propagation path
`0x00813d04 -> 0x0081357c -> 0x00317db8` appears to maintain the local selected
profile/character buffers after data has been received. It is probably not the
network ingress.

Current conclusion: the server needs to feed the BAP/raw simulation-message
transport that eventually reaches raw messages `0x1d` and `0x1e`, plus the
selected character/activity payload consumed by the stage-35 investment lookup.
HTTP SignOn, bdAuth, `/m`, encrypted 210 type-4 ready, and encrypted 210 type-2
outer pushes do not populate these structures.

## 2026-05-09 10:12 PDT - BAP Notes Consolidation

Local `date` reported `2026-05-09 10:12 PDT` after the context resume; this
entry is appended after the older `10:20` heading because the pre-resume notes
already contained that heading.

Created `notes/bap-protocol.md` to collect stable BAP protocol facts from this
chronological log. The intent is to give future sessions a shorter starting
point before they dive back into the full progress history.

Current open RE task remains unchanged: map how the BAP endpoint/envelope is
populated before `0x0041481c -> 0x00414664 -> 0x007c3080`, then finish the
16-byte container frame format so the Go server can implement the actual BAP
socket service instead of experimenting with Demonware 210 lobby pushes.

## 2026-05-09 10:16 PDT - BAP Envelope Correction

Corrected `notes/bap-protocol.md` after tracing the two known
`0x00414664` callers and the state switch below `0x007c5cf4`.

The important correction: `0x007c2e04` is a transition helper used by many BAP
states, not the whole state driver. `0x007c3080` copies the 0x40-byte envelope
and the observed wrappers leave `envelope+4 == 0`, which requests state `1`.
State `1` then performs the first confirmed socket setup in `0x007c5b64` and
transitions to state `2`.

The `0x00429be8` caller builds an envelope from an object with fields that look
like local network configuration:

```text
object+0x30 -> envelope+0x8
object+0x40 -> envelope+0xc
object+0x58 -> selected/saved BAP slot
```

Because `0x007c5b64` uses those envelope fields as `entry+0x11d8/+0x11dc`
during local socket setup, they are likely local bind address/port data rather
than the remote BAP endpoint. The remote endpoint is still unresolved.

Open next lead: inspect `0x007c63e4` plus the socket helpers around
`0x001147dc`/`0x00114820` and the queue helpers at `entry+0x50` to find where
remote peer address data enters the BAP transport.

## 2026-05-09 10:22 PDT - SignOn Provides BAP Endpoint

Corrected the endpoint interpretation after tracing `0x007c5b64` into the
socket wrapper:

```text
0x007c5b64 builds entry+0x11e0:
  +0x00 = IPv4 address
  +0x10 = port
  +0x12 = 4 / IPv4-family marker

0x001147dc -> 0x00115bb0 converts that structure into a sockaddr and goes
through the connect path.
```

The default endpoint comes from the SignOn success payload:

```text
0x0012156c returns signon_global+0x41e4
0x0012157c returns signon_global+0x41e8 unless DAT_0176c550 overrides the port
0x0012655c writes both from SignOn root.field2/success:
  success.field6 (+0x248) byte-swapped -> signon_global+0x41e4
  success.field7 (+0x24c) halfword     -> signon_global+0x41e8
```

This is likely why the mocked server was still leaning on patches through the
BAP stages: the current SignOn encoder does not emit fields 6 and 7, so the
normal BAP connect endpoint is unset. Next implementation step is to emit a
local BAP endpoint in SignOn, add a BAP listener, and observe the first real
client frame instead of continuing to force stage advancement.

## 2026-05-09 10:26 PDT - First Live BAP Frame

Implemented SignOn BAP endpoint emission and a minimal Go BAP TCP listener on
`127.0.0.1:10000`, then launched the patched `EBOOT.d1stage33advance.elf`.

The client connected to the advertised BAP port and sent the first real frame:

```text
01020000004a0019000000000a4067616d655f617574686f72697479...
```

Interpretation:

```text
outer:
  01 02
  u32be length = 0x4a

inner:
  u16be message id = 0x0019
  u32be context/sequence = 0
  payload = protobuf-like field 1 bytes, length 0x40
            body is the SignOn authority blob
```

RPCS3's network log also showed a direct connect to `127.0.0.1:10000`, proving
the SignOn endpoint fields are taking effect.

Next experiment added a parsed BAP frame loop and an initial `0x19 -> 0x1a`
response with status `200` and a padded 0x60-byte blob. This is based on the
`0x007c6d20..0x007c6df4` response path, which maps request class 1 to response
id `0x1a`, checks a decoded status halfword against `0xc8`, and then extracts
up to `0x60` bytes into `entry+0x1035`.

## 2026-05-09 10:32 PDT - Resume: BAP Login Response Still Blocking

After resuming, the Go server and RPCS3 were both still running from the prior
BAP experiment:

```text
d1-server: HTTP 127.0.0.1:80, HTTPS 127.0.0.1:443, lobby TCP 127.0.0.1:3074, BAP TCP 127.0.0.1:10000
RPCS3: EBOOT.d1stage33advance.elf
```

`rpcs3ctl.py status` showed PINE still available and the Destiny title running.
A fresh screenshot at `.d1/screenshots/rpcs3-20260509-103223.png` showed the
same black loading screen with a bottom-right spinner.

Server logs after the first BAP response showed only Demonware/NAT keepalives
and 4-byte lobby keepalives. No second BAP application frame arrived after the
experimental `0x1a` response. RPCS3 DNS/connect logs still only show:

```text
www6.signon.gravityshavings.net -> 127.0.0.1:443
panther-ps3-auth3.prod.demonware.net -> 127.0.0.1:443
panther-ps3-lobby.prod.demonware.net -> 127.0.0.1:3074
direct BAP connect -> 127.0.0.1:10000
```

Current interpretation: the BAP endpoint advertisement is working, and the
client accepts the TCP connection enough to keep the game alive, but the `0x1a`
login response payload is probably not decoded as a completed/successful
response. The next blocker is the exact parser/encoding for BAP response id
`0x1a`, especially the vtable decode path used from `0x007c6d20..0x007c6df4`.

## 2026-05-09 10:43 PDT - BAP `0x1a` Payload Shape Fixed

Static inspection of the tracked response handler found that response id `0x1a`
uses parser object `0x019067b4` (`0x0041501c(0x1a)`). The parser's vslot
`+0x04` returns `2`, which is the 2-byte parser-specific header size. The
status object selected by `0x0051aad8(2)` reports bitmask `0x18`, and its
vslot `+0x3c` reads a halfword from offset `+6`; the tracked handler requires
that status to be `0xc8`.

The important new finding is parser vslot `+0x0c` at `0x0041676c`. It extracts
the remaining payload only if:

```text
remaining_payload_len <= 0x60
u32be(payload[0:4]) == remaining_payload_len - 4
u32be(payload[0:4]) <= 0x5c
```

The prior mock sent:

```text
id 0x1a, context 0, status 200, then raw padded ASCII bytes
```

That means the extractor saw ASCII bytes as the 32-bit length prefix and should
have rejected the response. Updated `internal/bap/server.go` so the mock sends:

```text
id 0x1a
context 0
u16be status 200
u32be blob_len 0x5c
0x5c-byte padded session blob
```

Added `internal/bap/server_test.go` to lock this exact frame shape down before
the next emulator run.

## 2026-05-09 10:47 PDT - Corrected `0x1a` Accepted, Fails Semantic Check `0x25`

Reran the updated server and booted `EBOOT.d1stage33advance.elf`. The client
connected to BAP and the server sent:

```text
010200000068001a0000000000c80000005c64312d6c6f63616c2d6261702d73657373696f6e...
```

No second BAP application frame followed. The screen stayed at the black
loading spinner, with PINE still responsive and only NAT/lobby keepalives in
the server log.

The important live-memory correction: BAP entries are allocated at the heap
pointer stored in `*(0x019e6e3c)`, not directly at `0x019e6e3c`. In this run:

```text
*(0x019e6e3c) = 0x405ae120
entry0+0x10f0 = 8       ; transport state/error state
entry0+0x17dc = 0x25    ; error reason
entry0+0x1e50 = 0064312d
entry0+0x1e51 = 64312d6c
entry0+0x1e61 = 64312d6c
```

The `d1-l...` bytes at `+0x1e50/+0x1e51/+0x1e61` prove the corrected `0x1a`
frame was parsed and the session blob reached the downstream stage. The next
failure is semantic validation of that arbitrary session blob. Static state-3
handler `0x007c57c0` calls:

```text
0x007c6a4c -> entry+0x1035 copied blob
0x007c75c8
0x007c75f8
0x007c7660
```

If `0x007c7660` returns zero, the client sets `entry+0x17dc = 0x25` and moves
the BAP transport to state `8`. Next target: reverse `0x007c75c8/0x007c75f8/
0x007c7660` well enough to construct a valid 0x5c-byte session blob or patch
that validation only long enough to reach the next BAP request.

Immediate `0x007c7660` structure finding and correction:

```text
r4 = entry+0x1035 copied blob
r5 = *(entry+0x1035 + 0x5c)
u32 blob[0:4] + 4 must be <= r5
```

Because the copied blob begins with the parser's `0x0000005c` length prefix,
the last word at `blob+0x5c` must be at least `0x60`. The first accepted
response left that trailing word zero, so it can fail before deeper validation.
Next trial changes the generated 0x5c-byte session blob so its last four bytes
are `0x00000060`, while keeping the parser length prefix at `0x0000005c`.

Correction: the response handler itself stores the copied length at
`entry+0x1091`, which is `entry+0x1035 + 0x5c`. A maximum-size copied payload
therefore overlaps that length word with the final four bytes of the copied
blob. That is probably not the intended record shape.

`0x007c7660` treats the leading length as an encrypted-record length:

```text
record_len = u32be(blob+0)
cipher_len = record_len - 0x30
HMAC/signature offset = blob + 0x14 + cipher_len
```

The next trial uses `record_len = 0x50`, so the parser copies `0x54` bytes,
the client writes copied length `0x54` at `+0x1091` outside the copied record,
and `cipher_len = 0x20` is AES-block aligned. This still does not solve the
HMAC/encryption contents; it just makes the structure sane enough to test the
next validator behavior.

The `0x50` cleartext-shaped trial still ended at `entry+0x17dc = 0x25`, as
expected if the HMAC/decrypt path is strict.

Next implementation change: generate the record as crypto data matching the
validator structure:

```text
SignOn success field 2 -> "d1-local-token-b" -> AES-128-CBC key
SignOn success field 3 -> "d1-local-token-c" -> HMAC-SHA256 key
record+0x00 u32be 0x50
record+0x04 16-byte IV
record+0x14 0x20-byte AES-CBC ciphertext
record+0x34 0x20-byte HMAC-SHA256(record[0:0x34])
```

Plaintext is currently a local marker plus PKCS#7 padding. If this passes
`0x007c7660`, the next expected call is `0x007c7550(entry+0x17e0, blob+0x0c,
blob)` and then the BAP state should progress past error `0x25`.

Runtime result: the AES/HMAC-shaped record still ended at:

```text
entry+0x10f0 = 8
entry+0x17dc = 0x25
```

No second BAP frame arrived. The next diagnostic split is to patch only
`0x00b0d33c` (the HMAC/SHA256 compare helper used by `0x007c7660`) to return
success:

```text
0x00b0d33c: 38600001  li r3,1
0x00b0d340: 4e800020  blr
```

If that changes the failure, the record layout/AES side is probably close and
the HMAC algorithm/range/key is wrong. If it stays at `0x25`, the AES-CBC or
plaintext/padding assumptions are also wrong.

## 2026-05-09 11:00 PDT - Resume after PPU/SPU interpreter switch

RPCS3 is now configured by the user to use interpreters, so repeated EBOOT patch
trials should avoid the long LLVM/JIT rebuild delay. The current server is still
running and the current game process is `EBOOT.d1stage33advance.elf`.

Next concrete trial: add a file-level `tools/patch_eboot.py` flag for the
`0x00b0d33c` BAP HMAC/SHA256 verifier shortcut. The prior live PINE writes to
this code page failed with `PINE command failed`, so instruction experiments
should be packaged into EBOOT variants instead of assuming writable runtime
code memory.

## 2026-05-09 11:02 PDT - BAP HMAC verifier patch flag added

Added `--patch-bap-hmac-verify` to `tools/patch_eboot.py`. It patches:

```text
VA 0x00b0d33c:
  7c0802a6 48178a7d  ->  38600001 4e800020
  mflr r0; bl prologue/helper -> li r3,1; blr
```

`python3 -m py_compile tools/patch_eboot.py`, `python3 tools/patch_eboot.py
--help`, `python3 tools/patch_eboot.py --dry-run ... --patch-bap-hmac-verify`,
and `go test ./...` all passed. The dry run preserved the
`EBOOT.d1stage33advance.elf` diagnostic profile and added only the HMAC
verifier shortcut, producing the intended next output name
`EBOOT.d1baphmac.elf`.

Runtime result for `EBOOT.d1baphmac.elf`: the instructions at `0x00b0d33c`
were patched live (`38600001 4e800020`), but the BAP entry still ended at:

```text
entry+0x10f0 = 8
entry+0x17dc = 0x25
```

This proved the blocker was not only the HMAC/SHA256 verifier return.

## 2026-05-09 11:12 PDT - Found duplicate length bug in BAP 0x1a record

Added `--patch-bap-preserve-failed-record`, which patches `0x007c7778` from the
failed-record wipe call to `li r3,0`. The patch keeps the failure return but
lets `entry+0x1035` survive after error `0x25`.

With `EBOOT.d1bapkeepfail.elf`, the failed record dump showed the Go server was
building the `0x1a` payload incorrectly: `loginResponse()` wrote a parser length
word, then copied `sessionRecord()`, which itself already began with the same
length word. That shifted the IV/ciphertext/HMAC by four bytes and truncated the
last four bytes of the HMAC. The correct shape is:

```text
status(0x00c8)
record:
  u32be record_len = 0x50
  16-byte IV
  0x20-byte ciphertext
  0x20-byte HMAC
```

Fixed `internal/bap/server.go` so `loginResponse()` copies exactly one
`sessionRecord()` after the status. Added a test assertion that the IV starts at
`remaining[4:20]`, which would have caught the duplicate-length bug.
`go test ./...` passes after the fix.

Runtime result with corrected server and the non-HMAC-bypassed
`EBOOT.d1stage33advance.elf`: the client accepted the BAP `0x1a`
session/auth response and no longer ends at error `0x25`. The BAP entry reached:

```text
entry+0x10f0 = 8
entry+0x17dc = 0x0b
```

The server then saw a new client frame immediately after sending `0x1a`:

```text
010100000016c3486628987510353689c5b060be6285b504eb4e1518
```

The current BAP server only accepts outer prefix `01 02`, so it logged this as
unknown. The next blocker is the post-session `01 01` BAP container/message
format, not the first `0x1a` crypto record.

## 2026-05-09 11:29 PDT - Implemented encrypted BAP 0x79/0x7a handshake

Disassembly of the BAP container helpers showed `01 01` is the encrypted
container path:

```text
outer: 01 01 + u32be body_len
body:  16-byte AES-GCM tag + encrypted inner bytes
```

The session plaintext produced by the `0x1a` record is used by
`0x007c7550 -> 0x00b0cd30`:

```text
nonce base = plaintext[0x00:0x0c] = "d1-local-bap"
AES key    = plaintext[0x0c:0x1c]
client transmit nonce toggles the last byte of the base nonce
```

The observed encrypted frame decrypts as:

```text
007900000001
id      = 0x79
context = 1
payload = empty
```

`0x007c6b94` maps request class `3` to response id `0x7a`, and the `0x7a`
parser is status-only. Added Go AES-GCM support for BAP encrypted frames and
implemented a `0x79 -> encrypted 0x7a status 200` response. `go test ./...`
passes, including a regression test that decrypts the observed `01 01` frame.

## 2026-05-09 11:34 PDT - Added BAP 0x12e/0x12f response

Runtime with encrypted `0x79 -> 0x7a` support accepted the `0x7a` response and
then sent:

```text
id      = 0x12e
context = 2
payload = 0024 c0a8010d 1127 00ff00ff000000ff00ff0000
          7f000002 1127 0000000000000100000000000002
```

This matches the class-4-ish NAT/address payload generator at `0x007c689c`.
`0x007c6b94` maps class `4` to response id `0x12f`, and parser `0x12f` is
status-only (`0x00025e98` header kind, no payload extractor). Added encrypted
`0x12e -> 0x12f status 200` handling. `go test ./...` passes.

## 2026-05-09 11:40 PDT - Added BAP 0xfa/0xfb response

Runtime with `0x12e -> 0x12f` support accepted the `0x12f` response. Five
seconds later the client sent:

```text
id      = 0xfa
context = 3
payload = empty
```

This is the class-2 request generated by `0x007c668c`, and `0x007c6b94` maps
class `2` to response id `0xfb`. Parser `0xfb` is status-only, so the server now
answers encrypted `0xfb status 200` with the same context. `go test ./...`
passes.

Runtime with `0xfa -> 0xfb` support accepted the `0xfb` replies. The client now
stays connected and sends an encrypted `0xfa` keepalive/request every five
seconds with monotonically increasing contexts:

```text
00fa00000003
00fa00000004
...
```

Live state during this loop:

```text
BAP entry +0x10f0 = 7
BAP entry +0x17dc = 0
manager stage marker = 0x23
stage-35 object still has +0x38/+0x3c = -1
profile/task slots at *(0x01a83e7c) remain all idle
```

This confirms the BAP transport is healthy enough for encrypted request/reply
traffic. The remaining black-screen blocker is missing server-originated
account/profile/character data, not the tracked BAP request acknowledgements.

## 2026-05-09 11:50 PDT - Starting server-originated BAP push trials

Explorer follow-up agrees with the live symptom: the BAP socket remains healthy
and the client keeps sending encrypted `0xfa` requests, so the next blocker is
likely an unsolicited BAP application push rather than another tracked response.

The strongest candidate wrapper is encrypted BAP id `0x0011` carrying:

```text
0x00 u8     0x01
+0x01 u32be application push id
+0x05 u32be application payload length
+0x09 u32be sequence/context
+0x0d bytes application payload
```

The first diagnostic target is application push id `0x12d`, because its handler
reaches selected-character/activity helpers. I am adding a configurable Go
server push path so we can send this after the tracked BAP connection setup and
distinguish wrapper acceptance from payload parse/semantic failures.

## 2026-05-09 11:52 PDT - `0x12d` zero push after NAT response fails BAP state

Ran the server with:

```sh
-bap-push-mode 12d-zero -bap-push-trigger post-nat
```

The server completed the normal encrypted BAP setup, answered `0x12e -> 0x12f`,
then sent one encrypted `0x0011` wrapper carrying application id `0x12d`, app
sequence `1`, and a 128-byte zero payload.

After that push, the client stopped sending the normal encrypted `0xfa`
keepalives. Live PINE state:

```text
BAP entry +0x10f0 = 8
BAP entry +0x17dc = 0x12
BAP entry +0x1230 = 7
BAP entry +0x1384 = 0
manager stage marker = 0x23
profile slots remain idle
```

The screen remained on the black loading/spinner state. This means the post-NAT
`0x0011/0x12d` zero trial makes the BAP connection fail rather than advancing
account/profile state. Next trial should delay the same wrapper until the first
`0xfa` keepalive, because the application consumer might not be fully ready at
the `0x12f` point.

## 2026-05-09 11:55 PDT - Delayed `0x12d` zero push fails the same way

Ran the same `0x0011/0x12d` zero wrapper with:

```sh
-bap-push-mode 12d-zero -bap-push-trigger first-keepalive
```

The client accepted the normal `0xfa -> 0xfb` keepalive response first. The
server then sent the `0x0011/0x12d` push. After that, encrypted BAP keepalives
stopped and live state again became:

```text
BAP entry +0x10f0 = 8
BAP entry +0x17dc = 0x12
BAP entry +0x1230 = 7
BAP entry +0x1384 = 0
profile slots remain idle
```

This rules out the simplest "push was too early" explanation. The next RE pass
needs to verify the BAP id/parser used for server-originated application pushes
and the exact encoded wrapper shape before spending time on richer `0x12d`
payloads.

## 2026-05-09 12:03 PDT - Direct `0x12d` is a better shape but payload still fails

Parser-table inspection shows `0x12d` has its own BAP parser and handler entry,
while `0x11` has a fixed 16-byte parser and does not look like the right wrapper
for the investment/account push IDs.

Ran:

```sh
-bap-push-mode direct-12d-zero -bap-push-trigger first-keepalive
```

The server sent encrypted BAP id `0x12d` directly with context/sequence `1` and
a 128-byte zero payload after the first accepted `0xfa -> 0xfb`. The connection
still failed, but with a different state:

```text
BAP entry +0x10f0 = 8
BAP entry +0x17dc = 0x1f
BAP entry +0x1230 = 1
profile slots remain idle
```

This suggests direct BAP push ids are more plausible than `0x0011` wrapping,
but the `0x12d` zero payload is not valid enough. Next trials should send the
simpler account/profile pushes first: direct `0x1b` with a 0x100-byte profile
buffer, direct `9` with the minimal variant-1 account payload, and direct `0x7b`
with an empty list.

## 2026-05-09 12:06 PDT - Direct `0x1b` profile buffer is accepted

Ran:

```sh
-bap-push-mode direct-1b-profile -bap-push-trigger first-keepalive
```

The server sent encrypted BAP id `0x1b` directly with a 0x100-byte buffer whose
prefix is `d1-local-profile`. The client continued sending encrypted `0xfa`
keepalives afterward, and live state remained healthy:

```text
BAP entry +0x10f0 = 7
BAP entry +0x17dc = 0
profile slots still idle
```

This confirms direct BAP server pushes are the correct transport shape for at
least some push IDs. `0x1b` alone is not enough to advance stage 35, so the next
trial is direct `9` with the minimal variant-1 selected-account payload.

## 2026-05-09 12:09 PDT - Direct `9` minimal selected-account payload is accepted

Ran:

```sh
-bap-push-mode direct-9-min -bap-push-trigger first-keepalive
```

The payload was 13 bytes: variant byte `1`, followed by zero u64/u32 fields.
The client continued sending encrypted `0xfa` keepalives after the push:

```text
BAP entry +0x10f0 = 7
BAP entry +0x17dc = 0
profile slots still idle
```

This confirms direct `9` can be transported and parsed, though the zero account
fields do not create enough state by themselves. Next trial is direct `0x7b`
with an empty-list payload.

## 2026-05-09 12:12 PDT - Direct `0x7b` empty-list payload fails

Ran:

```sh
-bap-push-mode direct-7b-empty-list -bap-push-trigger first-keepalive
```

The server sent direct encrypted BAP id `0x7b` with a four-byte zero payload.
After that, the client stopped BAP keepalives and failed the BAP entry:

```text
BAP entry +0x10f0 = 8
BAP entry +0x17dc = 0x1f
```

This matches the direct `0x12d` zero failure class, so `0x7b` needs its real
bit/list encoding; a raw big-endian zero count is not accepted. The accepted
pushes so far are direct `0x1b` and direct `9`, so the next useful runtime trial
is sending those two together, preferably with nonzero selected-account ids.

## 2026-05-09 12:17 PDT - Direct `0x1b + 9` with nonzero ids fails

Ran:

```sh
-bap-push-mode direct-profile-account -bap-push-trigger first-keepalive
```

The server sent direct `0x1b` followed immediately by direct `9`, with the `9`
payload using variant `1`, u64 `1`, and u32 `1`. The client stopped BAP
keepalives and failed with:

```text
BAP entry +0x10f0 = 8
BAP entry +0x17dc = 0x1f
```

Because individual direct `0x1b` and zero-valued direct `9` were both accepted,
the next diagnostic is direct `9` with nonzero ids by itself. That will separate
"bad account id semantics" from "two pushes sent back-to-back too quickly".

## 2026-05-09 12:19 PDT - Direct `9` with nonzero ids is accepted

Ran:

```sh
-bap-push-mode direct-9-account -bap-push-trigger first-keepalive
```

The `9` payload used variant `1`, u64 `1`, and u32 `1`. The client continued
BAP keepalives afterward. This means the `direct-profile-account` failure was
not caused by nonzero ids; it was most likely because two encrypted push frames
were sent back-to-back. Added a `-bap-push-delay` flag so multi-push trials can
space frames apart.

## 2026-05-09 12:24 PDT - One-second multi-push delay still fails

Retried `direct-profile-account` with:

```sh
-bap-push-delay 1s
```

The client still failed with BAP state `8` / error `0x1f` after the second push.
Added `-bap-push-cadence per-trigger` so multi-push modes can send only one
server-originated push per client `0xfa` keepalive cycle instead of injecting a
second push while the receive/handler state is still settling.

## 2026-05-09 12:28 PDT - Per-keepalive `0x1b + 9` is accepted

Ran:

```sh
-bap-push-mode direct-profile-account -bap-push-trigger first-keepalive -bap-push-cadence per-trigger
```

The server sent direct `0x1b` on context `3`, then direct `9` on context `4`.
The client continued BAP keepalives afterward:

```text
BAP entry +0x10f0 = 7
BAP entry +0x17dc = 0
profile slots still idle
```

This confirms multi-push sequencing should be paced by client keepalives. The
accepted `0x1b + 9` pair still does not advance stage 35, so the next test is
whether `0x7b` remains invalid after those prerequisites.

## 2026-05-09 12:33 PDT - `0x7b` still fails after accepted prerequisites

Ran:

```sh
-bap-push-mode direct-bootstrap-min -bap-push-trigger first-keepalive -bap-push-cadence per-trigger
```

The server sent `0x1b` on one keepalive, `9` on the next, and `0x7b` on the
third. The client accepted the first two and then stopped BAP keepalives after
the `0x7b` push. It never reached the fourth `0x12d` push. This confirms the
current four-byte `0x7b` payload is malformed even after profile/account
prerequisites are present.

## 2026-05-09 12:34 PDT - Added parser-valid `0x7b` and `0x12d` trial payloads

Explorer resolved the parser constraints:

```text
0x7b requires record_count > 0 and then at least one structured record.
0x12d mode-4 payload is 0x74 bytes with u16 0x0024 at +0x18 and u16 4 at +0x6a.
```

Added new server modes:

```text
direct-7b-one-zero
direct-7b-one-account
direct-12d-mode4
direct-bootstrap-valid
```

`direct-bootstrap-valid` sends `0x1b`, `9`, the account-ish one-record `0x7b`,
and the mode-4 `0x12d` payload. It should be run with
`-bap-push-cadence per-trigger`.

## 2026-05-09 12:45 PDT - Parser-valid bootstrap pushes are accepted but still idle

Ran:

```sh
-bap-push-mode direct-bootstrap-valid -bap-push-trigger first-keepalive -bap-push-cadence per-trigger
```

The server paced one push per client `0xfa` keepalive and sent:

```text
0x1b profile buffer, payload len 256
9 selected account, payload len 13
0x7b one account-ish record, payload len 25
0x12d mode-4 activity/status, payload len 116
```

All four pushes were accepted. The client kept BAP alive through later
keepalives, and PINE showed:

```text
BAP +0x10f0 = 7
BAP +0x17dc = 0
stage helper = 0x00329704
stage marker = 0x23
profile slots still ffffffff/idle
```

This means the BAP envelope, push pacing, and parser-minimal payload shapes are
now valid enough not to trip the receive path. They still do not populate the
profile/character state needed to leave the black loading screen. The next
blocker is likely the raw profile/account binding messages registered around
`0x1d`/`0x1e`, or richer semantic contents for the already accepted investment
pushes.

## 2026-05-09 12:48 PDT - BAP accepted pushes changed only partial account state

Live memory after the accepted `direct-bootstrap-valid` run:

```text
DAT_018ea5fc account manager = 0x4074a930
account_mgr+0x640 begins with the profile buffer from the `0x1b` push
account_mgr+0x8a0 = 0xffffffff
account_mgr+0x8e0 = 0xffffffff

DAT_018ea68c profile/global = 0x405cabf0
FUN_003174c8(0) would still return null because the per-profile state at
0x405cac00+0x7eb8 is still 0
```

So `0x1b` is definitely reaching its handler and mutating the account manager,
but it is not enough to mark an account active or bind a live profile handle.
The raw registered-message producers remain missing:

```text
raw 0x1d -> account_mgr slot +0x8a0 = 6
raw 0x1e -> account_mgr slot +0x8e0 = live profile handle
```

## 2026-05-09 12:50 PDT - BAP push state table is now explicit

Runtime table `0x017601f8` contains 12 BAP push state objects. `0x0051c174(id)`
iterates this table and matches each object's slot-0 message id:

```text
0x7b  handler 0x0051ca08  list/investment records -> 0x0041b75c/0x0041b8c0
0x7c  handler 0x0051ca30  compact record -> 0x0041aba4
9     handler 0x0051c2e0  selected-account-ish -> 0x00305484
0x1b  handler 0x0051c554  profile buffer -> 0x00305510
0xa0  no-op success handler
0xa1  handler 0x0051c3b8  variable/blob path, gated on state 3
0x64  handler 0x0051c5a4  may send local update via 0x00414da4 when state is 3
6     no-op success handler
8     handler 0x0051c31c  state-gated helper path
0x12d handler 0x0051ca78  selected activity/character helpers
0x14  handler 0x0051cbe0
0x1c  handler 0x003d7e94 -> 0x00b6e608(parsed, 0, 0)
```

The next server-side experiments should try parser-valid forms of the remaining
non-noop handlers, paced one per keepalive, before spending time on unsupported
direct BAP ids. Direct BAP `0x1d` is not the raw registered message: parser
table `0x0175fba8` has a BAP parser for id `0x1d`, but the push state table
does not include it.

## 2026-05-09 12:52 PDT - Resuming BAP bootstrap experiment

RPCS3 was still running `EBOOT.d1stage33advance.elf` with Destiny loaded, and
no old `d1-server` process was listening on the test ports. The next run is the
new `direct-bootstrap-extended` mode, which sends the previously accepted
bootstrap pushes plus parser-valid candidates for `0x64`, `0x7c`, `0x7b`,
`0x12d`, and `0x14`, paced one per client `0xfa` keepalive. The goal of this
trial is to see whether any additional registered BAP handlers move account or
profile state past the black loading screen without crashing the BAP receive
path.

Result: `0x1b`, `0x09`, and `0x64` were sent and accepted under
`direct-bootstrap-extended`; the client kept sending `0xfa` keepalives after
each of them. The next push, `0x7c` with the compact account-shaped record,
changed behavior: no further BAP keepalives arrived, so the server never sent
the queued `0x7b`, `0x12d`, or `0x14` pushes. The screen stayed at the black
loading view with the lower-right spinner.

Live memory after the `0x7c` stall:

```text
BAP +0x10f0 = 7
BAP +0x17dc = 0
BAP +0x1384 = 2
BAP +0x137c = 0xfffffff3
stage helper = 0x00329704
stage marker = 0x23
stage err = 0

account_mgr+0x640 begins with the profile buffer
account_mgr+0x8a0 = 0xffffffff
account_mgr+0x8e0 = 0xffffffff
profile0 state = 0
profile slots remain idle/ffffffff
```

Interpretation: `0x64` did not obviously hurt the connection, but `0x7c` with
our guessed record contents is not safe enough to leave in the bootstrap
sequence. The next experiments should skip `0x7c` and test `0x14` after the
already accepted `0x1b`, `0x09`, `0x7b`, and `0x12d` sequence.

## 2026-05-09 12:58 PDT - `0x14` accepts but does not activate profile

Added server modes `direct-bootstrap-valid-14-zero` and
`direct-bootstrap-valid-14-minus1`; `go test ./...` passed after the change.
The `direct-bootstrap-valid-14-zero` run sent all five pushes successfully:

```text
0x1b profile buffer
0x09 selected account
0x7b one account-ish record
0x12d mode-4 activity/status
0x14 compact nine payload, value 0
```

Unlike the `0x7c` trial, the client continued normal BAP `0xfa` keepalives
after `0x14`. The visible state still stayed on the black loading screen, and
memory did not show account/profile activation:

```text
BAP +0x10f0 = 7
BAP +0x17dc = 0
BAP +0x1230 = 1
BAP +0x1384 = 0
BAP +0x137c = 0
account_mgr+0x8a0 = 0xffffffff
account_mgr+0x8e0 = 0xffffffff
profile0 state = 0
profile slots remain idle/ffffffff
```

So `0x14` is safe in this form, but it is not the missing login-completion
event. The strongest current hypothesis remains that the client expects a
separate raw account/profile binding message path, likely the callbacks around
raw ids `0x1d` and `0x1e`, not another BAP push-state-table entry.

## 2026-05-09 13:08 PDT - More BAP table context

Stopped the leftover RPCS3 process from the previous table-read session
(`EBOOT.d1stage33advance.elf`) to keep the workspace clean before further
trials.

Runtime parser table `0x0175fba8` maps several BAP ids to parser objects:

```text
id 0x06  parser=0x019067e0 vt=0x012b9448
id 0x08  parser=0x01906828 vt=0x012b96a0
id 0x09  parser=0x01906800 vt=0x012b9600
id 0x14  parser=0x01906820 vt=0x012b9650
id 0x1b  parser=0x01906804 vt=0x012b9628
id 0x1c  parser=0x01906808 vt=0x012b96f0
id 0x1d  parser=0x01906814 vt=0x012b9718
id 0x1e  parser=0x00000000 vt=0x00000000
id 0x64  parser=0x0190682c vt=0x012b95b0
id 0x7b  parser=0x01906798 vt=0x012b99c8
id 0x7c  parser=0x0190679c vt=0x012b99f0
id 0xa0  parser=0x01906824 vt=0x012b9678
id 0xa1  parser=0x019067e8 vt=0x012b93f8
id 0x12d parser=0x01906844 vt=0x012b98d0
```

Important distinction: this BAP parser id `0x1d` is not the same thing as the
raw registered-message callback that writes account manager slot `+0x8a0`.
The BAP `0x1d` parser object uses the shared parser/decrypt path at
`0x004168b4`, with parser-object field `+4 = 0x0129fbc0` and max/shape field
`+8 = 0x98`. BAP `0x1c` uses the same parser/decrypt path with field
`+4 = 0x0129fb00` and `+8 = 0x114`; its handler calls
`0x00b6e608(parsed, 0, 0)`, which looks like content/download or patch manager
state rather than account/profile auth.

The decoded BAP push path appears to be:

```text
network BAP push -> 0x0051bdf4 -> 0x00824d18(event type 0x12)
simulation apply -> 0x00824f60 -> 0x00417270 -> BAP state/parser handlers
```

The internal event stores two leading u32s, an `0x84`-byte decoded BAP metadata
block, then a payload length and payload bytes. This is useful for tracing, but
the server should continue sending upstream BAP frames rather than this internal
event shape.

Other candidate BAP ids inspected so far:

```text
0x08 / 0xa1 parser 0x004164c8:
  variant byte 1 or 2; blob-carrying parser.
  handlers are gated on 0x00414540() == 3, so they likely cannot activate the
  account/profile state while we are still stuck before state 3.

0xa0 parser 0x00416370:
  fixed 9-byte parser; state handler is no-op success.

0x06 parser 0x00415a68:
  fixed 0x0c1f-byte parser, first byte variant 1 or 3; state handler is no-op
  success.
```

Current direction: either find the raw `0x1d`/`0x1e` ingress path that drives
`0x00828938` and `0x00828974`, or use interpreter-mode PINE writes to simulate
the effects of those callbacks and identify the minimal account/profile state
needed to advance beyond the loading screen.

## 2026-05-09 13:30 PDT - Raw auth producer payload shapes

Static branch scans and r2 disassembly filled in the raw account/profile
producer side:

```text
0x008284c4 builds raw msg 0x1d and calls 0x00262bc4
  payload[0] = account record index
  payload[1] = private/profile selector
  payload[2] = current/profile selector

0x00828508 builds raw msg 0x1e and calls 0x00262bc4
  payload[0] = account record index
  payload[1] = private/profile selector
  payload[2] = current/profile selector
  payload[0x10:0x18] = 8-byte token from FUN_000bccf8()
```

Call sites:

```text
0x00303c24 -> 0x008284c4  // raw 0x1d producer after account state update
0x00308254 -> 0x00828508  // raw 0x1e producer after profile bind/update checks
```

The queue path is still internal:

```text
producer -> 0x00262bc4 -> 0x001e3450/0x001e3510 -> simulation queue
processor -> 0x001e3054 -> 0x00262a80 raw registered-message dispatcher
```

So a final server-correct solution still needs the real server-originated path
that causes these raw messages, but for diagnosis we can route existing BAP
handlers to the raw callbacks.

Added a diagnostic client patch flag:

```text
--patch-bap-raw-auth-trampolines
```

It replaces:

```text
0x0051cbe0 BAP 0x14 handler -> mr r4,r7; li r3,0; bl 0x00828938; li r3,1; blr
0x0051ca78 BAP 0x12d handler -> mr r4,r7; li r3,0; bl 0x00828974; li r3,1; blr
```

Added server mode:

```text
-bap-push-mode direct-raw-auth-trampoline
```

This sends:

```text
0x1b  existing profile-buffer payload
0x09  existing selected-account payload
0x14  raw 0x1d selector payload, currently 00 00 00 plus padding
0x12d raw 0x1e selector/token payload, currently selectors 00 00 00 and
      token "d1local0" at +0x10
```

`go test ./...` and `python3 -m py_compile tools/patch_eboot.py` both pass.
Generated `EBOOT.d1rawauth.elf` by applying only the new raw-auth trampoline
patches on top of `EBOOT.d1stage33advance.elf`.

Runtime result with `direct-raw-auth-trampoline`:

```text
0x1b profile-buffer push accepted
0x09 selected-account push accepted
0x14 raw-0x1d trampoline push sent
no further BAP keepalives; queued 0x12d raw-0x1e push was not sent
screen stayed on black loading/spinner
```

Memory after the stop:

```text
BAP +0x10f0 = 7
BAP +0x17dc = 0
BAP +0x1230 = 1
BAP +0x1384 = 0
BAP +0x137c = 0
stage helper = 0x00329704
stage marker = 0x23
stage err = 0

account_mgr+0x640 begins with the profile buffer
account_mgr+0x8a0 = 0xffffffff
account_mgr+0x8e0 = 0xffffffff
profile0 state = 0
profile slots remain idle/ffffffff
```

Follow-up static check on `0x00303ef8` explains why this did not set
`+0x8a0`: the function only writes `account_record+0x8a0 = 6` when
`FUN_0066c2d4()` returns nonzero. At the current stage that predicate appears
false, so the raw `0x1d` callback can run without activating the account
record. The next narrow diagnostic patch should either remove the branch at
`0x00303f40` (`beq 0x00303f50`) or find the state that makes
`FUN_0066c2d4()` true before raw auth messages are applied.

## 2026-05-09 13:32 PDT - Raw 0x1d guard bypass trial

Added another diagnostic client patch flag:

```text
--patch-raw-1d-state-guard
```

It replaces the conditional branch at `0x00303f40` with a NOP:

```text
0x00303f40  41820010 -> 60000000
```

This lets `0x00303ef8` store `account_record+0x8a0 = 6` even when
`FUN_0066c2d4()` is false. Generated `EBOOT.d1rawauth2.elf` from
`EBOOT.d1stage33advance.elf` with both:

```text
--patch-bap-raw-auth-trampolines
--patch-raw-1d-state-guard
```

Runtime trial used:

```text
-bap-push-mode direct-raw-auth-trampoline
-bap-push-trigger first-keepalive
-bap-push-cadence burst
```

The burst cadence worked: on the first keepalive the server sent all four
diagnostic BAP pushes in the same tick:

```text
0x1b profile-buffer
0x09 selected-account
0x14 raw-0x1d trampoline
0x12d raw-0x1e trampoline
```

Observed memory after the push burst:

```text
BAP +0x10f0 = 8
BAP +0x17dc = 0x1f
stage helper = 0x0032820c
stage marker = 0x22
stage err = 0

account_mgr+0x640 begins with profile buffer bytes
account_mgr+0x8a0 = 6
account_mgr+0x8e0 = 0xffffffff
profile0 state = 0
all profile slots still ffffffff/idle
```

Screen stayed black after the push burst. This confirms the raw `0x1d` callback
side is now being reached/effective, but raw `0x1e` did not bind a live profile
handle. Next blocker is therefore inside the `0x00828974 -> 0x003052cc ->
0x003050dc` profile-bind path, or the `msg+0x10` payload passed into it.

Subagent static passes also converge on these points:

```text
Demonware 210 type 5 is a pending-task reply drain, not account/profile push.
HTTP manifest/config is not the producer for raw 0x1d/0x1e.
BAP/raw simulation messages are still the likely source for account/profile
state, followed by selected character/investment data.
```

## 2026-05-09 13:40 PDT - Raw 0x1e carrier corrected, still no profile handle

Static disassembly of `0x003050dc` shows the profile bind path:

```text
0x003050dc:
  if FUN_0066c2d4() == 0:
    FUN_001c6d00(&local_a0)    // allocate private/profile handle
    if local_a0 != -1:
      profile_obj = FUN_001c4994(local_a0)

  if profile_obj == 0: return/clear +0x8e4 only

  FUN_001c6d64(&local_9c)      // allocate current/activity handle
  if local_9c[0] == -1: release local_a0 and return

  ... initialize profile/current structures ...
  FUN_00257688(profile_obj, private_selector, current_selector,
               PRIVATE[private_selector], CURRENT[current_selector],
               record+0x970, msg+0x10, current_obj)
  account_record+0x8e0 = local_a0
```

Important implication: the `msg+0x10` bytes passed by raw `0x1e` are not the
source of the private handle itself. They are passed later into
`FUN_00257688`; the first blocker is whether `FUN_001c6d00` returns a valid
handle and `FUN_001c4994(handle)` returns a nonzero object.

Runtime allocator descriptors after the failed raw-auth trampoline run looked
non-empty:

```text
private descriptor 0x018addf0:
  +0=43c757b8 +8=43c61c00 +c=0x6938 +18=0x00030003 +1c=0x00030000
current descriptor 0x018ade70:
  +0=70227890 +8=70225600 +c=0x0b80 +18=0x00030003 +1c=0x00030000
third descriptor 0x018adef0:
  +0=702389b0 +8=70227900 +c=0x5ae0 +18=0x00030003 +1c=0x00030000
```

This suggests the handle pools exist and have capacity; raw `0x1e` still not
setting `+0x8e0` is more likely caused by our trampoline/register path or by
the exact BAP handler parse output pointer than by an empty handle pool.

Also corrected the server's `raw1ETrampolinePayload` to start from the known
parser-valid mode-4 `0x12d` payload shape:

```text
len 0x74
+0x18 u16 0x0024
+0x6a u16 0x0004
+0x00..0x02 selector bytes
+0x10..0x17 token "d1local0"
```

`go test ./...` passed. Retesting `EBOOT.d1rawauth2.elf` with this corrected
carrier still gave the same state:

```text
BAP +0x10f0 = 8
BAP +0x17dc = 0x1f
stage helper = 0x0032820c
stage marker = 0x22
stage err = 0

account_mgr+0x8a0 = 6
account_mgr+0x8e0 = 0xffffffff
profile0 state = 0
all profile slots idle
```

The next narrow diagnostic is to change the `0x12d` trampoline so it bypasses
the raw `0x1e` wrapper and calls `0x003052cc` directly with known arguments
instead of relying on `0x00828974` and the BAP handler's parsed-payload pointer:

```text
r3 = 0  // account index
r4 = 0  // private selector
r5 = 0  // current selector
r6 = r7 + 0x10  // token/data pointer from parsed payload
bl 0x003052cc
li r3,1
blr
```

If that still leaves `+0x8e0 = -1`, patching/logging the internal branch points
inside `0x003050dc` is the next step: `0x00305128`, `0x0030513c`,
`0x0030515c`, `0x00305190`, and `0x00305298`.

## 2026-05-09 13:44 PDT - Direct `0x003052cc` trampoline also fails to bind

Added a diagnostic patch flag:

```text
--patch-bap-raw-auth-direct-1e
```

When combined with `--patch-bap-raw-auth-trampolines`, it leaves the BAP `0x14`
raw-`0x1d` trampoline in place but replaces the BAP `0x12d` trampoline with a
direct call to `0x003052cc`:

```text
0x0051ca78  addi r6,r7,0x10
0x0051ca7c  li r3,0
0x0051ca80  li r4,0
0x0051ca84  li r5,0
0x0051ca88  bl 0x003052cc
0x0051ca8c  li r3,1
0x0051ca90  blr
```

Generated and verified:

```text
EBOOT.d1rawauth3.elf
```

using:

```text
--patch-bap-raw-auth-trampolines
--patch-bap-raw-auth-direct-1e
--patch-raw-1d-state-guard
```

Runtime result with the same server mode (`direct-raw-auth-trampoline`, burst):

```text
0x1b, 0x09, 0x14, 0x12d all sent in the first keepalive tick
BAP +0x10f0 = 8
BAP +0x17dc = 0x1f
stage helper = 0x0032820c
stage marker = 0x22
stage err = 0

account_mgr+0x8a0 = 6
account_mgr+0x8e0 = 0xffffffff
profile0 state = 0
all profile slots idle
```

This rules out the raw `0x1e` wrapper (`0x00828974`) as the only problem.
Either the direct trampoline still receives an unexpected parsed-pointer shape
from the BAP `0x12d` handler, or `0x003050dc` exits through one of its internal
failure branches before `0x00305298`.

Next concrete diagnostic should instrument `0x003050dc` itself. Good marker
points:

```text
0x00305128  after FUN_0066c2d4() check
0x0030513c  private handle == -1 branch
0x0030515c  profile object == 0 branch
0x00305190  current handle == -1 branch
0x00305298  successful account_record+0x8e0 store
```

A useful patch would write a small stage marker to unused diagnostic memory
around `0x01a72b60` at each branch/store, then continue original control flow.

## 2026-05-09 20:20 PDT - Profile binding is stable, but stage 35 still stalls

The raw auth/profile-bind path is now stable with the relocated preserved-`0x14`
patch instead of clobbering the real `0x12d` handler. The current good trial
used:

```text
EBOOT.d1rawauth10.elf
server mode: direct-bootstrap-valid-14-zero
trigger: first keepalive
cadence: per-trigger
```

The server sent direct BAP pushes in this order:

```text
0x1b, 0x09, 0x7b, 0x12d, 0x14
```

Runtime state after the pushes:

```text
BAP +0x10f0 = 7
BAP +0x17dc = 0
BAP +0x1230 = 1
BAP +0x1384 = 0
account_mgr+0x8e0 = 0x00fd0000
profile0+0x63b0 = 0x012c39a0
profile0+0x6ba8 = 0x012c3ae0
```

So the BAP connection stayed alive and the account manager now has a valid live
profile handle. This is a real improvement over the old `0x12d`/`0x14`
trampoline trials that produced BAP error `0x1f` and left
`account_mgr+0x8e0 = -1`.

The game still does not reach character selection. Screenshot:

```text
.d1/screenshots/rpcs3-20260509-202004.png
```

shows the black loading screen with the small bottom-right spinner. Runtime
stage state:

```text
manager = 0x4074b6a0
cur = 0x23
next = 0x23
param = 0xffffffff
s35_obj = 0x018ec600
s35+0x30 = 0x01000000
s35+0x31 = 0
s35+0x32 = 0
s35+0x34 = 0
s35+0x38 = 0xffffffff
s35+0x3c = 0xffffffff
s35+0x40 = 0
s35+0x44 = 0
s35+0x48 = 0
s35+0x4c = 0x01725360
s35+0x58/0x60/0x68 = 0
s35+0x70 = 0x012b8090
s35+0x7c = 0x003fffff
s35+0x80 = 0x01000000
all 8 profile/character slot entries remain idle
```

The latest EBOOT includes these stage-side bypasses:

```text
--patch-profile-wrapper-ready
--patch-stage35-early-profile-gate
--patch-stage35-force-activity26
```

Verified live code bytes:

```text
0x00317544 = 0x4800002c
0x00329028 = 0x60000000
0x00329160 = 0x48000050
0x0051cbe0 = 0x48a10624
0x00f2d204 = 0x7c0802a6
```

Those bypasses did not move the stage manager past `0x23`. The next useful
step is instrumentation, not more blind branch forcing. Instrument the active
stage-35 tick (`0x00328f64` path) to record which branch/call blocks run and the
return values around:

```text
0x00329020 / 0x00329028  FUN_003170e8 profile gate
0x00329158 / 0x00329160  FUN_003055a8 activity gate
0x00329164 / 0x0032916c  FUN_00305608 gate
0x00329170..0x00329184  FUN_003174c8 + FUN_00eb1cc8 selected data path
0x003291b0              FUN_00320358(0, 0x1a, 5)
0x00329200..0x00329210  transition to stage 0x18
```

The likely remaining gap is semantic payload content in `0x7b`/`0x12d`
(selected character, activity, or investment/profile records). The current
payloads are parser-valid shells, but the client state that stage 35 consumes
is still empty.

## 2026-05-09 20:37 PDT - Stage-35 marker proof narrows missing profile/activity state

Added a diagnostic patch flag:

```text
--patch-stage35-flow-markers
```

It patches the active stage-35 tick and a cave at `0x00f2d240`, writing marker
words at `0x01a72b80`:

```text
+0x00 last marker
+0x04 FUN_003170e8(0) return
+0x08 FUN_003055a8 return
+0x0c FUN_00305608 return
+0x10 FUN_003174c8(0) wrapper pointer
+0x14 FUN_00eb1cc8(profile_wrapper+0x7f8) return
+0x18 activity setter block reached
+0x1c stage-24 handoff block reached
```

Generated:

```text
EBOOT.d1stage35probe.elf
source: EBOOT.d1rawauth8.elf
flags: --patch-profile-wrapper-ready --patch-stage35-flow-markers
```

Runtime with the usual server mode (`direct-bootstrap-valid-14-zero`) reached
the same black loading spinner. Marker results:

```text
last marker = 0x3506
FUN_003170e8(0) = 0
FUN_003055a8 = 0
FUN_00305608 = 0
FUN_003174c8(0) = 0x405d0fb0
FUN_00eb1cc8(0x405d17a8) = 0
activity setter block reached = 0x3506
stage-24 handoff marker not reached
```

Static check of `FUN_00eb1cc8` showed why the selected-data pointer is zero:

```text
FUN_00eb1cc8(arg):
    if FUN_0080f2f8(arg) != 0:
        return arg + 0xd8
    return 0

FUN_0080f2f8(arg):
    return *(u8 *)(arg + 0xd0) & 1
```

Here `arg = profile_wrapper + 0x7f8 = 0x405d17a8`, so the selected-data valid
flag is at `0x405d1878`; it was `0`. A live PINE write setting
`0x405d1878 = 1` made the marker record `FUN_00eb1cc8(...) = 0x405d1880`, but
stage 35 still did not hand off because the activity setter itself had another
profile-ready dependency.

Added another diagnostic patch flag:

```text
--patch-activity-setter-profile-gate
0x00320380 4182001c -> 60000000
```

This lets `FUN_00320358(slot,state,param)` attempt its wrapper write even when
`FUN_003170e8(slot)` returns false. Generated:

```text
EBOOT.d1stage35setter.elf
source: EBOOT.d1rawauth10.elf
flags:
  --patch-profile-wrapper-ready
  --patch-activity-setter-profile-gate
  --patch-stage35-early-profile-gate
  --patch-stage35-force-activity26
```

That patch alone still did not make the setter write. Static inspection of
`FUN_008129f0`, `FUN_00812af4`, and `FUN_00812b38` showed the wrapper activity
state layout:

```text
wrapper+0xd0 bit 0  valid flag checked by FUN_0080f2f8(wrapper)
wrapper+0xd4        current activity/state returned by FUN_00812af4
wrapper+0xd8        current activity param returned by FUN_00812b38
wrapper+0xdc        valid/count byte; readers require it to be > 0
wrapper+0xe0/e4/e8  alternate pending activity triplet
```

The setter first calls `FUN_0080f304(wrapper)`, which requires
`*(wrapper+0xc)+0x7eb8` (the owning profile state) to be `6..9`. In this run:

```text
profile = 0x405cac00
profile+0x7eb8 = 0
wrapper = profile+0x63b0 = 0x405d0fb0
wrapper+0xd0 = 0
wrapper+0xd4/d8/dc = 0/0/0
```

Live PINE proof:

```text
write8  0x405d1080 0x01        # wrapper+0xd0 valid flag
write32 0x405d2ab8 0x00000006  # profile+0x7eb8 ready state
```

After those writes, the patched setter ran:

```text
profile+0x7eb8 = 6
wrapper+0xd0 = 1
wrapper+0xd4 = 0x1a
wrapper+0xd8 = 5
wrapper+0xdc = 1
transition helper = 0x00329214 / stage 0x18 / param 5
```

So the stage-35 blocker is now understood more concretely: the server/client
payload sequence must populate the profile ready state and wrapper validity so
the selected activity/character wrapper looks ready. The current `0x7b`/`0x12d`
payload shells bind the account handle but leave:

```text
profile+0x7eb8 = 0
wrapper+0xd0 = 0
selected-data-subobject+0xd0 = 0
```

The live proof advanced to stage 24 with param `5`, but the screen remained
black. Stage 24 fields at that point:

```text
stage24 = 0x018eb030
+0x48c = 1
+0x490 = 0xffffffff
+0x494 = 5
+0x498 = 0xffffffff
+0x49c = 0xffffffff
```

Next concrete work:

1. Identify which BAP record normally writes `profile+0x7eb8`, `wrapper+0xd0`,
   and `selected-data-subobject+0xd0`.
2. Replace the live proof writes with either a targeted diagnostic patch in the
   raw-auth/profile-bind cave or, preferably, a better `0x7b`/`0x12d` server
   payload.
3. Once stage 24 receives a sane `+0x498` target again, retry the guarded
   `--patch-stage24-ui-wait` path to see whether it proceeds toward the
   character list.

## 2026-05-09 20:48 PDT - Ready-helper proof reaches stage 27, not character select

Added a broad diagnostic patch flag:

```text
--patch-profile-ready-helpers
```

It stubs these helpers to `li r3,1; blr`:

```text
0x003170e8  FUN_003170e8(slot profile ready)
0x0080f2f8  wrapper valid-flag check
0x0080f304  wrapper owner profile-state ready check
0x0080f470  alternate wrapper ready check
```

Generated:

```text
EBOOT.d1readyproof.elf
source: EBOOT.d1rawauth10.elf
flags:
  --patch-profile-wrapper-ready
  --patch-profile-ready-helpers
  --patch-activity-setter-profile-gate
  --patch-stage35-early-profile-gate
  --patch-stage35-force-activity26
  --patch-stage24-ui-wait
```

Runtime result:

```text
SignOn, bdAuth, lobby auth, BAP handshake all succeeded
BAP direct pushes sent: 0x1b, 0x09, 0x7b, 0x12d, 0x14
screen: black
manager current stage = 0x1b (decimal 27)
manager requested stage = 0x1b
manager param = 0
transition helper marker = 0x003360ac / stage 0x1b / param 0
stage27 object = 0x018eb848
```

Live code bytes confirmed the downstream proof patches were present:

```text
0x00333410 = 0x60000000  (--patch-stage27-mask-wait)
0x00333420 = 0x48000010  (--patch-stage27-mask-wait)
0x00334b14 = 0x4800001c  (--patch-stage28-final-gate)
0x00332f40 = 0x4800023c  (--patch-stage29-force-stage30)
0x00336328 = 0x38600003  (--patch-stage30-force-stage31-on-account-miss)
0x00333d14 = 0x48000064  (--patch-stage32-force-after-update)
```

Stage 27 remained parked:

```text
stage27+0x30 = 0
stage27+0xd8 = 0
selected stage27/vtable-adjacent fields sampled:
  +0xd8 = 0
  +0xdc = 2
  +0xe0 = 0x012b8918
```

This proves that satisfying the profile/wrapper readiness predicates and the
stage-35 activity setter is enough to leave stage 35 and pass the guarded
stage-24 handoff, but still not enough to render character select. The next
blocker is again in the stage-27 path, under a much more synthetic profile-ready
environment. Next RE step should map the active stage-27 tick that owns object
`0x018eb848` and explain why the existing `0x00333410/0x00333420` patch pair
does not advance this particular state-27 instance.

## 2026-05-09 21:16 PDT - Stage 27 and Stage 34 bypasses expose a stage 24/35 loop

Added a narrow stage-27 diagnostic patch:

```text
--patch-stage27-ready-handoff
0x00333450 40820010 -> 48000010
```

This targets the post-mask `FUN_00318ed8(1,7)` gate in the active stage-27 tick.
The old ready-helper proof was parked with `stage27+0xdc = 2`; forcing this
branch made the manager reach decimal stage `34`:

```text
EBOOT.d1readyproof2.elf
manager current = 0x22
manager requested = 0x22
manager param = 0
transition marker = 0x0032820c / stage 0x22 / param 0
screen = black
```

Stage 34 did not hand off reliably under the interpreter. Its tick at
`0x00329660` seeds/decrements `stage34+0x30`, and the live counter cycled instead
of reaching the existing `FUN_00320ba8(0x23)` call. A live code write failed
because executable memory is read-only through PINE, so I added:

```text
--patch-stage34-timer-handoff
0x003296b8 41810014 -> 48000044
```

Generated:

```text
EBOOT.d1readyproof3.elf
source: EBOOT.d1readyproof2.elf
```

That patch reached stage 35 immediately, but the existing stage-35 diagnostic
patch `--patch-stage35-force-activity26` drove the active tick through
`FUN_00320358(0, 0x1a, 5)`. Runtime then looped:

```text
stage35 -> stage24(param 5) -> stage25 -> stage27 -> stage28 -> stage29
       -> stage30 -> stage31 -> stage32 -> stage33 -> stage34 -> stage35
```

The screenshot stayed black with the lower-right loading mark:

```text
.d1/screenshots/rpcs3-20260509-210640.png
```

I then added a retargeting diagnostic:

```text
--patch-stage35-force-activity26-state-only
0x00329160 48000050 -> 48000064
```

Generated:

```text
EBOOT.d1readyproof4.elf
source: EBOOT.d1readyproof3.elf
```

This routes the already-forced stage-35 branch to the nearby state-only
`FUN_003203a8(0, 0x1a)` block instead of the param-5 setter. The loop changed to
stage-24 param `0`, but it still did not reach character select:

```text
stage35 marker = 0x00329214 / stage 0x18 / param 0
screen = black
.d1/screenshots/rpcs3-20260509-211315.png
```

A live data proof then set the two known profile objects into a ready-looking
state:

```text
slot0 profile = 0x405cac00
slot1 profile = 0x405dc538

write32 slot0+0x7eb8 = 6
write8  slot0 wrapper+0xd0 = 1
write8  slot0 selected+0xd0 = 1
write32 slot1+0x7eb8 = 6
write8  slot1 wrapper+0xd0 = 1
write8  slot1 selected+0xd0 = 1
```

That collapsed the loop into a stage-24 wait:

```text
manager current = 0x18
manager requested = 0x18
manager param = 0
stage24+0x488 byte = 0x06
stage24+0x48c = 1
stage24+0x498 = -1
stage24+0x49c = -1
stage24+0x470 = stage24+0x480 = 0
screen = black with no spinner
.d1/screenshots/rpcs3-20260509-211509.png
```

Trying to live-poke `stage24+0x488 = 0`, `stage24+0x498 = 0x19`, and
`stage24+0x49c = 0` was immediately overwritten back to `0x06/-1/-1`. So the
current blocker is not a stale field; the stage-24/stage-35 handoff is still
semantically invalid. The most likely missing server-side data remains real
slot/profile/character population, not just readiness bits.

## 2026-05-09 21:33 PDT - Stage-24 param-0 wait flags bypass proves the next blocker is semantic data

Added a narrow stage-24 constructor-table diagnostic patch:

```text
--patch-stage24-param0-clear-wait-flags
0x011eb540 003300d8 -> 003300f0
```

This retargets the stage-24 param-0 constructor table entry from the block that
sets `stage24+0x488 |= 4|2` to the next block, so the normal stage-24 tick can
compute its own transition target instead of being held in the wait-flag drain.

Generated:

```text
EBOOT.d1readyproof5.elf
source: EBOOT.d1readyproof4.elf
```

Runtime with the usual server mode (`direct-bootstrap-valid-14-zero`,
`per-trigger`) reached a stable loop, not character select:

```text
stage24 param 0:
  stage24+0x488 = 0
  stage24+0x498 = 0x19
  transition marker = 0x00330c70 / stage 0x19 / param 0

loop:
  stage24 -> stage25 -> stage27 -> stage28 -> stage29 -> stage30
       -> stage31 -> stage32 -> stage33 -> stage34 -> stage35 -> stage24
```

The screenshot stayed black:

```text
.d1/screenshots/rpcs3-20260509-212735.png
```

Profile/account state after all five per-trigger BAP pushes:

```text
account_mgr+0x8a0 = 0
account_mgr+0x8e0 = 0xffffffff
slot0 profile+0x7eb8 = 0
slot0 wrapper valid/state/param = 1 / 0x1a / 0
slot0 selected-data valid = 0
slot1 profile+0x7eb8 = 0
slot1 wrapper valid/state/param = 1 / 0x23 / 0
slot1 selected-data valid = 0
```

Rerunning the same EBOOT with `-bap-push-cadence burst` sent all five pushes on
the first keepalive. I initially sampled the wrong structure here:
`DAT_018ea68c` is the profile/global table, while the account manager used by
the raw profile-bind path is published at `DAT_018ea5fc`.

Added profile-bind markers:

```text
--patch-profile-bind-markers
0x00305128, 0x0030513c, 0x0030515c, 0x00305190, 0x00305298
marker base: 0x01a72ba0
```

Generated:

```text
EBOOT.d1bindprobe2.elf
source: EBOOT.d1readyproof5.elf
```

Runtime with burst pushes showed `FUN_003050dc` succeeds:

```text
DAT_018ea5fc account_mgr = 0x4074a930
DAT_018ea68c profile_global = 0x405cabf0

marker = 5
private handle = 0x00fd0000
profile object = 0x43c61c00
current handle = 0x00fce000
success store value = 0x00fd0000
success store record pointer = 0x4074a930

account_mgr+0x8e0 = 0x00fd0000
account_mgr+0x8e4 = 0
```

So the preserved BAP `0x14` path is still producing the live profile handle in
the current proof build. The earlier `0xffffffff` reading was from
`profile_global+0x8e0`, not the account manager.

The still-missing state after the successful profile bind:

```text
profile0+0x7eb8 = 0
profile0 wrapper valid/state/param = 1 / 0x1a / 0
profile0 selected-data valid = 0
```

Live-writing both known profile slots into a ready-looking state after the
burst run, and also trying `account_mgr+0x8a0 = 6`, did not change the loop.
The account manager word was quickly restored to `0x21`, and the stage cycle
continued:

```text
write32 slot0+0x7eb8 = 6
write8  slot0 wrapper+0xd0 = 1
write8  slot0 selected+0xd0 = 1
write32 slot1+0x7eb8 = 6
write8  slot1 wrapper+0xd0 = 1
write8  slot1 selected+0xd0 = 1
```

The client kept cycling through the same stage sequence, with stage 24 still
computing `0x19/0` correctly.

Current conclusion:

- `--patch-stage24-param0-clear-wait-flags` is a good diagnostic split: it
  proves the previous stage-24 wait was not the only blocker.
- The profile bind itself is not the blocker: `account_mgr+0x8e0` is valid.
- Even forced profile-ready bits are not enough; the missing data is likely a
  coherent selected character/investment record consumed by the stage-35/24
  loop, especially the `profile_wrapper+0x7f8` selected-data subobject and the
  investment lookup reached from the selected halfword.

## 2026-05-09 22:26 PDT - Profile update helper and selected tuple proof

Added diagnostic BAP `0x14` variants:

```text
--patch-bap14-profile-update
--patch-bap14-profile-update-secondary
--patch-bap14-seed-selected-tuple
--patch-profile-update-markers
```

The first profile-update patch extends the preserved-auth BAP `0x14` cave and
calls `0x00813d04(profile_global+0x10,0,0,0,0)` after the raw `0x1d`/`0x1e`
profile bind. Runtime result:

```text
profile0+0x7eb8 = 9
profile0 wrapper = valid, state 0x1a, param 0
profile0 selected-data valid = 0
screen = black
```

`--patch-profile-update-markers` showed why only slot 0 updated at first:

```text
r28 profile arg                 = 0x405cac00
computed active/selected profile = 0x405ede70
profile_global                  = 0x405cabf0
```

Calling `0x00813d04` for both `profile_global+0x10` and
`profile_global+0x23280` set both profiles to state `9`, but both selected-data
wrappers still had `valid = 0`. Static follow-up identified the source tuple
that `0x00317db8` expects on the live profile object:

```text
live_profile_obj+0x6910  u16 selected id, must not be 0xffff
live_profile_obj+0x6912  u8 selected variant
live_profile_obj+0x6918  u64 value A
live_profile_obj+0x6920  u64 value B
live_profile_obj+0x6928  u32 index/param
```

Seeding the profile wrapper itself was ineffective. Seeding the observed live
profile object at `0x43c61c00+0x6910`, then calling `0x00813d04` for the active
and slot-0 profiles, produced the first fully valid selected wrappers:

```text
live tuple id/variant = 0001 / 0
profile0+0x7eb8 = 9, selected valid = 1, selected id = 0001
active profile+0x7eb8 = 9, selected valid = 1, selected id = 0001
```

The run still did not reach character select. Stage 25 requested decimal stage
27 through the normal transition helper:

```text
transition helper marker = 0x003360ac / stage 0x1b / param 0
stage25+0x48 = 1
stage25+0x58 = 1
```

but the game then crashed to the RPCS3 overlay:

```text
.d1/screenshots/rpcs3-20260509-222051.png
```

Static check of `FUN_003204a8` confirms the helper stores the requested stage
in manager `+0x128` and param in `+0x12c`, so the next bad state is probably
when the manager consumes the stage-27 transition with synthetic profile data.
The remaining server-side work is still to replace these local tuple/profile
proof patches with real BAP `0x7b`/`0x12d` payloads that create coherent
selected character/investment state.

## 2026-05-09 22:55 PDT - BAP 0x7b/0x12d payload trials

Static follow-up on the two most likely state payloads produced these parser
layouts.

BAP `0x7b` is a parent/child record-list payload. The top-level layout is:

```text
+0x00 u32be record_count
record:
  +0x00 u32be parent type/id
  +0x04 u64be parent key
  +0x0c s32be sequence/index
  +0x10 u8 flags
  +0x11 u32be child_count
  +0x15 child records...
child:
  +0x00 u32be child type/hash
  +0x04 u64be child key/instance
  +0x0c u32be child_payload_len
  +0x10 child_payload bytes
```

`0x0041b75c` looks up the parent in the table returned by `0x0041a0d0()`.
It matches the low byte of the parent type against entry `+0x40` and the
parent key against entry `+0x58`. If the entry is already state `3`, a packet
without flags bit 0 is only accepted when the sequence is the previous
sequence plus one. If the entry is state `2`, flags bit 0 is required to move
it to state `3`.

BAP `0x12d` has two accepted modes:

```text
mode 4  length 0x74, raw +0x6a == 4
mode 16 length 0x80, raw +0x6a == 0x10
raw +0x18 must be 0x24 in both modes
raw +0x1a is a 0x24-byte key later matched by 0x0079c0d0
```

The mode-16 form carries a richer tuple at raw `+0x6c`, but sending a synthetic
mode-16 packet too early is not safe.

Runtime trials after adding explicit server push modes:

- `0x7b` with flags bit 0 set, parent id/key `1`, and no children crashes or
  poisons the client before the BAP `0x14` profile update path runs.
- `0x12d` mode 16 before BAP `0x14` also crashes before profile state is
  updated.
- Sending BAP `0x14` before the older mode-4 `0x12d` packet crashes with
  profile state still zero.
- Sending the older mode-4 `0x12d` packet before BAP `0x14`, then trying to
  send mode 16 later, still paused/crashed before the synthetic profile update
  was observed in the last run.

Conclusion: the no-op parser-valid packets are enough to reach the diagnostic
profile tuple proof, but they do not create real investment/selected-character
records. The next useful probe is to discover the live `0x0041a0d0` table
entries and identify the parent type/key and child body that stage 35 expects,
rather than guessing `0x7b` parent ids.

## 2026-05-09 22:52 PDT - Stable bootstrap crash before profile tuple update

Retried `EBOOT.d1seedabs.elf` with the previously best server mode:

```text
-bap-push-mode direct-bootstrap-valid-14-zero
-bap-push-trigger first-keepalive
-bap-push-cadence burst
```

After pressing Cross from the title screen, the server completed SignOn,
bdAuth, lobby auth, BAP handshake, and sent:

```text
0x1b, 0x09, 0x7b(flags 0), 0x12d(mode 4), 0x14
```

This run paused/crashed before the BAP `0x14` profile-update cave was observed:

```text
RPCS3 overlay: "The PS3 application has likely crashed"
.d1/screenshots/rpcs3-20260509-225204.png
RPCS3 log: Segfault executing location 0 at 0
manager = 0x4074b6a0
current stage = 0x19
requested stage = 0x1b
param = 0
slot0 profile state = 0
active profile state = 0
slot0 selected-data valid = 0
```

The BAP `0x7b` table pointer was live:

```text
DAT_019068c4 = 0x700c7400
```

The sampled table only showed template-like entries at that moment, mostly
type `2`, key `0`, state `0`, sequence `-1`, plus one type `1` entry. No
entry had state `2`/`3` or a nonzero key before the crash. This means the
earlier successful selected-tuple proof is timing/build-sensitive, and the
current payload work should avoid relying on the BAP `0x14` cave firing after
arbitrary synthetic pushes.

## 2026-05-09 23:15 PDT - BAP 0x14 cave fixed; next blocker is investment data

The selected-tuple BAP `0x14` cave had two diagnostic bugs:

- The first version called `0x00813d04` with `r3` still pointing at the raw
  live profile object, which can crash at a null PC before slot profile state is
  updated.
- The next version seeded a hard-coded raw object address (`0x43c61c00`).
  That happened to be right in some runs, but it is not a safe invariant.

Updated `tools/patch_eboot.py` so `--patch-bap14-seed-selected-tuple` now:

```text
1. runs raw 0x1d / raw 0x1e binding as before
2. loads account_mgr = *(u32*)0x018ea5fc
3. loads handle = account_mgr+0x8e0
4. calls 0x001c4994(handle) to resolve the live profile object
5. seeds live_profile+0x6910/0x6912/0x6918/0x6920/0x6928
6. calls 0x00813d04(profile_global+0x23280)
7. calls 0x00813d04(profile_global+0x10)
8. resumes the original BAP 0x14 body
```

Generated two intermediate EBOOTs from the old `EBOOT.d1seedabs.elf` lineage:

```text
EBOOT.d1seedfix.elf  - fixed the wrong 0x00813d04 argument
EBOOT.d1seeddyn.elf  - resolves the raw live profile object dynamically
```

Runtime with `EBOOT.d1seeddyn.elf` and the stable burst server mode no longer
crashes. It consistently produces:

```text
account_mgr+0x8e0 = 0x00fd0000
resolved live profile object = 0x43c61c00
live tuple at +0x6910 = id 1, variant 0, values 1/1, index 1
slot0 profile state = 9
active profile state = 9
slot0 selected-data valid = 0
active selected-data valid = 0
```

The raw tuple is present, but `0x00317db8` still does not leave the selected
wrappers valid. A live proof then wrote the same tuple directly into both
selected wrapper buffers:

```text
slot0 selected wrapper  = 0x405d17a8
active selected wrapper = 0x405f4a18

+0xd0 valid = 1
+0xd8 u16 selected id = 1
+0xda u8 variant = 0
+0xe0 u64 value A = 1
+0xe8 u64 value B = 1
+0xf0 u32 index = 1
```

That moved the bootflow past the immediate selected-wrapper gap:

```text
stage24 -> stage25 -> stage27 -> stage28 -> stage29 -> stage30
```

but it looped back to stage 24 instead of rendering character select. The
screen stayed black with the loading mark:

```text
.d1/screenshots/rpcs3-20260509-231250.png
.d1/screenshots/rpcs3-20260509-231344.png
```

This proves selected wrapper state is necessary but not sufficient. The next
missing piece is the real investment/selected-character record consumed by
stage 35:

```text
selected halfword -> FUN_002885b0(...)
record pointer -> record+0x28
FUN_001f3a90(..., &record+0x28) must return != -1
```

Static 0x7b/table findings:

```text
DAT_019068c4 is a 157-entry parent-slot table.
slot(i) = table + 0x40 + i*0x38

i 0x00..0x13  type 0
i 0x14        type 1
i 0x15..0x97  type 2
i 0x98        type 3
i 0x99        type 4
i 0x9a        type 5
i 0x9b        type 6
i 0x9c        type 7
```

The raw handler at `0x0041c554`, registered as raw id `0x2c`, binds a parent
slot before `0x7b` updates can work:

```text
payload +0x00 s8  parent type
payload +0x08 u64 parent key
payload +0x10 s8  state arg

state arg 2 or -1 puts the slot into state 2.
```

Then BAP `0x7b` can promote that `(type,key)` slot with `flags bit0` and apply
child bodies. For the stage-35 path, the strongest current candidate is
parent type `4`, child class `2`, because type4/class2 rows are stride `0x78`
and contain fields used by `0x0041d138` and the selected/investment path.

Open protocol work:

- Server now has experimental push modes for the next table-state probe:
  `direct-2c-type4-bind`, `direct-7b-type4-snapshot`, and
  `direct-bootstrap-valid-2c4-7b4-14-zero`.
- Runtime trial with raw `0x2c` as a direct BAP id did not mutate the type-4
  table slot: key stayed `0`, state stayed `0`, sequence stayed `-1`.
- Runtime trial with the adjusted app-wrapper form also did not mutate the
  type-4 table slot. The server sent `bap_id=0x11`, `app_id=0x2c`,
  `seq=3`, `payload_len=17`, but the type-4 slot still read back key `0`,
  state `0`, and sequence `-1`. This means the current app-wrapper shape is
  not reaching the raw `0x0041c554` handler either. Do static inspection of
  the inbound raw/app dispatch path before more network-format trials.
- Added a diagnostic client patch,
  `--patch-bap14-seed-selected-tuple-type4-bind`, which extends the working
  BAP `0x14` cave and calls the real raw `0x2c` parent bind handler
  `0x0041c554` with payload `{type=4, key=1, state_arg=2}`. Generated:

```text
EBOOT.d1seedbind4.elf
```

- Runtime with `EBOOT.d1seedbind4.elf` plus server mode
  `direct-bootstrap-valid-14bind-7b4` proved the bind/update path:

```text
type4 slot before/after post-0x14 0x7b:
  key      = 1
  state    = 3
  sequence = 0

bootflow:
  stage 0x1d/0x1e -> 0x21/0x22 -> 0x1d/0x1e
```

The client now accepts the parent type-4 snapshot once the raw bind handler has
run, but still loops because the type4/class2 child row is absent. The next
probe should send a type4/class2 child record. Runtime descriptor bytes show
the likely child checksum/type for this row class is `0x80801732`, with row
count `0x180` and row stride `0x78`.
- Added server mode `direct-bootstrap-valid-14bind-7b4-childraw`, which sends
  one type4/class2 child with child type/checksum `0x80801732`, child key `1`,
  and a raw `0x78`-byte memory-row-shaped body whose first qword is key `1`.
  Runtime result:

```text
parent type4 slot:
  key      = 1
  state    = 3
  sequence = 0

type4/class2 rows at table + 0x1cc60:
  row0 key = 0
  row1 key = 0
  row2 key = 0
  row3 key = 0
```

So the child header is plausible enough for the parent snapshot to remain
valid, but the body is not a raw row dump. The decoder path must be fed the
schema/bitstream format consumed by `0x001c9fe8` / `0x0025e25c`, or we need a
client-side diagnostic patch that seeds the row after parent bind.
- Resolve the runtime child type/checksum for type4/class2 from
  `DAT_019068c4 + 0x2a4ec` using the same handle logic as `0x0041b928`.
- Encode a valid type4/class2 child body; a raw 0x78 row is probably not enough,
  because `0x0041b9ec` decodes the child body through schema code rather than
  memcpying it.

## 2026-05-10 00:25 PDT - Type4/Class2 Child Delta Still Not Populating

Important correction: the type4/class2 row base is not simply
`table + row_offset`. The descriptor offset is relative to `table + 0x2298`:

```text
table = *(u32*)0x019068c4
desc  = table + (4 << 6) + (2 << 4) + 0x2a3c0
      = table + 0x2a4e0
rows  = table + 0x2298 + *(u32*)(desc + 0x00)
```

For the latest live runs this was:

```text
table    = 0x700c7400
desc     = 0x700f18e0
offset   = 0x1cc60
row base = 0x700e62f8
stride   = 0x78
count    = 0x180
schema/checksum candidate = 0x80801732
```

The current server modes tested the minimal schema-encoded child body for field
0, not a raw row dump:

```text
child type = 0x80801732
child key  = 1
body bits  = present bit 1, then u64 value 1, MSB-first
body hex   = 80 00 00 00 00 00 00 00 80
```

Results:

- `direct-bootstrap-valid-14bind-7b4-childkey`: parent type4 slot reached
  key `1`, state `3`, sequence `0`, but row0 at the corrected row base stayed
  zero.
- `direct-bootstrap-valid-14bind-7b4-childkey-nopres`: raw big-endian u64 body
  also left row0 zero.
- `direct-bootstrap-valid-14bind-7b4-childkey-delta`: sent a parent snapshot
  first (`flags=1`, `seq=0`, no children), then a child delta
  (`flags=0`, `seq=1`). The parent slot sequence advanced to `1`, proving the
  delta parent was accepted, but row0 still stayed zero.

The delta result rules out the simple stale-sequence theory. The current likely
failure points are:

```text
0x0051c7ec / 0x0051c6ac child pass not running
0x0041b928 child class lookup returning -1
0x0041b9ec row allocation/fill failing before decode
0x001c9fe8 decode succeeds but row key check fails, causing error code 5
```

Useful next diagnostic: find the error object returned by
`_opd_FUN_001c81b0(&DAT_018da724)`. The child path writes the first nonzero
error through `0x0028d4c0(obj, code)`:

```text
3 = child class/schema lookup failed
4 = row allocation/range failed
5 = decoded row key did not match child key
```

If that object is hard to resolve statically, add a file-level marker patch
around the child path instead of relying on live PINE code writes. Good marker
sites are `0x0051c7d4`, `0x0041bac8`, `0x0041bc80`, `0x0041bc8c`, and
`0x0041bc98`.

Process hygiene note: the long-running Go server session and RPCS3 run were
stopped after this trial, and the old subagents were closed so future runs do
not inherit unnecessary background work.

## 2026-05-10 00:40 PDT - Corrected Type4/Class2 Child Header Populates Row0

The previous child type guess `0x80801732` was the nested row/schema checksum,
not the BAP `0x7b` child header token used by `0x0041b928`. Resolving the
type4/class2 descriptor handle with the same registry logic used by the client
showed:

```text
class 2 descriptor handle = 0x80801732
resolved schema object    = 0x00f89c08
schema object + 0x04      = 0x264e4bef
```

Added `--patch-bap7b-child-markers`, which preserves the child replay path and
writes diagnostics at `0x01a72bc0`:

```text
0x7b01 = child replay call reached
0x7b02 = class lookup reached
0x7b03 = schema decode reached
0x7b04 = decoded row key loaded before compare
0x7b05 = decoded row key mismatch/error-5 path reached
+0x04  = class lookup result
+0x08  = decoded row key low word
```

With the old child header `0x80801732`, the delta payload failed in the lookup:

```text
mark   = 0x00007b02
lookup = 0xffffffff
rowkey = 0
```

With the corrected child header `0x264e4bef`, server mode
`direct-bootstrap-valid-14bind-7b4-childschema-delta` reached decode and
populated the corrected type4/class2 row base:

```text
mark        = 0x00007b04
lookup      = 0x00000002
rowkey      = 0x00000001
parent seq  = 1
row0 qword  = 0x0000000000000001
```

This proves the current child payload is a syntactically valid minimal
schema-encoded row. The game still did not reach character select. After the
row populated, the visible gap was selected profile/character state:

```text
slot0 profile state      = 9
slot0 wrapper valid      = 1
slot0 selected valid     = 0
active profile state     = 9
active wrapper valid     = 0
active selected valid    = 0
account_mgr+0x8a0        = 0x21
```

Next focus: inspect the type4/class2 schema fields and encode more than just
field 0/key, or identify the BAP/raw message that fills the selected tuple and
active profile wrapper naturally.

## 2026-05-10 00:55 PDT - Full Type4/Class2 Scalar Trial Still Loops

Static schema inspection decoded the type4/class2 row enough to build a fuller
child bitstream. The row root is `0x00f89c68`, token `0x80801732`, stride
`0x78`, with five top-level fields:

```text
field 0: row+0x00, u64 key
field 1: row+0x08, nested 0x80801920
field 2: row+0x18, nested 0x80801711
field 3: row+0x24, biased 16-bit scalar
field 4: row+0x28, nested 0x80801846
```

The nested schemas found so far:

```text
0x80801920 @ 0x01061a34, stride 0x10:
  u64 at +0x00, 2-bit biased scalar at +0x08

0x80801711 @ 0x00fdf980, stride 0x0c:
  two biased u32 fields and one biased 16-bit scalar

0x80801846 @ 0x01034680, stride 0x50:
  several nested leaves, plus scalar-friendly fields at +0x20 and +0x4e
```

Added server mode
`direct-bootstrap-valid-14bind-7b4-childschema-full-delta`. It emits the
correct child header `0x264e4bef`, sets known scalar-friendly values to `1`,
and omits the still-unknown nested leaves under `0x80801846`. Body hex:

```text
8000000000000000c0000000000000006e00000007000000038001c000cc000901
```

Runtime result with `EBOOT.d1seedbind4probe2.elf`:

```text
mark   = 0x00007b04
lookup = 0x00000002
rowkey = 0x00000001
seq    = 0x00000001

row0:
00000000 00000001 00000000 00000001
01000000 00000000 00000001 00000001
00010000 00010000 00000000 00000000
00000000 ffff0000 ffffffff ffffffff
ffffffff ffffff00 00010000 00000000
...
```

So the fuller sequential bitstream is accepted and writes more than the key.
The game still did not reach character select; screenshot
`.d1/screenshots/rpcs3-20260510-005026.png` was black. The bootflow kept
cycling through manager stages `0x18` through `0x23`.

Account/profile state after the row update:

```text
account_mgr = 0x4074a930
account_mgr+0x8a0 = 0x21
account_mgr+0x8e0 = 0x00fd0000
profile_global = 0x405cabf0
slot0 profile state = 9
active profile state = 9
```

The next blocker is no longer "can the client decode type4/class2 children";
it is the semantic selected-character/investment state consumed by stage 35.
The next concrete RE target is the object returned by
`FUN_002885b0(investment_mgr, selected_id)`, especially the record pointer that
stage 35 reads at `out+4` and the `record+0x28` value passed to
`FUN_001f3a90`.

## 2026-05-10 01:00 PDT - Stage35 Selected-Lookup Marker Did Not Fire

Added `--patch-stage35-selected-lookup-markers`, which patches:

```text
0x00329918  selected-data pointer / selected halfword
0x0032993c  FUN_002885b0 output object and record pointer
0x00329950  record+0x28 value before FUN_001f3a90
0x0032995c  FUN_001f3a90 lookup result
marker base 0x01a72be0, cave 0x00f2d2e4
```

Generated:

```text
EBOOT.d1seedbind4s35lookup.elf
```

Runtime with the same server mode
`direct-bootstrap-valid-14bind-7b4-childschema-full-delta` did not hit these
markers before shutdown. The marker region stayed at its initial random bytes
while the manager kept cycling through stages `0x18..0x23`.

Live stage object snapshot from that run:

```text
stage 0x23 object = 0x018ec600
stage 0x23 vtable = 0x012b8028
stage 0x23 +0x30 bytes = 01 00 00 00
stage 0x23 +0x38 = 0xffffffff
```

The selected lookup probe may be too far downstream for the current path. The
next probe should instrument the state-35 active tick around `0x0032989c` and
`0x00329904` to determine why it branches away from the state-1 selected lookup
block at `0x00329908`. In particular, confirm what value the PPU sees from
`lwz r3,0x30(r31)` and whether the state byte/word layout is being initialized
inconsistently by the current diagnostic path.

## 2026-05-10 01:08 PDT - Stage35 Byte-State Patch Reaches Black-Screen BAP Loop

Added `--patch-stage35-byte-state` after noticing the live stage-35 object had:

```text
stage 0x23 object = 0x018ec600
stage 0x23 +0x30 bytes = 01 00 00 00
```

Static code at the active tick loaded this field with `lwz r3,0x30(r31)`, which
would see `0x01000000` on PS3 big-endian memory while the state comparisons are
against small constants `1`, `2`, and `3`. The diagnostic patch changes the
stage-35 local state load/store sites to byte operations:

```text
0x0032989c  lwz -> lbz
0x003298f4  stw -> stb
0x003299a4  stw -> stb
0x00329b2c  stw -> stb
```

Generated `EBOOT.d1seedbind4s35byte.elf` with both byte-state and selected
lookup markers. Runtime behavior:

```text
screenshot before Cross: .d1/screenshots/rpcs3-20260510-010405.png
screenshot after Cross:  .d1/screenshots/rpcs3-20260510-010528.png

selected-lookup marker base 0x01a72be0 stayed random:
98d220bc efd5102a 71b18589 06b6b51f 9fbfe4a5 e8b8d433 7807c9a2

old stage-object address probe:
st8=0x01
st32=0x01000000
```

The game accepted Cross and reached black-screen network/BAP startup. The server
handled SignOn, Demonware auth/lobby, BAP handshake, and sent the current
`direct-bootstrap-valid-14bind-7b4-childschema-full-delta` push sequence. The
BAP connection then stayed in keepalive/push cadence until the client closed
after about 86 seconds:

```text
01:04:23 BAP client connected
01:04:28 full bootstrap push seq=1
01:04:33 keepalive delta seq=2
01:04:38 type4/class2 childschema-full delta seq=3
...
01:05:49 Demonware lobby closed
01:05:49 BAP client disconnected
```

This confirms the title-screen input path and initial network flow still work
with the byte-state patch, but the selected-character lookup block at
`0x00329908` still was not reached. Next diagnostic step: instrument earlier in
the live stage-35 tick, especially the branch decisions immediately around
`0x0032989c..0x00329908`, and locate the current live stage object each tick
instead of assuming `0x018ec600` remains the active object after boot advances.

## 2026-05-10 01:24 PDT - Selected Wrapper Validity Is Not Sufficient

Static correction: `0x00329908` is a sibling/nested selected-investment state
machine, not the first path the active stage-35 tick depends on. The live
stage-35 tick at `0x00328f64` reads selected data through:

```text
0x00329170  FUN_003174c8(0)
0x00329178  wrapper + 0x7f8
0x0032917c  FUN_00eb1cc8(selected_wrapper)
0x00329188  lhz selected id
0x00329194  lbz selected variant
0x003291a4  FUN_0041eec8(global_selected, packed_id_variant, 1)
0x003291ac  FUN_00322fb8(selected_data)
0x003291b0  FUN_00320358(0, 0x1a, 5)
```

`FUN_00eb1cc8(x)` returns `x + 0xd8` only if `x + 0xd0` has valid bit 0 set.
For the profile object this selected wrapper is at `profile + 0x6ba8`.

Added diagnostic patch flag:

```text
--patch-bap14-seed-selected-wrapper-type4-bind
```

Generated:

```text
EBOOT.d1seedwrap4.elf
source: EBOOT.d1seedbind4.elf
```

This extends the BAP `0x14` selected-tuple/type4-bind cave to also seed both
slot-0 and active selected-data wrappers:

```text
profile+0x7eb8 = 9
profile+0x6c78 = 1       selected-wrapper valid flag
profile+0x6c80 = 0x0001  selected id
profile+0x6c82 = 0       selected variant
profile+0x6c88 = 1       selected value A
profile+0x6c90 = 1       selected value B
profile+0x6c98 = 1       selected index/param
```

Runtime with server mode
`direct-bootstrap-valid-14bind-7b4-childschema-full-delta`:

```text
slot0 profile state/selected = 9 / valid=1 id=1 variant=0
active profile state/selected = 9 / valid=1 id=1 variant=0
slot0 activity wrapper = valid=1 state=0x1a param=0
type4/class2 row0 = 0x0000000000000001 after the 0x7b child delta
screenshot = .d1/screenshots/rpcs3-20260510-012014.png
```

The game still remained on a black screen and continued the late bootflow loop.
The BAP keepalive continued until the client disconnected after about three
minutes. A narrow live proof also forced the active activity wrapper to:

```text
active profile+0x6480 = 1
active profile+0x6484 = 0x1a
active profile+0x6488 = 0
active profile+0x648c = 1
```

That did not change the screen or break the loop. Current conclusion: the
remaining blocker is not just profile readiness, selected-wrapper validity, or
the minimal/full scalar type4/class2 row. The next useful probe is to identify
the stage in the late loop that transitions back toward stage `0x18` and the
specific semantic record it tests there, likely another investment/activity
record or a richer type4/class2 nested field under `0x80801846`.

## 2026-05-10 02:15 PDT - Stage35 Force Path Is an Activity-Launch Loop

Added targeted stage-35 and stage-24 diagnostics:

```text
--patch-stage35-force-stage24-param5
0x00329204 60640000 -> 38800005

--patch-stage35-force-selected-block
0x00329160 48000064 -> 48000010 in the current derived build

--patch-stage24-param5-clear-wait-flags
0x011eb554 003300d8 -> 003300f0

--patch-stage35-restore-activity-gate
0x00329160 48000064 -> 41820070
```

The selected-block run proved the block at `0x00329170..0x003291bc` executes
and is able to populate selected state:

```text
slot0 activity wrapper = valid=1 state=0x1a param=5
global_selected        = id 1 / variant 0-ish, no longer the invalid ffffff pattern
transition marker      = 0x00329214 / stage 0x18 / param 5
```

With `--patch-stage24-param5-clear-wait-flags`, stage 24 no longer parks on
param `5`. It computes `stage24+0x498 = 0x19` and transitions to stage 25 with
param `5`:

```text
cur=0x18 cpar=5 req=0x19 rpar=5 marker=0x00330c70/0x19/5
```

That produced a stable loop:

```text
0x18 -> 0x19 -> 0x1b -> 0x1c -> 0x1d -> 0x1e
     -> 0x1f -> 0x20 -> 0x21 -> 0x22 -> 0x23 -> 0x18
```

Static confirmation: the selected block explicitly calls
`FUN_00320358(0, 0x1a, 5)`, and the normal stage-35 handoff at
`0x003291d0..0x00329210` requests stage `0x18` only when
`FUN_00320438(0) == 0x1a`. So forcing the selected block is an activity-launch
path, not the character-list path.

Restoring the original stage-35 branch changes behavior materially. With the
same seeded profile/selected-wrapper data and no stage-35 force, the client
parks at manager stage `0x23` instead of looping:

```text
current stage = 0x23
requested     = 0x23
slot0 state   = 9
slot1 state   = 0
slot2 state   = 9
screenshot    = .d1/screenshots/rpcs3-20260510-015928.png
```

The stage-35 object vtable confirms the relevant descriptors:

```text
stage35 object = 0x018ec600
vtable         = 0x012b8028
descriptor 0x01725358 -> code 0x00328f64
descriptor 0x01725350 -> code 0x00328d50, env/next 0x00328f64
```

The parked path calls `0x00328e10` from `0x00328f64`. Its first hard gates are:

```text
0x00328e30 FUN_00318480()
0x00328e38 bne return if busy/nonzero
0x00328e3c FUN_00315450(1)        ; slot-1 profile
0x00328e48 lwz profile1+0x7eb8
0x00328e50 bne return unless state == 6
```

Important profile indexing correction:

```text
profile_global = *(u32*)0x018ea68c = 0x405cabf0
slot0 profile  = profile_global + 0x10               = 0x405cac00
slot1 profile  = profile_global + 0x11938 + 0x10     = 0x405dc538
slot2 profile  = profile_global + 0x23270 + 0x10     = 0x405ede70
```

The current `--patch-bap14-seed-selected-wrapper-type4-bind` seeds slot 0 and
slot 2, not slot 1. Live writes of slot-1 `profile+0x7eb8 = 6`, then mirroring
slot-0 selected-wrapper data into slot 1, did not render the character list.

Two disposable probes also failed to advance beyond the parked black screen:

```text
--patch-stage35-profile-update-gates
0x00328e38 -> nop
0x00328e50 -> nop

--patch-stage35-profile-update-force-final
0x00328e38 -> nop
0x00328e50 -> b 0x00328f48
```

The second probe should force `FUN_007f7d7c(profile1, -1, 2, 1)` after resolving
slot-1 profile. It still parked at stage `0x23`, even after slot-1 state and
selected-wrapper live writes:

```text
screenshot = .d1/screenshots/rpcs3-20260510-021259.png
```

Conclusion: the next missing server-side data is deeper than profile
`+0x7eb8`, selected-wrapper validity, or the type4/class2 scalar row. The next
best target is to instrument `FUN_00317288(1)` and the stage-35 render/update
path at `0x003292f4`, especially the helpers `0x004cb108`, `0x007fb700`,
`0x001c9290`, `0x00805008`, `0x00804fbc`, and the list copy/sort block at
`0x00329424..0x00329510`.

## 2026-05-10 03:05 PDT - Stage35 Profile Update Reaches Final Call, Render Still Not Entered

Added reusable marker/bypass support in `tools/patch_eboot.py` and ran a series
of EBOOTs derived from `EBOOT.d1seedwrap4restore.elf`.

Key new patch flags:

```text
--patch-bap14-seed-all-selected-wrapper-type4-bind
--patch-stage35-render-markers
--patch-stage35-update-markers
--patch-stage35-profile-update-busy-gate
--patch-profile-list-helper-markers
--patch-profile-list-helper-first-validator-gate
--patch-profile-list-helper-second-validator-gate
--patch-stage35-late-update-markers
```

Findings:

```text
Render/list marker base  = 0x01a72c20
Update marker base       = 0x01a72c80
FUN_00317288 marker base = 0x01a72cc0
Late update marker base  = 0x01a72ce0
```

1. With only render markers, `FUN_00317288(1)` was called before slot-1 BAP
   data landed and returned `0`; the render entry at `0x003292f4` did not run.
2. The new all-slot BAP `0x14` cave does execute. After the BAP push, profile
   states become:

```text
slot0 profile+0x7eb8 = 9
slot1 profile+0x7eb8 = 6
slot2 profile+0x7eb8 = 9
```

3. Stage35 profile update is normally stuck at `FUN_00318480() != 0`:

```text
update markers: tag=0x3582, FUN_003170e8(1)=1, FUN_00318480()=1
```

4. Bypassing only the busy branch at `0x00328e38` is better than bypassing both
   busy and state. It lets the helper wait at the slot-1 state gate until the
   BAP seed sets slot1 state `6`.
5. After the state gate, `FUN_00317288(1)` and `FUN_00317288(0)` still returned
   `0` until both validator branches inside `FUN_00317288` were bypassed:

```text
FUN_004cb108(profile) = 0
FUN_007fb700(profile) = 0
FUN_001c9290(slot0 profile) = 0x405cac10
FUN_001c9290(slot1 profile) = 0x405dc548
```

6. With busy-gate bypass plus both `FUN_00317288` validator branches bypassed,
   the late stage35 profile update path reaches the final call:

```text
late tag                   = 0x3593
FUN_003174c8(0) wrapper    = 0x405d0fb0
slot1 object before loop   = 0x405dc548
final-call profile1 (r29)  = 0x405dc538
final-call r28             = 0x405d17a8
final-call slot0 object    = 0x405cac10
screenshot                 = .d1/screenshots/rpcs3-20260510-030331.png
```

So the path reaches `FUN_007f7d7c(profile1, -1, 2, 1)`, but the screen remains
black with the spinner and the actual character-list render entry at
`0x003292f4` still does not fire (`render tag` remains `0x3530`, never
`0x3531`). The next blocker is after `FUN_007f7d7c`, not before the profile
update helper.

Next target:

```text
Instrument or decompile FUN_007f7d7c and the descriptor/state transition after
stage35 update state 1. Determine what state/event should switch stage35 from
the update descriptor (`0x00328f64` -> `0x00328e10`) into the render/list
descriptor (`0x003292f4`).
```

## 2026-05-10 03:30 PDT - Active Stage35 Reaches UI Registration, Final-Ready Gate Is Not Enough

Added two more diagnostic flags:

```text
--patch-stage35-active-post-update-markers
--patch-stage35-final-ready-gate
```

Important generation detail: these trials must be derived from
`EBOOT.d1seedwrap4restore.elf`. Generating from the clean `EBOOT.elf` omits the
earlier stage-progression patches and falls back to the termite/config-file
error before BAP. The active-post marker cave reuses the old BAP `0x14` cave at
`0x00f2d204`; this is safe only after `--patch-bap14-seed-all-selected-wrapper-type4-bind`
redirects the BAP `0x14` trampoline to the newer cave at `0x0120ed90`.

Runtime with `EBOOT.d1seedallbothpost3.elf`:

```text
active tag                         = 0x35a9
stage35 object                     = 0x018ec600
stage35 state word                 = 0x01000000
FUN_003170e8(0)                    = 1
FUN_00323714()                     = 0
stage35 +0x31 flag                 = 0
FUN_003055a8()                     = 0
FUN_00320438(0)                    = -1
UI/render registration reached     = 0x018ec600
FUN_00819534()                     = 0
render descriptor entered          = no, tag stayed 0x3530
```

`FUN_00819534()` decompiles to a simple global flag check:

```text
return DAT_01a04c88 != 0 && DAT_01a04c8b != 0
```

Forced `0x0032929c` from `beq 0x003292c0` to `nop` in
`EBOOT.d1seedallbothfinalgate.elf`. This forced the existing
`FUN_00320358(0, 0x1a, 0x39)` / `FUN_003204a8(0x18, 0x39, 0)` path far enough
that `FUN_00320438(0)` returned `0x1a`, but the screen stayed black and the
character-list render descriptor still never entered. The next blocker is not
only the `FUN_00819534()` gate; the client is missing the state/UI conditions
that make the stage-35 object switch into or get called through its render/list
descriptor (`0x003292f4`).

## 2026-05-10 04:10 PDT - Render Descriptor Can Succeed; Frontend Attach Still Missing

Static and runtime work narrowed the parked stage-35 path further:

```text
FUN_003055d8() returns FUN_00b26d88() == 7
FUN_003055a8() returns FUN_00b26d88() == 8
```

In the active stage-35 tick, the false `FUN_003055d8()` branch skips arming the
render/list descriptor bit. Runtime before the patch showed:

```text
stage35+0x4c = 0x01725360
*(0x01725360) = 0x003292f4
stage35 pending/completed/busy masks = 0
render marker tag = 0x3530 only
```

Added `--patch-stage35-render-mode-ready` to force `FUN_003055d8()` true. That
made the render/list descriptor enter. The first real render pass showed
`profile1+0x10` as the render object, but `object+0x08 == -1`, so the helper
returned false. Relevant render object fields:

```text
object = profile1 + 0x10 = 0x405dc548
object+0x08  = profile+0x18  ; selected/list slot id, must not be -1
object+0x10  = profile+0x20  ; selected/list index, must not be -1
object+0x5d04 = profile+0x5d14; must equal object+0x10
object+0x1cf4               ; render-list bitmask for up to 20 entries
object+0x1cf8 + index*0xe0  ; render-list entries
```

Added `--patch-stage35-render-seed-list`, which seeds those fields after
`FUN_00317288(1)` returns and clears the descriptor busy/completed masks for
the in-flight render pass. Clean run with
`EBOOT.d1seedallbothrenderseed2.elf` reached:

```text
manager cur=0x23
render tag=0x353c
render final result=1
selected/list slot id=1
activity-ready result=1
first list index=0
frontend DAT_01a04c8b=0
active final-ready result=0
screenshot=.d1/screenshots/rpcs3-20260510-040814.png
```

So the stage-35 render/list helper can be made to accept a minimal synthetic
list, but the screen remains black with spinner because `FUN_00819534()` still
fails on `DAT_01a04c8b`.

Live writes confirmed that forcing `DAT_01a04c8b=1` is not the character-list
solution. It makes active stage 35 continue into the existing
`FUN_00320358(0,0x1a,0x39)` / late bootflow loop:

```text
cur=0x18 -> 0x19 -> 0x1b -> ... -> 0x23 -> 0x18
```

`FUN_00818bb0` appears to be the normal frontend attach/update routine:

```text
0x00818ca4 stores DAT_01a04c8b = 1 for mode 5
0x00818cac stores DAT_01a04c98 = 5
0x00818ccc calls FUN_0082c37c

0x00818d3c stores DAT_01a04c8b = 1 for mode 7
0x00818d44 stores DAT_01a04c98 = 7
0x00818d64 calls FUN_0082c37c
```

The mode-5 path requires `DAT_01a04c89 != 0` and a UI singleton field at `+4`
to be nonzero; simply live-writing `DAT_01a04c89=1` while parked/looping did
not make the attach path fire. The next target is to identify the server or
profile-list record that normally drives `FUN_00818bb0` into mode 5 or 7,
rather than forcing `DAT_01a04c8b` directly.

Follow-up RE confirms `DAT_01a04c8b` is owned by the frontend attach tick
`FUN_00818bb0`, called from the main UI frame path at `0x002ff044`. The real
writers are:

```text
0x00818ca4 mode 5: DAT_01a04c8b = 1
0x00818cac mode 5: DAT_01a04c98 = 5
0x00818cc8 mode 5: DAT_01a04c90 = frontend resource/context
0x00818ccc mode 5: FUN_0082c37c(frontend_mgr)

0x00818d3c mode 7: DAT_01a04c8b = 1
0x00818d44 mode 7: DAT_01a04c98 = 7
0x00818d60 mode 7: DAT_01a04c90 = frontend resource/context
0x00818d64 mode 7: FUN_0082c37c(frontend_mgr)
```

The mode-7 attach path is now the cleaner target:

```text
DAT_01a04c88 = 1
DAT_01a04c8b = 0
FUN_0066c1fc() = 1
frontend_mgr+0x04 == 1
frontend_mgr+0x44 != 0
```

`FUN_0066c1fc()` depends on session/network global `0x0197ede0`. Forcing only
the byte skipped `FUN_0082c37c`, so the next diagnostic should either patch a
full synthetic mode-7 attach or identify the BAP/profile/activity record that
populates `frontend_mgr+0x44`.

## 2026-05-10 05:05 PDT - Service 0x8a/9 Must Not Get Empty Success

The first render-seed cave kept rearming the stage-35 descriptor masks every
frame. That made the client emit Demonware lobby service `0x8a`, task `9`
continuously:

```text
8a0309100008091759300a000000000000000009000000000000000000
```

Static tracing identifies this as `FUN_007bb6b4`, with
`FUN_007baee4` owning `DAT_019d75c8`, `DAT_019d75cc`, and `DAT_019d75d0`.
While the task object's status method returns `1`, `DAT_019d75c8` remains
nonzero. Once the task completes or fails, the wrapper is freed and
`DAT_019d75c8` is cleared.

The Go lobby now replies to generic service tasks with a typed no-error service
reply, but deliberately holds service `0x8a` task `9` open until the proper
result object schema is known. This run used `EBOOT.d1uidataonly.elf`, whose
stage-35 render/list cave seeds only data fields and does not rearm descriptor
masks. Runtime result:

```text
cur=0x23 next=0x23
masks=1/1/0
render tag=0x353c
render final result=1
ui tag=0x7b64
DAT_019d75c8=1
DAT_019d75d0=0x423eb2e0
screenshot=.d1/screenshots/rpcs3-20260510-050044.png
```

This confirms the old empty success response was wrong for service `0x8a/9`:
it made the UI task complete and cleared `DAT_019d75c8`, which drove the render
helper to result `2`. Holding the task open keeps the client in the in-progress
UI state and the render helper returns `1`, but the screen still remains on the
black spinner. The next blocker is the real task-9 response payload or the
client-side object fields that response populates.

## 2026-05-10 05:15 PDT - Correct Type-5 Task Completion Still Needs Real List Data

The previous "empty success" conclusion mixed two effects: the server was using
a typed 210 message type `0x01` payload for generic service replies, while the
client's pending-task completion path is encrypted 210 message type `0x05`.
The Go lobby server now uses the correct generic task completion envelope:

```text
message type = 0x05
payload      = u64le(transaction_id) || 08 <u32le result_count>
empty result = 0100000000000000 0800000000
```

Added `-lobby-hold-character-list-task` so service `0x8a` task `9` can be
held open or completed without editing code.

Runtime with `-lobby-hold-character-list-task=false` and
`EBOOT.d1uidataonly.elf`:

```text
task completion payload = 0100000000000000 0800000000
task object status/result = 2 / 0
cur=0x23 next=0x23
masks=1/1/1
render tag=0x3530
render final result=2
ui tag=0x7b64
DAT_019d75c8=0
screenshot=.d1/screenshots/rpcs3-20260510-051215.png
```

So the corrected type-5 completion is accepted cleanly, but it still collapses
the descriptor to the black-spinner state because the synthetic render/list
entry has no meaningful account/profile/list data. Holding the task open is
useful only as a diagnostic to keep `render final result=1`; it is not the
character-list solution.

## 2026-05-10 05:28 PDT - Slot Target 0 Triggers Service 0x8a/1

The profile/account slot table behind `*(0x01a83e7c)` is tied to Demonware
account indices, not the stage-35 profile-slot index. Runtime inspection showed
the active connected account state at index `0`:

```text
DAT_01907090 = 0x40594b80
FUN_0042c6c8(0) -> 0x40594b84
conn+0x3c4 -> 0x423ed3d0
session+0xc8 = 2
session+0x1d4 = 3
```

Writing slot target id `1` left the updater idle. Writing target id `0` to
`slot+0x08` immediately changed `slot+0x00` to `0` and caused the client to
send service `0x8a`, task `1`:

```text
payload_head =
8a0301100013080000000008000000000800000000130860010000130850000000...
```

The empty type-5 completion is accepted for task `1`, but it only completes the
profile-slot update with the staging object's default data.

Static inspection of the task-1 staging object at `slot+0x5a0`:

```text
vtable                 = 0x012bcbd0
serialize fields blob = 0x0051d254
deserialize fields    = 0x0051d93c
size/helper           = 0x0051e284 / 0x0051e28c
```

The serializer/deserializer use Demonware typed byte-buffer fields beyond the
ones originally implemented locally:

```text
0x07 signed int32
0x0d float32
0x10 null-terminated string
0x13 blob with typed u32 length
```

I added those writers to `internal/demonware/bytebuffer.go` and added full
decrypted `payload_hex` logging for service tasks so the next restart captures
complete task `0x8a/1` and `0x8a/9` request bodies.

Task `0x8a/9` appears to be status-only from the client side:

```text
FUN_007bb6b4 -> FUN_00a27ca4(...)
FUN_00a27ca4 starts task 0x8a/9 but does not call FUN_00a35d0c
```

That means task `9` has no obvious output object attached to parse a result
body into. The data used by task `9` is copied from the local render-list entry
before the task is sent. A live attempt to seed entry key/data qwords and rearm
the stage-35 descriptor still produced the same zero-ish task-9 request after a
reconnect:

```text
8a0309100008091759300a000000000000000009000000000000000000
```

So the remaining blocker is still the real local profile/render-list data
producer, likely the BAP/raw profile objects feeding `FUN_007fd628` and
`FUN_00805288`, not a task-9 response payload alone.

## 2026-05-10 05:35 PDT - Echoing Service 0x8a/1 Profile Body Does Not Populate Character List

With full decrypted service-task logging enabled, service `0x8a` task `1`
emits a typed byte-buffer object after the leading service/task/string fields:

```text
0x00 8a03011000        service 0x8a, task 1, empty string
+0x05 130800000000      blob length 8
+...                    repeated int32/float/string/blob fields
```

The Go lobby server can now run with `-lobby-echo-profile-task=true`, which
returns a type-5 task-completion payload containing result code `0` followed by
the request object's body:

```text
0100000000000000 0800000000 <echoed profile object bytes>
```

The client accepted the encrypted 210/type-5 reply at the wire/task layer, but
the live slot staging fields remained default-like:

```text
slot=0x405a9c40
+0x000=0x00000000 +0x004=0xffffffff +0x008=0x00000000
+0x5a0=0x012bcbd0 +0x5a4=0x01010101
+0x6ac=0 +0x6bc=0 +0x70c=0 +0x790=0
+0x874=0xffffffff +0x878=0
```

The screen stayed on the black spinner:

```text
screenshot=.d1/screenshots/rpcs3-20260510-053217.png
render marker tag=0x3530
render final result=0x2
```

This strongly suggests task `0x8a/1` is not a simple echo/update object and is
not the missing character-list response. The next useful client-side experiment
is to force the normal render-list entry writer `FUN_00805288`, because task
`0x8a/9` copies its request payload out of that local entry before sending.

## 2026-05-10 06:08 PDT - Task 0x8a/1 Schema And Forced Render-Entry Trial

Static tracing corrected the task `0x8a/1` response shape. The first typed
UInt32 in a type-5 completion payload is a `result_count`; a value of `0`
makes the client skip output-object deserialization. The output object for
task `1` is not the large staging object at `slot+0x5a0`. The start path is:

```text
FUN_00bb8e68 -> FUN_00a26de4(..., slot+0x5a0, slot+0x868)
             -> FUN_00a35d0c(task, slot+0x868, 1)
```

`slot+0x868` is a 0x0c-byte object that deserializes one 8-byte blob:

```text
u64le(tx) || 08 01000000 || 08 00000000 || 13 08 08000000 <8 bytes>
```

The server now sends a stable nonzero blob for task `0x8a/1`, and task `0x8a/9`
still completes with result count `0` because it has no attached output
deserializer.

The forced render-entry patch was split into a separate cave to avoid
overlapping the stage-35 update marker cave:

```text
0x0120ef2c: all-slot BAP 0x14 cave return branch
0x01270d04: forced render-entry cave
target     : *(u32*)0x018ea68c + 0x11958
writer     : FUN_00805288(object, 1, 0, key, six_qword_data, 1, 1, 0)
```

The first version targeted `+0x11948`, but runtime showed
`FUN_00317288(1)` returns `*(0x018ea68c)+0x11958`. After correcting that, the
cave executed and populated the expected object:

```text
marker 0x01a72de0 = 0x7f53
marker 0x01a72de4 = 0
object+0x1cf0     = 1
object+0x1cf4     = 1
object+0x1cfc     = 01020304
object+0x1d00     = 05060708
```

The stage-35 data-only seed cave later overwrote the synthetic item qwords.
`--patch-stage35-render-seed-nonzero-qwords` changes those stores from `r11=0`
to `r10=1`; the patched file contains:

```text
0x01213548..0x0121355c = f95f1d40 f95f1d48 f95f1d50 f95f1d58 f95f1d60 f95f1d68
```

With that patch, the task `0x8a/9` request changed from the all-zero object
field to a nonzero value:

```text
before: 8a0309100008091759300a000000000000000009000000000000000000
after : 8a0309100008091759300a010000000000000009000000000000000000
```

The screen still stayed on the black spinner:

```text
screenshot=.d1/screenshots/rpcs3-20260510-060427.png
```

One easy trap: reading `object+0x1d40` with `read32` returns the high word of a
big-endian 64-bit value. A qword value of `1` therefore appears as high word
`0`; the task payload is better evidence that the low word is nonzero.

Additional static tracing explains why only one `0x0a` UInt64 appeared in the
task `0x8a/9` request. `_opd_FUN_003292f4` copies six qwords from
`entry+0x48..0x70` to a stack array, but `FUN_007bb6b4` wraps each entry in a
small object whose serializer is:

```text
FUN_00a21964(buffer, object+0x08)  // qword from stack+0x28, the sixth copied qword
FUN_00a21a24(buffer, object+0x10)  // timestamp/int from FUN_0088a70c()
```

So task `0x8a/9` is a status/check request keyed by a derived list item handle
and timestamp. The remaining blocker is not making all six qwords appear in the
task request; it is making the local render/frontend state accept the entry and
transition from the black loading spinner to a visible list.

## 2026-05-10 06:40 PDT - Natural Render-Record Writer Trial Reaches Return Code 6

The next diagnostic tried to stop hand-building only the final render-list entry
and instead call the natural character-record writer path:

```text
BAP 0x14 all-slot seed cave
  -> synthetic 0xa30-byte character record
  -> FUN_007fd628(0, record, record, 0)
  -> expected normal path calls FUN_00805288(...)
```

One false start placed executable cave code at `0x01706060`. RPCS3 crashed with
an illegal opcode at `0x01706078`. `objdump -p` showed the executable LOAD
segment ends at virtual address `0x01706078`, so caves after that point must be
data-only. The fixed split uses:

```text
0x01270d04  executable code cave
0x0178a3b0  synthetic character-record data
```

With that split the cave executes, but `FUN_007fd628` returns `6` before the
expected entry qwords are populated:

```text
0x01a72de0 = 0x7f53
0x01a72de4 = 0x00000006
```

The task `0x8a/9` request therefore remains the previous single-handle request:

```text
8a0309100008091759300a000000000000000009000000000000000000
```

Static tracing of `FUN_007fd188`, the validator called at the start of
`FUN_007fd628`, shows several ways to return `6`. Known gates include:

```text
profile object +0x7eb8 must be one of 6, 7, 8, 9
FUN_0080f2f8(object+0x64a0) must be true for record+0xa11 != 3
for record+0xa11 == 0 and positive capacity:
  (object+0x6576 & 0x1f) must be zero
  object+0x6572/object+0x6573 must be high enough for the requested count
  object+0x6574 or object+0x6575 must show usable capacity
```

The cave currently seeds `object+0x6570=1`, `+0x6572=3`, `+0x6574=1`, and
`+0x6576=0` before calling `FUN_007fd628`, and runtime reads confirm those
bytes changed:

```text
object+0x6570..0x6577 = 01 2b 03 68 01 00 00 02
```

That still returns `6`, so the next useful step is to instrument
`FUN_007fd188` branch decisions directly instead of adding broader bypasses.
The most likely unknowns are whether the call is validating a different profile
object than the cave seeded, whether `object+0x7eb8` is wrong at that moment, or
whether the synthetic record shape trips a later return-6 path.

For this trial, `--patch-stage35-render-seed-preserve-qwords` was added to NOP
the six qword stores in the stage-35 data-only seed cave. That preserves qwords
written by the natural writer instead of replacing them with zero or one.

## 2026-05-10 07:00 PDT - Natural Render Writer Produces Task-9 Handle 6

`--patch-fun-007fd188-markers` was added to split the return-code-6 cases in
`FUN_007fd188`. The first marked run showed reason `0x7601`: the forced
render-record cave was calling `FUN_007fd628` with `r3=0`, so the validator saw
a null profile/context pointer and failed the state check.

Static tracing clarified that `FUN_00c85d88` is a save-register prologue helper,
not a context getter. `FUN_007fd628` uses its incoming `r3` as the owner/context
object, then derives the render/list object as `context+0x10`. Passing
`*(DAT_018ea68c)+0x11958` therefore made the function treat the render object as
the context and crash once `context+0x7eb8` was forced to state `9`. The cave now
passes `*(DAT_018ea68c)+0x11948`, so `context+0x10` is the observed render/list
object at `+0x11958`.

The static synthetic record blob at `0x0178a3b0` was also not stable. At runtime,
fields such as `record+0x3c` were overwritten by unrelated string/package data,
and `FUN_007fd628` returned `0x15`. The cave now builds the minimal 0xa30-byte
record into scratch RAM at `0x01a73000` immediately before the call.

With those corrections, the cave reaches the after-call marker and
`FUN_007fd628` returns `0x0c` instead of `6`:

```text
0x01a72de0 = 0x00007f53
0x01a72de4 = 0x0000000c
```

The `FUN_007fd188` return-6 marker base `0x01a72e20` did not contain a `0x760*`
tag during this run, so the validator no longer appears to be the immediate
failure. The BSS record looked sane through PINE:

```text
0x01a73000:
00000000 00000001 00000001 01020304
05060708 00000000 00000000 00000000
...
00000000 00000001 00000001 00000000
```

The render/list object at `*(DAT_018ea68c)+0x11958` also showed an entry with the
synthetic key/data, and the next task `0x8a/9` request changed to a nonzero
handle:

```text
8a0309100008091759300a060000000000000009000000000000000000
```

The screenshot after this run was still the black loading screen with the
lower-right activity mark:

```text
screenshot=.d1/screenshots/rpcs3-20260510-070224.png
```

The next blocker is therefore the later `FUN_007fd628` return path that produces
`0x0c`, or the frontend state that should consume the entry after the local
writer produces handle `6`. Instrumenting the `0x0c` return path is the next
highest-signal client-side step.

## 2026-05-10 07:17 PDT - Return-0x0c Split: Table Key Collides Early

Static tracing of the natural caller at `0x007b550c` showed the real call shape
for `FUN_007fd628`:

```text
r3 = profile/context object
r4 = selected_record + 0x20
r5 = selected_record
r6 = *(selected_record + 0xc18)
```

The synthetic render-record cave was adjusted to match this shape by passing
`record+0x20` as `param_2` and `record` as `param_3`. It also tried to satisfy
the final lookup helper's special key path by setting `record+0x12 = 0xfffe`,
`record+0 = 0`, and copying the runtime table key from `DAT_018d95e8+0x18`
into `record+0x2c`.

That still produced the same visible result:

```text
after-call marker: 0x01a72de0 = 0x00007f53
return code:       0x01a72de4 = 0x0000000c
task 0x8a/9:       ... 0a0600000000000000 ...
screenshot:        .d1/screenshots/rpcs3-20260510-071236.png
```

`--patch-fun-00804bcc-markers` was then added at `0x00804d80`, the final
`FUN_00804bcc` return site, to capture the computed lookup key and active slot
state at `0x01a72e80`. In the marker run, `0x01a72e80` did **not** contain tag
`0x84bc`, even though `FUN_007fd628` still returned `0x0c`:

```text
0x01a72de0 = 0x00007f53
0x01a72de4 = 0x0000000c
0x01a72e80 = random-looking data, not 0x000084bc
```

This splits the `0x0c` cases: with the table-derived key variant, the function
does not reach the final `FUN_00804bcc` lookup. The earlier duplicate check is
the active branch:

```text
lVar4 = FUN_00804a78(context+0x10, param2+0x0c)
if lVar4 != -1:
    local_c0 = 0x0c
```

So the table-derived key collides with an existing list slot. The prior
unique-key variant avoided this early duplicate and likely hit the later final
lookup miss instead. The next useful experiment is either:

```text
1. restore the unique raw key path and use the FUN_00804bcc marker/patch there
2. instrument FUN_00804a78 directly to identify the colliding slot/key
3. add a diagnostic-only bypass for the duplicate branch to see the next local
   gate after the synthetic writer succeeds
```

## 2026-05-10 07:30 PDT - Final-Lookup Bypass Lets Writer Continue, But Frontend Still Waits

Added `--patch-fun-007fd628-final-lookup-bypass` for the unique-key synthetic
record path. This patch intercepts the later `FUN_00804bcc` miss in
`FUN_007fd628`: when the final lookup would set local error `0x0c`, it records a
marker at `0x01a72f20`, reuses the slot index just written, and jumps back to the
original success path.

Runtime with the bypass plus stage-35/UI markers:

```text
task 0x8a/9 request:
8a0309100008091759300a060000000000000009000000000000000000

task 0x8a/9 empty completion:
01000000000000000800000000

stage35 marker 0x01a72c20:
0000353c 405dc548 405dc538 405dc548 00000001 00000001 00000000 12b7e950
00000001 019ba530 00000000 ffffffff 423ec580 00000000 00000002 405dc548

ui marker 0x01a72d80:
00007b64 30591709 00000001 d0113260 00000001 00000000 00000000 00000000
d0113190 423ec580 00000001 423ec580

writer after-call marker:
00007f53 00008b70 9c0906a9 eb0e363f

final-lookup bypass marker:
00007f0c 00000001 00000002 405dc548 01a73000 00000000 00000000 00000000

screenshot:
.d1/screenshots/rpcs3-20260510-072947.png
```

Interpretation:

- The writer no longer returns local error `0x0c`; the after-call marker recorded
  `0x8b70` instead.
- The bypass fired for render/list object `0x405dc548`, synthetic record
  `0x01a73000`, and slot index `1`.
- The character-list UI builder reached its final marker `0x7b64`, with key
  `0x30591709`, count `1`, and stored task/object pointer `0x423ec580`.
- The stage-35 render/list descriptor reached final marker `0x353c`, but final
  result was `2` after the accepted empty task completion.
- The screen still stayed on the black loading spinner with the lower-right
  activity mark.

Conclusion: the current synthetic local entry is now accepted far enough to
create the service `0x8a/9` task object and run the render descriptor to
completion. The remaining blocker is not just the `FUN_007fd628` local error.
It is either the real result/side effect expected after the character-list task,
or a frontend/session state that should attach the visible character-list UI
after the local task object completes.

The next useful experiments are:

```text
1. rerun this exact build with -lobby-hold-character-list-task=true now that the
   writer bypass is active, to split "task completed too empty" from "task
   pending forever"
2. instrument FUN_007bb894 / FUN_007baee4 around DAT_019d75c8 and the result-2
   path, since this is now the render descriptor's final state after task 9
3. instrument or force the frontend attach path from FUN_00818bb0, because the
   local list/task path is now present but the visible UI still does not attach
```

## 2026-05-10 07:35 PDT - Holding Task 9 With Writer Bypass Still Waits

Reran `EBOOT.d1funmark.elf` with the same final-lookup bypass and
`-lobby-hold-character-list-task=true`.

The client emitted the same service `0x8a` task `9` request with handle `6`, and
the server held it open:

```text
8a0309100008091759300a060000000000000009000000000000000000
```

Markers while the task was still pending:

```text
stage35 marker 0x01a72c20:
0000353c 405dc548 405dc538 405dc548 00000001 00000001 00000000 12b7e950
00000001 019ba530 00000000 ffffffff 423eb2e0 00000001 00000001 405dc548

ui marker 0x01a72d80:
00007b64 30591709 00000001 d0113260 00000001 00000000 00000000 00000000
d0113190 423eb2e0 00000001 423eb2e0

writer after-call marker:
00007f53 00008b70 9c0906a9 eb0e363f

final-lookup bypass marker:
00007f0c 00000001 00000004 405dc548 01a73000 00000000 00000000 00000000

screenshot:
.d1/screenshots/rpcs3-20260510-073455.png
```

Compared with the empty-completion run, holding the task keeps the descriptor in
the expected in-progress state:

```text
render pending-result marker = 1
render final result          = 1
ui task object               = 0x423eb2e0
```

The screen still stayed on the black spinner. This splits the blocker: the
client is not merely losing the UI because the empty task-9 completion arrives
too early. With the local entry accepted and task 9 pending, the visible
frontend still does not attach.

Next focus: `FUN_00818bb0` / frontend attach state, or the upstream profile/UI
record that should make that attach path run naturally.

## 2026-05-10 07:41 PDT - Active Stage35 Says Frontend Ready, Still No Visible List

`EBOOT.d1funmark.elf` already contains both the mode-7 frontend attach gate
bypasses and `--patch-stage35-active-post-update-markers`; attempting to apply
those flags on top of it reported every patch as already present.

Reran with `-lobby-hold-character-list-task=false` and read the active
stage-35 marker block that was missed in the previous run:

```text
task 0x8a/9 completion:
01000000000000000800000000

stage35 render marker 0x01a72c20:
0000353c 405dc548 405dc538 405dc548 00000001 00000001 00000000 12b7e950
00000001 019ba530 00000000 ffffffff 423eb2e0 00000000 00000002 405dc548

stage35 active marker 0x01a72d20:
000035a9 018ec600 01000000 00000001 00000000 6e6b06e7 fed41b76 00000000
ffffffff 00000000 f9b9df6f ffffffff 00000000 018ec600 00000001 a1d1937e

frontend globals 0x01a04c88:
01000001 00000000 00000000 00000ad4 00000007 00000000 00000000 00000000

bootflow manager:
mgr=0x4074b6a0 cur=0x23 next=0x00 param=0xffffffff

screenshot:
.d1/screenshots/rpcs3-20260510-074115.png
```

Marker interpretation:

- Stage 35 reaches the active render/UI registration marker `0x35a9`.
- The active final-ready result at `0x01a72d58` is `1`, so
  `FUN_00819534()` is satisfied in this build.
- The frontend globals show attached/enabled bytes at `0x01a04c88` and
  `0x01a04c8b`, and mode `7` at `0x01a04c98`.
- The render descriptor still ends at result `2` after task-9 completion.
- The bootflow manager remains parked at stage `0x23`.

Conclusion: the current blocker is no longer the simple frontend attach gate.
The client has a local character-list task, render descriptor completion, and
forced mode-7 frontend readiness, but the visible character-list UI does not
appear. The next target should be either:

```text
1. the stage-35 state/descriptor owner after render result 2, to learn why
   manager stage 0x23 does not hand off
2. the task-9 completion semantics, despite the lack of a known output object
3. richer synthetic character/profile record contents consumed by the frontend
   after FUN_007fd628/FUN_00805288
```

## 2026-05-10 07:53 PDT - Restoring Final Handoff Moves Manager, But Loops Task 9

Static RE of the active stage-35 owner clarified that render descriptor result
`2` is not itself a bootflow transition. The descriptor scheduler only marks
the bit at `stage35+0x68` done. The actual handoff is the final block in the
active stage-35 tick:

```text
0x00329294  bl FUN_00819534
0x00329298  cmpwi r3,0
0x0032929c  beq 0x003292c0
0x003292a0  li r3,0
0x003292a4  li r4,0x1a
0x003292a8  li r5,0x39
0x003292ac  bl FUN_00320358
0x003292b0  li r3,0x18
0x003292b4  li r4,0x39
0x003292b8  li r5,0
0x003292bc  bl FUN_003204a8
```

`EBOOT.d1funmark.elf` still had `--patch-stage35-suppress-final-handoff`
applied at `0x0032929c`, which explains why the previous run was parked at
manager stage `0x23` even though `FUN_00819534()` returned `1`.

Added `--patch-stage35-restore-final-handoff` to `tools/patch_eboot.py` and
generated `EBOOT.d1handoff.elf` from the current funmark build. This restores
`0x0032929c` from unconditional branch `48000024` back to the original
conditional `41820024`.

Runtime result:

```text
task 0x8a/9 request, repeated continuously:
8a0309100008091759300a060000000000000009000000000000000000

stage35 render marker 0x01a72c20:
0000353c 405dc548 405dc538 405dc548 00000001 00000001 00000000 12b7e950
00000001 019ba530 00000000 ffffffff 423ec950 fbd44c65 00000001 405dc548

stage35 active marker 0x01a72d20:
000035a9 018ec600 01000000 00000001 00000000 6e6b06e7 fed41b76 00000000
ffffffff 00000000 f9b9df6f 0000001a 00000000 018ec600 00000001 a1d1937e

ui marker 0x01a72d80:
00007b64 30591709 00000001 d0113260 00000001 00000000 00000000 00000000
d0113190 423ec950 00000001 423ec950

writer after-call marker:
00007f53 00008b70 9c0906a9 eb0e363f

final-lookup bypass marker:
00007f0c 00000001 00000004 405dc548 01a73000 00000000 00000000 00000000

bootflow manager:
mgr=0x4074b6a0 cur=0x19 next=0x00 param=0xffffffff

screenshot:
.d1/screenshots/rpcs3-20260510-075030.png
```

Interpretation:

- Restoring the handoff is real progress: manager current stage changes from
  `0x23` to `0x19`.
- The restored path also reintroduces an activity/stage loop that continuously
  emits the same `0x8a/9` character-list task with handle `6`.
- The active marker's activity result field changed to `0x1a`, so
  `FUN_00320438(0)` now sees the requested activity state after the handoff.
- The next highest-signal probe is around the final handoff calls themselves,
  especially whether `FUN_003204a8(0x18,0x39,0)` stores manager
  `+0x128=0x18` and `+0x12c=0x39` before the manager consumes or clears it.

Next focus: use `--patch-transition-helper-probe` or add a narrower stage-35
handoff marker around `0x003292ac`/`0x003292bc`, then decide whether the next
blocker is the handoff store or the stage-24/stage-25 consumer.

## 2026-05-10 08:58 PDT - Param-39 Stage24 Wait Is Real; First-Keepalive Trigger Was Too Late

Generated and tested several derived handoff builds from `EBOOT.d1handoffmark.elf`:

```text
EBOOT.d1park35.elf
  --patch-stage35-suppress-activity-handoff
  --patch-stage35-final-activity-only

EBOOT.d1singlehandoff.elf
  --patch-stage35-suppress-activity-handoff

EBOOT.d1stage24wait.elf
  --patch-stage24-restore-ui-mask-wait

EBOOT.d1stage24orig.elf
  --patch-stage24-restore-ui-wait

EBOOT.d1param39wait.elf
  --patch-stage24-param39-mask-wait

EBOOT.d1param39sync.elf
  --patch-stage24-param39-mask-wait
  --patch-stage24-restore-ui-sync
```

The important split is:

- `d1singlehandoff` lets the final `FUN_003204a8(0x18,0x39,0)` handoff run and
  immediately loops through stage 24/35, reissuing service `0x8a` task `9`.
- `d1param39wait` and `d1param39sync` stop the task-9 flood by restoring the
  original stage-24 UI mask wait only when `stage24+0x494 == 0x39`.
- `d1park35` proves the final activity setter alone is not enough to show the
  list; suppressing the final manager handoff parks after the render path.

One false lead: the first `d1param39sync` trial used:

```text
-bap-push-trigger first-keepalive
-bap-push-cadence per-trigger
```

That run never reached BAP keepalive `0xfa`; it only reached `0x79` and `0x12e`,
so no synthetic profile/character pushes were sent. Retesting with:

```text
-bap-push-trigger post-nat
-bap-push-cadence burst
```

sent all six current synthetic BAP pushes immediately after the `0x12e` NAT
report and still parked at the same stage-24 param-39 mask wait:

```text
stage35 render marker:
0000353c 405dc548 405dc538 405dc548 00000001 00000001 00000000 12b7e950
00000001 019ba530 00000000 ffffffff 423eb2e0 fbd44c65 00000001 405dc548

stage35 active marker:
000035a9 ... ffffffff ... ffffffff ... 018ec600 00000001 ...

manager:
cur=0x18 current_param=0x39 req=0x18 req_param=0x39

stage24:
+0x494=0x39 +0x498=0x19 +0x49c=0
+0x470/+0x474 desired = 00001800 6c7de7ef
+0x480/+0x484 current = 00001000 047da587
```

So the corrected BAP trigger gets the client to the natural character-list
render/task path, but the UI mask still does not settle. A live proof copied
`stage24+0x470/+0x474` to `+0x480/+0x484`; the values stayed matched in memory,
but the manager did not consume a new request. Writing manager `+0x128/+0x12c`
directly to `0x19/0x39` also did not advance in that parked run. Treat this
PINE proof as inconclusive for the code path; file-level instruction patches
remain more reliable than late data writes.

Retesting `d1singlehandoff` under the corrected post-NAT/burst server confirmed
that forcing stage 24 through the param-39 wait is too broad:

```text
first task 0x8a/9 completed normally
subsequent task 0x8a/9 requests held after completion limit 1
held counts: 1000, 2000...
RPCS3 paused on PPU trap
screen: "The PS3 application has likely crashed"

transition marker:
0x01a72b40 = 00329704 00000023 00000000 ...

manager:
cur=0x23 req=0x23 req_param=0
```

`0x00329704` is the epilogue after the stage-34 timer handoff block calls
`FUN_00320ba8(0x23)`. The trap itself logged at `0x00a1dd58`. This looks like
the forced stage24 path amplifying an invalid activity/list loop rather than a
valid route to character select.

Next focus:

```text
1. keep post-nat/burst for BAP trials; first-keepalive can be too late
2. do not force param-39 stage24 through globally
3. instrument the UI mask producer around 0x00d26a40 / stage24+0x470..0x484,
   or identify which frontend/content bits map to desired mask 0x1800:6c7de7ef
4. continue treating task 0x8a/9 as status-only unless a task-9 output object
   is found
```

## 2026-05-10 11:08 PDT - Clean Baseline Reframed at Stage 18

Reset to the clean bring-up goal: keep only the minimal structural patches and
avoid diagnostic bootflow skips. The current clean EBOOT is generated with:

```text
--ca-cert .d1/certs/d1-local.crt
--patch-demonware-auth
--patch-content-manifest-signature
--patch-content-manifest-defaults
```

Clean fixes now confirmed:

- Stage 8 no longer needs runtime memory writes. `--patch-content-manifest-defaults`
  seeds the engine-config defaults for `https://www1.signon.deadorbit.net/m`
  and secondary token `d1-local-config`.
- Stage 17 (`bootflow:package_registration`) is cleared by server manifest data.
  Package entries need field 4 as a varint containing the package header
  qword at local package header offset `+0x08`; encoding it as fixed64 makes the
  raw manifest parse fail. Locale variants also have duplicate package IDs, so
  the manifest now emits one selected locale package per ID. The latest `/m`
  response emits 163 package entries.

Latest no-push clean runtime:

```text
SignOn -> bdAuth -> lobby auth -> GET /m
stage 17 package_registration -> stage 18 bap_signin -> stage 19 investment_signin
stage 19 local state reaches 7, then manager enters stage 24 cleanup
stage24+0x494 observed as 0xa1 in the no-response BAP id 0x0a run
```

BAP observations from the clean stage-18 pass:

- The client sends encrypted BAP ids `0x79`, `0x12e`, then `0x0a`. The server
  correctly answers `0x79 -> 0x7a` and `0x12e -> 0x12f`.
- A status-only experiment replying to `0x0a` with `0x0b` is wrong. Static table
  `0x0041501c` indexes parser pointers at `0x0175fba8`, and entries for
  `0x0a`/`0x0b` are zero. Runtime disconnected immediately after the `0x0b`
  response and cleaned up with `stage24+0x494 = 0xa0`. That server change was
  reverted.
- Starting the server with `-bap-push-mode direct-bootstrap-valid
  -bap-push-trigger post-nat` on the clean EBOOT is also not a clean fix. The
  server sends pushes `0x1b`, `0x09`, `0x7b`, and `0x12d` immediately after the
  `0x12e` NAT response; the client disconnects before sending `0x0a`, stage 19
  is not entered, and cleanup again uses param `0xa0`.

Current clean blocker:

```text
Stage 18 reaches substate 0x15 and stage18+0x34 can become 3, but a stage-18
cleanup request with param 0xa0/0xa1 is still queued/consumed around the BAP
connection workflow. The next high-signal target is the real contract around
0x00414af8, 0x0041481c, 0x00414540, and the stage-18 cleanup calls at
0x0032abf0/0x0032acb4, not more stage skips.
```

## 2026-05-10 11:32 PDT - Stage 19 Is The First Clean Blocker

Rerunning the clean baseline with no BAP push mode showed that stage 18 is not
the first remaining blocker anymore. The client clears SignOn, bdAuth, lobby
auth, `/m`, package registration, and BAP sign-in, then enters decimal stage 19
(`bootflow:investment_signin`). Stage 19 reaches local substate `7` and
aux/state field `+0x34 == 2`, waits for roughly eight seconds, then enters
cleanup with `stage24+0x494 = 0xa1` and `stage24+0x498 = 4`.

The blocking stage-19 branch is:

```text
0x0032cf44 stage-19 tick
  state+0x30 != 7 -> 0x0032cca4 substate worker
  state+0x34 == 3 -> success path at 0x0032d0dc
  state+0x34 == 2:
    timeout >= engine_config+0x122c -> FUN_00320bd0(0x18, 0xa1)
    FUN_00294a54(investment_table) != 0 -> FUN_00320bd0(0x18, 0xa7)
    FUN_00294a5c() && FUN_004249d8() && profile predicates -> state+0x34 = 3
```

`FUN_00294a5c` scans the investment/sign-in table at `DAT_018da7cc+4` and
requires the selected entry to have status byte `3` plus a nonzero qword at
entry `+0x10`. The clean run keeps that table empty.

Two focused one-push trials were run at `-bap-push-trigger first-keepalive`
with RPCS3 launched under `ulimit -n 4096`:

```text
-bap-push-mode direct-7b-type4-snapshot
-bap-push-mode direct-7b-type4-childschema-full
```

Both pushes were accepted at the socket level. Both changed the first
investment entry status byte from `0` to `2`, but neither filled entry `+0x10`
or promoted the entry to status `3`; both still timed out through cleanup
`0xa1`. This narrows the stage: BAP `0x7b` parent snapshots create/prepare the
investment entry, but the missing server message is the later promotion/update
path.

The likely promotion helper is `0x00295794`, reached from callback
`0x00bb8a40`. When that callback receives a payload whose first byte is `0`,
and an existing entry is already in state `2`, it builds a replacement row with
status `3`, stores a qword from the message at row `+0x10`, and calls
`0x00295588`. The next clean target is to identify which server-originated
BAP/raw message uses the `0x00bb8a40 -> 0x00295794` callback and encode that
message, not to force stage 19.

One runtime hygiene note: an attempted `0xa1` push trial did not reach BAP
because RPCS3 hit `sys_fs_open` `errno=24` (`Too many open files`). Launch
future RPCS3 runtime passes with a higher descriptor limit:

```sh
ulimit -n 4096; python3 tools/rpcs3ctl.py start --boot-path "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.d1stage8config.elf"
```

## 2026-05-10 - BAP `0x0a` Same-ID Response Trial Prep

Static follow-up on the clean stage-19 blocker found that the client-generated
encrypted BAP `0x0a` request is backed by a real parser object, not by the
simple status-response map used for `0x79 -> 0x7a`, `0xfa -> 0xfb`, and
`0x12e -> 0x12f`.

Relevant mapping:

```text
0x00414fb4..0x00415010 registers parser objects from 0x0175faf4
id 0x0a object 0x01906790
vtable 0x012b9a18
slot0 OPD 0x01728650 -> 0x000eaef8 returns 0x0a
slot2 OPD 0x01728660 -> 0x00419f20 request encoder
slot3 OPD 0x01728668 -> 0x00419f54 response decoder
```

`0x00429df8` explicitly builds the outgoing `0x0a` payload. The generic
response path parses incoming responses using the parser for the received id,
so the next controlled server trial is same-id `0x0a`, not `0x0b`.

Code change:

```text
internal/bap.Server.ZeroAResponse
cmd/d1-server -bap-0a-response echo|zero16|off
```

The initial default was `echo`, but the runtime trials below made the response
path opt-in (`off` by default). `go test ./...` passes after this change.

Runtime result with `-bap-0a-response echo`:

```text
client sent encrypted id 0x0a context 3 payload_len 47
server replied encrypted id 0x0a context 3 payload_len 47
client immediately closed BAP and lobby
visible error: centipede
stage 24 fields: +0x494 = 0xa0, +0x498 = 4
```

Runtime result with `-bap-0a-response zero16`:

```text
client sent encrypted id 0x0a context 3 payload_len 47
server replied encrypted id 0x0a context 3 payload_len 16
client immediately closed BAP and lobby
visible error: centipede
stage 24 fields: +0x494 = 0xa0, +0x498 = 4
```

Conclusion: same-id `0x0a` is still the likely response-id direction, but the
payload is a structured response, not an echo and not an all-zero 16-byte body.
Leave `-bap-0a-response off` for clean baseline trials so the client reaches the
stage-19 `0xa1` blocker again.

## 2026-05-10 12:22 PDT - Raw Investment Handler Mapping

Static tracing found that the constructor near strings
`investment_user_manager` and `investment_presence_manager` registers raw
message IDs `0x24` and `0x2b`:

```text
0x00295b60 raw id 0x24 -> object 0x018da7d8
0x00295b70 raw id 0x2b -> object 0x018da7dc
```

The raw `0x24` parser wrapper uses schema pointer `*(0x017ba7d8)` and the raw
`0x2b` wrapper uses `*(0x017ba7dc)`. The investment callback at `0x00bb8a40`
receives already-decoded span/pointer pairs for schemas associated with
`*(0x017ba7b8)` / `*(0x017ba76c)`, then calls `0x00295794` when
`FUN_0028d1d0(DAT_018da7cc)` succeeds.

`0x00295794` is now the best-understood clean promotion helper for stage 19:
message type `0` scans existing status-`2` investment rows, validates the
incoming selected identity, writes a qword from `message+0x08` to row `+0x10`,
promotes the row status to `3`, and publishes the update. Message type `4`
sets manager byte `+0x12d`, which would drive cleanup `0xa7`, and other
nonzero types set byte `+0x12c`.

The next clean target is to identify the network/BAP carrier that reaches this
raw handler naturally. Do not replace this with a broad stage-19 skip.

## 2026-05-10 12:22 PDT - BAP `0x0a` Token Trial Failed

Added a diagnostic `-bap-0a-response token1f7-zero8` mode that replies to the
client's encrypted same-id BAP `0x0a` request with:

```text
01 f7 00 00 00 00 00 00 00 00
```

Runtime with `direct-7b-type4-snapshot` delayed until first keepalive showed
the client sent encrypted `0x79`, `0x12e`, and `0x0a`; the server replied with
same-id `0x0a` context `3`, payload length `10`; the client immediately closed
BAP and lobby before any `0xfa` keepalive. The visible screen showed
`centipede`, and the manager was already in stage `24`.

Conclusion: the token-plus-zero payload is semantically invalid, just like the
older `echo` and `zero16` trials. Keep `-bap-0a-response off` as the clean
baseline until the real `0x0a` response structure is identified.

## 2026-05-10 12:41 PDT - Promotion Schemas Are Not Known 0x7b Children

Corrected the schema-global addresses from the raw/investment mapping:

```text
raw 0x24 wrapper:
  *(0x017ba7d8) -> object 0x01a3f9a8 -> token 0x99038e11

raw 0x2b wrapper:
  *(0x017ba7dc) -> object 0x01a3f9b8 -> token 0xdd7caa75

promotion callback 0x00bb8a40:
  *(0x017ba7b8) -> object 0x01a3f548 -> token 0x72a170b6
  *(0x017ba76c) -> object 0x01a3ed58 -> token 0xae1df3a3
```

Started RPCS3 briefly without the private server, read the live BAP table
pointer `*(0x019068c4) = 0x700c7400`, scanned the `0x0041b928` child-class
descriptors for parent IDs `0..15`, then stopped RPCS3. The known
type4/class2 schema object resolved as expected:

```text
parent 1 class 2 -> token 0x264e4bef
parent 4 class 2 -> token 0x264e4bef
```

The promotion-related tokens `0x72a170b6`, `0xae1df3a3`, and raw-`0x24` token
`0x99038e11` were not present in those BAP `0x7b` child-class descriptors.
This makes a plain `0x7b` child payload an unlikely carrier for the stage-19
promotion callback. The next static target is the raw/app dispatch path that
delivers descriptor-table callbacks like `0x00bb8a40`, not another stage skip.

## 2026-05-10 13:14 PDT - Raw Queue and Promotion Dispatch Table

Corrected the raw event jump table address. The earlier `0x011db478` note was
off by `0x10000`; the actual table used by `0x001e3054` is:

```text
0x001e30d4 table base 0x011cb478
0x001e30ec dispatch through 0x00262a80
0x001e30f4 consume/free without raw dispatch
```

This table routes event/raw IDs `0x24` and `0x2b` to `0x001e30ec`, confirming
they can reach the registered investment objects. BAP pushes do not simply
arrive as these raw IDs: `0x0051bdf4` queues simulation event `0x12`, which is
handled by the BAP event path and applied through
`0x00824f60 -> 0x00417270`.

Static data search found the promotion callback as a generated
schema/dispatch-table callback:

```text
0x0174fc88 OPD -> 0x00bb8a40
0x0125d290 row: token 0xcd5140f9, flags 0x03000001, callback OPD 0x0174fc88
0x01781f18 variant table includes entry 18 -> fields at 0x0125d278, count 3

entry 18 fields:
  0x0125d278 token 0xcd5140f9 -> 0x000a62a0
  0x0125d288 token 0xb114e44c -> 0x00bb89a8
  0x0125d298 token 0xcd5140f9 -> 0x00bb8a40
```

This explains why the known BAP `0x7b` child-token scan did not find the
promotion schemas: the callback appears to belong to a generated notification
dispatch table. The next RE target is the code that walks the
`0x01781f18`/`0x0125d278` table so we can identify the BAP/app carrier and
payload shape cleanly.

Added non-default server push mode
`direct-7b-type4-snapshot-a1-emptyblob` for one focused carrier probe. It sends
the known `0x7b` type-4 snapshot first, then a parser-valid empty BAP `0xa1`
kind-2 variable blob:

```text
02 00 00 00 00 00 00 00 00
```

`go test ./...` passes after adding the mode. This is not treated as a fix; it
is a runtime check for whether `0xa1` reaches the BAP app/update machinery
without disconnecting after the stage-19 row has been prepared.

## 2026-05-10 - `0xa1` Empty-Blob Runtime Probe

Ran the clean baseline EBOOT with:

```text
-bap-push-mode direct-7b-type4-snapshot-a1-emptyblob
-bap-push-trigger first-keepalive
-bap-push-cadence burst
-bap-push-delay 250ms
```

RPCS3 was launched with `ulimit -n 4096` and the clean
`EBOOT.d1stage8config.elf`. The server observed the usual clean sequence:

```text
POST /SignOn
POST /auth/
Demonware lobby auth
GET /m
BAP 0x19 login
BAP 0x79 -> 0x7a
BAP 0x12e -> 0x12f
BAP 0x0a request, no response
BAP 0xfa -> 0xfb first keepalive
```

Immediately after the `0xfa` keepalive, the server sent the configured pushes:

```text
seq 1: BAP 0x7b, payload_len 25
seq 2: BAP 0xa1, payload_len 9, payload 02 00000000 00000000
```

The client did not show an immediate parser-style disconnect when the empty
`0xa1` blob arrived, but it still closed BAP/lobby about 4.5 seconds later and
displayed the visible error code `chicken`. PINE was still readable after the
disconnect and showed the same stage-19 timeout shape:

```text
manager current/request = 0x18 / 0x18  # decimal 24 cleanup
manager request param   = 0x000000a1
stage18 +0x30/+0x34     = 0x15 / 0x03
stage19 +0x30/+0x34     = 0x07 / 0x02
stage24 +0x48c/+0x494/+0x498 = 0x02 / 0x000000a1 / 0x00000004
```

Conclusion: the empty `0xa1` variable blob is not the missing promotion/update
payload. It can stay as a diagnostic mode, but the next useful work is still to
map the generated notification/table walker that reaches
`0x00bb8a40 -> 0x00295794`.

One caveat from this run: the final investment row dump was invalid because the
poll script dereferenced `DAT_018da7cc` before adding `+4`. Do not use that row
snapshot as evidence for entry status or `entry+0x10`; rerun with the corrected
table expression if row contents matter.

## 2026-05-10 - BAP Dispatch Static Lead

Follow-up static work on the generated promotion table found the initializer and
a likely upstream BAP dispatch path:

```text
0x00885ff8 fills generated table 0x01781f18
0x0125d310 descriptor: table=0x01781f18, count=0x15
0x0088617c passes descriptor 0x0125d310 to 0x0010df8c
```

The promotion callback row from the previous note is therefore part of a larger
generated descriptor/table registration, not a one-off hard-coded BAP handler.

The BAP layer has generic parser/state dispatchers that are now the best lead:

```text
0x0051b908 -> 0x0051cc98
0x0051b97c -> 0x0051cd48
0x0051b9d8 -> 0x0051ce6c
```

The middle path is especially interesting:

```text
0x0051b97c validates/looks up parser state for message id at payload+0
0x0051cd48 extracts several decoded spans
0x0051ce58 calls 0x0086c154(object+0x20, span_a, span_b, span_c)
0x0086c154 dynamically calls a generated callback through *(0x0176c1f0)
```

Sibling helper `0x00886190` is the only direct caller path that reached the
known generated callback selection helper during this pass:

```text
0x0051cd30 -> 0x00886190
```

The unresolved piece is the id-to-entry map for the larger parser/object table
initialized by `0x0051b460` at `0x0190ad84...` and indexed through
`0x0051b448` / `0x01760194`. Finish that mapping before adding new server
payload guesses; it should identify which BAP id/parser vtable owns the
`0x0051b97c -> 0x0051cd48 -> 0x0086c154` route.

## 2026-05-10 13:26 PDT - BAP `0x0a` Parser Correction And Runtime Check

Mapped the larger BAP parser/object table initialized by `0x0051b460` and
indexed through `0x0051b448` / `0x01760194`. Entries `0` and `1` are the
important `0x0a` family rows:

```text
idx 00: objptr 0x0190ad88, vtable 0x012bc9a0
  id slot -> 0x000eaef8 returns 0x0a
  response/dispatch helpers -> 0x0051b908, 0x0051b97c, 0x0051b9d8
  sibling id slot -> 0x000614a0 returns 0x0b

idx 01: objptr 0x0190ad84, vtable 0x012bc968
  id slot -> 0x000eaef8 returns 0x0a
  response/dispatch helpers -> 0x0051b908, 0x0051b97c, 0x0051b9d8
  sibling id slot -> 0x000614a0 returns 0x0b
```

This makes the same-id `0x0a` parser path a real route into the generic
decoded-span dispatch machinery:

```text
0x0051b97c -> 0x0051cd48 -> 0x0086c154
0x0051cd48 decodes spans using 0x00410fa0, 0x00411048,
and schema *(0x017ba71c).  Earlier notes that said 0x017ca71c were off by
0x10000.
```

The full larger-table pass also identified nearby BAP ids:

```text
idx 02 id 0x06/0x07    idx 04 id 0xa1/0xa2
idx 08 id 0x6e/0x70    idx 15 id 0x12/0x13
idx 20 id 0x28/0x12e/0x12f
```

The exact payload shape for `0x0a` is still not solved. Static inspection of
`0x00b4e444` shows the response decoder consumes a bitstream and only writes a
16-byte decoded result after successful schema decode; that 16-byte object is
not necessarily the wire format. I temporarily added a narrow diagnostic server
mode based on the hypothesis that the outgoing request payload had a 16-bit
encoded-length prefix. Runtime disproved that hypothesis, and the diagnostic
mode was removed again: the actual encrypted request payload begins with
schema/token `0x01f7`, not a length.

Runtime command used the clean EBOOT, `-bap-0a-response strip-len-echo`, and a
single delayed `direct-7b-type4-snapshot` push. The server observed:

```text
BAP 0x79 -> 0x7a
BAP 0x12e -> 0x12f
BAP 0x0a context 3 payload_len 47
payload = 01 f7 52 50 43 53 33 5f 37 4b 43 4a 30 55 49 55 63 55 ...
diagnostic rejected response because 0x01f7 != len(payload)-2
BAP 0xfa -> 0xfb
sent delayed BAP 0x7b type-4 snapshot
client disconnected about 4.8s later
```

Conclusion: the useful new fact is the actual `0x0a` request is a structured
`0x01f7` object containing the local session/profile label
(`RPCS3_7KCJ0UIUcU`) and trailing packed data. Future `0x0a` work should
identify the expected `0x01f7` response object rather than echoing or trimming
the request.

## 2026-05-10 13:35 PDT - Promotion Callback Address Corrections

Cleaned up two static-analysis mistakes in the stage-19 promotion notes:

```text
0x00bb8a40 first schema global:
  raw instruction bytes show lis r5,0x17b; lwz r5,-0x5848(r5)
  effective address is 0x017aa7b8, not 0x017ba7b8
  *(0x017aa7b8) -> object 0x01a22078

0x00bb8a40 second schema global:
  lis r4,0x17c; lwz r4,-0x5894(r4)
  effective address is 0x017ba76c
  *(0x017ba76c) -> object 0x01a3ed58
```

`0x00bb89a8` is likely the setup/copy callback in the same generated entry. It
decodes an identity object and a `*(0x017ba76c)` object, then copies six qwords
from the first decoded object into the second object's `+0x08..+0x30` fields.
`0x00bb8a40` later decodes a message-body object through `*(0x017aa7b8)` and
passes that body plus the six identity qwords from the `*(0x017ba76c)` object
into `0x00295794`.

The generated entry-18 field order was also corrected from raw `pxw` at
`0x0125d278`:

```text
0x0125d278: OPD 0x0174fc78 -> 0x000a62a0, token 0xb114e44c, flags 0x01000001
0x0125d288: OPD 0x0174fc80 -> 0x00bb89a8, token 0xcd5140f9, flags 0x03000001
0x0125d298: OPD 0x0174fc88 -> 0x00bb8a40, token 0xcd5140f9, flags 0x03000001
```

Older references to `0x017ba7b8` or to entry 18 having
`0xcd5140f9`/`0xb114e44c` in the opposite order should be treated as stale.
The next static target remains the generated dispatch/table walker that invokes
the `0x00bb89a8` then `0x00bb8a40` pair from a decoded BAP/app payload.

## 2026-05-10 13:55 PDT - BAP `0x0a` Generated-Message Path

Static tracing of the clean `0x0a` lead now ties the live request payload to
the generated schema/message machinery rather than to a simple status reply.

`0x00412044` is the local path that prepares the `0x1f7` object used by the
observed live BAP `0x0a` request:

```text
0x00412090 li r5,0x1f7
0x00412094..0x004120a4 lookup/allocate the generated message token
0x004120b8 calls 0x00414540
0x0041214c..0x00412194 calls 0x0028c610 and then 0x00414da4
```

The helper at `0x00b5f70c`, called at the start of `0x00412044`, uses schema
global `*(0x017aa7b4)`:

```text
0x00b5f71c lis r5,0x17b
0x00b5f730 lwz r27,-0x584c(r5)  => 0x017aa7b4
0x00b5f744 lwz r27,4(r27)
...
0x00b5f7f0..0x00b5f81c copy 0x30 bytes from the local object into the outgoing object
```

That explains the live `0x0a` request body shape: it starts with schema/message
token `0x01f7`, then carries the local label (`RPCS3_...`) and packed generated
object data. It also explains why the temporary `token1f7-zero8` response was
not useful: the response decoder expects a full generated bitstream/body for
the selected token and variant, not merely the token header and padding.

The same family contains the adjacent `0x1f8` path at `0x004121a0`, which is
worth keeping in mind for future `0x0a` response work:

```text
0x004121ec li r5,0x1f8
...
0x004122d8 calls 0x00414da4
```

`0x00b4e444` is the BAP parser response decoder reached by the `0x0a` parser
vtable. It reads the 16-bit generated token from the wire, resolves the
generated schema object, and writes a compact decoded result object. The
16-byte output object is a parsed result, not the wire body itself.

The decoded `0x0a` result can then flow into:

```text
0x0051b97c
  reads the decoded result's leading hword token
  validates the token with 0x00411048 / 0x0041109c
  calls 0x0051cd48

0x0051cd48
  decodes up to three spans:
    0x00410fa0(token)
    0x00121278(schema from decoded_result+4)
    0x00121278(schema *(0x017ba71c), decoded_result+8/+0xc)
    0x00411048(token) and 0x00121278(schema from caller)
  calls 0x0086c154(object+0x20, span_a, span_b, span_c)

0x0086c154
  resolves a generated callback out of *(0x0176c1f0)
  invokes it with the decoded spans
```

This is the cleanest current route to the stage-19 promotion callbacks
`0x00bb89a8` and `0x00bb8a40`. The server-side task is to construct a valid
generated `0x0a` response object that the `0x00b4e444` parser accepts and whose
decoded spans select generated entry 18. Do not treat raw `0x01f7`/`0x01f8`
plus zero padding as a real protocol implementation.

## 2026-05-10 14:08 PDT - Narrow `0x1f8` Response Candidate Added

Started RPCS3 briefly with the clean EBOOT only to read initialized schema
globals and parser objects through PINE, then stopped it. This was not a
server/bootflow trial.

## 2026-05-10 - Generated `0x0a` Dispatch Correction

Static follow-up separated two `0x0a` builder paths that should not be conflated.
`0x00429df8` looks up parser id `0x0a` and builds a generated object through
internal token `0x517`, but the observed investment sign-in request comes from
`0x00294100 -> 0x00412044`, which loads generated token `0x1f7` directly. The
live encrypted BAP `0x0a` payload begins with wire bytes `01 f7`, matching the
investment row-state path, not necessarily the `0x00429df8` path.

This keeps the prior conclusion intact: raw `0x1f7`/`0x1f8` response bodies are
too shallow, but `0x00412044` remains the high-signal live request producer for
stage 19.

The useful response target is the generated callback dispatcher reached after a
successful `0x00b4e444` parse:

```text
0x0051b97c -> 0x0051cd48 -> 0x0086c154
```

The descriptor at `0x0125d310` points at generated table `0x01781f18`. Entry
18 contains the callback rows for `0x00bb89a8` and `0x00bb8a40`. `0x00bb89a8`
copies the six-qword identity object, while `0x00bb8a40` decodes the
message-body object and calls `0x00295794`. That helper is the known clean
promotion path for the investment table row: a `message[0] == 0` body can move a
status-2 row to status 3 and copy the nonzero qword at `message+0x08` into the
entry handle slot.

Next static target: identify which generated response token/object selects
entry 18 or 19 and how its decoded spans must be shaped. Do not run more
runtime payload trials until that object shape is substantially mapped.

Runtime schema-global snapshot:

```text
*(0x017aa7b4) = 0x01a22068  # helper used by 0x00412044 / token 0x1f7 path
*(0x017aa7b8) = 0x01a22078  # 0x00bb8a40 message-body schema global
*(0x017aa7bc) = 0x01a22088  # adjacent helper used by 0x004121a0 / token 0x1f8 path
*(0x017ba71c) = 0x01a3e9d8  # schema used inside 0x0051cd48's middle span
*(0x017ba76c) = 0x01a3ed58  # identity/selection object used by 0x00bb89a8/0x00bb8a40
*(0x017ba7d8) = 0x01a3f9a8  # raw 0x24 schema
*(0x017ba7dc) = 0x01a3f9b8  # raw 0x2b schema
```

The initialized schema arrays confirm the globals are generated descriptor
arrays, not opaque byte templates. The first few descriptors under the `0x1f7`
and adjacent `0x1f8` globals are shifted views into the same descriptor region:

```text
0x01a22068: 0x80801726, 0x00fc420c, ...
0x01a22078: 0x80801825, 0x00f764dc, ...
0x01a22088: 0x808017ce, 0x00fdb2c4, ...
```

Static encoder trace of `0x00b4e208` explains the observed live request:

```text
0x00b4e230 -> 0x001bee5c resolves the generated token object
0x00b4e238 reads the local object's leading hword token
0x00b4e2b4 reads resolved_object+0x08 and writes that 16-bit generated token
0x00b4e304 calls 0x001c9fc4 to schema-encode the local object
```

For the `0x1f7` request path, `0x00412044` uses `0x00b5f70c`, which copies
0x30 bytes from the local object. For the adjacent `0x1f8` path,
`0x004121a0` uses `0x00b5f828`, which copies only 8 bytes from the local object
after resolving `*(0x017aa7bc)`. That makes
`01 f8 00 00 00 00 00 00 00 00` a much narrower diagnostic candidate than the
earlier `01 f7` zero-body trial.

Added non-default server mode:

```text
-bap-0a-response token1f8-zero8
```

It sends same-id encrypted BAP `0x0a` with payload:

```text
01 f8 00 00 00 00 00 00 00 00
```

This is still a diagnostic, not a claimed protocol implementation. It is
defensible for one bounded runtime check because it is based on the adjacent
generated `0x1f8` response/object path and the helper's observed 8-byte object
copy size. `go test ./...` passes after adding the mode.

## 2026-05-10 13:57 PDT - `0x1f8` Zero-Body Runtime Trial Rejected

Ran one bounded runtime trial with the clean staged EBOOT:

```text
EBOOT.d1stage8config.elf
-bap-0a-response token1f8-zero8
-bap-push-mode direct-7b-type4-snapshot
-bap-push-trigger first-keepalive
```

Artifacts:

```text
.d1/logs/server-token1f8-20260510-135527.log
.d1/screenshots/token1f8-20260510-135527-before.png
.d1/screenshots/token1f8-20260510-135527-after.png
```

Result: the client reached `/SignOn`, Demonware `/auth/`, `/m`, BAP login,
`0x79 -> 0x7a`, and `0x12e -> 0x12f`. The live BAP `0x0a` request was:

```text
00 0a 00 00 00 03
01 f7 52 50 43 53 33 5f 37 4b 43 4a 30 55 49 55 63 55
00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00
c3 84 73 a5 3c 17 a7 9e 00
```

The server sent the same-id encrypted `0x0a` response with payload:

```text
01 f8 00 00 00 00 00 00 00 00
```

The client immediately closed both the Demonware lobby and BAP connections and
the screen showed `centipede`. No `0xfa` keepalive was observed after this
response, so no `0x7b` push was sent. Treat `token1f8-zero8` as a rejected
diagnostic, not a viable server response.

## 2026-05-10 14:24 PDT - `0x1f8` Schema Layout Correction

The runtime schema globals are descriptor tuples, and the useful schema root
field lists are reached through a relative pointer at `root+0x54`. Parsing the
initialized roots produced:

```text
0x1f7 object root 0x00fc420c: one nested field at object offset 0x0, stride 0x30
0x1f8 object root 0x00fdb2c4: one scalar u64 field at object offset 0x0, stride 0x08
message-body root 0x00f764dc: five fields at offsets 0x0, 0x8, 0x10, 0x14, 0x18
```

The generated encoder at `0x00b4e208` writes the generated token, invokes the
schema encoder, then writes a final extension/no-extra-data flag bit. The
rejected `token1f8-zero8` payload contained the token and 64 zero data bits, but
not an extra byte carrying that terminal flag bit after byte padding. Added a
separate non-default diagnostic:

```text
-bap-0a-response token1f8-zero8-term
payload: 01 f8 00 00 00 00 00 00 00 00 00
```

This is only a parser-boundary check for the same-id `0x0a` response path, not
a stage skip or a claimed server response contract.

Runtime result: rejected. A bounded clean-EBOOT trial used:

```text
EBOOT.d1stage8config.elf
-bap-0a-response token1f8-zero8-term
-bap-push-mode direct-7b-type4-snapshot
-bap-push-trigger first-keepalive
```

Artifacts:

```text
.d1/logs/server-token1f8term-20260510-141312.log
.d1/screenshots/token1f8term-20260510-141312-before.png
.d1/screenshots/token1f8term-20260510-141312-after.png
```

The client reached `/SignOn`, Demonware `/auth/`, `/m`, BAP login,
`0x79 -> 0x7a`, and `0x12e -> 0x12f`. It then sent the normal encrypted BAP
`0x0a` request with context `3`; the server replied same-id `0x0a` with the
11-byte `01 f8 ... 00` payload. The client immediately closed BAP and the
Demonware lobby. No `0xfa` keepalive occurred, no `0x7b` push was sent, and the
final screenshot shows `centipede`.

Conclusion: the missing terminal flag byte is not sufficient. The clean route
still needs the actual generated `0x0a` response object, not raw `0x1f8` plus
zero data.

## 2026-05-10 14:55 PDT - Generated Dispatch Selection Boundary

Static follow-up and a short initialized-memory read clarified where the
remaining unknown is. RPCS3 was launched only long enough to read PINE memory
for generated registries; no private server or bootflow trial was run, and
RPCS3 was stopped afterward.

The generated descriptor registration list is live at `0x01879628`:

```text
0x01879628 = 6
0x0187962c = 0x01238440
0x01879630 = 0x0123dda0
0x01879634 = 0x012407f0
0x01879638 = 0x01252430
0x0187963c = 0x0125d310
0x01879640 = 0x011d7070
```

`0x0125d310` is registered by `0x0088617c -> 0x0010df8c`; it is not a direct
BAP handler. Runtime-initialized `0x01781f18` now confirms entry 18:

```text
entry 18 at 0x01781ff0:
  runtime type 0x8080345b
  fields       0x0125d278
  count        3

entry 19 at 0x01781ffc:
  runtime type 0x80803418
  fields       0x0125d2a8
  count        3
```

The entry-18 field callbacks remain:

```text
0x0125d278 token 0xb114e44c, flags 0x01000001 -> 0x0174fc78 -> 0x000a62a0
0x0125d288 token 0xcd5140f9, flags 0x03000001 -> 0x0174fc80 -> 0x00bb89a8
0x0125d298 token 0xcd5140f9, flags 0x03000001 -> 0x0174fc88 -> 0x00bb8a40
```

`0x0086c154` selects the callback through generated dispatch metadata:

```text
0x0051cd48 passes r3 = object + 0x20
0x0086c154 uses:
  *(object+0x08) as a selector key
  *(object+0x0c) as a selector bias
  a tag/off pair from 0x00188aa8(object)
  table base *(0x0176c1f0) = 0x01abc8c0
```

The three spans built by `0x0051cd48` are callback arguments, not selector
inputs. This is the important boundary: the server needs a same-id BAP `0x0a`
generated response object that decodes into selector fields resolving to entry
18 (`0x8080345b`), then supplies span data that lets `0x00bb89a8` copy identity
and `0x00bb8a40` promote the status-2 investment row.

No new server payload mode was added from this pass because the exact response
wire token/schema is still unresolved. Raw `0x01f7` and `0x01f8` variants stay
rejected diagnostics, not implementation paths.

## 2026-05-10 15:05 PDT - BAP `0x0a` Token Registry Boundary

Cleaned up the local runtime state first: no RPCS3, server, tcpdump, lldb, or
radare2 processes were live before this check. The repeated unified-exec warning
appears to be tool-session bookkeeping rather than active local processes.

Started RPCS3 briefly only to the title screen, captured
`.d1/screenshots/rpcs3-20260510-150308.png`, and stopped it immediately after
the memory snapshot. Title-screen reads confirmed:

```text
*(0x0175cbcc) = 0x43f10d00
0x43f10d00 vtable = 0x012b63a8
*(0x0176c1f0) = 0x01abc8c0
*(0x017aa7b4) = 0x01a22068
*(0x017aa7b8) = 0x01a22078
*(0x017aa7bc) = 0x01a22088
*(0x017ba76c) = 0x01a3ed58
```

Static vtable mapping around `0x012b63a8` explains the generated token
translation:

```text
token manager vslot +0x130 -> OPD 0x0171ee48 -> 0x001bbe58
token manager vslot +0x1f0 -> descriptor lookup used by 0x00b602fc
```

`0x001bbe58` is the outbound lookup used by the `0x00412044` request builder.
It receives internal token `0x1f7`, calls the token-manager vslot `+0xe4` table
getter, scans entries with 36-byte stride, compares each entry token at
`entry+0x1c`, and writes the matching local hword index to the caller.

`0x00b4e444` is the inbound same-id response decoder. It reads a 16-bit wire
token, then calls `0x00b602fc`, which scans the same token table via vslot
`+0x1f0` and compares the returned descriptor's `+0x08` hword to the wire token.
After a match, `0x00b4e444` uses the resolved descriptor's schema pointer to
decode the rest of the response payload. For the same-id `0x0a` parser wrapper
`0x00419f54`, decode direction is `0`, so descriptor `+0x0c` is the schema slot
used for this response.

Conclusion: the first two response bytes are a registry token, but they are not
enough to select the investment callback. The decoded generated object must
still contain selector fields that route through `0x0086c154` to descriptor
entry 18 (`0x8080345b`, fields `0x0125d278`). Do not run more raw
`0x01f7`/`0x01f8` zero-body trials; the next runtime snapshot, if needed, should
run to stage 19 and dump the populated token table/descriptor for the actual
same-id response path.

Follow-up bounded runtime probe:

```text
.d1/logs/server-token-registry-20260510-151005.log
```

The probe started the server and RPCS3 with `EBOOT.d1stage8config.elf`, tapped
Cross twice, waited for the BAP `0x0a` request, dumped token-cache globals, and
then stopped RPCS3/server. It did not reach SignOn or BAP; the server log only
contains Demonware NAT discovery and NAT traversal keepalives. The token cache
globals stayed zero:

```text
018adb98 = 00000000
018adb9c = 00000000
018adba0 = 00000000
018adba4 = 00000000
018adba8 = 00000000
```

Interpretation: no-GUI launch plus blind keyboard injection was not reliable
enough to drive the title screen into login for this snapshot. If a stage-19
runtime token dump is needed, use the RPCS3 GUI/computer-control path or verify
with screenshots before waiting on BAP logs.

## 2026-05-10 - BAP `0x0a` Dispatch Object Boundary

Follow-up static disassembly of the same-id `0x0a` response path corrected the
split between token selection and payload spans:

```text
0x0051b97c
  lhz decoded_result+0
  0x00411048(token) checks/returns the generated token table row
  0x0041109c(token) resolves the generated dispatch object
  0x0051cd48(dispatch_object, token, decoded_result, schema)

0x0051cd48
  builds span A from decoded_result+4 using schema 0x00410fa0(token)
  builds span B from decoded_result+8/+0xc using *(0x017ba71c), if present
  builds span C from the caller/schema path using 0x00411048(token)
  calls 0x0086c154(dispatch_object+0x20, span_a, span_b, span_c)
```

This means the first response hword is not just a schema selector. It also
chooses the generated dispatch object whose selector fields route to a callback
row. Raw `0x1f7`/`0x1f8` zero bodies failed because they did not produce the
right decoded object/spans, and possibly not the right dispatch object.

The clean target for stage 19 remains entry 18 in the generated callback table:

```text
entry 18 runtime type 0x8080345b, fields 0x0125d278, count 3
  0x00bb89a8 copies identity into *(0x017ba76c)
  0x00bb8a40 decodes message-body *(0x017aa7b8) and calls 0x00295794
```

The next useful step is to identify the token-table entry whose
`0x0041109c(token)` result is the dispatch object for entry 18, then encode a
same-id `0x0a` response body whose decoded spans contain:

```text
identity span: six qwords matching the status-2 investment row identity
message span:  message type 0 plus a nonzero qword at message+0x08
```

## 2026-05-10 - Delayed `0x0a` Response Trial Harness

The latest runtime cleanup step stopped a stale no-GUI RPCS3 instance at the
title screen. The only useful artifact from that run was the screenshot:

```text
.d1/screenshots/rpcs3-20260510-153704.png
```

It showed the game still at `PRESS X TO PLAY`; no server/BAP trial happened in
that session. Runtime reads from the same title-screen state confirmed the
token-manager object and generated dispatch table pointers were initialized:

```text
*(0x0175cbcc) = 0x43f10d00
*(0x0176c1f0) = 0x01abc8c0
```

The server now supports two diagnostic changes for the next clean stage-19 run:

```text
-bap-0a-trigger first-keepalive
-bap-0a-response hex:<payload>
```

`first-keepalive` queues a configured same-id encrypted BAP `0x0a` response
until after the first encrypted `0xfa` keepalive, letting the existing
`direct-7b-type4-snapshot` push prepare the investment row first. This is meant
to test the current model of `0x00bb8a40 -> 0x00295794`: status-2 row first,
then a message-type-0 update with a nonzero handle. It is not proof of real
server ordering.

Two narrow `0x01f7` response-body candidates were added for that delayed trial:

```text
token1f7-msg0-handle1-raw8-term: 01 f7 00 00 00 00 00 00 00 01 00
token1f7-msg0-handle1-raw9-term: 01 f7 00 00 00 00 00 00 00 00 01 00
```

`go test ./...` passed after these changes. If both delayed candidates
disconnect or leave the row at status `2`, stop testing payload variants and go
back to static/runtime mapping of the generated token table entry whose
`0x0041109c(token)` dispatch object resolves to generated callback table entry
18.

Follow-up runtime hygiene: two attempted delayed-`0x0a` trials were invalid
before protocol interpretation. The first sent Cross before the Destiny title
screen was actually ready and only saw NAT discovery/keepalives. The second
captured a full-screen Ghidra screenshot because RPCS3 window bounds were not
available, then stopped early after misclassifying startup stage `1` as
post-stage-19 progress. Do not use those logs for BAP conclusions.

A third attempt failed at the in-game PSN gate with visible `buffalo`:

```text
.d1/screenshots/rpcs3-20260510-160153.png
```

RPCS3's runtime log showed RPCN failed to connect. The cause was the earlier
global `Net: Bind address = 127.0.0.1`; this bound RPCN's outbound connection
to loopback. Resetting it fixed RPCN:

```sh
python3 tools/rpcs3ctl.py network --bind-address 0.0.0.0
```

The first valid delayed-`0x0a` run after that reset was:

```text
.d1/logs/trial-delayed0a-raw8-bind0-20260510-160350.txt
.d1/logs/server-delayed0a-raw8-bind0-20260510-160350.log
.d1/screenshots/rpcs3-20260510-160649.png
```

RPCN connected, SignOn/bdAuth/lobby/manifest/BAP all cleared to the clean BAP
`0x0a` request. On the first encrypted `0xfa` keepalive, the server sent the
status-2-producing `direct-7b-type4-snapshot` push and then the queued same-id
`0x0a` response payload:

```text
01 f7 00 00 00 00 00 00 00 01 00
```

The client immediately closed BAP/lobby and entered cleanup `0xa0`
(`stage24+0x494 = 160`). This rejects the raw8 delayed response candidate.

The second valid delayed-`0x0a` run was:

```text
.d1/logs/trial-delayed0a-raw9-bind0-20260510-160859.txt
.d1/logs/server-delayed0a-raw9-bind0-20260510-160859.log
.d1/screenshots/rpcs3-20260510-161157.png
```

It used:

```text
01 f7 00 00 00 00 00 00 00 00 01 00
```

The result was identical: clean flow to BAP `0x0a`, first `0xfa` keepalive,
`direct-7b-type4-snapshot` push, queued same-id `0x0a` response, immediate
BAP/lobby close, cleanup `0xa0`. Both pre-added handle-position candidates are
rejected. Stop raw payload-shape trials here and return to mapping the
generated dispatch object/token-table entry that reaches callback table entry
18.

## 2026-05-10 16:58 PDT - Correct Stage-19 Token Descriptor Dump

Cleaned up the runtime first. `rpcs3ctl.py status` reported RPCS3 not running,
and the process scan only found the status/scan commands themselves. The
repeated unified-exec warnings appear to be tool-session bookkeeping, not live
RPCS3/server/tcpdump/lldb/radare processes.

Three stage-19 memory probes from this pass should not be used as protocol
evidence:

```text
.d1/logs/stage19-desc-dump-20260510-163742.txt
.d1/logs/stage19-desc-cache-20260510-164358.txt
.d1/logs/stage19-inbound-desc-cache-20260510-164937.txt
```

The first used the wrong table path (`desc_base + 4` style indexing). The
cache probes looked at guessed `0x018adb*` globals, which were empty for this
flow. Those failures were useful only because they pushed the lookup back to
the token-manager vtable.

The corrected dump is:

```text
.d1/logs/stage19-correct-desc-20260510-165813.txt
.d1/logs/server-stage19-correct-desc-20260510-165813.log
.d1/logs/rpcs3-stage19-correct-desc-20260510-165813.log
```

It ran the clean baseline EBOOT with the server sending the known
status-2-producing `direct-7b-type4-snapshot` push and no `0x0a` response. At
stage 19, the token-manager table path was:

```text
*(0x0175cbcc) = 0x43f10d00
tm+8 encrypted inner -> 0x80076f40
inner+0x20c encrypted descriptor table -> 0x80206ee0
table = 0x80206eec, count = 0x42, row offset = 0x10
row(i) = table + row_offset + i*0x24
desc(i) = row(i) + 0x14
```

The stage-19 response descriptor for the live `0x1f7` request is local index
`0x30`:

```text
idx 0x30 desc=802075d0 words:
  0c662090 00000000 01f70000 80801726 80801825 ...

idx 0x31 desc=802075f4 words:
  7d6146cc 00000000 01f80000 808017ce 80801845 ...
```

So the raw response token `01 f7` was correct for the same-id `0x0a` response.
The rejected payloads failed because the body did not encode schema
`0x80801726`, not because the first two bytes selected the wrong descriptor.
For `0x00419f54 -> 0x00b4e444`, decode direction is `0`, so the schema slot is
descriptor `+0x0c` (`0x80801726`), not descriptor `+0x10`
(`0x80801825`).

This also separates two tables that were previously easy to conflate. The
token-registry descriptor table above is the table used by
`0x00b4e444`/`0x00b602fc` for wire-token decoding. It is not the generated
dispatch row table rooted at `0x80076d90`/`0x80133884`, whose local row `0x30`
contains runtime type `0x8080345b` and points at the entry-18 investment
callbacks. The next task is therefore schema encoding for `0x80801726`, not
more raw `0x01f7` body guessing.

## 2026-05-10 17:21 PDT - Delayed Echo Rejected

Ran one bounded runtime trial based on the corrected `0x80801726` schema
mapping. The live `0x0a` request body after `01 f7` has the same broad shape as
the decoded schema root (`0x80801726 -> 0x80800b1a -> 0x808043c6 + u64`), so
this trial delayed a literal echo of the client request payload until after the
known `0x7b` row-prep push:

```text
server:
  sudo go run ./cmd/d1-server ... \
    -bap-push-mode direct-7b-type4-snapshot \
    -bap-push-trigger first-keepalive \
    -bap-0a-response echo \
    -bap-0a-trigger first-keepalive

EBOOT:
  EBOOT.d1stage8config.elf

screenshots:
  .d1/screenshots/rpcs3-20260510-172027.png  # title ready
  .d1/screenshots/rpcs3-20260510-172125.png  # final centipede
```

Result: clean flow to SignOn, Demonware auth, lobby, manifest, BAP login, NAT,
and encrypted BAP `0x0a`. The server queued the echo payload, replied to the
first encrypted `0xfa`, sent `direct-7b-type4-snapshot`, then sent the queued
same-id `0x0a` echo. The client immediately closed BAP and the Demonware lobby;
the final screen showed `centipede`.

This is useful because it rejects the possibility that the server can simply
return the client's `0x1f7` object after the row is prepared. The first hword
and high-level schema are not enough; the response object has different
semantic contents, and likely a different nested `0x80800b1a` selector/body
than the request's local identity probe.

## 2026-05-10 17:45 PDT - Stage-19 `0x1f7` Schema Boundary

Static/decompiler pass confirmed the exact structural template for the same-id
BAP `0x0a` response selected by wire token `01 f7`:

```text
01 f7
<36 bytes>  # 0x808043c6 identity-like scalar-byte object
<8 bytes>   # 0x80800b1a u64 scalar at decoded +0x28
00          # final no-extension bit; byte-aligned here
```

The adjacent `0x8080148a` at `0x00fc42b8` is not the nested schema for this
path; it is the next generated descriptor header after the `0x80801726` field
block. The real nested root is the `0x80800b1a` root at `0x010060f4`, which
contains `0x808043c6` plus the 64-bit scalar.

`0x00b4e444` decodes this into a 16-byte result object:

```text
decoded+0x00: local token hword
decoded+0x04: pointer to the primary decoded object
decoded+0x08: optional extension pointer
decoded+0x0c: optional extension length
```

No-extension responses leave `decoded+8/+0xc` zero. `0x0051b97c` then resolves
the token through `0x00411048`/`0x0041109c` and calls
`0x0051cd48`, which builds span A from `decoded+4`, optional span B from
`decoded+8/+0xc`, and span C from the caller schema before calling
`0x0086c154(dispatch_object+0x20, spanA, spanB, spanC)`.

Added a named diagnostic server mode for the structurally valid zero-identity
template:

```text
-bap-0a-response token1f7-zero-identity-handle1-term
```

Do not run this as a high-confidence trial yet. It is only a bounded parser
candidate. The subagent conclusion matches the static pass: there is no
defensible final payload until the span values are tied to the generated
entry-18 dispatch path and the status-2 investment row identity. Next focus is
mapping whether the `0x0051b97c -> 0x0051cd48` path reaches the identity-copy
callback (`0x00bb89a8`) or the promotion callback (`0x00bb8a40`), and what
primary/extension spans each callback expects.

## 2026-05-10 17:46 PDT - Stage-19 Entry-18 Response Semantics

Static follow-up tightened the `0x1f7` response model enough to avoid more
blind payload trials.

`0x0041109c(0x1f7)` resolves the local token-manager row through its encoded
object at row `+0x10`; for the live local row `0x30`, that resolves to the
generated row whose runtime type is `0x8080345b`. `0x0041109c` returns the
generated dispatch object at `obj + *(obj+0x0c) + 0x0c`, and
`0x0051cd48` passes that object plus `0x20` into `0x0086c154`. In the live row
dump this is the `arg=801af1a0` object for generated row `0x30`, not an
unrelated response token.

`0x00bb89a8` and `0x00bb8a40` both call `0x0001290c` on the primary span.
That helper is just:

```text
lwz r3, 4(r3)
blr
```

So the callbacks use the primary decoded pointer directly. There is no schema
cast at that point. The same `0x1f7` decoded object is treated as:

```text
source identity copied by 0x00bb89a8 into *(0x017ba76c)
message body consumed by 0x00bb8a40 -> 0x00295794
```

This explains the delayed echo failure: the echoed request body starts with
ASCII `R` (`0x52`), and `0x00295794` only promotes the status-2 row when
`message[0] == 0`. Message byte `4` sets cleanup `+0x12d`; other nonzero values
set error byte `+0x12c`.

Added one focused server diagnostic mode:

```text
-bap-0a-response token1f7-msg0-id1-handle1-term
```

It encodes the full `0x1f7` body as message type `0`, qword `1` at
`message+0x08`, zero remaining identity bytes, scalar `1` at decoded `+0x28`,
and the final no-extension bit. This replaces the older truncated raw
message/handle candidates as the only currently defensible runtime payload.
If this fails, inspect the selected identity object returned by
`0x00298774` / `DAT_018ea990` and the prepared `DAT_018da7cc+4` row before
changing the token or outer schema again.

Runtime result: rejected. The clean EBOOT reached SignOn, Demonware auth,
lobby auth, `/m`, BAP login, NAT, and encrypted BAP `0x0a`. The server queued
`token1f7-msg0-id1-handle1-term`, replied to the first encrypted `0xfa`, sent
`direct-7b-type4-snapshot`, then sent the queued same-id `0x0a` response:

```text
2026-05-10T17:48:18.078-07:00 queued 0x0a response, payload_len=47
2026-05-10T17:48:23.115-07:00 sent 0x7b snapshot, payload_len=25
2026-05-10T17:48:23.115-07:00 sent 0x0a response, payload_len=47
2026-05-10T17:48:23.181-07:00 Demonware lobby closed; BAP disconnected
```

Screenshot:

```text
.d1/screenshots/rpcs3-20260510-174843.png  # final centipede
```

This rules out the all-zero identity plus qword-1 message/body as the missing
server update. The response token and outer `0x1f7` schema are still plausible,
but the next static result below shows this path only selects the identity-copy
field callback, not the promotion callback.

## 2026-05-10 17:55 PDT - `0x0086c154` Selects One Field Callback

Static evidence now confirms that `0x0086c154` does not walk all three
entry-18 field callbacks. It selects exactly one callback from the generated
entry/field metadata and performs one indirect call.

For the live row-`0x30` object from
`.d1/logs/stage19-row-scan-20260510-163118.txt`, `0x0051cd48` calls:

```text
0x0051ce4c  r3 = dispatch_object + 0x20
0x0051ce50  r4 = span A
0x0051ce54  r5 = span B
0x0051ce58  r6 = span C
0x0051ce5c  bl 0x0086c154
```

The selected object is `0x801af1a0`:

```text
8080345b 00000001 80a583df 00000050
```

`object+0x00 = 0x8080345b` selects generated entry 18. `object+0x04 = 1`
selects field index 1, whose row is:

```text
0x0125d288 -> OPD 0x0174fc80 -> 0x00bb89a8
```

`0x0086c154` has one indirect call site at `0x0086c214..0x0086c220`
(`mtctr r7; bdnzctrl`) and no loop over the entry's three field rows. The
`0x000a62a0` call at `0x0051ce40` is only a gate (`li r3,1; blr`).

The promotion callback `0x00bb8a40` would be selected by the adjacent field-2
selector at `dispatch_object+0x34`, whose live address is `0x801af1b4` and
whose `object+0x04 == 2`. The sibling helper `0x0051ce6c` appears to dispatch
through that selector at `0x0051cf80..0x0051cf90`.

Immediate implication: same-id encrypted BAP `0x0a` slot-3 response handling
through `0x0051b97c -> 0x0051cd48` is the identity-copy path. The clean server
still needs to identify the natural carrier that invokes `0x0051ce6c` or an
equivalent field-2 selector for the already-prepared status-2 row.

## 2026-05-10 18:25 PDT - Stage-19 idx-1 route mapped

Static mapping of the `0x00414da4 -> 0x00417f30` path found that the second
argument to `0x00414da4` is a local message-family/table index, not a BAP id.
`0x00417f30` resolves it through `0x0051b448(index)` and then splits between
immediate processing and queued simulation-event processing based on the
returned object's vslot `+0x0c`.

The two relevant `0x0a` family rows are:

```text
idx 0: obj 0x0190ad88, vtable 0x012bc9a0
  vslot +0x0c -> 0x0007de30 returns 0, so processing is immediate
  this matches the same-id 0x0a response path that selected field 1

idx 1: obj 0x0190ad84, vtable 0x012bc968
  vslot +0x0c -> 0x000a62a0 returns 1, so 0x00417f30 queues an event
  queued consumer 0x004182c8 calls vslot +0x2c
  vslot +0x2c -> 0x0051b9d8 -> 0x0051ce6c -> field-2 selector
```

That makes idx 1 the clean route to
`0x00bb8a40 -> 0x00295794`, while the same-id `0x0a` response trials were
landing on the direct idx-0/field-1 side.

Caller context:

```text
0x00294100 -> 0x00412044 is the stage-19 request builder
0x00412090 li r5,0x1f7
0x00412188 li r4,1
0x00412194 bl 0x00414da4

0x004121a0 is the adjacent generated handler
0x004121ec li r5,0x1f8
0x004122cc li r4,0
0x004122d8 bl 0x00414da4
```

Also confirmed that BAP `0xa1` does not naturally reach this route:
`0x0051c520` passes table idx `5`, and `0x0051c674` passes idx `9`.

Next step: do not run more raw `0x01f7`/`0x01f8` body guesses. Map the decoded
same-id `0x0a` response object from `0x00b4e444` into the adjacent
`0x004121a0`/idx-0 handler, then verify whether a valid response lets the
already-created idx-1 `0x1f7` queued event reach `0x0051ce6c`.

Follow-up on the callback itself confirms why field-1 responses are
insufficient. `0x00bb8a40` decodes the message body from span A through
`*(0x017aa7b8)` and decodes the selected identity from span C through
`*(0x017ba76c)`, then calls `0x00295794`. The promotion helper uses
`message[0] == 0`, compares the supplied identity against status-2 rows, writes
the qword from `message+0x08`, and moves the row to status `3`.

Therefore the clean protocol target is a carrier that invokes field 2 with
both spans populated. A more accurate same-id `0x0a` field-1 payload can copy
identity state through `0x00bb89a8`, but cannot directly promote the row.

Additional static pass:

`0x00294100` is the stage-19 row worker around the live
`0x00294100 -> 0x00412044` request path. It treats row status `1` as the state
that sends the `0x1f7`/idx-1 encrypted BAP `0x0a` request, then locally copies
the row as status `2`. Status `2` is the wait state. Status `3` is the ready
state consumed by the later local path. This explains why the clean runtime can
send `0x0a` before any extra diagnostic `0x7b` push: the client already created
an in-flight investment row and is waiting for the server completion/promotion.

The sibling idx-1 generated callers in the same table family are:

```text
0x004115f4 token 0x068 -> idx 1
0x00411750 token 0x069 -> idx 1
0x004119f4 token 0x131 -> idx 1
0x0041258c token 0x2bd -> idx 1
0x004126e8 token 0x2be -> idx 1
```

All of them follow the same generated-object pattern as `0x00412044`: build a
local object, resolve a wire token through the token-manager vslot `+0x130`,
gate on `FUN_00414540(0) == 3`, and enqueue through `0x00414da4(..., idx=1)`.
The stage-19 live path remains token `0x1f7`, but these callers confirm that
idx `1` is a deliberate queued request/completion family rather than a one-off
special case.

## 2026-05-10 - Corrected Stage-19 `0x0b` Completion Path

Follow-up static RE corrected the earlier over-broad "do not use `0x0b`"
conclusion. A plain status-style `0x0b` reply is still wrong, but the generated
idx-1 route for the live `0x1f7` stage-19 request expects the response id slot
at vtable `+0x18` to return BAP id `0x0b`.

```text
idx 0 object 0x0190ad88:
  id slot returns 0x0a
  vslot +0x0c returns 0
  immediate/direct path reaches 0x0051b97c -> 0x0051cd48 -> field 1

idx 1 object 0x0190ad84:
  id slot returns 0x0a
  response-id slot +0x18 returns 0x0b
  vslot +0x0c returns 1
  queued consumer 0x004182c8 calls vslot +0x2c
  vslot +0x2c -> 0x0051b9d8 -> 0x0051ce6c -> field 2
```

For token `0x1f7`, descriptor row `0x30` carries two decode schema slots:
`0x80801726` for the direct same-id field-1 diagnostic path and `0x80801825`
for the queued BAP `0x0b` generated completion candidate. The server now
supports:

```text
-bap-0a-response id0b-token1f7-msg0-handle1-term
-bap-0a-response id0b-hex:<payload>
```

The named `id0b-token1f7-msg0-handle1-term` mode is intentionally only a
parser-boundary probe. It uses the `0x0b` id and the direction-1 `0x1f7`
descriptor shape, but the nested fields under schema `0x80801825` still need
more static mapping before the payload can be treated as protocol evidence.

Additional schema inspection refined that built-in probe. The leading
`0x80801796` nested field in `0x80801825` appears to be a zero-field embedded
base in this direction, so writing an all-zero 8-byte nested body before the
handle would shift the qword out of field 1. The server now emits the shorter
candidate:

```text
01 f7 00 00 00 00 00 00 00 01 00 00 00 00 00 00 00 00 00
```

That is token `0x01f7`, qword `1` at field 1 (`message+0x08`), zero u32 fields
2 and 3, and one zero byte covering the unresolved trailing `0x80801941`
presence/extension probe bits. If this disconnects, do not reinsert a leading
zero nested body; map the selected `0x80801941` descriptor instead.

Runtime result: invalid. Two bounded runs both reached SignOn, Demonware auth,
lobby auth, `/m`, BAP login, NAT, encrypted BAP `0x0a`, queued the generated
`0x0b` response, sent it after the first BAP `0xfa` keepalive, then immediately
closed BAP/lobby and displayed centipede:

```text
.d1/logs/server-id0b-20260510-190541.log
  with direct-7b-type4-snapshot first-keepalive push
  sent 0x7b push, then BAP id 0x0b context 3 payload_len=19
  disconnected at 2026-05-10T19:06:45.709-07:00

.d1/logs/server-id0b-nopush-20260510-190956.log
  no BAP push
  sent BAP id 0x0b context 3 payload_len=19
  disconnected at 2026-05-10T19:11:00.769-07:00
```

Screenshots:

```text
.d1/screenshots/rpcs3-20260510-190816.png
.d1/screenshots/rpcs3-20260510-191216.png
```

This rules out the current short `id0b-token1f7-msg0-handle1-term` body and
also shows the diagnostic `0x7b` push is not the immediate disconnect cause.
The next static task remains the selected `0x80801941` nested field or another
field in the idx-1 generated completion object, not more reruns of this mode.

Added and tested one more bounded diagnostic:

```text
-bap-0a-response id0b-echo
```

This sends the client's exact encrypted BAP `0x0a` request payload back under
generated response id `0x0b` after the first keepalive. Runtime result:
invalid. `.d1/logs/server-id0b-echo-20260510-191738.log` reached the same
clean bootflow point, queued a 47-byte `id0b-echo` payload, sent BAP id `0x0b`
context `3`, then BAP/lobby closed immediately at
`2026-05-10T19:18:42.791-07:00`. Final screenshot:
`.d1/screenshots/rpcs3-20260510-191958.png` (centipede).

This rules out "same payload, corrected response id" as the completion. Keep
`id0b-echo` only as a regression/diagnostic mode.

Added and tested a narrower generated-completion diagnostic:

```text
-bap-0a-response id0b-token1f7-request-id-term
```

The mode decodes the live client `0x01f7` request as the first-level
`0x80801825` shape, copies the three leading identity-looking fields into a
fresh BAP id `0x0b` payload, and writes a single zero trailer byte for the
unresolved `0x80801941` optional/extension area:

```text
01f7 52504353335f374b 434a3055 49556355 00
```

Runtime result: invalid. `.d1/logs/server-id0b-request-id-20260510-192707.log`
reached SignOn, Demonware auth, lobby auth, `/m`, BAP login, NAT, and the live
encrypted BAP `0x0a` request. The server queued the 19-byte diagnostic payload,
sent BAP id `0x0b` context `3` after the first `0xfa` keepalive at
`2026-05-10T19:28:11.893-07:00`, then BAP/lobby closed at
`2026-05-10T19:28:11.960-07:00`. Final screenshot:
`.d1/screenshots/rpcs3-20260510-192942.png` (centipede).

This rules out minimal identity-only completion. Continue with static mapping
of the idx-1 generated completion body, especially the `0x80801941` nested
field, before running another server trial.

A short follow-up run sampled the investment manager flags immediately after
the same failure:

```text
.d1/logs/server-id0b-request-id-flags-20260510-193539.log
.d1/screenshots/rpcs3-20260510-193711.png
manager+0x12c = 0
manager+0x12d = 0
```

Because `0x00295794` sets `+0x12c` for unexpected nonzero `message[0]` and
`+0x12d` for `message[0] == 4`, both flags staying zero suggests the generated
payload is rejected before the promotion helper consumes the decoded message
body. The next target is the generated parser/dispatcher boundary, not the
message-type byte alone.

### 2026-05-10 20:10 PDT Static 0x0b Parser Checkpoint

Static follow-up mapped the queued BAP id `0x0b` parser more tightly. The
parser vtable at `0x01728688` uses the direction-1 generated decode wrappers:

```text
0x00419fd8 -> 0x00b4e208(..., direction=1)
0x0041a00c -> 0x00b4e444(..., direction=1)
```

For the live `0x01f7` request, descriptor row `0x30` maps direction 1 to
schema `0x80801825`. That schema is:

```text
0x80801825 @ 0x00f7653c
  field 0: nested 0x80801796, zero-field/no payload bits
  field 1: u64
  field 2: u32
  field 3: u32
  field 4: nested 0x80801941

0x80801941 @ 0x01100030
  six presence-bit optional fields
```

Therefore the already-tested server mode
`id0b-token1f7-msg0-handle1-term` is the minimal structural body, not a
malformed first attempt:

```text
01 f7
00 00 00 00 00 00 00 01
00 00 00 00
00 00 00 00
00
```

Since that mode still disconnected immediately, the next runtime diagnostic
should not be another hand-written payload guess. Add a narrow client marker
around `0x004182c8` to record:

```text
parser vslot +0x0c return value
whether idx-1 object vslot +0x2c is called
whether 0x00295794 is reached
```

This should distinguish generated parse failure, queue/matching rejection, and
field-2 promotion rejection without forcing the bootflow forward.

### 2026-05-10 20:35 PDT Added 0x0b Completion Marker Patch

Added `tools/patch_eboot.py --patch-bap0b-completion-markers`. It is
diagnostic-only and preserves the original instructions through trampolines:

```text
marker base 0x01a72f60
0x01a72f60 = last tag
0x01a72f64 = generated parser return at 0x00418384
0x01a72f68 = parser consumed length from stack +0x70
0x01a72f6c = idx-1 completion dispatcher return after 0x004183b8
0x01a72f70..0x01a72f88 = 0x00295794 entry arguments r3..r9
```

Dry-run against the current retail EBOOT succeeded. Use this marker on the next
single runtime trial with the existing server response mode
`id0b-token1f7-msg0-handle1-term`. If tag stops at `0x0b01`, the generated
`0x0b` schema parse is failing. If it reaches `0x0b02` but not `0x0b03`, the
idx-1 dispatcher or span decode is rejecting the body. If it reaches `0x0b03`,
then inspect the recorded promotion arguments and the status-2 row identity
instead of changing the wire payload first.

### 2026-05-10 20:50 PDT 0x0b Response Reaches Event Apply, Not Completion Consumer

Extended `--patch-bap0b-completion-markers` to also instrument the earlier
inbound response path:

```text
0x004181cc entry
0x004181e8 manager state gate
0x00418270 inbound response parser return
0x004182b4 call to 0x00417740(event apply)
```

Runtime command:

```text
server: sudo go run ./cmd/d1-server ... -bap-0a-trigger first-keepalive \
        -bap-0a-response id0b-token1f7-msg0-handle1-term
EBOOT:  EBOOT.d1bap0bmark.elf
log:    .d1/logs/server-bap0bmark3-20260510-202000.log
shot:   .d1/screenshots/rpcs3-20260510-201711.png
```

Server reached the usual clean path and sent generated BAP id `0x0b` context
`3` after the first `0xfa`. BAP/lobby still closed immediately, but marker
state is now precise:

```text
tag=0x0b13
response_state=1
response_parser_ret=1
response_consumed=0x40
event_index=1
event_payload_len=0x2f
apply_r4=0
apply_r5=1
apply_r6=0x40130280
apply_r7=0x40
apply_r8=0x40110210
apply_r9=0x2f
apply_r10=0x40130210
apply_ret=0x43db1500
completion_parser_ret=0
completion_consumed=0
completion_dispatch_ret=0
promotion args r3..r9=0
```

Important interpretation: our BAP id `0x0b` frame is not being dropped by the
outer encrypted channel, the response-path state gate, or the inbound generated
parser. It parses and applies as a table-index-1 event. The failure is between
`0x00417740` and the queued consumer `0x004182c8`, or in the scheduler/event
type chosen by the parsed event. Stop rerunning `id0b-token1f7-msg0-handle1-term`
as a payload candidate until `0x00417740` and its downstream queue dispatch are
mapped.

### 2026-05-10 21:15 PDT 0x0b Response Row Drains From Primary Queue

Extended `--patch-bap0b-completion-markers` again, but kept the probe narrow:

```text
+0xd8..+0xe8   0x004185b8 readiness entry/return
+0xec..+0x114  0x0041865c queue-drain entry/return
```

Also fixed the `0x00295794` promotion-entry marker so it records `r10` without
clobbering it. `r10` is the message pointer used by the original promotion
prologue, so the older marker was only safe while the promotion helper was not
being reached.

Runtime command:

```text
server: sudo go run ./cmd/d1-server ... -bap-0a-trigger first-keepalive \
        -bap-0a-response id0b-token1f7-msg0-handle1-term
EBOOT:  EBOOT.d1bap0bqueue.elf
log:    .d1/logs/server-bap0bqueue-20260510-210433.log
```

This run reached the usual clean path: SignOn, bdAuth, lobby auth, `/m`, BAP
login/NAT, client BAP id `0x0a` context `3`, and then the server sent BAP id
`0x0b` context `3` after the first `0xfa` keepalive. BAP/lobby still closed
immediately after the generated `0x0b` response.

The important new marker evidence:

```text
last tag                          = 0x0b41
readiness latest manager          = 0x405b5b30
readiness latest queue count      = 0
readiness latest processed cursor = 0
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

Interpretation: the generated BAP id `0x0b` response is not merely enqueued.
The manager readiness predicate later reports the row ready, and `0x0041865c`
successfully drains/serializes one primary-queue row. The current blocker has
moved downstream of the primary response queue: either the simulation event
delivery path does not invoke `0x00419dcc`/`0x0041849c` before cleanup, or it
does invoke the completion consumer and the completion parser/dispatcher rejects
the row.

The next runtime read should include the full marker window, especially
`+0xac..+0xd4` and `+0x04..+0x2c`, because the last tag can be overwritten by a
later readiness poll. Do not conclude from the latest final tag alone that
outer dispatch or completion never ran.

Static follow-up after this trial mapped the next handoff:

```text
0x004188bc  retires the processed primary row and may mirror it to the secondary queue
0x00418d80  processes a secondary row and calls 0x008248cc at 0x0041912c
0x008248cc  inserts/serializes simulation event type 0x11
0x00824be0  decodes type 0x11 and calls 0x00419dcc -> 0x0041849c
```

So the next diagnostic should instrument `0x004188bc`, `0x00418d80`, and the
`0x0041912c` call return. That will answer whether the row fails to mirror into
the secondary queue, the type-`0x11` simulation event insertion fails, or the
event is inserted but never decoded back into `0x00419dcc` before cleanup.

### 2026-05-10 21:35 PDT Pause Handoff: 0x0b Mirroring Proven, Secondary Processor Target Corrected

Before pausing for tooling work, one more diagnostic pass was run with:

```text
server log: .d1/logs/server-bap0brealqueue-20260510-212601.log
EBOOT:      EBOOT.d1bap0brealqueue.elf
response:   -bap-0a-trigger first-keepalive
            -bap-0a-response id0b-token1f7-msg0-handle1-term
```

The server again reached SignOn, bdAuth, Demonware lobby auth, `/m`, BAP login,
NAT, BAP id `0x79`, BAP id `0x12e`, then client BAP id `0x0a` with context
`3`. The server queued and sent BAP id `0x0b` with the same context after the
first keepalive.

Important marker results:

```text
response parser return/consumed = 1 / 0x40
response event index/len        = 1 / 0x2f
apply validation                = 1
drain entry primary count       = 1
drain return                    = 1
drain processed cursor after    = 1
retire entry primary count      = 1
retire entry processed cursor   = 1
retire secondary count before   = 0
retire return                   = 1
retire secondary count after    = 1
retire secondary cursor after   = 0
completion entry/parser         = not reached
promotion helper                = not reached
```

So the current generated `0x0b` response is accepted, enqueued, drained from the
primary response queue, and mirrored into the secondary queue. It is not yet a
valid stage-19 answer because queued completion/promotion still never fires.

The latest runtime still ended with RPCS3 paused on:

```text
Segfault executing location 0000000000000000 at 0000000000000000
PPU[0x1000008] job #0/2
```

Treat this as a live protocol/dispatcher failure until proven to be
instrumentation-induced. The crash occurs after the row mirrors into the
secondary queue and before the newly corrected `0x004192c8` marker fires.

Static correction from Ghidra:

```text
0x004188bc  retires a drained primary row and can mirror a 0x78-byte row into
            manager+0x21bc
0x004192c8  is the real queue processing/cleanup function for this manager:
            it can dispatch current primary rows, drains/clears primary rows,
            resets manager+0x2124, then processes secondary rows from
            manager+0x21bc, and finally clears manager+0x8c
0x00419544  secondary row class/message id load
0x00419550  generated class-handler lookup return
0x00419590  secondary row callback target before bctrl
0x00419598  secondary row callback return value
```

Earlier notes that named `0x00418d80` and `0x0041912c -> 0x008248cc` as the
next secondary-event path are suspect. The corrected `--patch-bap0b-completion-
markers` dry-runs cleanly and now hooks `0x004192c8`, `0x00419544`,
`0x00419550`, `0x00419590`, and `0x00419598` instead. Its marker slots did not
fire in the latest runtime before the null-PC crash.

The next useful work is tooling, not more blind payload trials:

```text
1. Add a reusable marker-window reader/decoder for 0x01a72f60.
2. Add a safer runtime launcher that always tears down go run child processes.
3. Add a way to diff/label applied diagnostic marker maps per EBOOT.
4. Use Ghidra first for the caller/scheduler path that should invoke 0x004192c8.
```

### 2026-05-10 22:20 PDT Patcher Reset to Baseline, GDB Becomes Live Inspection Path

The large diagnostic/force/marker patch surface was removed from
`tools/patch_eboot.py`. The script now only supports the clean local-server
baseline:

```text
always: low local UDP bind fixes for Demonware and voice-adjacent sockets
optional: --ca-cert
optional: --patch-tls-callback
optional: --patch-demonware-auth
optional: --patch-demonware-auth-result
optional: --patch-content-manifest-signature
optional: --patch-content-manifest-defaults
```

The expected active command remains:

```sh
python3 tools/patch_eboot.py \
  --ca-cert .d1/certs/d1-local.crt \
  --patch-demonware-auth \
  --patch-content-manifest-signature \
  --patch-content-manifest-defaults
```

Validation performed immediately after the reset:

```text
python3 -m py_compile tools/patch_eboot.py
python3 tools/patch_eboot.py --help
python3 tools/patch_eboot.py --dry-run --ca-cert .d1/certs/d1-local.crt \
  --patch-demonware-auth --patch-content-manifest-signature \
  --patch-content-manifest-defaults
```

All three passed. Future runtime work should use RPCS3's GDB server for
breakpoints/registers/memory instead of adding new informational EBOOT marker
patches. The historical marker findings are still useful as evidence, but the
active implementation goal is now server/protocol work plus live inspection.

### 2026-05-10 21:59 PDT GDB Stub Behavior and Clean Baseline Progress

RPCS3's GDB server is active on `127.0.0.1:2345`, but attaching with
`target remote` stops the emulated target. The stub also reports detach as
unsupported. Killing or closing GDB can leave RPCS3 paused or leave the stub with
a stale `CLOSE_WAIT` client until RPCS3 is restarted.

Practical workflow:

```text
1. Start RPCS3 and get through the title prompt first.
2. Attach GDB only when about to inspect a specific edge.
3. Set one or a small number of breakpoints.
4. Use `continue` immediately after attach/breakpoint setup.
5. Use GDB interrupt to pause for inspection.
6. Prefer restarting RPCS3 over trying to detach/re-attach repeatedly.
```

Avoid broad batch GDB scripts with many auto-continue software breakpoints. The
first attempt stalled at the title screen and later hit an RPCS3 SPU fatal after
the session was killed:

```text
Segfault executing location 00000003890e2d70 at 00000003890e2d70
SPU[0x3000100] JQSPURSCellSpursKernel3
```

A fresh clean-baseline run, with no GDB attached and the title prompt advanced
manually, reached the known BAP blocker again:

```text
SignOn request/response
bdAuth request/response
Demonware lobby auth_done and ready
GET https://www1.signon.deadorbit.net/m
BAP id 0x19 -> 0x1a
BAP id 0x79 -> 0x7a
BAP id 0x12e -> 0x12f
BAP id 0x0a ctx 3 payload_len 47
server queued id 0x0b ctx 3 id0b-token1f7-msg0-handle1-term
first keepalive id 0xfa ctx 4 -> 0xfb
server sent generated id 0x0b ctx 3 payload_len 19
BAP and lobby disconnected immediately afterward
```

This confirms the current blocker is still the validity/effect of the stage-19
BAP `0x0b` response path, not the removed diagnostic patches or title input.

### 2026-05-10 22:40 PDT GDB Limits and Stage-19 Dispatcher Mapping

Attaching GDB to RPCS3 does stall the emulated target until GDB is continued.
This is visible at the title screen: after `target remote 127.0.0.1:2345`, the
game appears stuck until `continue` is issued, then a later controller `X` press
can advance normally. Treat GDB as a stop-the-world debugger for this stub, not
as a passive observer.

The stub also reports frequent PS3 syscall stops as `SIGTRAP` at `0x000f7cf8`.
Using `handle SIGTRAP nostop noprint nopass` gets through those syscall traps,
but it likely suppresses ordinary software breakpoint stops as well. Any trial
that said "no breakpoint hit" with SIGTRAP ignored is weak evidence. Future GDB
work should try a smaller manual flow, hardware breakpoints if supported, or a
single breakpoint followed by immediate inspection, and should restart RPCS3
after the session because detach is unsupported.

Two timing checks narrowed the current server-side blocker:

```text
45s delayed generated 0x0b:
  BAP 0x0a queued response after first keepalive
  Demonware lobby closed during the delay before 0x0b was sent
  conclusion: 45s delay exceeds a client timeout

3s delayed generated 0x0b:
  BAP 0x0a queued response after first keepalive
  server sent generated 0x0b payload_len 19
  BAP and lobby closed immediately after the 0x0b
  conclusion: timing alone is not the fix
```

Static disassembly now gives a clearer model for the generated `0x0b` path:

```text
0x0051b9d8  idx-1 response wrapper for generated id 0x0b
0x0051ce6c  builds three callback spans, then calls 0x0086c154
0x0086c154  selects and calls the generated-completion callback
0x00bb8a40  expected field-2 promotion callback for the stage-19 investment row
0x00295794  promotion target after span A/body and span C/identity decode
```

Important correction: the current `id0b-token1f7-msg0-handle1-term` body only
feeds span A, the generated message body. `0x0051ce6c` builds span C separately
from the original row/header pointer via the descriptor returned by
`0x00411048`. The six-qword identity used by `0x00bb8a40` therefore is not
encoded directly in our 19-byte body. The next useful question is whether the
mirrored secondary row carries a valid span-C identity and reaches
`0x0051ce6c`/`0x0086c154`, not whether the minimal span-A body can be parsed.

Current clean baseline status remains:

```text
SignOn OK
Demonware bdAuth OK
Demonware lobby auth OK
GET /m OK
BAP 0x19/0x79/0x12e OK
BAP 0x0a seen
generated BAP 0x0b sent
BAP/lobby close immediately after 0x0b
no character list or character creation reached cleanly
```

### 2026-05-10 23:15 PDT Response Queue/Event Path Correction

Follow-up static work with Ghidra xrefs and short `gdb -batch` disassemblies
corrected the current queue model. `0x004192c8` is not the normal completion
dispatcher for the stage-19 generated `0x0b` response. The useful path to keep
probing is:

```text
0x00414da4  original request setup, builds 88-byte header
0x00417f30  outgoing generated request packager/dispatcher
0x004181cc  incoming response/event parser
0x00417740  queue insert
0x0041865c  queue row serializer/drain
0x00419dcc  simulation event replay
0x0041849c  manager route when manager+0x8c == 1
0x004182c8  generated response completion consumer
0x0051b9d8 -> 0x0051ce6c -> 0x00bb8a40 -> 0x00295794
```

Important details:

```text
0x00414da4 copies 74 bytes of original request header, then stores token high/low
           halves at header offsets 0x50 and 0x54.
0x00417f30 packages the original request header. For idx 1 it takes the queued
           handling path because vslot +0x0c returns 1.
0x004181cc parses returned response/event payloads and feeds 0x00417740.
0x00417740 allocates a 0x78-byte row and copies the original header into it.
0x0041865c serializes a queued row and preserves the generated index/response id
           into the event arguments before advancing manager+0x2124.
0x00419dcc chooses 0x0041849c unless 0x66c1fc and 0x66c2d4 are both true.
```

Ghidra decompiled the two `0x00419dcc` branch gates:

```text
0x0066c1fc true when:
  DAT_0197ede0 != 0
  DAT_0197ede0[0x2740] != 0
  DAT_0197ede0[0] == 0
  DAT_0197ede0[1] != 0

0x0066c2d4 true when:
  DAT_0197ede0 != 0
  (DAT_0197ede0[0] != 0 || DAT_0197ede0[1] != 0)
  *DAT_0197ede4 != 0
```

These look like game-instance/simulation state gates. On the next GDB run, stop
at the first `0x00419dcc` after generated `0x0b` and read `DAT_0197ede0`,
`DAT_0197ede4`, bytes `base+0`, `base+1`, `base+0x2740`, event words
`+0/+4/+8/+0xec/+0x200f0`, and the target manager's `+0x8c` using manager base
`0x019068a0`. A hit at `0x00419dfc` means both gates were true and the replay is
taking alternate `0x00418530`; a hit at `0x00419e20` means fallback manager
replay into `0x0041849c`. This should determine whether the replay branch or
manager state is rejecting completion before `0x004182c8`.

Added `tools/rpcs3_gdb_probe.py` to generate that probe without another EBOOT
marker patch:

```text
python3 tools/rpcs3_gdb_probe.py event-replay
gdb -q -x .d1/gdb/event-replay.gdb
```

The command file uses software breakpoints by default and breaks at
`0x00419dcc`, `0x00419dfc`, and `0x00419e20` to identify the selected branch. It
prints the event pointer, game-instance globals, event words, derived manager,
manager `+0x8c`, and queue counters. It intentionally leaves the target stopped
after each hit unless generated with `--continue-after-hit`.

Lovelace's follow-up static read agrees with this: for stage-19 generated BAP
completion, the expected normal route appears to be fallback
`0x00419dcc -> 0x0041849c`, not the both-gates-true `0x00418530` path. The
alternate path still can call `0x004182c8`, but passes zero for the manager
callback/context stack argument and a static playback/handle-response context
instead of `manager+0x41c4`, so it is unlikely to be the manager-scoped
investment promotion route.

Lovelace also confirmed there is no obvious missing required field in our
current 19-byte `0x80801825` body. The nested `0x80801941` fields are
presence-gated and optional from static evidence. The better next probe is not a
new guessed server payload; it is to verify whether the event replay reaches
`0x0041849c/0x004182c8`, and if not, whether the branch gate or serialized queue
row is the reason the client closes after the generated `0x0b`.

2026-05-10 live GDB event-replay probe result:

```text
RPCS3 GDB stub behavior:
  - attaching GDB stops/stalls the emulated target until `continue`
  - hardware breakpoints were rejected by the stub
  - software breakpoints were accepted at 0x00419dcc, 0x00419dfc, 0x00419e20

server probe:
  - delayed generated BAP id 0x0b until 8s after first keepalive
  - server sent id 0x0b at 23:02:29.562
  - BAP/lobby closed at 23:02:47.532

GDB result:
  - no breakpoint output for 0x00419dcc, 0x00419dfc, or 0x00419e20
  - after interrupt, GDB stopped at the recurring RPCS3 SIGTRAP 0x000f7cf8
  - breakpoints remained installed and 0x00419dcc disassembled correctly
```

Treat this as weak but useful evidence: either the generated `0x0b` response is
rejected before the event-replay function at `0x00419dcc`, or software
breakpointing through this RPCS3 GDB stub is not reliable enough for this
address range. The next static target should move one step earlier to the
producer/decoder that should feed `0x00419dcc`, especially the type-`0x11`
handler around `0x00824be0` and nearby functions that populate event rows.

Follow-up static correction: the type-`0x11` path has two relevant sides.
`0x00824be0` is the decode/apply side that calls `0x00419dcc`, but
`0x008248cc` is the serialize/insert side and it calls `0x00419d90` at
`0x008248b0`. `0x00419d90` derives the manager from object word `+4` using
global `0x019068a0`, then calls `0x004181cc(manager, object)`. The latter is
the generated response parser that can call `0x00417740` if manager `+0x8c == 1`
and the schema parser accepts the object payload.

Added a second GDB probe:

```text
python3 tools/rpcs3_gdb_probe.py response-dispatch --continue-after-hit
gdb -q -x .d1/gdb/response-dispatch.gdb
```

This probe breaks at `0x008248b0`, `0x00419d90`, `0x004181cc`, `0x00418270`,
`0x004182b4`, `0x00417740`, `0x0041865c`, and `0x004182c8`. Use it before the
next payload experiment to distinguish parser rejection, queue insertion, queue
drain, and final generated-completion dispatch.

First live response-dispatch attempt result:

```text
server/RPCS3:
  - launched cleanly on EBOOT.d1patch.elf
  - Cross triggered SignOn, Demonware auth, lobby auth, /m, BAP 0x19/0x79/0x12e
  - GDB attached after 0x12e and installed all response-dispatch breakpoints

GDB failure mode:
  - after `continue`, RPCS3 immediately reported the recurring SIGTRAP at 0x000f7cf8
  - the non-interactive gdb process then exited because stdin closed
  - RPCS3 remained paused until stopped
  - no response-dispatch breakpoint output was produced
```

This was a tooling failure, not evidence about the `0x0b` payload. The probe
generator now emits `handle SIGTRAP nostop noprint pass` before attaching so the
next run should continue through RPCS3's internal trap instead of stopping the
emulator at `0x000f7cf8`.

Second live response-dispatch attempt:

```text
server/RPCS3:
  - reached BAP 0x19, 0x79, 0x12e cleanly
  - server received BAP 0x0a context 3 and queued generated id 0x0b
  - GDB attached before first BAP keepalive could trigger the delayed response

GDB result:
  - breakpoints installed
  - after the generated `handle SIGTRAP nostop noprint pass`, `continue`
    produced `warning: Invalid remote reply:`
  - RPCS3 stayed paused; a manual `continue` did not resume it
  - no response-dispatch breakpoint output was produced
```

Conclusion: the currently exposed RPCS3 GDB stub on this macOS build is not yet
usable for this live attach workflow. Keep `tools/rpcs3_gdb_probe.py` because
the address set is useful if the stub is fixed or a different RPCS3 build is
used, but do not spend more iterations treating the missing GDB hits as client
behavior. Continue with Ghidra/static analysis or a more reliable runtime
instrumentation channel.

Switched back to small marker-only EBOOT instrumentation per user direction.
Added `tools/patch_eboot.py --patch-bap0b-secondary-markers`, scoped to the
current BAP `0x0b` blocker:

```text
marker base: 0x01a72f60
patched sites:
  0x004188bc  primary-row retire entry
  0x00418b50  primary-row retire return/mirror result
  0x004192c8  secondary queue processor entry
  0x00419544  secondary row before generated handler lookup
  0x00419550  generated handler lookup result
  0x00419590  callback target before bctrl
  0x00419598  callback return
```

This marker set does not skip stages or force success; it only writes to the
existing marker window and tail-calls/preserves the original instructions. Also
added `tools/read_bap0b_markers.py` so future runs can decode the marker window
without manually labeling `read32` output.

First runtime with the restored marker-only patch:

```text
EBOOT:  EBOOT.d1bap0bsecondary.elf
server: -bap-0a-trigger first-keepalive
        -bap-0a-response id0b-token1f7-msg0-handle1-term

server progress:
  - SignOn, bdAuth, lobby auth, /m, BAP 0x19/0x79/0x12e all reached
  - client sent BAP 0x0a context 3
  - server queued generated id 0x0b, but did not send it yet because no
    subsequent BAP 0xfa keepalive arrived

RPCS3:
  - paused on the known null-PC fault before generated id 0x0b was sent
```

Marker window at the pause:

```text
last_tag                         = 0x0b51 primary-row retire return
retire_manager                   = 0x405b5b30
retire_entry_primary_count       = 1
retire_entry_processed_cursor    = 1
retire_entry_secondary_count     = 0
retire_ret                       = 1
retire_after_primary_count       = 0
retire_after_processed_cursor    = 1
retire_after_secondary_count     = 1
retire_after_secondary_cursor    = 0
secondary queue processor entry  = not reached
secondary row/callback markers   = not reached
completion/promotion markers     = not reached
```

Important caveat: because generated id `0x0b` had not been sent yet, this
retire/mirror event cannot be treated as evidence about the generated `0x0b`
row. The restored marker sites are currently too broad and can record unrelated
queue traffic. The next marker refinement should record row identity at
`0x004188bc`/`0x00418b50` (row pointer and row words such as `+0x00/+0x04/+0x08`)
or predicate the marker on the generated row's table/index before using it to
draw conclusions about the BAP `0x0b` response.

### 2026-05-10 23:58 PDT - Marker-Only 0x0b Dispatch Correction

Per the switch back to small debug/discoverability patches, the active
`--patch-bap0b-secondary-markers` patch was refined instead of reintroducing
stage skips. It now also records:

```text
0x00418914  primary retire row pointer and row words +0/+4/+8
0x0041831c  generated-completion virtual call 0 target
0x0041837c  generated-completion schema decode call target
0x004183b4  generated-completion handler call target
0x0041844c  generated dispatch selected callback target
0x00418480  generated-completion fallback callback target
0x0041a00c  BAP 0x0b parser wrapper entry args
0x0041a038  BAP 0x0b parser wrapper return regs
```

The dispatcher marker cave is in a separate validated zero run at
`0x0120ebf0`; the older secondary-queue cave at `0x01271510` remains 0x250
bytes. Dry-run byte verification, `py_compile`, `git diff --check`, and
`go test ./...` passed after this split.

Three focused runs with:

```text
-bap-0a-trigger immediate
-bap-0a-response id0b-token1f7-msg0-handle1-term
```

all reached SignOn, bdAuth, lobby auth, `/m`, BAP `0x19`, encrypted `0x79`,
encrypted `0x12e`, client encrypted `0x0a`, and server generated encrypted BAP
id `0x0b` context `3`. RPCS3 then paused on the recurring null-PC PPU fault:

```text
Segfault executing location 0000000000000000 at 0000000000000000
```

The row-identity marker showed the broad primary-row retire marker was firing
for the client's outgoing `0x0a` request row, not for the generated `0x0b`
response:

```text
retire_row_ptr     = 0x43db1500
retire_row_word_00 = 0
retire_row_word_04 = 1
retire_row_word_08 = 0x43d31550

0x43d31500 contains:
  00 30 00 00 ...
  52 50 43 53 33 5f 37 4b 43 4a 30 55 49 55 63 55
  ... c3 84 73 a5 3c 17 a7 9e 00
```

Those bytes are the live client `0x0a` request identity/body
(`RPCS3_7KCJ0UIUcU...`), so the retire/mirror markers cannot be used as proof
that the generated `0x0b` response parsed, enqueued, or mirrored.

The new generated-completion markers all stayed zero after the generated
`0x0b` response and null-PC pause:

```text
completion_call0_target              = 0
completion_decode_target             = 0
completion_handler_target            = 0
generated_selected_callback_target   = 0
completion_fallback_target           = 0
```

The parser wrapper markers also stayed zero:

```text
parser0b_entry_r3..r10  = all 0
parser0b_return_r3..r10 = all 0
```

Current corrected interpretation:

```text
server-generated encrypted BAP id 0x0b is sent,
but the client faults before entering 0x0041a00c (the static id-0x0b
direction-1 generated parser wrapper) and before the generated-completion
consumer at 0x004182c8.
```

This supersedes older notes that claimed the current `id0b-token1f7-msg0-
handle1-term` body was proven to parse/enqueue/drain. Those older conclusions
came from broader markers and are now considered ambiguous unless reproduced
with row identity or a parser-entry marker hit. The next marker should move
one level earlier than `0x0041a00c`: the BAP id-to-parser dispatch/lookup layer
that should select the parser object or its OPD before calling the wrapper.

### 2026-05-11 00:12 PDT - Parser Table Lookup Marker

Added one more marker-only probe to the active
`--patch-bap0b-secondary-markers` build: `FUN_0041501c` now records the last
BAP parser-table lookup's shifted index, table base, result pointer, and LR
return address. This preserves the original `lwzx` table read and returns
directly to the caller.

Focused run:

```text
-bap-0a-trigger immediate
-bap-0a-response id0b-token1f7-msg0-handle1-term
```

again reached SignOn, bdAuth, lobby auth, `/m`, BAP `0x19`, encrypted `0x79`,
encrypted `0x12e`, client encrypted `0x0a`, and then sent generated encrypted
BAP id `0x0b` context `3`. RPCS3 then paused on the same null-PC PPU fault.

Marker values at the pause:

```text
parser_lookup_shifted_index = 0x0000002c  # id 0x0b
parser_lookup_table_base    = 0x0175fba8
parser_lookup_result        = 0x01906794
parser_lookup_lr            = 0x00418ce4
```

Static/live pointer chain:

```text
*(0x0175fba8 + 0x2c) = 0x01906794
*(0x01906794 + 0x00) = 0x012b9a40  # parser object vtable
*(0x012b9a40 + 0x00) = 0x01728688  # OPD
*(0x01728688 + 0x00) = 0x000614a0  # returns 0x0b
*(0x012b9a40 + 0x0c) = 0x017286a0  # OPD for 0x0041a00c wrapper
*(0x017286a0 + 0x00) = 0x0041a00c
```

Ghidra context shows the live lookup returns to `0x00418ce4` in the primary
queue drain path:

```text
0x00418ce0  bl 0x0041501c
0x00418ce4  lwz r4,0(r3)
0x00418ce8  lwz r4,0(r4)
0x00418cec  lwz r4,0(r4)
0x00418cf0  mtctr r4
0x00418cf4  bctrl
```

This rules out "id 0x0b parser table lookup returned null" as the direct cause
of the null-PC fault. The id table entry is present, and its slot-0 OPD points
to `0x000614a0`, not zero. It also explains why the current marker at
`0x0041a00c` stayed zero: this specific live path is calling vtable slot `+0`,
not the generated parser wrapper at vtable slot `+0x0c`.

Next narrow marker target: record the actual `mtctr`/`bctrl` target and return
around `0x00418cf0`/`0x00418cf4`, plus the row pointer feeding
`0x00418cb8`, before adding or guessing any more response fields. The broader
primary-retire marker still records the outgoing client `0x0a` row, so row
identity remains mandatory for interpreting post-queue markers.

### 2026-05-11 00:38 PDT - Post-Retire Pump Boundary

Expanded the marker-only `--patch-bap0b-secondary-markers` diagnostics without
adding any bootflow force/skip behavior. The new probes preserve original
instructions and record:

```text
0x00418cf4  primary drain parser slot-0 call target/row/return
0x00418b58  primary retire epilogue saved caller LR
0x007c4950  caller state immediately after primary retire returns
0x007c4aa0  same caller cleanup entry
0x007c4b94  same caller epilogue
0x007c4e24  outer caller virtual call target/return
0x007c4e94  outer caller epilogue
```

The generated-dispatch cave at `0x0120ebf0` is now bounded to the validated
0x400-byte zero run. A separate outer-caller marker cave at `0x012133f0` uses
0x120 bytes from another validated zero run. Dry-run verification passed.

Focused runtime:

```text
-bap-0a-trigger immediate
-bap-0a-response id0b-token1f7-msg0-handle1-term
```

again reached SignOn, bdAuth, lobby auth, `/m`, BAP `0x19`, encrypted `0x79`,
encrypted `0x12e`, client encrypted `0x0a`, and server-generated encrypted BAP
id `0x0b` context `3`. RPCS3 still paused on the null-PC PPU fault.

New marker values at the pause:

```text
parser_lookup_shifted_index       = 0x2c      # id 0x0b
parser_lookup_result              = 0x01906794
primary_drain_slot0_target        = 0x000614a0
primary_drain_slot0_ret           = 0x0000000b
primary_ret_epilogue_saved_lr     = 0x007c4950

caller_after_retire_r3            = 1
caller_after_retire_error_slot    = 0
caller_after_retire_row_ptr       = 0x43ca2620
caller_after_retire_row_word_00   = 3
caller_after_retire_row_word_04   = 1
caller_epilogue_return_r3         = 1
caller_epilogue_saved_lr          = 0x007c4de0

outer_virtual_object              = 0x405b5b30
outer_virtual_target              = 0x004185b8
outer_virtual_ret                 = 0
outer_epilogue_return_r3          = 1
outer_epilogue_saved_lr           = 0x007c53c8
```

This moves the known fault boundary outward again:

```text
0x00418cf4 slot-0 id method returns normally
0x004188bc/0x00418b58 primary retire returns normally
0x007c47d8 caller returns normally
0x007c4c7c outer BAP pump caller returns normally
null-PC happens after returning to 0x007c53c8
```

Static context around the next caller:

```text
0x007c53c4  bl 0x007c4c7c
0x007c53c8  cmpwi r3,0
0x007c53d8  bl 0x007c42c0     # reached if r3 != 0
0x007c541c  profile/status branch after 0x007c42c0 returns nonzero
0x007c5580  later epilogue/exit region
```

Next useful marker target is this caller around `0x007c53c8` and the
`0x007c42c0` call/return. The latest evidence says the current server response
gets through several BAP pump layers cleanly; the remaining null-PC is not the
id table, the `0x00418cf4` slot-0 call, or the immediate retire/caller returns.

### 2026-05-11 00:47 PDT - State-Machine Tick Boundary

Added one final marker-only epilogue probe at `0x007c5e2c`, the shared exit of
the BAP/profile state-machine tick that was reached through the high-caller
path. This probe only records the return value, saved LR, manager pointer,
state field, and error slot, then executes the original stack restore.

Focused runtime stayed consistent:

```text
server sent generated encrypted BAP id 0x0b context 3
RPCS3 paused on the null-PC PPU fault
last marker tag = 0x0be0 (BAP state-machine epilogue)
```

New marker values:

```text
high_profile_call_ret              = 1
high_epilogue_return_r3            = 0
high_epilogue_saved_lr             = 0x007c5e2c

state_machine_epilogue_return_r3   = 0
state_machine_epilogue_saved_lr    = 0x00414a70
state_machine_epilogue_manager     = 0x405ae120
state_machine_epilogue_state       = 7
state_machine_epilogue_error_slot  = 0
```

Updated boundary:

```text
0x007c42c0 returns 1
0x007c5318 high BAP/profile tick returns 0
0x007c5cf4 / 0x007c5e2c state-machine tick returns 0 with state 7
null-PC happens after returning to 0x00414a70
```

Static context for `0x00414a70`: the caller is a higher-level loop over entries
from `manager+0x6780`. For each selected object it resolves an object via
`0x007c6360`, checks `0x007c5f94` and `0x007c2b04`, then calls the object's
state tick:

```text
0x00414a48  mr r3,r28
0x00414a4c  bl 0x007c5f94
0x00414a58  mr r3,r28
0x00414a5c  bl 0x007c2b04
0x00414a68  mr r3,r28
0x00414a6c  bl 0x007c5cf4
0x00414a70  addic r29,r29,1
```

The next probe, if continuing this marker strategy, should instrument the
`0x00414a70` caller loop and its epilogue, not the BAP parser or immediate
`0x0b` response handling.

### 2026-05-11 01:02 PDT - Generated Completion Static Branch Notes

Static follow-up on the generated BAP completion path around `0x00419dcc`
found two plausible branches:

```text
0x00419dcc -> 0x0041849c  normal fallback-manager path
0x00419dcc -> 0x00418530  alternate playback/replay-style path
```

The branch appears to be controlled by the broad global gates behind
`0x0066c1fc` and `0x0066c2d4`, which read state under `0x0197ede0` and
`0x0197ede4`. These do not look like row-specific BAP validators. For the
generated stage-19 event, the fallback-manager path currently looks like the
normal route; the playback path is still valid code, but it passes zero for
the manager-scoped arguments that the fallback path supplies.

If the marker strategy moves back into generated-completion handling, capture
the first `0x00419dcc` hit after generated id `0x0b`:

```text
r3 event pointer
u32[event+0x00]
u32[event+0x04] manager index
u32[event+0x08] parser/table index
u32[event+0xec]
u32[event+0x200f0]
u32[0x0197ede0] and related gate bytes
u32[0x0197ede4] and related gate word
```

For the fallback path, `base = u32[0x019068a0]` and
`manager = base + u32[event+0x04] * 0x41c8`; `u32[manager+0x8c]` must be `1`
or `0x0041849c` rejects before the later virtual callback.

### 2026-05-11 01:28 PDT - Bootflow Caller Loop Exits Normally

Extended the marker-only `--patch-bap0b-secondary-markers` diagnostics one
level farther out from the `0x007c5cf4` state-machine tick. The new marker
sites record the first loop in `0x00414940` and the caller epilogue after that
loop returns:

```text
0x00414a1c  first bootflow loop entry
0x00414a6c  first loop state-machine tick call/return
0x00414a70  first loop increment
0x00414af0  bootflow caller epilogue
```

The reduced markers fit in the validated `0x012133f0..0x012137ef` cave. An
earlier attempt to add a new cave at `0x012136f0` failed dry-run because that
range is real nonzero data, not padding.

Focused runtime again reached the usual clean path and sent generated encrypted
BAP id `0x0b` context `3` with the current
`id0b-token1f7-msg0-handle1-term` body. RPCS3 paused on the same null-PC fault,
but the marker window moved the boundary outward:

```text
last_tag                       = 0x0be9
primary_drain_slot0_target     = 0x000614a0
primary_drain_slot0_ret        = 0x0000000b
outer_virtual_target           = 0x004185b8
high_profile_call_ret          = 1
first_loop_entry_manager       = 0x01900000
first_loop_entry_index         = 3
first_loop_entry_slot_id       = 0xffffffff
bootflow_caller_epilogue_r3    = 0x405c6558
bootflow_caller_epilogue_lr    = 0x0079740c
```

Important caveat: because the tick marker wraps the `bl 0x007c5cf4` call from
inside the cave, the older `state_machine_epilogue_saved_lr` value can now show
the cave return address (`0x0121374c`) instead of the original `0x00414a70`.
The newer `0x0be9` epilogue marker proves the original `0x00414940` caller loop
still returned normally to `0x0079740c`.

Static context at the return site:

```text
0x00797408  bl 0x00414940
0x0079740c  li r3,0
0x00797410  stb r3,0x44d8(r30)
0x00797414  stb r3,1(r29)
0x0079741c  bl 0x003016a8
0x00797420  bl 0x0010df80
0x00797428  b 0x00c85e14
```

PINE state at the pause still showed stage 19 blocked, not promoted:

```text
bootflow manager *(0x018ea5f4)      = 0x4074b6a0
manager current/requested stage     = 19 / 19
stage19 object                      = 0x018eae78
stage19 +0x30/+0x34/+0x38/+0x3c     = 7 / 2 / 0 / 0x9402
```

So the current server response is still not satisfying
`bootflow:investment_signin`. The immediate BAP parser/pump chain and the
`0x00414940` caller loop are no longer the highest-signal target. The next
useful target is either the scheduler/callback path after return to
`0x0079740c` and `0x0010b8b8`, or the server-side generated response object
that should promote the investment row from status 2 to status 3.

### 2026-05-11 01:34 PDT - Selector Payload And Scheduler Boundary

Static inspection of the generated callback resolver at `0x0086c154` showed it
reads decoded generated-object fields at `object+0x08` and `object+0x0c` to
select a generated callback. The generated entry-18 table includes callbacks at
`0x000a62a0`, `0x00bb89a8`, and `0x00bb8a40`, and earlier runtime notes had
entry 18 associated with runtime type `0x8080345b`.

Added server response mode
`id0b-token1f7-entry18-selector-term` as a bounded diagnostic. It sends a
direction-1 schema `0x01f7` payload with field1 set to
`0x8080345b00000000` and fields2/3 zero. Runtime result: invalid/unchanged.
The client still reached the same BAP path and paused on the same null-PC
fault; stage 19 remained blocked at local state `+0x30=7`, `+0x34=2`, and the
generated-completion/promotion markers stayed zero. Treat this mode as a
failed selector hypothesis, not a better baseline.

Then extended the marker-only `--patch-bap0b-secondary-markers` patch into the
scheduler path after the bootflow caller returns to `0x0079740c`. New marker
sites:

```text
0x0010ba08  optional scheduler/global callback target before bdnzctrl
0x0010ba70  scheduler event callback target before bdnzctrl
0x001220e0  first indirect target inside scheduler event callback 0x00122090
```

Runtime with the current baseline response
`id0b-token1f7-msg0-handle1-term` showed the first scheduler callbacks are not
the null-PC target:

```text
last_tag                      = 0x0bf2
scheduler_global_object       = 0x017311f0
scheduler_global_target       = 0x00693a6c
scheduler_global_ret          = 0
scheduler_event_record        = 0x4085f980
scheduler_event_handler_ptr   = 0x0171df08
scheduler_event_target        = 0x00122090
scheduler_event_ret           = 0   # outer event call did not return before crash
scheduler_inner_event_record  = 0xd0113be0
scheduler_inner_context       = 0x4423af28
scheduler_inner_target        = 0x002fef8c
scheduler_inner_ret           = 1
```

The scheduler event callback `0x00122090` reconstructs a context pointer from
the event record, stores it in `r30`, then calls through `*(context_pair_hi)`.
In this run that first inner callback was `0x002fef8c` and returned `1`, so the
null-PC is later than the first indirect call inside `0x00122090`.

Useful paused memory from the same run:

```text
event record 0xd0113be0:
  +00 0x4423af28
  +04 0x0029c944
  +08 0x01725e00
  +0c 0x70b34d60
  +10 0x00812380
  +14 0x5bfe1b02
  +18 0xffffffff
  +20 0x00000007
  +24 0x00000007
  +28 0x00000009

context 0x4423af28:
  +00 0x00000000
  +04 0x000004b7
  +08 0x00000000
  +0c 0x00812380
  +10 0x40524fd0
  +14 0x0000000e
  +18 0xffffffff
  +1c 0xffffffff
  +20 0xffffffff
  +24 0x00812380
  +28 0x40525060
  +2c 0x0000000e
  +30 0xac000000
  +3c 0x000004b8
```

Next highest-signal patch is inside `0x00122090` after `0x001220e8`:
record `r30+0x08/+0x10/+0x14`, the `cmpw` at `0x001220f4`, whether it exits at
`0x00122100`, or enters the completion block at `0x0012210c` and calls
`0x00121e40`/`0x000fb1a8`. This should show whether the scheduler event is a
normal end-of-frame task that later exposes missing investment/profile state,
or the immediate source of the null-PC.

2026-05-11 follow-up scheduler marker trial with the added post-inner,
completion-entry, and completion-lookup markers reached the same RPCS3 null-PC
crash after generated encrypted BAP id `0x0b` was queued. Runtime used
`id0b-token1f7-msg0-handle1-term` and the diagnostic EBOOT
`EBOOT.d1bap0bsecondary.elf`.

RPCS3 screenshot:

```text
.d1/screenshots/rpcs3-20260511-014313.png
```

The screenshot and log both confirmed a fatal null-PC crash:

```text
Segfault executing location 0000000000000000 at 0000000000000000.
```

New marker values from this run:

```text
last_tag                              = 0x0bf2
scheduler_inner_target               = 0x002fef8c
scheduler_inner_ret                  = 1
scheduler_post_inner_record          = 0xd0192be0
scheduler_post_inner_context         = 0x4423b008
scheduler_post_inner_count           = 0
scheduler_post_inner_limit           = 7
scheduler_post_inner_table           = 0x404b62f0
scheduler_post_inner_event_count     = 0x03ff4002
scheduler_completion_record          = 0xd0192be0
scheduler_completion_context         = 0x4423af98
scheduler_completion_event_field10   = 0x00812001
scheduler_completion_event_field14   = 0x03ff4002
scheduler_completion_context_table   = 0x404b61d0
scheduler_completion_context_limit   = 8
scheduler_lookup_arg_r3              = 0x4423af80
scheduler_lookup_arg_r4              = 0x4423af98
scheduler_lookup_ret                 = 0
```

Static context from the clean EBOOT:

```text
0x00122090  scheduler event callback
0x001220e0  mtctr r3
0x001220e4  bdnzctrl              # first inner callback
0x001220e8  lwz r3,8(r30)
0x001220fc  beq 0x0012210c        # completion block when incremented count == limit
0x00122174  bl 0x00121e40         # queue pop from computed descriptor
0x00122178  cmpwi r3,0
0x0012217c  beq 0x00122100        # empty queue exits
0x0012218c  bl 0x000fb1a8         # only called for non-empty queue pop
```

`0x00121e40` is a small lock-free ring/queue pop helper. Returning `0` means
the computed completion queue was empty, and the local caller exits normally via
`0x00122100`. Therefore `scheduler_lookup_ret=0` is useful state, but it is not
itself the null-PC target.

Important correction: `last_tag` still ended at `0x0bf2`. The later
`0x0bf3`-`0x0bf5` slots were populated by earlier scheduler-event invocations,
but the final observed boundary before the crash was another entry into the
inner scheduler callback. The most likely next diagnostic is to instrument
inside `0x002fef8c`, or wrap its direct subcalls, to find which call chain
eventually branches through a null target.

Tried a broad `0x002fef8c` direct-subcall wrapper patch under
`--patch-scheduler-inner-markers`. First version placed wrappers at
`0x01706080`; RPCS3 immediately faulted with:

```text
Unknown/Illegal opcode: 0x00000000 at 0x1706080
```

That file-backed zero range is not usable as a runtime code cave despite being
patchable in the ELF. Retargeted the wrappers into known-loaded `0x0127xxxx`
zero ranges. That booted farther and no longer faulted at the cave, but it
paused before SignOn with an SPU STOP instead of reaching the normal login
flow:

```text
SPU[0x4000100] Thread (JQSPURSCellSpursKernel4)
Unknown STOP code: 0x8c
```

The server saw NAT keepalives only and no `/SignOn` request, so this broad
wrapper patch is too disruptive for bootflow trials. Keep the option as a
failed diagnostic unless narrowed heavily; do not treat its marker state as
evidence about the BAP `0x0b` server response.

## 2026-05-11 02:29 PDT - Scheduler 0x0079666c Boundary

Added a narrow fixed-point diagnostic flag, `--patch-scheduler-79666c-step-markers`, after the `0x002fef8c` inner scheduler markers showed the null-PC occurs inside the call to `0x0079666c` from `0x002ff038`. The first implementation placed caves at `0x01272c00+`; that booted to an SPU illegal-instruction pause before SignOn and is not evidence about the server path. The flag now uses the same two known-good `0x01270d10`/`0x01272430` cave ranges and is mutually exclusive with `--patch-scheduler-inner-step-markers`.

Useful run:

```text
EBOOT:      EBOOT.d179666csteps2.elf
server log: .d1/runlogs/server-79666csteps2-20260511-022646.log
markers:    .d1/runlogs/markers-79666csteps2-20260511-022646.txt
screenshot: .d1/screenshots/rpcs3-20260511-022806.png
```

This run hit the normal null-PC crash:

```text
Segfault executing location 0000000000000000 at 0000000000000000.
```

Marker result:

```text
last_tag                         = 0x0c1a
scheduler_79666c_step_site       = 0x0079671c
scheduler_79666c_step_r3         = 0x0000bbdd
scheduler_79666c_step_r30        = 0x018a0000
scheduler_79666c_step_r31        = 0x019b71a0
scheduler_inner_target           = 0x002fef8c
scheduler_inner_ret              = 1
scheduler_lookup_ret             = 0
```

Interpretation: `0x0079666c` entered its large init block. Execution passed the first init call at `0x00796718` and reached the fixed point at `0x0079671c`, then crashed before the next coarse marker at `0x00796798`. The next useful probe is within the direct-call group from `0x00796724` through `0x00796794`:

```text
0x00796724 bl 0x0002bf20
0x00796728 bl 0x007b420c
0x0079672c bl 0x007af0b4
0x00796730 bl 0x007aadc8
0x00796734 bl 0x007b32d4
0x00796738 bl 0x007d5158
0x0079673c bl 0x007f2400
0x00796740 bl 0x0042b4a8
0x00796744 bl 0x0042bf18
0x00796748 bl 0x0042a750
0x0079674c bl 0x00b6f338
0x00796750 bl 0x00b71088
0x00796754 bl 0x00111ab0
0x00796758 bl 0x00b6a588
0x0079675c bl 0x00123d00
0x00796760 bl 0x00b69ab8
0x00796764 bl 0x007d27cc
0x00796768 bl 0x00b73534
0x0079676c bl 0x00b723dc
0x00796770 bl 0x00b70124
0x00796774 bl 0x00b70b70
0x00796778 bl 0x0002bf20
0x0079677c bl 0x0002bf20
0x00796780 bl 0x007baee4
0x00796784 bl 0x0002bf20
0x00796788 bl 0x00817780
0x0079678c bl 0x0002bf20
0x00796790 bl 0x007d2500
0x00796794 bl 0x007d250c
```

Operational note: one run left a compiled `go run` child holding port 80. If a later server launch reports `bind: address already in use`, check `pgrep -fl d1-server` and terminate that stale server before treating the run as evidence.

## 2026-05-11 02:37 PDT - Marker-Free Baseline Is Centipede, Not Null-PC

Built a marker-free runtime EBOOT with only the necessary server patches:

```text
EBOOT.d1serverbase.elf
  --ca-cert .d1/certs/d1-local.crt
  --patch-demonware-auth
  --patch-content-manifest-signature
  --patch-content-manifest-defaults
  default low-port bind remaps
```

Ran the usual server mode:

```text
-bap-0a-trigger first-keepalive
-bap-0a-response id0b-token1f7-msg0-handle1-term
```

Useful run artifacts:

```text
server log: .d1/runlogs/server-baseline-20260511-023525.log
screenshot: .d1/screenshots/rpcs3-20260511-023650.png
```

Result: no RPCS3 null-PC crash. The game remained running and displayed the in-game connection error:

```text
Your connection to Destiny servers has been lost.
error code: centipede
```

The server path was complete through the current implemented flow:

```text
/SignOn
bdAuth /auth/
Demonware lobby ready
GET /m manifest
BAP 0x19 -> 0x1a
BAP 0x79 -> 0x7a
BAP 0x12e -> 0x12f
BAP 0x0a context 3 queued generated 0x0b
BAP 0xfa -> 0xfb
generated encrypted BAP 0x0b context 3 sent
client immediately closed BAP and lobby
```

This corrects the latest diagnostic interpretation: the null-PC behavior is tied to marker instrumentation and should not be treated as the clean baseline blocker. The clean blocker is now Centipede immediately after the generated BAP `0x0b` response. The server is still not satisfying investment/profile sign-in semantics, but we can now iterate on server responses without chasing a null function pointer as the primary baseline failure.

The bulk-call diagnostic EBOOT (`EBOOT.d179666cbulk.elf`) also reached Centipede and showed all 29 calls in the `0x00796724..0x00796794` init group returned (`last_tag=0x0c7c`). Keep that as supporting evidence only; marker-free baseline is stronger.

## 2026-05-11 02:54 PDT - Stage19 Narrow Marker Probe Was Too Narrow

Added a new diagnostic patcher flag, `--patch-bap0b-stage19-arg-markers`, intended to wrap the suspected generated-completion handoff around `0x00bb8a40` / `0x00bb8b04 -> 0x00295794`. The first cave choice at `0x01273cb0` stalled before BAP; the wrapper was moved to the previously proven BAP secondary marker cave at `0x01271510` and made mutually exclusive with the other BAP marker sets.

Runtime with the moved narrow marker reached the clean server flow and final `centipede`:

```text
server log: .d1/runlogs/server-stage19args-20260511-0248.log
screenshot: .d1/screenshots/rpcs3-20260511-024926.png
server sent generated encrypted BAP 0x0b context 3
client closed BAP/lobby and displayed centipede
```

However, neither the final `0x00bb8b04 -> 0x00295794` marker nor the earlier `0x00bb8aac -> 0x0028d1d0` lookup marker fired. That means this narrow hook does not describe the actual path taken by the current generated `0x0b` response, despite older notes suggesting `0x00bb8a40` was the selected callback.

Re-running the broad `--patch-bap0b-secondary-markers` set showed why it should not be used as current baseline evidence: it populated the usual BAP parser/retire and bootflow/scheduler markers, but the run crashed before the delayed keepalive flush logged the generated `0x0b`. Treat those broad-marker values as historical/discovery data only for this exact question.

Current corrected interpretation:

```text
marker-free EBOOT.d1serverbase.elf remains the source of truth
clean blocker is centipede after generated encrypted BAP 0x0b
the current 0x0b body is parsed enough for primary BAP drain/retire in broad markers
stage19-specific 0x00bb8a40/0x00295794 hook did not fire in a clean centipede run
next RE target should re-identify the actual consumer path for response id 0x0b / token 0x01f7 from fresh static evidence before adding more wrappers
```

Useful static hint from the broad marker run: primary drain slot-0 target was `0x000614a0`, which decompiles to a trivial return of `0x0b`; the outer virtual target was `0x004185b8`, whose body drains queued rows and calls `0x004182c8`. That path is more directly supported by runtime markers than the stale `0x00bb8a40` hypothesis.

## 2026-05-11 03:10 PDT - Narrow Dispatch Marker Also Did Not Fire

Added `--patch-bap0b-dispatch-markers` as a less invasive alternative to the
older broad BAP secondary marker set. It records only:

```text
0x004182d0  generated completion dispatcher entry
0x0041831c  first generated-completion virtual call target
0x0041837c  schema decode call target
0x004183b4  completion handler call target
0x0041844c  selected callback target
0x00418480  fallback callback target
0x0041a00c  BAP 0x0b parser-wrapper entry
0x0041a038  BAP 0x0b parser-wrapper return
cave:       0x0120ebf0
```

Validation:

```text
python3 -m py_compile tools/patch_eboot.py tools/read_bap0b_markers.py
python3 tools/patch_eboot.py --dry-run ... --patch-bap0b-dispatch-markers
python3 tools/patch_eboot.py --dry-run --patch-bap0b-secondary-markers --patch-bap0b-dispatch-markers
```

The mutual-exclusion dry run correctly rejects combining the narrow dispatch
markers with the broad secondary marker set.

Runtime artifact:

```text
EBOOT:      EBOOT.d1bap0bdispatch.elf
server log: .d1/runlogs/server-dispatch-20260511-030541.log
screenshot: .d1/screenshots/rpcs3-20260511-030718.png
```

The run reproduced the marker-free flow: SignOn, bdAuth, lobby, manifest,
BAP `0x19/0x79/0x12e`, queued `0x0a`, first `0xfa` keepalive, generated
encrypted BAP id `0x0b` context `3`, immediate BAP/lobby close, visible
`centipede`.

Marker result: `last_tag` stayed `0x0000`; all new dispatch/parser marker slots
stayed zero. This is stronger negative evidence than the stage19 callback
probe: the current generated `0x0b` response is not reaching the
`0x0041a00c` parser-wrapper or the `0x004182c8` generated-completion consumer
in this clean centipede run.

Do not overcorrect this into a socket/decrypt hypothesis. Older ingress markers
showed the response-path parser at `0x004181cc` can parse and apply this frame
as a table-index-1 event. The next RE target is the transition between
`0x004181cc`/`0x00417740` event apply and the later `0x004182c8` queued
consumer. Also re-check response ordering: the server currently sends response
context `3` after responding to keepalive context `4`, which may affect whether
the event is eligible for later queued consumption.

## 2026-05-11 03:18 PDT - Ingress And Dispatch Boundary Reconfirmed

Added `--patch-bap0b-ingress-markers`, which wraps the known inbound response
path independently from the generated-dispatch markers:

```text
0x004181cc  inbound response parser entry
0x004181e8  manager +0x8c state gate
0x00418270  parser return / consumed length
0x004182b4  call to 0x00417740 event apply
cave:       0x01271510
```

The ingress marker can be combined with `--patch-bap0b-dispatch-markers`, but
not with the broad secondary/bulk/stage19 markers that reuse the same cave.

Runtime artifact:

```text
EBOOT:      EBOOT.d1bap0bingressdispatch.elf
server log: .d1/runlogs/server-ingressdispatch-20260511-031350.log
screenshot: .d1/screenshots/rpcs3-20260511-031602.png
```

Result: the client again reached visible `centipede` after generated encrypted
BAP id `0x0b` context `3`. The marker window ended at `0x0b13`, confirming the
response frame was parsed and event-applied:

```text
response_state             = 1
response_parser_ret        = 1
response_consumed_len      = 0x40
response_event_payload_len = 0x2f
apply_arg_r5               = 1
apply_arg_r6               = 0x40130280
apply_arg_r7               = 0x40
apply_arg_r8               = 0x40110210
apply_arg_r9               = 0x2f
apply_arg_r10              = 0x40130210
apply_ret                  = 0x43db1500
```

All generated-completion consumer/dispatch marker slots stayed zero:

```text
dispatch_entry_*           = 0
completion_*               = 0
parser0b_*                 = 0
generated_selected_*       = 0
```

Current corrected boundary: the server's generated `0x0b` is accepted by the
inbound generated response parser and reaches `0x00417740`, but it does not
become work for `0x004182c8`. Next focus should be `0x00417740` internals and
its queue/result predicates, especially why `apply_arg_r5=1` / payload length
`0x2f` yields no queued generated-completion consumption. The wire body may be
structurally parseable but semantically selecting an event path that does not
satisfy the pending stage-19 request.

## 2026-05-11 03:27 PDT - Event Apply Queues The Row, Drain Still Missing

Added `--patch-bap-event-apply-markers`, a small diagnostic marker set inside
`0x00417740`. It records:

```text
0x004179dc  validator result
0x00417a18  commit-gate callback result
0x00417a68  row allocation result
0x00417aa8  row insert and queue counters
0x00417ef0  final callback result, if reached
```

Runtime artifact:

```text
EBOOT:      EBOOT.d1bapapply.elf
server log: .d1/runlogs/server-bapapply-20260511-032502.log
screenshot: .d1/screenshots/rpcs3-20260511-032652.png
```

The flow again reached `centipede` after the server sent generated encrypted
BAP id `0x0b` context `3`. Marker results:

```text
last_tag                         = 0x0b24
response_parser_ret              = 1
response_consumed_len            = 0x40
apply_arg_r5                     = 1
apply_arg_r9                     = 0x2f
apply_validator_ret              = 1
apply_alloc_ret                  = 0x43db1500
apply_row_ptr                    = 0x43db1500
apply_process_gate               = 0
apply_process_count              = 1
apply_process_cursor             = 0
apply_loop_type                  = 1
apply_loop_index                 = 0
dispatch_entry_*                 = 0
parser0b_*                       = 0
completion_*                     = 0
```

The inserted row was readable before stopping RPCS3:

```text
43db1500: 00000000 00000001 43d31550 0000002f
43db1510: 43d31500 00000038 00000000 00000000
43db1560: 00000000 00000000 00000001 00876000
43db1570: 00000000 0000efc9 00000000 00000000
```

Static/runtime notes:

```text
0x0051b448(1) -> 0x0190ad84
state-object slot +0x08 for index 1 reaches 0x000eaef8 and returns id 0x0a
0x0041501c(0x0b) table entry remains 0x01906794, but this queued row is table-index 1 / state-object id 0x0a
```

Current corrected boundary: generated BAP id `0x0b` is not rejected at decrypt,
parse, validation, or allocation. It is inserted into the event queue, but the
row is not drained into the generated-completion dispatcher `0x004182c8` before
the client closes BAP/lobby. The next target is the drain/readiness path
(`0x004185b8` and `0x0041865c`) and whether the server's response ordering or
the table-index/state-id pairing is semantically wrong for the pending stage-19
request.

## 2026-05-11 03:42 PDT - Queued Response Ordering Test Was Negative

Added a server knob:

```text
-bap-0a-first-keepalive-order after-status   # default, old behavior
-bap-0a-first-keepalive-order before-status  # send queued generated response before 0xfa -> 0xfb
```

Unit coverage now verifies that `after-status` writes `0xfb` context `4` then
generated `0x0b` context `3`, while `before-status` reverses those two writes.

Runtime test used:

```text
EBOOT:      EBOOT.d1bapapply.elf
server log: .d1/runlogs/server-beforestatus-20260511-033958.log
screenshot: .d1/screenshots/rpcs3-20260511-034147.png
```

The server did send the generated BAP id `0x0b` context `3` before the
keepalive ack `0xfb` context `4`:

```text
03:41:22.697 generated encrypted response sent id=11 context=3
03:41:22.697 encrypted response sent id=251 context=4
03:41:22.764 client disconnected
```

Visible result was still `centipede`. Marker result was effectively unchanged:

```text
last_tag                         = 0x0b24
response_parser_ret              = 1
response_consumed_len            = 0x40
apply_validator_ret              = 1
apply_alloc_ret                  = 0x43db1500
apply_row_ptr                    = 0x43db1500
apply_process_count              = 1
dispatch_entry_*                 = 0
parser0b_*                       = 0
completion_*                     = 0
```

Conclusion: the no-drain boundary is not caused solely by sending the queued
generated response after the keepalive ack. Keep `before-status` as a useful
diagnostic option, but the next useful work is static/runtime inspection of the
drain/readiness path and the table-index/state-id semantics of the queued row.

## 2026-05-11 03:56 PDT - Secondary Queue Processor Boundary

Added a narrower diagnostic EBOOT with ingress, event-apply, and secondary queue
processor/router markers:

```text
EBOOT:      EBOOT.d1router.elf
server log: .d1/runlogs/server-router-20260511-035124.log
screenshot: .d1/screenshots/rpcs3-20260511-035335.png
server args: -bap-0a-trigger first-keepalive -bap-0a-response id0b-token1f7-msg0-handle1-term
```

Visible result was still `centipede`. The important change is that the row did
reach the secondary queue processor at `0x004192c8`; it did not just sit
undrained after `0x00417740` queue insertion.

Key marker values:

```text
last_tag                         = 0x0d45
response_parser_ret              = 1
response_consumed_len            = 0x40
response_event_payload_len       = 0x2f
apply_validator_ret              = 1
apply_alloc_ret                  = 0x43db1500
apply_row_ptr                    = 0x43db1500
apply_process_count              = 1
secondary_router_manager         = 0x405b5b30
secondary_router_manager_state   = 1
secondary_router_primary_count   = 0
secondary_router_secondary_count = 1
secondary_router_row_ptr         = 0x43db1590
secondary_router_row_word_00     = 0
secondary_router_row_word_04     = 1
secondary_router_row_word_08     = 0x43d31550
secondary_router_row_word_10     = 0x43d31500
secondary_router_row_word_14     = 0x38
secondary_router_lookup_ret      = 0x0190ad84
secondary_router_callback_target = 0x0007de30
secondary_router_callback_ret    = 0
completion_entry_*               = 0
parser0b_*                       = 0
generated_selected_*             = 0
```

The payload pointer still held the generated event body:

```text
43d31500: 00300000 00000000 52504353 335f374b
43d31510: 434a3055 49556355 00000000 00000000
43d31520: 00000000 00000000 00000000 00000000
43d31530: c38473a5 3c17a79e
```

Current corrected boundary: the server's generated BAP id `0x0b` is decrypted,
parsed, validated, queued, and routed through the secondary queue processor. The
handler lookup for row index `1` returns object `0x0190ad84`, whose vslot
callback target `0x0007de30` returns `0`; the client then closes BAP/lobby and
shows `centipede`. Next target is the callback semantics at `0x0007de30` and the
handler object/table fields around `0x0190ad84`, not more broad socket/decrypt
instrumentation.

2026-05-11 parser-object correction: the secondary-router result above did not
prove that the 19-byte generated `0x0b` body was queued directly. A follow-up
marker captured the parsed response object after `0x004181cc` and showed:

```text
response_parser_object_ptr      = 0x40110200
response_parser_object_word_00  = 0
response_parser_object_word_04  = 0
response_parser_object_word_08  = 1
response_parser_object_word_0c  = 0x2f
response_parser_object_word_10  = 0x01f75250
response_parser_object_word_14  = 0x4353335f
response_parser_object_word_18  = 0x374b434a
```

The `0x2f` length and `01 f7 RPCS3_7KCJ...` bytes match the original client
stage-19 `0x0a` request payload, not the server response payload. So the current
`id0b-token1f7-msg0-handle1-term` response appears to select or resurrect the
pending request as a table-index-1 event, then route it through the secondary
queue. That route looks up `0x0051b448(1) -> 0x0190ad84`, calls the vslot target
`0x0007de30`, receives `0`, and the client closes BAP/lobby into visible
`centipede`.

Current boundary: the response frame is decrypted and parsed enough to mutate
the pending request state, but it is not yet a semantically valid stage-19
completion. The next useful diagnostic should be small and aimed at the queue
route split: either confirm whether a primary queue row is processed before the
secondary callback, or identify what event fields choose the generated
completion path at `0x004182c8` / stage callback `0x00bb8a40` instead of the
secondary empty-stub callback.

## 2026-05-11 04:15 PDT - Primary Queue Route Did Not Fire

Added two narrow hooks to `--patch-bap-secondary-router-markers`:

```text
0x00419368 primary queue callback target
0x00419370 primary queue callback return
```

Run artifacts:

```text
EBOOT:      EBOOT.d1routerprimary.elf
server log: .d1/runlogs/server-routerprimary-20260511-041305.log
screens:    .d1/screenshots/rpcs3-routerprimary-20260511-041410.png
            .d1/screenshots/rpcs3-routerprimary-20260511-041450.png
server args: -bap-0a-trigger first-keepalive -bap-0a-response id0b-token1f7-msg0-handle1-term
```

Runtime result was still visible `centipede`. The client completed SignOn,
bdAuth, lobby auth, manifest, BAP `0x19`, `0x79`, `0x12e`, sent stage-19 BAP
`0x0a`, received our delayed generated `0x0b`, and closed BAP/lobby about
66 ms later.

Key markers:

```text
last_tag                         = 0x0d45
secondary_router_primary_count   = 0
secondary_router_secondary_count = 1
secondary_router_row_word_04     = 1
secondary_router_lookup_ret      = 0x0190ad84
secondary_router_callback_target = 0x0007de30
secondary_router_callback_ret    = 0
response_parser_object_word_08   = 1
response_parser_object_word_0c   = 0x2f
response_parser_object_word_10   = 0x01f75250
primary_router_callback_target   = 0
primary_router_callback_ret      = 0
```

This confirms the current response does not create or drain a primary queue row
before the secondary callback. The parser-selected object is still the original
`0x0a` request payload, and the only observed route is secondary index `1` to
the empty stub at `0x0007de30`. Next target: identify which parsed response
field or pending-request state determines secondary-vs-primary/generated route,
rather than adding more instrumentation to the already-quiet primary path.

## 2026-05-11 04:28 PDT - Added Route Decision Markers

Static context around `0x004188bc` shows it is the primary-row retire/mirror
function. The key route decision happens before mirroring:

```text
0x004188dc  load manager vtable
0x004188e8  load vtable slot +0x0c
0x004188f8  load slot target code pointer
0x0041890c  load current primary row pointer from manager+0x124[cursor]
0x00418910  call the slot target
0x00418918  if return is nonzero, mirror a 0x78-byte row into secondary queue
0x004189a8  copy primary row into allocated secondary row
0x00418acc  remove/free original primary row
```

`--patch-bap-event-apply-markers` now wraps only the `0x00418910` route vcall
and records the target, `r4` argument, primary row words, route return, secondary
allocation return, and copied secondary row words. This should answer whether
the current generated `0x0b` response is choosing the secondary route because
the route callback deliberately returns true for the resurrected pending `0x0a`
row, and which vtable target is making that decision.

Validation:

```text
python3 -m py_compile tools/patch_eboot.py tools/read_bap0b_markers.py
go test ./...
python3 tools/patch_eboot.py --dry-run ... --patch-bap0b-ingress-markers --patch-bap-event-apply-markers --patch-bap-secondary-router-markers
```

## 2026-05-11 04:32 PDT - Route Decision Explains Secondary Mirror

Runtime with `EBOOT.d1routedecision.elf` reproduced visible `centipede`.

Artifacts:

```text
server log: .d1/runlogs/server-routedecision-20260511-0428.log
screens:    .d1/screenshots/rpcs3-routedecision-20260511-0428-pre.png
            .d1/screenshots/rpcs3-routedecision-20260511-0428-aftertap.png
            .d1/screenshots/rpcs3-routedecision-20260511-0428-final.png
EBOOT:      EBOOT.d1routedecision.elf
```

The server flow was unchanged: after stage-19 `0x0a`, the first keepalive
triggered generated encrypted BAP id `0x0b`, context `3`, payload length `19`;
the client closed BAP/lobby about 66 ms later and displayed `centipede`.

New route-decision markers:

```text
retire_route_manager                 = 0x405b5b30
retire_route_opd                     = 0x017285c0
retire_route_target                  = 0x00418b60
retire_route_arg_r4                  = 0
retire_route_row_ptr                 = 0x43db1500
retire_route_row_word_00             = 0
retire_route_row_word_04             = 1
retire_route_row_word_08             = 0x43d31550
retire_route_row_word_10             = 0x43d31500
retire_route_row_word_14             = 0x38
retire_route_primary_count           = 1
retire_route_secondary_count         = 0
retire_route_ret                     = 0x0b
retire_secondary_alloc_ret           = 0x43db1590
retire_copied_secondary_row_word_00  = 0
retire_copied_secondary_row_word_04  = 1
retire_copied_secondary_row_word_08  = 0x43d31550
retire_copied_secondary_row_word_10  = 0x43d31500
retire_copied_secondary_row_word_14  = 0x38
secondary_router_callback_target     = 0x0007de30
secondary_router_callback_ret        = 0
```

Static disassembly shows `0x00418b60(manager, row_id)` searches primary rows
and then secondary rows for `row+0 == row_id`; if it finds a row, it looks up
the row class (`row+4`) through `0x0051b448`, calls the class vslot `+0x18`,
and, if nonzero, calls the parser table vslot `+0`. For this row,
`row+4 == 1`, class object `0x0190ad84`, and the result is `0x0b`.

So the secondary mirror is not a scheduler accident. The current generated
response is creating a row with `row+0 == 0` and class/index `1`, then the
normal retire path asks `0x00418b60` about row id `0`, gets parser/message id
`0x0b`, and mirrors the row into the secondary queue. That copied secondary row
then routes class `1` vslot `+0x28` to the empty stub `0x0007de30`, returns `0`,
and no generated-completion dispatch markers fire.

Next target: determine what class/index and row fields stage-19 success should
produce. The problem is now narrowed to the inbound response parser/schema for
generated BAP `0x0b`, not socket timing, keepalive ordering, encryption, or the
primary/secondary scheduler mechanics.

## 2026-05-11 04:43 PDT - Response Sidecar Block Is Empty

Added a small marker to `--patch-bap0b-ingress-markers` that records the first
32 bytes at the `r10` pointer passed from `0x004181cc` into `0x00417740`.
Static context:

```text
0x00418278..0x004182b4 builds the event-apply call
r8  = response object + 0x10       # original/pending request payload block
r9  = response object + 0x0c       # original/pending request payload length
r10 = response object + 0x20010    # fixed-size sidecar block
```

Run artifacts:

```text
EBOOT:      EBOOT.d1responseextra.elf
server log: .d1/runlogs/server-responseextra-20260511.log
screen:     .d1/screenshots/rpcs3-responseextra-20260511-final.png
```

Runtime still ended in `centipede`. The new marker showed the sidecar block is
all zeros for the current `id0b-token1f7-msg0-handle1-term` response:

```text
response_extra_word_00 = 0
response_extra_word_04 = 0
response_extra_word_08 = 0
response_extra_word_0c = 0
response_extra_word_10 = 0
response_extra_word_14 = 0
response_extra_word_18 = 0
response_extra_word_1c = 0
```

Static outer-parser context around `0x008244d0`/`0x00824750` suggests the object
that reaches `0x00419d90` is bit-packed as:

```text
u32 field0
u32 field1
u32 field2
u32 field3
field3 * 8 bits into object+0x10
0x2c0 bytes into object+0x20010
```

For the current response, the parser ultimately gives `0x004181cc` field0 `0`,
field2/class `1`, field3/length `0x2f`, object+0x10 equal to the original
stage-19 request payload, and object+0x20010 all zero. The server likely needs
to populate the outer `0x0b` response object with nonzero sidecar/completion
data, not just a tiny schema candidate after token `0x01f7`.

## 2026-05-11 04:55 PDT - Outer Object Decoder Probe

Extended `--patch-bap0b-ingress-markers` with two more narrow, observational
hooks:

```text
0x00824750  entry to the serialized outer-object decoder
0x008248b0  decoded object before the call to 0x00419d90
```

This was run with:

```text
EBOOT:      EBOOT.d1outerobject.elf
server:     -bap-0a-trigger first-keepalive
            -bap-0a-response id0b-token1f7-msg0-handle1-term
screens:    .d1/screenshots/rpcs3-outerobject-20260511-aftertap.png
            .d1/screenshots/rpcs3-outerobject-20260511-final.png
```

The run reproduced the current clean blocker: the client reached SignOn,
bdAuth, lobby auth, manifest, BAP login, NAT status, sent encrypted BAP `0x0a`
context `3`, received the queued generated encrypted BAP `0x0b`, then closed
BAP/lobby and displayed `centipede`.

New marker result:

```text
outer_source_envelope_ptr = 0x43bcbe60
outer_source_len          = 0x97
outer_source_buf_ptr      = 0x43bcbe70
outer_source_word_00      = 0
outer_source_word_04      = 0
outer_source_word_08      = 1
outer_source_word_0c      = 0x2f
outer_source_word_10      = 0x01f75250
outer_source_word_14      = 0x4353335f
outer_source_word_18      = 0x374b434a
outer_source_word_1c      = 0x30554955

outer_decoded_object_ptr  = 0x40110200
outer_decoded_word_00     = 0
outer_decoded_word_04     = 0
outer_decoded_word_08     = 1
outer_decoded_word_0c     = 0x2f
outer_decoded_word_10     = 0x01f75250
outer_decoded_word_14     = 0x4353335f
```

The source and decoded object already match the pending stage-19 request shape
before `0x00419d90` calls `0x004181cc`. The serialized length `0x97` also
clarifies a previous wording error: the fixed sidecar copied by
`0x008244d0`/`0x00824750` is `0x2c0` bits (`0x58` bytes), not `0x2c0` bytes.
The serialized object layout is therefore:

```text
16 bytes  four u32 fields
47 bytes  object+0x10 pending request payload
88 bytes  object+0x20010 sidecar
= 151 bytes total
```

For the current flow, the pending-request payload is already the variable data
in the outer serialized object. This first run only sampled sidecar words
`+0x00..+0x1c`, so the "decoded sidecar remains zero" conclusion was too broad.
The next target is upstream of `0x004181cc`: identify who builds this outer
object before `0x008244d0` serializes it, and determine what response-side data
or pending-row fields should differ so the generated `0x0b` completion routes
to the real stage-19 completion path instead of class/index `1` cleanup.

## 2026-05-11 05:05 PDT - Outer Sidecar Token Probe

Static inspection of `0x00414da4 -> 0x00417f30 -> 0x008244d0` showed the
outer sidecar is a 0x58-byte block:

```text
0x00414da4 clears 0x58 bytes on the stack
0x00414da4 copies 0x4a bytes from its request/header argument into sidecar+0
0x00414da4 writes token halves to sidecar+0x50 and sidecar+0x54
0x00417f30 copies the 0x58-byte sidecar to outer_object+0x20010
0x008244d0 serializes it as the final fixed 0x58 bytes of the outer object
```

Updated the sidecar marker to sample `+0x00/+0x04/+0x08/+0x0c`, plus
`+0x40/+0x44/+0x50/+0x54`, then reran:

```text
EBOOT:   EBOOT.d1outerobject2.elf
screen:  .d1/screenshots/rpcs3-outerobject2-20260511-final.png
server:  -bap-0a-trigger first-keepalive
         -bap-0a-response id0b-token1f7-msg0-handle1-term
```

Runtime again reached `centipede` after the generated encrypted BAP `0x0b`.
The refined sidecar sample was:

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

So the decoded sidecar is not empty. The first sampled header words are zero,
but the token/handle tail that `0x00414da4` writes is present. The current
server response still produces a valid-but-wrong queued row:

```text
retire_route_ret                 = 0x0b
secondary_router_row_word_04     = 1
secondary_router_callback_target = 0x0007de30
secondary_router_callback_ret    = 0
```

This narrows the next small diagnostic patch: instrument the builder inputs at
`0x00414da4` and/or the queue object setup at `0x00417f30` to capture the
sidecar source argument, token argument, and class/index fields before
serialization.

## 2026-05-11 05:12 PDT - Outer Builder Probe

Added two more observational hooks to `--patch-bap-event-apply-markers`:

```text
0x00417f30  entry to the outer-object builder
0x00418138  call to 0x008244d0 that serializes the outer object
```

Run artifacts:

```text
EBOOT:   EBOOT.d1builderprobe.elf
screen:  .d1/screenshots/rpcs3-builderprobe-20260511-final.png
server:  -no-http
         -bap-0a-trigger first-keepalive
         -bap-0a-response id0b-token1f7-msg0-handle1-term
```

The run reproduced the same behavior: BAP `0x0a` context `3`, generated BAP
`0x0b`, immediate BAP/lobby close, and `centipede`.

Builder markers:

```text
builder_arg_r3          = 0x405b5b30
builder_arg_r4          = 1
builder_sidecar_ptr     = 0xd0113560
builder_arg_r6          = 0xd0113670
builder_arg_r7          = 0x10
builder_sidecar_word_00 = 0
builder_sidecar_word_04 = 0
builder_sidecar_word_08 = 0
builder_sidecar_word_0c = 0
builder_sidecar_word_40 = 0
builder_sidecar_word_44 = 0
builder_sidecar_word_50 = 1
builder_sidecar_word_54 = 0x00876000

serialize_object_ptr    = 0x40110200
serialize_object_word_00 = 0
serialize_object_word_04 = 0
serialize_object_word_08 = 1
serialize_object_word_0c = 0x2f
serialize_object_word_10 = 0x01f75250
serialize_object_word_14 = 0x4353335f
serialize_object_word_18 = 0x374b434a
serialize_object_word_1c = 0x30554955
serialize_sidecar_word_00 = 0
serialize_sidecar_word_04 = 0
serialize_sidecar_word_50 = 1
serialize_sidecar_word_54 = 0x00876000
serialize_ret            = 1
```

This confirms the outer object is wrong before serialization, not mutated by
the decoder. `0x00417f30` is being called with class/index `1`, a 47-byte
pending request payload, and the token-tail sidecar. The client then decodes
that same object and routes it through class/index `1` secondary callback
`0x0007de30`.

Next target: use static RE and a small marker at `0x00414da4` to identify its
original call site and arguments (`r3..r8`). The likely server-side fix is not
inside `0x008244d0` or `0x00824750`; it is whatever response/parser state
causes the stage-19 pending request to call `0x00414da4` with class/index `1`
and payload length `0x2f` instead of a success-completion class/route.

Static direct-branch scan found 37 direct `bl 0x00414da4` call sites. The
runtime builder args (`r4 == 1`, `r7 == 0x10`) match this dense bootflow-family
subset:

```text
0x00411744
0x004118a4
0x00411b64
0x00412194
0x004126dc
0x00412848
```

Representative nearby setup for the matched family:

```text
li r3,0
mr r5,r31       # or equivalent local payload/header pointer
li r4,1
ld r8,stack     # token qword
li r7,0x10
bl 0x00414da4
```

Other `0x00414da4` callers pass different class/index constants such as `0`,
`0xc`, `0xd`, `0xe`, `0xf`, `0x10`, `0x13`, `0x16`, and `0x17`. The next
high-signal target is one of the matching callers, especially the surrounding
branch predicates that decide whether stage-19 response handling uses the
`r4 == 1` path or a different success path.

## 2026-05-11 05:25 PDT - Enqueue Caller Probe

Added an observational entry marker at `0x00414da4` to capture the real caller
LR and arguments before the function builds its 0x58-byte sidecar. This marker
uses cave `0x01270d10`, so `--patch-bap-event-apply-markers` now conflicts
with the scheduler step/trace marker sets that also use that cave.

Run artifacts:

```text
EBOOT:   EBOOT.d1callsiteprobe.elf
screen:  .d1/screenshots/rpcs3-callsiteprobe-20260511-final.png
server:  -no-http
         -bap-0a-trigger first-keepalive
         -bap-0a-response id0b-token1f7-msg0-handle1-term
```

The run reproduced the same `centipede` blocker. The new marker result:

```text
enqueue_caller_lr = 0x00412198
enqueue_arg_r3    = 0
enqueue_arg_r4    = 1
enqueue_arg_r5    = 0xd01136b0
enqueue_arg_r6    = 0xd0113670
enqueue_arg_r7    = 0x10
enqueue_arg_r8_hi = 1
enqueue_arg_r8_lo = 0x00876000
```

Therefore the live enqueue call site is `0x00412194`, inside `FUN_00412044`.
That is the known stage-19 request-builder path that loads generated token
`0x1f7`:

```text
0x00412090 li r5,0x1f7
...
0x00412188 li r4,1
0x0041218c ld r8,0x58(r1)
0x00412190 li r7,0x10
0x00412194 bl 0x00414da4
```

This corrects the working interpretation again: the request-shaped outer object
is the original pending stage-19 `0x1f7` request object. The server's generated
`0x0b` payload is accepted enough to retire that pending request, but the
pending request's class/index-1 route is then mirrored to the secondary queue
and calls empty callback `0x0007de30`.

Next target: identify how the response parser's decoded output is supposed to
drive completion handling for this pending `FUN_00412044` request. The call
site is no longer ambiguous; the missing server work is the body/schema content
that makes the class/index-1 pending request complete through the generated
completion path instead of secondary cleanup.

## 2026-05-11 06:10 PDT - Secondary Row Optional-Field Probe

Added a small extension to the existing
`--patch-bap-secondary-router-markers` secondary-row hook at `0x00419544`.
The marker already captured the compact row header:

```text
row+0x00 event sequence / id
row+0x04 generated table index
row+0x08 response id/index argument
row+0x10 payload handle
row+0x14 payload length / related scalar
```

It now also captures row words `+0x18..+0x2c`. Static inspection of the queue
row serializer identifies `row+0x18` as the flags byte/word controlling optional
serialized fields, and `row+0x20/+0x28` as optional qword fields. This should
answer whether the current generated `0x0b` response ever populates semantic
optional data before the row is copied into the secondary queue and dispatched
to class/index `1`'s empty `0x0007de30` callback.

Runtime result with `EBOOT.d1rowopts.elf` and the current baseline server mode:

```text
server:  -no-http
         -bap-0a-trigger first-keepalive
         -bap-0a-response id0b-token1f7-msg0-handle1-term
screen:  .d1/rowopts-after-x.png
result:  SignOn, Demonware auth, manifest, BAP login/NAT, stage-19 0x0a,
         generated encrypted 0x0b, then centipede
```

Final marker values at the secondary callback:

```text
last_tag                             = 0x0d45
response_parser_ret                  = 1
response_consumed_len                = 0x40
response_event_payload_len           = 0x2f
apply_ret                            = 0x43db1500
retire_route_ret                     = 0x0b
secondary_router_row_word_00         = 0
secondary_router_row_word_04         = 1
secondary_router_row_word_08         = 0x43d31550
secondary_router_row_word_10         = 0x43d31500
secondary_router_row_word_14         = 0x38
secondary_router_callback_target     = 0x0007de30
secondary_router_callback_ret        = 0
secondary_router_row_word_18         = 0
secondary_router_row_word_1c         = 0
secondary_router_row_word_20         = 0
secondary_router_row_word_24         = 0
secondary_router_row_word_28         = 0
secondary_router_row_word_2c         = 0
```

So the current generated `0x0b` response does not populate the queue row's
optional/semantic fields before the pending stage-19 request is retired and
mirrored to the secondary queue. This strengthens the current read: the
response envelope is syntactically accepted, but the payload body is still too
thin or structurally wrong to attach the data needed by the class/index-1
pending request. The next useful probes should be about the stage-19 response
schema and decoded object fields before row retirement, not about forcing later
UI/scheduler stages.

## 2026-05-11 06:20 PDT - 0x80801941 Optional Scalar Response Probe

Added a bounded server-side diagnostic mode:

```text
-bap-0a-response id0b-token1f7-msg0-handle1-opt-scalars-term
```

It keeps the same BAP id `0x0b`, context, root token `0x01f7`, and leading
`0x80801825` shape as `id0b-token1f7-msg0-handle1-term`, but populates the
scalar-looking optional fields of nested descriptor `0x80801941`:

```text
01 f7
0000000000000001   # root field 1
00000000           # root field 2
00000000           # root field 3
8000000000000000   # nested field 0 present, value 1
c000000000000000   # nested field 1 present, value 1
4400000004         # nested fields 2-4 absent, field 5 present, value 1, no extension
```

The exact encoder output is now covered by `TestBuildZeroAResponsePayload`, and
`go test ./...` passes.

Runtime artifact:

```text
EBOOT:   EBOOT.d1rowopts.elf
server:  -no-http
         -bap-0a-trigger first-keepalive
         -bap-0a-response id0b-token1f7-msg0-handle1-opt-scalars-term
screen:  .d1/optscalars-after-x.png
result:  SignOn, Demonware auth, manifest, BAP login/NAT, stage-19 0x0a,
         generated encrypted 0x0b payload_len=39, then BAP/lobby close and
         visible centipede
```

Final markers were unchanged in the important places:

```text
last_tag                         = 0x0d45
response_parser_ret              = 1
response_consumed_len            = 0x40
response_event_payload_len       = 0x2f
retire_route_ret                 = 0x0b
secondary_router_callback_target = 0x0007de30
secondary_router_callback_ret    = 0
secondary_router_row_word_18     = 0
secondary_router_row_word_1c     = 0
secondary_router_row_word_20     = 0
secondary_router_row_word_24     = 0
secondary_router_row_word_28     = 0
secondary_router_row_word_2c     = 0
response_parser_object_word_10   = 0x01f75250
response_parser_object_word_14   = 0x4353335f
response_parser_object_word_18   = 0x374b434a
```

Important conclusion: adding guessed `0x80801941` optional scalar values to the
generated server payload does not populate the queued row sidecar and does not
change the route. The object being retired still carries the original
stage-19 request payload (`01 f7 "RPCS3_7KCJ0UIUcU" ...`) with length `0x2f`;
the generated response body is accepted enough to trigger retirement of the
pending request, but not enough to alter the pending request row or complete it
through a success path.

Do not spend more iterations guessing inner `0x80801941` values until the
response parser's decoded-result object is visible. The next small
discoverability patch should capture the parser/decode output passed as `r6`
from `0x004181cc` into `0x00417740`, and the parser-manager state immediately
before `0x004188bc` calls the class/index-1 route helper. That should show
where the server body is stored, compared, or discarded before the original
pending row is mirrored into the secondary cleanup callback.

## 2026-05-11 06:30 PDT - Decoded Result Object Probe

Added another narrow marker to `--patch-bap0b-ingress-markers`: the branch at
`0x004182b4` now goes through a separate cave at `0x01272430`, records the
`r6` decoded-result pointer and the first 0x40 bytes of that object, then calls
the original `0x00417740`. `tools/read_bap0b_markers.py` now labels
`response_result_ptr` and `response_result_word_00..3c`.

Verification:

```text
python3 -m py_compile tools/patch_eboot.py tools/read_bap0b_markers.py
go test ./...
dry-run build of EBOOT.d1resultprobe.elf with ingress + event-apply + secondary-router markers
```

Runtime artifact:

```text
EBOOT:   EBOOT.d1resultprobe.elf
server:  -no-http
         -bap-0a-trigger first-keepalive
         -bap-0a-response id0b-token1f7-msg0-handle1-opt-scalars-term
screen:  .d1/resultprobe-after-x.png
result:  same centipede close after generated BAP id 0x0b
```

New marker values:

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
response_result_word_20  = 0
response_result_word_24  = 0
response_result_word_28  = 0
response_result_word_2c  = 0
response_result_word_30  = 0
response_result_word_34  = 0
response_result_word_38  = 0xc38473a5
response_result_word_3c  = 0x3c17a79e
```

The rest of the path remained unchanged:

```text
response_event_payload_len           = 0x2f
response_parser_object_word_10       = 0x01f75250
retire_route_ret                     = 0x0b
secondary_router_callback_target     = 0x0007de30
secondary_router_row_word_18..2c     = all zero
```

Conclusion: `r6` is not the generated optional-scalar response body. It is a
decoded representation of the original stage-19 request identity/nonce data
(`RPCS3_7KCJ0UIUcU` plus trailing request nonce words). The generated server
body is sufficient to match/unblock the pending request, but by the time
`0x00417740` enqueues/reties the row, the object being applied is still the
pending request object and result identity tuple. The server does not yet
provide whatever completion/status data class/index `1` expects to change the
route away from secondary cleanup.

Next target: inspect the parser/validator for the class/index-1 pending
request route rather than the `0x80801941` optional trailer. Concretely, trace
the vslot calls inside `0x00417740` for table index `1`: the class vslot
`+0x10` validator, parser vslot `+0x1c`, and the route helper
`0x00418b60` class vslot `+0x18`. The useful question is which fields from
`response_result_ptr` or the original outer object are compared to the server's
`0x0b` body, and what return path would avoid `retire_route_ret = 0x0b`.

## 2026-05-11 06:55 PDT - Class-1 Validator Static Trace and Bad Probe

Static tracing of the table-index-1 class object from the secondary router
dump gives this vtable for class object `0x0190ad84`:

```text
slot +0x08 -> 0x000eaef8  returns 0x0a
slot +0x10 -> 0x0051b908  validates a decoded result object
slot +0x14 -> 0x0051b97c  dispatches field-1 via 0x0051cd48
slot +0x18 -> 0x000614a0  returns response/route id 0x0b
slot +0x1c -> 0x000a62a0  returns 1
slot +0x28 -> 0x0007de30  empty secondary callback, returns 0
```

The validator at `0x0051b908` is now the best static target for the generated
`0x0b` response path:

```text
r4 = decoded result object
r5 = consumed length
field_id = lhz(result+0)
0x00411048(field_id) must not return -1
0x0041109c(field_id) returns a descriptor/value handler pointer
0x0051cc98(descriptor, field_id, *(result+4)) returns the validator bool
```

In the current decoded-result probe the result object starts with
`0x00300000`, so the validator's first field id is `0x30`; the recorded
`0x00411048(0x30)` lookup return was `0x80803485`.

I added a small validator marker to `--patch-bap0b-ingress-markers`, but the
first runtime with `EBOOT.d1validatorprobe.elf` is not valid evidence for the
generated `0x0b` path. Server log showed:

```text
BAP clear login succeeded
encrypted 0x79 -> 0x7a succeeded
encrypted 0x12e -> 0x12f succeeded
no encrypted 0x0a request was sent
normal 0xfa -> 0xfb keepalives followed
screen: .d1/validatorprobe-after-x.png = chicken
```

Because no `0x0a` was queued, the server never sent generated encrypted id
`0x0b` in that run. Treat any marker values from that run as either stale or
from normal pre-stage traffic, not as proof about the queued generated
completion. Before using the validator marker again, reproduce the clean
baseline where the client sends encrypted `0x0a` context `3` and the server
sends generated encrypted `0x0b`; if the validator marker itself suppresses
that `0x0a`, make it narrower or remove the entry hook at `0x0051b908`.

## 2026-05-11 - Validator Marker Split

The class-1 validator probe is now separated from
`--patch-bap0b-ingress-markers` into its own explicit flag:
`--patch-bap0b-validator-markers`.

Reason: the first validator-instrumented runtime did not send the encrypted
BAP `0x0a` request, so it cannot be trusted as generated-`0x0b` evidence. The
validator hook may be perturbing timing/control flow, or the run may simply
have failed earlier. Either way, baseline generated-response probes should keep
validator markers disabled until the clean `0x0a` -> generated `0x0b` exchange
is reproduced.

Clean baseline diagnostic build flags for the next runtime probe:

```text
--patch-demonware-auth
--patch-content-manifest-signature
--patch-content-manifest-defaults
--patch-bap0b-ingress-markers
--patch-bap-event-apply-markers
--patch-bap-secondary-router-markers
```

Only add `--patch-bap0b-validator-markers` after that baseline still sends
encrypted `0x0a` context `3` and receives generated encrypted `0x0b`.

Tool verification after the split:

```text
python3 -m py_compile tools/patch_eboot.py tools/read_bap0b_markers.py tools/dump_bap_runtime_objects.py
go test ./...
dry-run patch with ingress markers
dry-run patch with validator markers
dry-run patch with ingress + event-apply + secondary-router markers
```

## 2026-05-11 06:45 PDT - Event-Apply Parser Object Probe

I added one more narrow observational marker to
`--patch-bap-event-apply-markers` at `0x004177a4`, immediately after
`0x0041501c()` returns the runtime parser object. It records the parser object,
vtable, slot `+0x14`, and slot `+0x1c`, then executes the original
`ori r29,r3,0`. This is still discoverability-only and does not force bootflow.

The runtime reproduced the clean generated-`0x0b`/`centipede` baseline:

```text
BAP 0x0a context 3 sent by client
server queued id0b-token1f7-msg0-handle1-term
BAP 0xfa context 4 sent by client
server sent status 0xfb then generated encrypted BAP id 0x0b context 3
client closed BAP/lobby immediately
```

New marker values:

```text
apply_parser_object_ptr    = 0x01906790
apply_parser_vtable        = 0x012b9a18
apply_parser_slot14_opd    = 0x01728678
apply_parser_slot14_target = 0x00419f90
apply_parser_slot1c_opd    = 0x01728050
apply_parser_slot1c_target = 0x0007de30
apply_decode_result_ptr    = 0x40130280
response_result_ptr        = 0x40130280
retire_route_ret           = 0x0b
secondary_callback_target  = 0x0007de30
```

Static follow-up on the parser targets:

```text
0x00419f90: moves the parser slot argument in r5 to r3, calls 0x00b19810
0x00b19810: returns the u16 at *(r3)
0x0007de30: empty callback, returns 0
```

Conclusion: the class/index-1 row's parser is intentionally minimal. Slot
`+0x14` just reads the leading halfword of the decoded result object, and slot
`+0x1c` is a no-op/false callback. The generated server body is not being
delivered into a rich generated-completion parser. It only releases the pending
stage-19 `0x0a` row, which is then retired and mirrored to the secondary queue
with class/index `1`, where the empty callback returns zero and the client
enters `centipede`.

The useful next target is no longer the parser slot for class/index `1`.
Instead, inspect why the response event is not routed through
`0x00419dcc -> 0x00418530` generated-completion routing. The existing
secondary-router marker labels for `0x00419dcc` (`router_entry_arg_r3`,
`router_gate1_ret`, `router_gate2_ret`) stayed zero in this run, while the
secondary queue markers fired, so this path likely bypasses the generated-event
router entirely for the current row shape. The branch condition around
`0x008248b0 -> 0x00419d90/0x00419dcc` or the row/class fields feeding that
dispatcher are the next small discoverability boundary.

## 2026-05-11 - Type-0x11 Simulation Event Boundary Probe

Static follow-up clarified the response/replay split:

```text
0x00824750 -> 0x008248b0 -> 0x00419d90 -> 0x004181cc
  direct inbound response decode/apply path for the current encrypted 0x0b

0x008248cc -> 0x001e3200
  type-0x11 simulation-event serialize/insert side

0x00824be0 -> 0x00824cfc -> 0x00419dcc
  type-0x11 simulation-event replay/decode side
```

The latest generated `0x0b` run reached the parser/object boundary and then
the secondary queue callback target `0x0007de30`, which is the no-op callback.
That suggests the immediate network response is being accepted as a row retire
event, but not yet as the type-`0x11` replay event that can route through
`0x0041849c`/`0x004182c8` into the generated completion handler.

Added `tools/patch_eboot.py --patch-bap-sim-event-markers`, which records:

```text
0x008248cc  type-0x11 serialize entry
0x00824b84  type-0x11 insert result/handle after 0x001e3200
0x00824be0  type-0x11 replay decoder entry
0x00824cfc  decoded replay object before 0x00419dcc
```

The marker cave reuses the validator cave at `0x01272c00`, so it intentionally
conflicts with `--patch-bap0b-validator-markers` and scheduler cave probes. It
is compatible with the current baseline ingress/event-apply/secondary-router
markers. `tools/read_bap0b_markers.py` now labels the marker values at
`0x930..0x98c`.

Verification:

```text
python3 -m py_compile tools/patch_eboot.py tools/read_bap0b_markers.py
python3 tools/patch_eboot.py --dry-run ... --patch-bap-sim-event-markers
```

Runtime with `EBOOT.d1simeventprobe.elf` reproduced the clean generated
`0x0b`/centipede baseline:

```text
client BAP 0x0a context 3
server queued id0b-token1f7-msg0-handle1-term
client BAP 0xfa context 4
server sent encrypted status 0xfb and generated encrypted BAP 0x0b context 3
client closed BAP/lobby immediately after
```

Marker result:

```text
last_tag                         = 0x0d45
response_parser_ret              = 1
response_consumed_len            = 0x40
apply_parser_object_ptr          = 0x01906790
apply_parser_slot14_target       = 0x00419f90
apply_parser_slot1c_target       = 0x0007de30
retire_route_target              = 0x00418b60
retire_route_ret                 = 0x0b
secondary_router_secondary_count = 1
secondary_router_callback_target = 0x0007de30
```

All new type-`0x11` simulation-event markers at `0x930..0x98c` remained zero:

```text
sim_serialize_entry_arg_r3       = 0
sim_serialize_insert_ret_r3      = 0
sim_replay_entry_arg_r3          = 0
sim_replay_dispatch_arg_r3       = 0
router_entry_arg_r3              = 0
router_gate1_ret/gate2_ret       = 0/0
```

Conclusion: the generated `0x0b` response is accepted by the direct inbound
response path and retires the pending row into the class/index-1 secondary
queue. It does **not** trigger type-`0x11` simulation-event creation or replay
before BAP teardown. The next clean question is why `0x00418b60` returns `0x0b`
for this row, and what response/body/class state makes the row route into the
event/replay/completion path instead of the no-op secondary callback.

Static check of `0x00418b60` showed it is a row lookup/helper, not the event
builder. It scans primary rows (`manager+0x120/+0x11c/+0x124`) first, then
secondary rows (`manager+0x21b8/+0x21b4/+0x21bc`) for a row whose `word_00`
matches its `r4` argument. If found, it resolves the class handler from
`row+0x04`, calls that handler's vslot `+0x18`, and if that returns nonzero it
calls the parser object's slot `+0x00`; the returned value is the helper's
return. For the current row this is why `retire_route_ret = 0x0b`: class/index
`1` vslot `+0x18` selects response id `0x0b`, and parser slot `+0x00` returns
that id. It does not build or enqueue the type-`0x11` replay event by itself.

The nearby type-`0x11` builder is `0x00418d80`, and it only runs when selected
through a different vtable slot/OPD (`0x017285d0`). Its build path reaches
`0x0041912c -> 0x008248cc`. The current class/index-1 row instead selects the
lookup/id helper at OPD `0x017285c0`, so the row shape or class route is still
wrong for generated-completion replay.

## 2026-05-11 - Type-0x11 Builder Entry Probe Added

Static Ghidra/r2 follow-up on the manager vtable split:

```text
0x017285c0 -> 0x00418b60  row lookup/id helper
0x017285d0 -> 0x00418d80  secondary-row type-0x11 builder
```

The current generated `0x0b` path selects `0x00418b60`, which only resolves the
pending row's generated response id (`0x0b`) and does not build a replay event.
`0x00418d80` is still useful as a boundary probe because it can be called and
then exit before the existing `0x008248cc` simulation-event marker.

Added `tools/patch_eboot.py --patch-bap-type11-builder-markers`. It records:

```text
0x00418d88  entry after shared prologue, including caller LR, manager, r5/r6,
            manager+0x21b8 secondary count, manager+0x21b4 cursor, and
            manager+0x21bc table pointer
0x00418dc4  selected secondary row and words +0/+4/+8/+0x10/+0x14
0x00418de8  route id from class vslot +0x18 and parser object from 0x0041501c
0x00418e24  parser flag byte before the `0x10` branch
0x00418e54  parser status halfword before the `0xc8` branch
0x0041912c  event object before `0x008248cc` serialization and serializer return
```

The marker reader now labels offsets `0x990..0x9fc` for these values and reads a
larger default window (`0x2b0` words). The probe uses the fixed zero cave at
`0x01273440` and is compatible with the current ingress/event-apply/router/sim
probe set, but it should not be combined with broad scheduler-inner markers.

Verification:

```text
python3 -m py_compile tools/patch_eboot.py tools/read_bap0b_markers.py
go test ./...
python3 tools/patch_eboot.py --dry-run ... \
  --patch-bap0b-ingress-markers \
  --patch-bap-event-apply-markers \
  --patch-bap-secondary-router-markers \
  --patch-bap-sim-event-markers \
  --patch-bap-type11-builder-markers
```

Next runtime question: after the generated encrypted BAP `0x0b` response, do any
`0x0d70..0x0d75` builder markers fire? If all remain zero while the secondary
queue no-op callback still fires, then the type-`0x11` builder is not scheduled
for this row at all and the next target is the caller/scheduler condition that
chooses `0x017285c0`/`0x00418b60` instead of `0x017285d0`/`0x00418d80`.

## 2026-05-11 - Type-0x11 Builder Probe Runtime Result

Runtime with `--patch-bap-type11-builder-markers` corrected the previous
scheduler theory. The type-`0x11` builder at `0x00418d80` **does run** for the
current generated encrypted BAP `0x0b` response, but it exits before
`0x0041912c -> 0x008248cc` because the decoded response status is not success.

Command shape:

```text
go run ./cmd/d1-server ... \
  -bap-0a-trigger first-keepalive \
  -bap-0a-response id0b-token1f7-msg0-handle1-term
```

Server log:

```text
.d1/runlogs/server-type11builder-20260511b.log
```

Important marker values:

```text
response_parser_ret              = 1
response_consumed_len            = 0x40
response_event_payload_len       = 0x2f
apply_validator_ret              = 1
secondary_router_callback_target = 0x0007de30

type11_builder_entry_lr          = 0x007c332c
type11_builder_secondary_count   = 1
type11_builder_row_ptr           = 0x43db1590
type11_builder_row_word_04       = 1
type11_builder_row_word_08       = 0x43d31550
type11_builder_row_word_10       = 0x43d31500
type11_builder_row_word_14       = 0x38
type11_builder_route_id          = 0x0b
type11_builder_parser_ptr        = 0x01906794
type11_builder_flag_byte         = 0x18
type11_builder_status_halfword   = 0x01f7
```

The serializer marker did not fire:

```text
type11_builder_serialize_obj     = 0
```

Static branch interpretation around `0x00418e24..0x00418e58`:

```text
flag byte 0x18 has bit 0x10 set, so the first gate passes.
status halfword 0x01f7 is compared with 0x00c8.
because status != 0x00c8, the function takes the non-success path and does not
build the type-0x11 replay/simulation event.
```

This means the immediate blocker is now response schema/content, not secondary
queue scheduling. The current short `id0b-token1f7-msg0-handle1-term` payload
starts with root token `0x01f7`, and the builder's parser/status accessor is
surfacing that same value as the status halfword. The next protocol target is
to identify the exact BAP `0x0b` response body field that must decode to
`0x00c8` while still using the correct generated-completion parser/route.

## 2026-05-11 - BAP 0x0b Status-Prefixed Response Advances Builder

Added server mode:

```text
-bap-0a-response id0b-statusc8-token1f7-msg0-handle1-term
```

It sends the same generated-completion body as
`id0b-token1f7-msg0-handle1-term`, but prepends a top-level success halfword:

```text
00c8 01f7 0000000000000001 00000000 00000000 00
```

This mirrors the already accepted BAP `0x1a` response convention where the
first decoded halfword is a status/result code and `0x00c8` means success.

Runtime result with `EBOOT.d1type11builderprobe.elf`:

```text
.d1/runlogs/server-statusc8-type11-20260511.log
```

The client received the generated encrypted BAP `0x0b` after the first
keepalive:

```text
bap generated encrypted response sent id=11 context=3
mode=id0b-statusc8-token1f7-msg0-handle1-term payload_len=21
```

Markers prove the status gate is now passed and the type-`0x11` event producer
runs:

```text
type11_builder_status_halfword = 0x00c8
type11_builder_serialize_obj   = 0x40110200
sim_serialize_entry_arg_r3     = 0x40110200
sim_serialize_entry_word_08    = 1
sim_serialize_entry_word_0c    = 0x12
sim_serialize_insert_handle    = nonzero
last_tag                       = 0x0d61, then later 0x0d45
```

The builder serializes an object whose word `+0x0c` is `0x12` and inserts a
simulation event handle. That is a real protocol advance over the previous
`0x01f7`-status failure.

Remaining blocker: the event replay/decode markers still did not fire before
disconnect:

```text
sim_replay_entry_arg_r3        = 0
sim_replay_dispatch_arg_r3     = 0
router_entry_arg_r3            = 0
```

BAP and Demonware lobby closed about five seconds after the generated `0x0b`
response, with no further BAP frames from the client:

```text
07:37:15.723 generated encrypted response sent
07:37:20.523 demonware lobby closed / bap client disconnected
```

So the active blocker is now downstream of the BAP payload parser and type-`0x11`
producer: either the inserted event is not replayed before timeout, or the
event queue/replay path is gated by local state. Next small diagnostic should
target the insertion handle / event queue consumer after `0x001e3200`, not more
raw `0x01f7` body variants.

## 2026-05-11 - Event Queue Marker Attempt Was Too Invasive

Added an opt-in diagnostic flag:

```text
--patch-bap-event-queue-markers
```

It wraps:

```text
0x001e3510  event handle submit helper
0x001e3620  global event queue iterator/poll helper
```

The patch compiles and dry-runs with the current BAP marker stack, but the
runtime trial with `EBOOT.d1eventqueueprobe.elf` is not usable protocol
evidence. RPCS3 paused before SignOn with:

```text
SPU[0x2000100] ... Unknown/Illegal instruction (0x00800000)
```

The only marker hit before the pause was an early generic submit:

```text
last_tag                  = 0x0d80
event_queue_submit_type   = 0x48
event_queue_submit_word_04= 6
```

So this probe either perturbs a hot generic event path or combines badly with
the current SPU/PPU interpreter state. Do not treat the lack of BAP traffic in
that run as server evidence. Prefer the previous clean
`EBOOT.d1type11builderprobe.elf` result for the confirmed state:

```text
00c8-prefixed BAP 0x0b -> type-0x11 builder passes status, serializes, and
0x001e3200 returns a nonzero inserted event handle.
```

Next target should be a narrower post-`0x001e3200` marker in an already proven
PPU-only path, or a static trace of the event queue's normal pump registration,
rather than wrapping `0x001e3510` globally.

## 2026-05-11 - Type-0x11 Insert/Gate Probe Tightened

The first copy/gate probe split two adjacent instructions into separate marker
trampolines:

```text
0x00824b84  lwz r4,0x118(r1)
0x00824b88  cmpwi r4,0
```

Runtime artifact:

```text
EBOOT:      EBOOT.d1type11gateprobe.elf
server log: .d1/runlogs/server-gateprobe-20260511.log
markers:    .d1/runlogs/markers-gateprobe-20260511.json
```

Useful evidence from that run:

```text
response_parser_ret             = 1
response_consumed_len           = 0x40
apply_ret                       = 0x43db1500
type11_builder_status_halfword  = 0x00c8
type11_builder_serialize_obj    = 0x40110200
sim_serialize_entry_arg_r3      = 0x40110200
sim_serialize_insert_handle     = nonzero
sim_serialize_insert_ret_r3     = 0
```

The contradictory part was the adjacent copy-gate marker: the insert-return
marker recorded a nonzero handle at `0x118(r1)`, while the next marker reported
zero at the same stack slot and the copy/submit markers never fired. Because
there is no original instruction between those two sites, this is likely marker
self-interference or a bad adjacent-trampoline observation, not yet a protocol
fact.

`--patch-bap-sim-event-markers` has now been tightened so the `0x00824b84`
marker records the insert return, reloads `r4`, records the actual compare
input, executes the original `cmpwi r4,0`, and returns directly to the original
`bne` at `0x00824b8c`. It no longer patches `0x00824b88`.

New marker labels to inspect after the next run:

```text
sim_serialize_insert_ret_r3
sim_serialize_insert_handle
type11_insert_gate_marker_hit
type11_insert_gate_loaded_r4
type11_insert_gate_stack_handle
type11_copy_handle_ptr
type11_submit_ptr
```

If `type11_insert_gate_loaded_r4` is nonzero but `type11_copy_handle_ptr`
stays zero, the branch/copy-start instrumentation is still suspect. If both
gate values are zero in the consolidated marker, then `0x001e3200` is not
leaving a usable event handle for this serialized object despite the earlier
read.

## 2026-05-11 - Status-Prefixed 0x0b Reaches Replay Router

Runtime artifact:

```text
EBOOT:      EBOOT.d1type11insertgate.elf
server log: .d1/runlogs/server-insertgate-20260511.log
markers:    .d1/runlogs/markers-insertgate-after-cross-20260511.json
screenshot: .d1/screenshots/insertgate-after-cross.png
```

After pressing Cross at the title screen, the server completed SignOn, bdAuth,
lobby auth, `/m`, BAP `0x19/0x1a`, `0x79/0x7a`, `0x12e/0x12f`, client BAP
`0x0a`, first keepalive `0xfa/0xfb`, then sent generated encrypted BAP id
`0x0b` context `3` with:

```text
00 c8 01 f7 0000000000000001 00000000 00000000 00
```

The client still shows `centipede`, but this run moves the confirmed boundary
forward. The tightened marker proves the type-`0x11` handle is real and not a
marker artifact:

```text
type11_builder_status_halfword = 0x00c8
type11_builder_serialize_obj   = 0x40165500
type11_builder_serialize_ret   = 1
sim_serialize_insert_handle    = 0x43bcbe30
type11_insert_gate_loaded_r4   = 0x43bcbe30
type11_copy_handle_ptr         = 0x43bcbe30
type11_copy_len                = 0x13b
type11_submit_ptr              = 0x43bcbe30
type11_submit_ret_r3           = 0x14b
sim_replay_entry_arg_r3        = 0x43bcbe30
sim_replay_dispatch_arg_r3     = 0x40110200
router_entry_arg_r3            = 0x40110200
```

So the server response now passes direct parse, type-`0x11` builder, serialized
copy, submit, replay decode, and entry into router `0x00419dcc`.

The new blocker is the router predicate:

```text
router_gate1_ret    = 1
router_gate2_ret    = 0
router_fallback_ret = 0
```

Static check of `0x00419dcc`:

```text
0x00419de0 -> 0x0066c1fc
0x00419dec -> 0x0066c2d4
both true  -> 0x00418530 -> generated-completion route
otherwise  -> 0x0041849c -> fallback route
```

`0x0066c1fc` returns true when global `DAT_0197ede0` is non-null, byte
`+0x2740` is set, byte `+0` is zero, and byte `+1` is nonzero. `0x0066c2d4`
also requires `*DAT_0197ede4 != 0`. Given gate1 is true and gate2 is false, the
likely missing state is the value behind `DAT_0197ede4`.

Known setter for that second gate:

```text
0x0066c31c(arg): *DAT_0197ede4 = arg; if arg != 0, clear byte +4
xrefs: 0x008187e8 sets 0, 0x008187f4 sets 1 based on a caller state word
```

Do not patch this gate as server progress. The next clean task is to understand
what server-side/account/profile condition should cause the client to set this
global before the type-`0x11` replay router runs, or whether a missing earlier
BAP/lobby response is responsible for leaving it zero.

## 2026-05-11 - BAP 0x7b Descriptor Resolver And Parent0/Class1 Probe

Added `tools/resolve_bap7b_descriptors.py` to resolve the live BAP `0x7b`
parent/child descriptor table through PINE. The schema registry pointer needs a
double dereference (`*(0x0175c1f0)` then `*owner`), and the bucket calculation
must match the PowerPC hash path rather than using a simple high-bit mask:

```text
srawi  r10,r8,0xd
rlwinm r8,r8,0,0x13,0x1f   # handle & 0x1fff
rlwinm r11,r10,0xe,0x12,0x1f
ori    r11,r11,0x3ff
and    r10,r11,r10
```

Short PINE run artifact:

```text
.d1/runlogs/bap7b-descriptors-20260511g.txt
```

Resolved live descriptor tokens of interest:

```text
parent=00 class=0 handle=0x80801921 schema=0x01022ed8 token=0x1d7bb8f6
parent=00 class=1 handle=0x808017fd schema=0x00fd0b04 token=0xa0a1bc80
parent=01 class=2 handle=0x80801732 schema=0x00f89c08 token=0x264e4bef
parent=04 class=2 handle=0x80801732 schema=0x00f89c08 token=0x264e4bef
parent=04 class=1 handle=0x80801743 schema=0x00f88a18 token=0x242b2f61
parent=05 class=3 handle=0x80801941 schema=0x010fffd0 token=0xf3eabc94
```

Static inspection of parent `0`, class `1` found handler `0x0041d138`, which
uses only the first decoded qword:

```text
uVar2 = FUN_00297ea0(&DAT_019069b0)
FUN_00422934(uVar2, *decoded_row)
```

The server now has a bounded probe mode
`direct-bootstrap-valid-14-zero-7b0c1`. It sends the existing five bootstrap
pushes and then a parent `0`, key `0`, one-child `0x7b` snapshot with class-1
child token `0xa0a1bc80`, child key `1`, and a minimal 9-byte body:

```text
800000000000000080
```

Runtime artifact:

```text
EBOOT:      EBOOT.d1routestate.elf
server log: .d1/runlogs/server-parent0c1-20260511.log
markers:    .d1/runlogs/markers-parent0c1-20260511.txt
screenshot: .d1/screenshots/parent0c1-after-cross.png
```

Result: the client reached SignOn, bdAuth, lobby auth, manifest, BAP login,
bootstrap pushes, generated encrypted BAP `0x0b`, type-`0x11` serialization,
submit, replay decode, and router entry. It still disconnected immediately
after the burst and showed `centipede`. The parent0/class1 probe did not cause
the route-enable setter to run and did not change the router decision:

```text
router_gate1_ret = 1
router_gate2_ret = 0
route_setter_*   = 0 / unhit
```

This rules out the minimal parent0/class1 qword probe as sufficient route-state
initialization. The next clean target is either a better-formed parent0/class1
body, another parent/class descriptor that drives the `world-controller-goal-data`
lifecycle callback, or an earlier non-BAP lobby/profile response that should
set `*DAT_0197ede4`.

Attempted world-controller-goal-data decode/apply marker trampolines were also
tested in `EBOOT.d1worldgoal.elf`, but that build crashed at the title screen
before SignOn/BAP traffic. `--patch-bap-world-goal-markers` is now disabled in
`tools/patch_eboot.py` until the trampoline is reworked.

## 2026-05-11 - Route-State Init/Activation Marker Extension

Extended `--patch-bap-route-state-markers` with two more marker sites:

```text
0x0082a6d4  route-mode object initializer write in FUN_0082a698
0x0066c254  game-instance activation write at DAT_0197ede0+0x2740
```

Runtime artifact:

```text
markers:    .d1/runlogs/markers-routeinit3-20260511.txt
all fields: .d1/runlogs/markers-routeinit3-all-20260511.txt
screenshot: .d1/screenshots/routeinit3-after.png
```

The client again reached SignOn, Demonware auth, lobby, manifest, BAP login,
`0x0a`, first `0xfa` keepalive, five bootstrap pushes, generated encrypted
`0x0b`, type-`0x11` submit/replay, and router entry. It still disconnected
after the burst. New marker data:

```text
route_init_object_ptr       = 0x40608f80
route_init_mode_arg         = 0
route_init_child_state_ptr  = 0x406e15d0
route_init_flag_arg         = 1
route_init_aux_arg          = 0x406e28c0
route_activate_state_ptr    = 0x700000a0
route_activate_value        = 1
route_activate_lr           = 0x006885ec
route_activate_byte_00      = 0
route_activate_byte_01      = 1
route_activate_byte_2740    = 0
router_gate1_ret            = 1
router_gate2_ret            = 0
route_setter_*              = 0 / unhit
route_gate_global_value     = 0
```

Static follow-up clarified the initializer path. `FUN_0081a124` calls
`FUN_0066c2c0()` and passes that return value as `r4` to `FUN_0082a698`:

```text
0x0081a328  bl 0x0066c2c0
0x0081a32c  mr r4,r3
0x0081a344  bl 0x0082a698
```

`FUN_0066c2c0()` is just `return *DAT_0197ede4`, so the first initialization is
currently circular: the route word starts at zero, the initializer receives
mode arg `0`, and `FUN_0082a698` writes object mode `2` rather than mode `1`.
The activation path does run through wrapper `0x006885d4`:

```text
0x006885e0  bl 0x0066b958
0x006885e4  li r3,0
0x006885e8  bl 0x0066c23c
```

`FUN_0066c23c` sets `DAT_0197ede0+0x2740 = 1` and calls `FUN_008193e8`, but it
does not call the `0x00818794` route-mode callback that invokes
`FUN_0066c31c(1/0)`. The clean server-side task is now narrower: identify the
registered lifecycle/event callback path that invokes `0x00818794` after the
world/profile object mode becomes `1`, or find the server message that makes
that happen. Do not force `*DAT_0197ede4` or the router branch as a progress
strategy.

## 2026-05-11 - Route-State Lifecycle Dispatcher Mapping

Mapped the table path that owns the `0x00818794` route-enable callback. The
callback is not directly called by code; it is an OPD entry in a larger callback
array. The relevant table is the 31-entry phase at `0x01764664`:

```text
dispatcher 0x0068c4b0:
  r29 = r3
  for i in 0..30:
    opd = *(0x01764664 + i*4)
    call opd->target(r29)
  *0x01982c80 = 0

0x01764684 / index 8 -> OPD 0x01743a68 -> target 0x00818794
```

Nearby dispatchers use the same callback-table cluster:

```text
0x0068c2e8  phase 3, callbacks at 0x01764624, count 2
0x0068c368  callbacks at 0x0176462c, count 2, then clears phase
0x0068c3c4  callbacks at 0x01764634, count 6
0x0068c410  phase 1, callback at 0x0176464c, count 1
0x0068c450  phase 2, callbacks at 0x01764650, count 5
0x0068c4b0  callbacks at 0x01764664, count 31, includes route index 8
```

The OPD cluster around `0x01743a70..0x01743a98` is also referenced from a
larger descriptor block at `0x012c3db0`, which is installed by code around
`0x00428bfc`. Static strings around `0x01214de8` label this area as
`game state proc globals`.

Added one small diagnostic hook to `--patch-bap-route-state-markers`:

```text
0x0068c4c0  entry to the 31-callback lifecycle phase
tag         0x0d95
fields      route_lifecycle_phase_arg
            route_lifecycle_phase_lr
            route_lifecycle_phase_global_ptr
            route_lifecycle_phase_global_value
```

This hook records whether the lifecycle pass that should call `0x00818794`
ever starts in a clean server trial. If tag `0x0d95` is absent, the missing
server work is earlier lifecycle/game-state readiness. If tag `0x0d95` is
present but the existing `0x0d90` route-mode callback marker is absent, inspect
the table/dispatcher path. If both are present and the mode is still `2`, focus
on the server message/state that should make the route object mode become `1`.

## 2026-05-11 - Lifecycle Cave Rollback

The first runtime trial with the `0x0068c4c0` lifecycle marker was not valid as
protocol evidence. A stale root-owned `d1-server` child from `sudo go run` kept
`127.0.0.1:10000` occupied, so the next run's BAP listener failed to bind.

After killing that child with `sudo -n /bin/kill`, a clean run of
`EBOOT.d1routestate.elf` built with the lifecycle hook still did not reproduce
the prior BAP path. It reached:

```text
SignOn -> Demonware auth/lobby -> GET /m
```

but never opened the BAP TCP connection. The screen was black at the end of the
trial, and the marker snapshot stayed at broad route-gate tag `0x0d92` with
all BAP/parser/router/generated fields zero. The `0x0d95` lifecycle marker did
not fire.

Interpretation: the `0x01273cb0` cave write is probably invasive even when the
new lifecycle branch is not executed. That same fixed address had already been
suspicious in earlier stage-19/world-goal marker attempts. I removed the
lifecycle hook from `--patch-bap-route-state-markers` so the normal route-state
probe returns to the previously useful BAP-reaching marker set. Keep the
`0x0068c4b0` dispatcher mapping, but relocate the hook to a proven-safe cave
before trying it again.

Runtime hygiene note: when starting the server with `sudo -n go run`, killing
the shell background PID can leave the compiled `d1-server` child reparented to
pid 1. Always verify and clean with:

```sh
ps -ax -o pid,ppid,stat,command | rg -i 'd1-server|RPCS3'
sudo -n /bin/kill <root-owned-d1-server-pid>
```

After removing the lifecycle hook from `--patch-bap-route-state-markers` and
rebuilding `EBOOT.d1routestate.elf`, the route-state diagnostic again reached
the prior useful boundary:

```text
run logs: .d1/runlogs/server-route-validate-20260511-103227.log
markers:  .d1/runlogs/markers-route-validate-20260511-103227.txt
screen:   centipede

BAP connected
0x19 -> 0x1a succeeded
encrypted 0x79/0x7a succeeded
encrypted 0x12e/0x12f succeeded
encrypted 0x0a context 3 queued
first keepalive sent 0xfa and bootstrap pushes
generated encrypted 0x0b sent

response_parser_ret       = 1
apply_ret                 = 0x43db1500
type11_builder_entry_lr   = 0x007c332c
type11_submit_type_byte   = 0x11
router_gate1_ret          = 1
router_gate2_ret          = 0
route_setter_*            = 0
route_init_mode_arg       = 0
route_activate_value      = 1
```

This validates the rollback: the `/m` black-frame stall was caused by the
experimental lifecycle cave, not by the server mode or route-state markers.
Continue from the clean boundary above.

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

Additional static detail from the same table region:

```text
large pointer table starts around 0x012b7a20
0x012b7b40 -> 0x01723f70
0x01723f70 OPD -> target 0x002d4880
0x002d4880 -> calls 0x0068b968(r4)
0x0068b968 -> calls 0x0068b678(1, 1, 0, 0, r4, 0)
```

Nearby table slots include wrappers around `0x818658`, `0x82c054`,
`0x68b928`, `0x68b638`, `0x301fe8`, `0x8286c8`, and a mapper at
`0x002d4aa4` that calls `0x00302060` and maps small return values into
`0..6`. This looks like a higher-level engine object/vtable surface around
the game-state lifecycle system. The next useful static question is what owns
or installs the table at `0x012b7a20`, and which method slot triggers the
transition that eventually reaches the 31-callback phase at `0x0068c4b0`.

## 2026-05-11 - First-Person Component Lifecycle Slot Probe

Static follow-up showed that the table rooted at `DAT_018e678c` is labeled by
the allocation string `first person component globals`, not a generic route
table. Its large method table at `0x012b7908` contains:

```text
0x012b7b40 -> 0x01723f70 -> 0x002d4880
0x002d4880:
  ori r3,r4,0
  bl 0x0068b968
0x0068b968 -> 0x0068b678(1,1,0,0,param,0)
```

I added a narrow diagnostic marker at `0x002d488c` inside
`--patch-bap-route-state-markers` (`tag 0x0d96`). It records whether the
first-person component table slot that calls the route lifecycle helper fires,
without changing the original `ori r3,r4,0; bl 0x0068b968` path.

Validation run:

```text
server log: .d1/runlogs/server-route-slot-go-20260511-105624.log
markers:    .d1/runlogs/markers-route-slot-go-20260511-105624.txt
screenshot: .d1/screenshots/rpcs3-route-slot-go-post.png
screen:     centipede
```

The server-backed trial reproduced the prior clean BAP boundary:

```text
response_parser_ret       = 1
apply_ret                 = 0x43db1500
type11_submit_type_byte   = 0x11
router_gate1_ret          = 1
router_gate2_ret          = 0
route_init_mode_arg       = 0
route_activate_value      = 1
route_setter_*            = 0 / unhit
```

New marker result:

```text
route_lifecycle_slot_arg_r4    = 0
route_lifecycle_slot_table_ptr = 0
last_tag                       = 0x0d92
```

Conclusion: the first-person component `+0x238` lifecycle slot is not reached
in the current server flow before centipede. The missing transition is earlier
than the `0x002d4880 -> 0x0068b968 -> 0x0068b678` route-lifecycle table slot.
The next target is the slice/activity lifecycle dispatcher around
`DAT_0175cb1c`; `FUN_00123a08` calls vslot `+0x274` there and is reached by
activity-slice code paths such as `FUN_0013ed48` and `FUN_0013ff9c`.

## 2026-05-11 - Slice/Activity Dispatch Marker

Added `tools/patch_eboot.py --patch-slice-dispatch-markers`, a standalone
marker-only probe at `FUN_00123a08`:

```text
0x00123a18  records DAT_0175cb1c object, vtable, vslot +0x274 OPD, target, LR
tag         0x0d97
```

It uses the proven `0x01270d10` cave and is intentionally mutually exclusive
with `--patch-bap-route-state-markers`, event-apply markers, and scheduler
markers. `tools/read_bap0b_markers.py` now labels:

```text
slice_dispatch_object_ptr
slice_dispatch_vtable_ptr
slice_dispatch_slot_opd
slice_dispatch_target
slice_dispatch_lr
```

Runtime artifact:

```text
EBOOT:      EBOOT.d1slicedispatch.elf
server log: .d1/runlogs/server-slice-dispatch-20260511.log
markers:    .d1/runlogs/markers-slice-dispatch-after-second-cross-20260511.txt
screenshot: .d1/screenshots/slice-dispatch-after-second-cross.png
screen:     centipede
```

The first injected Cross was too early and left the game at the title screen.
After a second Cross, the run reached the same clean server-backed boundary:

```text
SignOn -> bdAuth -> lobby -> /m -> BAP 0x19/0x1a -> 0x79/0x7a
       -> 0x12e/0x12f -> 0x0a queued -> first 0xfa keepalive
       -> five bootstrap pushes -> generated encrypted 0x0b -> centipede
```

New marker result:

```text
last_tag                  = 0x0d97
slice_dispatch_object_ptr = 0x018e678c
slice_dispatch_vtable_ptr = 0x012b7908
slice_dispatch_slot_opd   = 0x01723fe8
slice_dispatch_target     = 0x002d4a84
slice_dispatch_lr         = 0x0013f31c
```

This proves `FUN_00123a08` is reached in the current flow, but the live object
is the already-identified first-person component globals table and vslot
`+0x274` targets `0x002d4a84`, not the route-lifecycle slot. `0x002d4a84`
calls `FUN_007977e4`, which stores activity/map slice bookkeeping into the
global at `0x019b71ac`.

Static map of the relevant first-person component table region:

```text
vslot +0x230 -> 0x002d4810 -> fatal/assert stub
vslot +0x234 -> 0x002d4848 -> FUN_0068b638(...)
vslot +0x238 -> 0x002d4880 -> FUN_0068b968(param)
vslot +0x23c -> 0x002d48a4 -> FUN_00301fe8()
...
vslot +0x274 -> 0x002d4a84 -> FUN_007977e4()
vslot +0x278 -> 0x002d4aa4 -> maps FUN_00302060() return to 0..6
```

`vslot +0x238` is still the direct path into
`0x0068b968 -> 0x0068b678(1,1,0,0,param,0)`, but the clean runtime has not
reached that slot yet. The missing server/protocol state is therefore earlier
than route-state enablement: something must advance the activity/component
lifecycle into the `+0x234/+0x238` phase, while our current responses only
reach the later `+0x274` slice bookkeeping dispatch before disconnect.

Static follow-up on likely slot callers:

```text
0x00123a08 -> vslot +0x274 only
0x00123a40 -> vslot +0x278
0x00123698 wrapper -> vslot +0x224
0x001236d4 wrapper -> vslot +0x228
0x001237c8 wrapper -> vslot +0x23c
0x001237f0 wrapper -> vslot +0x240
...
```

There is no obvious `FUN_00123xxx` wrapper for `+0x234` or `+0x238`. A raw
scan for the pattern `lwz ...,0x238(...); lwz ...,0(...); mtctr ...` found
unrelated/generic sites near `0x00adbc54`, `0x00add668`, `0x00ade174`,
`0x00ade1b0`, `0x00adfefc`, and `0x00ae0224`, but no simple callsite that
obviously invokes the first-person component `+0x238` route slot. Treat the
route slot as phase-driven until proven otherwise; next useful work is to map
which engine phase owns component slots `+0x234/+0x238` or identify the
server-originated state update that schedules that phase.

## 2026-05-11 - BAP 0x14 Correction And 0x12d Activity-State Marker

Static recheck corrected an older note about the BAP `0x14` handler. The live
code at `0x0051cbe0` does not call `0x00828938`; it parses a one-byte mode and
a 32-bit value, then calls `0x00323c80`:

```text
if payload[0] != 0:
  FUN_00323c80(0, -1)
else if *(u32 *)(payload+1) == -1:
  FUN_00323c80(1, -1)
else:
  FUN_00323c80(1, time_base + *(u32 *)(payload+1))
```

`FUN_00323c80` stores the byte/value on the stage-3 account/activity manager
at offsets `+0x266c` and `+0x2670`. This means the current
`compactNinePayload(0, 0)` is an enable/timestamp update, not a direct route
state initializer. A `0x14` value of `1` would only perturb that timestamp by
one tick, so it is not a strong candidate for setting `*DAT_0197ede4`.

The cleaner next target is BAP `0x12d`, because its path reaches
`FUN_003050dc`, which builds per-slot activity state:

```text
0x00828974:
  r3 = signext(payload[0])   # account/activity slot
  r4 = signext(payload[1])   # private slot
  r5 = signext(payload[2])   # current slot
  r6 = payload + 0x10
  bl 0x003052cc -> 0x003050dc
```

`FUN_003050dc` first calls the same route gate `FUN_0066c2d4`. If the route
gate is false it obtains a candidate handle through `0x001c6d00/0x001c4994`,
then calls `FUN_00257688(...)` with the `0x12d` payload body and stores the
candidate handle at the selected slot's `+0x8e0`. This is likely where our
synthetic activity body either succeeds semantically or remains too empty to
schedule the later first-person component `+0x234/+0x238` lifecycle phase.

Added a small opt-in marker set:

```text
tools/patch_eboot.py --patch-bap-activity-state-markers

0x003050dc  tag 0x0d98, records 0x12d activity-state entry args and payload fields
0x003052b8  tag 0x0d99, records 0x12d activity-state result and selected state regs
```

The marker reuses the proven `0x01270d10` cave and is mutually exclusive with
route-state, slice-dispatch, and scheduler marker sets. `tools/read_bap0b_markers.py`
now labels the marker window offsets `0xbb4..0xbfc`. Use this before adding
more server guesses so the next trial can answer whether the accepted `0x12d`
payload returns success and what body fields the client sees.

Runtime artifact for this first marker attempt:

```text
EBOOT:      EBOOT.d1activitystate.elf
server log: .d1/runlogs/server-activity-state-20260511.log
markers:    .d1/runlogs/markers-activity-state-20260511.txt
screenshot: .d1/screenshots/activity-state-after.png
```

The run reached the normal clean boundary:

```text
SignOn -> bdAuth -> lobby -> /m -> BAP -> bootstrap pushes -> generated 0x0b
```

but the marker window stayed all zero (`last_tag = 0`). Static follow-up
explains why: the active direct BAP `0x12d` handler is `0x0051ca78`, not the
`0x00828974 -> 0x003050dc` wrapper-path handler. The current direct packet
goes through:

```text
0x0051ca78 direct BAP 0x12d handler
  payload+0x1a..0x3d copied as a 0x24-byte activity key
  payload+0x68..0x7c copied into stack body words
  FUN_0028c838(manager, payload[0x7c], ...)
```

`FUN_0028c838` updates a record under `DAT_018d95e8`: it allocates or reuses
one of 0x26 records, stores the 0x24-byte key at record `+0x18`, stores five
body words at `+4..+0x14`, and copies several strings/keys from payload offsets
`0`, `0x10`, `0x40`, `0x50`, and `0x58` into record fields. If the later
post-registration path fails, `0x0051ca78` calls `0x0028cafc` to clear the
record again.

Added a second, accurately targeted opt-in marker:

```text
tools/patch_eboot.py --patch-bap-direct12d-markers

0x0051ca88  tag 0x0d9a, records direct 0x12d payload pointer and key fields
0x0051cb40  tag 0x0d9b, records FUN_0028c838 return and stack/output words
0x0051cb84  tag 0x0d9c, records the direct handler final success/registration result
```

`tools/read_bap0b_markers.py` now reads enough words by default to include the
new `0xc00..0xc64` labels. This should be the next runtime probe for the
current `direct-bootstrap-valid-14-zero` server mode.

Runtime artifact for the corrected direct-handler probe:

```text
EBOOT:      EBOOT.d1direct12d.elf
server log: .d1/runlogs/server-direct12d-20260511.log
markers:    .d1/runlogs/markers-direct12d-20260511.txt
screenshot: .d1/screenshots/direct12d-after.png
```

The server again reached the same clean boundary and disconnected after the
bootstrap burst plus generated `0x0b`. The direct `0x12d` marker fired:

```text
last_tag                          = 0x0d9c
direct12d_payload_ptr             = 0x40130300
direct12d_entry_lr                = 0x0051ca80
direct12d_record_update_ret       = 1
direct12d_stack_word_94           = 4
direct12d_stack_word_a8           = 0x0000fffe
direct12d_final_success_flag      = 1
direct12d_final_registration_ret  = 1
```

Interpretation: the current `direct-bootstrap-valid-14-zero` mode-4 activity
packet is accepted by the direct `0x12d` record path and is not immediately
cleaned up by `0x0028cafc`. The earlier route-state failure is therefore not
because this direct `0x12d` packet is rejected outright. The next server-side
hypothesis is timing/order: we currently send `0x1b`, `0x09`, `0x7b`, `0x12d`,
`0x14`, and the generated `0x0b` response in the same keepalive handler. Use
`-bap-0a-delay` or a new explicit deferral mode to test whether route/lifecycle
state appears after the bootstrap pushes but before generated replay.

## 2026-05-11 12:20 PDT - Route-state copy source is zero

Added `--patch-bap-route-copy-markers`, a diagnostic-only marker set around
`FUN_0066b730`. It records the source block at `param+0x2730`, the destination
`DAT_0197ede4` pointer, and the four copied words before and after the 0x10-byte
copy. This does not force route state; it only records the real values copied by
the client.

Runtime artifact:

```text
EBOOT:      EBOOT.d1routecopy.elf
server log: .d1/runlogs/server-routecopy-20260511.log
markers:    .d1/runlogs/markers-routecopy-20260511.txt
screenshot: .d1/screenshots/routecopy-after2.png
```

The first Cross tap happened before the title screen was ready, so the client
initially stayed on `PRESS X TO PLAY`. A second Cross at the title screen reached
the normal baseline flow:

```text
SignOn -> bdAuth -> lobby auth -> GET /m -> BAP 0x19/0x1a
-> 0x79/0x7a -> 0x12e/0x12f -> BAP 0x0a queued
-> first 0xfa -> five bootstrap pushes -> generated encrypted 0x0b
-> disconnect
```

Focused route-copy markers:

```text
route_copy_source_ptr            = 0x01ab5500
route_copy_state_ptr             = 0x700000a0
route_copy_global_ptr            = 0x404b5360
route_copy_lr                    = 0x0066b774
route_copy_source_word_00        = 0
route_copy_source_word_04        = 0
route_copy_source_word_08        = 0
route_copy_source_word_0c        = 0
route_copy_global_word_00_before = 0
route_copy_global_word_04_before = 0
route_copy_global_word_08_before = 0
route_copy_global_word_0c_before = 0
route_copy_global_word_00_after  = 0
route_copy_global_word_04_after  = 0
route_copy_global_word_08_after  = 0
route_copy_global_word_0c_after  = 0
```

This proves `FUN_0066b730` is not losing a nonzero route word. The upstream
object feeding it already has an all-zero 16-byte route block at `+0x2730`.
Static work should now map writes to the wrapper object's `+0x2740` block
before `0x00d340fc -> FUN_0066b730`, or identify the server-originated message
that should populate that block. Current BAP `0x14` is still unlikely to be
that direct source: the corrected handler only updates account/activity manager
fields `+0x266c/+0x2670`.

## 2026-05-11 12:45 PDT - Route builder source flag is unset

Added a narrower `--patch-bap-route-build-markers` probe around the stack object
builder that eventually feeds `0x004282d4 -> 0x00d340fc -> FUN_0066b730`.
Static cross-reference checks:

```text
0x00302728  route/profile stack-object builder
0x003030fc  only direct code caller found for 0x00302728
0x004282d4  copies the 0x2740-byte stack object to global object 0x01ab5500
0x00302bb0  only direct caller found for 0x004282d4
```

Runtime artifact from the first route-build marker trial:

```text
EBOOT:      EBOOT.d1routebuild.elf
server log: .d1/runlogs/server-routebuild-20260511.log
markers:    .d1/runlogs/markers-routebuild-20260511.txt
screenshot: .d1/screenshots/routebuild-after.png
```

This trial crashed before the BAP `0xfa` keepalive stage, so do not treat it as
a full bootflow run. It did get far enough to capture the builder after-init
marker:

```text
last_tag                              = 0x0daa
route_build_after_init_source_word_00 = 0x1590
route_build_after_init_source_flag_1581 = 0
route_build_after_init_source_flag_a51  = 0
route_build_after_init_source_flag_a50  = 0
route_build_after_init_route_word_00..0c = 0
route_build_snapshot_* = 0 / not reached
```

This hook runs after `0x0066be30` and before the original
`stb r25,0x27a4(r1)`, so the byte clear at `0x003029f4` is not what zeroes the
route block. The decisive static branch is earlier:

```text
0x003027fc  lbz r3,0x1581(r31); if nonzero, skip route construction
0x00302808  lbz r3,0x0a51(r31); if zero, branch to 0x00302988
```

Our live source object has `+0x0a51 == 0`, so it takes the skip branch and never
enters the route-construction path that could populate stack `+0x2730`. The next
RE/server target is therefore the writer or inbound message that should set the
source object's `+0x0a51` and related fields (`+0x0a50`, `+0x0a68`,
`+0x0a5c`, `+0x0a58`) before `0x00302728` runs.

After the crash, the route-build marker implementation was tightened: it now
shares the compact route marker slots with route-copy via tag-specific labels,
and `tools/patch_eboot.py` rejects combining
`--patch-bap-route-build-markers` with `--patch-bap-route-copy-markers`. Dry-run
and `py_compile` pass. Rerun it alone with route-state markers if the after-init
snapshot needs validation; do not combine it with route-copy.

## 2026-05-11 13:20 PDT - Route-enabled builder path is not reached

Added a narrow `--patch-bap-route-source-markers` probe for the alternative
route-enabled builder path around `0x00302f14`. This path statically looks like
the clean route-object build we want: it gates on `0x0066c1fc`, copies the
current global route wrapper via `0x0066b948`, sets source `+0x0a51 = 1`, then
calls `0x00302728`.

An initial wider version also hooked the generic `0x1590` source-object
constructor at `0x00d24a4c`. That was too invasive: the run reached SignOn,
bdAuth, lobby, `/m`, and BAP through `0x12e/0x12f`, then the game crashed before
the normal `0xfa` BAP keepalive. Keep that constructor instrumentation out of
normal trials.

Artifacts from the constructor-hook failure:

```text
EBOOT:      EBOOT.d1routesource.elf
server log: .d1/runlogs/server-routesource-20260511-01.log
screenshot: .d1/screenshots/routesource-final.png
visible:    "The PS3 application has likely crashed"
```

After removing the constructor hook, the narrowed route-source marker behaved
like the baseline and reached the normal centipede boundary:

```text
EBOOT:      EBOOT.d1routesource2.elf
server log: .d1/runlogs/server-routesource2-20260511-01.log
screenshot: .d1/screenshots/routesource2-final.png
flow:       SignOn -> bdAuth -> lobby -> /m -> BAP 0x19/0x1a
            -> 0x79/0x7a -> 0x12e/0x12f -> 0x0a queued
            -> first 0xfa -> pushes -> generated encrypted 0x0b
            -> disconnect -> centipede
```

The key result is negative but useful: none of the route-source marker slots
for the `0x00302f14` path were written before centipede. The last marker was
still the route-state gate (`0x0d92`), and the route-state readings matched the
known blocker:

```text
last_tag                 = 0x0d92
route_init_mode_arg      = 0
route_activate_value     = 1
route_gate_global_value  = 0
route_source_* slots     = 0 / unhit
```

So the current server-driven flow is not invoking the route-enabled source
builder at `0x00302f14`. The active path remains the fallback/default source
object path, which leaves `+0x0a51 == 0` and produces an all-zero route block.
The next target is the state/lifecycle event that should select or enable the
`0x00302f14` builder path, not another patch that forces route words directly.

## 2026-05-11 23:09 PDT - Prepared route-progress callback probes

Static Ghidra follow-up on the route/profile registration table showed the
nearby registry entries are useful boundaries for the current blocker:

```text
0x00302234..0x00302254  registers id 0x0a
  r5/opd 0x01724bb8 -> 0x00302f14  route-enabled source builder
  r6/opd 0x01724c28 -> 0x00303560  "Reload world." formatter
  r7=0, r8=1

0x00302258..0x00302278  registers id 0x0b
  r5/opd 0x01724bc0 -> 0x00303108  id0b handler path
  r6/opd 0x01724c30 -> 0x0030358c  "Exit game." formatter
  r7=1, r8=1
```

That confirms the unhit `0x00302f14` route-source path belongs to registry id
`0x0a`, adjacent to the id `0x0b` handler path already being exercised by the
generated response. The next runtime question is whether the route-progress
callback machinery ever advances the progress state that can materialize the
id `0x0b` slot.

Prepared two separate narrow diagnostic EBOOTs:

```text
EBOOT.d1routeprogresscb.elf
  --patch-bap-route-progress-callback-markers
  hook: 0x002d2898, records args to the wrapper that writes DAT_018daa30+0x0c

EBOOT.d1routeprogresstick.elf
  --patch-bap-route-progress-tick-markers
  hook: 0x0029c5ec, records direct progress ticks and DAT_0175ea28 threshold
```

Both builds include only the local-server/client trust patches plus one of the
route-progress marker flags, and `python3 -m py_compile` still passes for the
patcher/marker tooling.

Runtime was not collected in this pass. RPCS3 was already open as an untracked
GUI process with PINE reporting `shutdown`; `open -a RPCS3
EBOOT.d1routeprogresscb.elf` returned successfully but did not boot the title.
The temporary server was stopped, and no `d1-server-test` process remains.

## 2026-05-11 23:21 PDT - Prepared route/profile selection predicate probe

Added a narrow fixed-cave marker for the branch that decides whether the
generic slot-3 fallback path has enough route/profile data to proceed:

```text
flag:  --patch-bap-route-selection-markers
hook:  0x00331870, replacing bl 0x001f4864
tag:   0x0dcf  BAP route/profile selection predicate
cave:  0x01270d10..0x01270e10
```

The marker snapshots the caller args, the record pointer loaded from
`arg+0x04`, primary/alternate active bytes, the primary record fields checked by
the `r5=0` predicate (`+0x110`, `+0x13c`), the nearby `r5=1` fields
(`+0x104`, `+0x108`), and the same fields for the alternate record at
`record+0x148`. It then calls the original `0x001f4864` predicate and records
its return value before resuming at the stock `cmpwi r3,0`.

Built artifact:

```text
EBOOT.d1routeselect.elf
  --local-https-port 8443
  --ca-cert .d1/certs/d1-local.crt
  --patch-demonware-auth
  --patch-content-manifest-signature
  --patch-content-manifest-defaults
  --patch-bap-route-selection-markers
```

Validation:

```text
python3 -m py_compile tools/patch_eboot.py tools/read_bap0b_markers.py tools/rpcs3ctl.py
python3 tools/patch_eboot.py --dry-run --patch-bap-route-selection-markers
python3 tools/patch_eboot.py --dry-run --patch-bap-route-selection-markers --patch-bap-direct12d-markers
```

The first two commands passed. The last command correctly rejects the combined
fixed-cave probe set. Runtime was intentionally not collected: RPCS3 is still an
untracked GUI process (`pid 359`) with PINE reporting `shutdown`, so launching
another title attempt would likely reproduce the prior non-booting state rather
than provide useful marker data.

## 2026-05-11 23:52 PDT - SignOn Discoverability Split Restores BAP Boundary

Runtime-tested `EBOOT.d1routeselect.elf` after clearing the stale RPCS3 process.
The route/profile selection predicate marker remains unhit at the current
boundary:

```text
last_tag: 0x0000
route_select_* snapshots: not written
```

Two small server discoverability knobs were added:

```text
-signon-feature-flags <value>
  exposes SignOn root field 8 instead of hard-coding/restoring 0x10

-https-accept-cleartext
  diagnostic mixed listener: accepts both TLS and plain HTTP on the HTTPS port
```

Results:

- Default SignOn feature flags (`0x10`) still reach the post-SignOn
  `JOIN AND CONQUER!` email opt-in UI before BAP starts.
- `-signon-mode account-detail-once` is worse: after the first SignOn response
  the client displays `SERVER OFFLINE`, with no BAP traffic.
- `-signon-feature-flags 0` skips the email opt-in path, but initially produced
  `cattle` because the client sends Demonware `/auth/` as cleartext HTTP to the
  patched HTTPS port. The mixed listener showed the request precisely:

```text
POST panther-ps3-auth3.prod.demonware.net /auth/  content_type=application/json
```

With both `-signon-feature-flags 0` and `-https-accept-cleartext`, the run
reached the known clean BAP boundary again:

```text
SignOn -> cleartext bdAuth on :8443 -> lobby auth -> /m ->
BAP 0x19/0x1a -> encrypted 0x79/0x7a -> 0x12e/0x12f ->
0x0a queued response -> 0xfa -> bootstrap pushes -> generated 0x0b ->
client closes BAP/lobby -> visible centipede
```

Screenshot:

```text
.d1/screenshots/routeselect-feature0-mixed-after-bap.png
```

Conclusion: `feature-flags=0` is useful for bypassing the email opt-in UI, but
it changes bdAuth transport selection and therefore needs the mixed listener
for local no-sudo runs. It does not advance far enough to hit the
route/profile selection predicate at `0x00331870`; that predicate is downstream
of the current generated-`0x0b`/bootstrap-push centipede boundary.

## 2026-05-12 00:05 PDT - BAP Probe Discoverability Cleanup

Added small file-only debug/discoverability cleanup after moving away from GDB:

- `bap.KnownPushModes()` is now the single source for `-bap-push-mode` help,
  so existing candidate modes such as
  `direct-bootstrap-valid-12d4-14-zero-12d16` are no longer hidden by stale CLI
  text.
- Unknown BAP push modes now report the accepted mode list instead of only
  `unknown BAP push mode`.
- The BAP server logs a compact push plan when it builds a push mode, e.g.
  `#1:bap=0x1b/len=256 ...`, making runtime logs easier to compare with marker
  snapshots.
- `tools/read_bap0b_markers.py --filter TEXT` filters labeled text output while
  preserving the `last_tag` header, useful for targeted reads like
  `--all --filter route_source` or `--filter router`.

Validation:

```text
go test ./cmd/d1-server ./internal/bap ./internal/signon ./internal/http
python3 -m py_compile tools/read_bap0b_markers.py
python3 tools/read_bap0b_markers.py --help
python3 tools/rpcs3ctl.py status
pgrep -fl d1-server-test
```

The Go tests and Python checks passed. RPCS3 reported not running, and no
`d1-server-test` process was running. No emulator runtime was attempted in this
pass.

## 2026-05-12 00:08 PDT - BAP Runtime Logs Now Include Message Names

Added another small log-only discoverability patch for BAP runtime trials:

- Normal clear/encrypted BAP message logs now include a stable `name` alongside
  numeric `id`.
- Status responses and generated encrypted responses also include `name`.
- Bootstrap push logs include both `bap_name` and `app_name` where known.
- The compact push-plan string now renders ids as named stages, for example:

```text
#1:bap=0x11(application-wrapper)/app=0x12d(activity-state)/len=128
#2:bap=0xfa(keepalive-request)/len=0
```

The naming is intentionally descriptive rather than authoritative protocol
schema: it covers the ids used in the current clean boundary
(`0x19/0x1a`, `0x79/0x7a`, `0x12e/0x12f`, `0xfa/0xfb`, `0x0a/0x0b`, and the
bootstrap push ids). No frame bytes or handler decisions changed.

Validation:

```text
go test ./internal/bap ./cmd/d1-server
go test ./cmd/d1-server ./internal/bap ./internal/signon ./internal/http
python3 tools/rpcs3ctl.py status
pgrep -fl d1-server-test
```

The Go tests passed. RPCS3 reported not running, and no `d1-server-test`
process was running. No emulator runtime was attempted in this pass.

## 2026-05-12 00:10 PDT - BAP 0x0a Response Modes Share Discoverability List

Finished the matching cleanup for generated-response probes:

- `bap.KnownZeroAResponseModes()` is now the single source for
  `-bap-0a-response` help text.
- Unknown `-bap-0a-response` values now report the known mode/pattern list,
  including `hex:<payload>` and `id0b-hex:<payload>`.
- Tests assert the generated `0x0b` probe modes remain visible in that list.

No response payload bytes changed.

Validation:

```text
go test ./internal/bap ./cmd/d1-server
go test ./cmd/d1-server ./internal/bap ./internal/signon ./internal/http
python3 tools/rpcs3ctl.py status
pgrep -fl d1-server-test
```

The Go tests passed. RPCS3 reported not running, and no `d1-server-test`
process was running. No emulator runtime was attempted in this pass.

## 2026-05-12 00:13 PDT - BAP Connection Summaries

Added a log-only BAP connection summary for the next runtime trial. Each BAP
connection now logs, on exit:

```text
client_messages="0x19(session-login-request) -> 0x79(encrypted-handshake-request) -> ..."
server_messages="0x1a(session-login-response) -> 0x7a(encrypted-handshake-status) -> ..."
pushes_sent="#1:bap=0x1b(profile-buffer)/len=256 ..."
push_index=<sent count>
push_count=<built count>
pending_0a_response=<bool>
```

The summary is intentionally derived from ids already parsed or sent by the
server. It does not affect frame bytes, push order, response payloads, or timing.
This should make the next `feature-flags=0`/mixed-listener runtime easier to
audit at the BAP boundary without scanning every encrypted-frame log.

Validation:

```text
go test ./internal/bap ./cmd/d1-server
go test ./cmd/d1-server ./internal/bap ./internal/signon ./internal/http
python3 tools/rpcs3ctl.py status
pgrep -fl d1-server-test
```

The Go tests passed. RPCS3 reported not running, and no `d1-server-test`
process was running. No emulator runtime was attempted in this pass.

## 2026-05-12 00:19 PDT - Route-source 8443 Runtime With Mode4/14/Mode16 Pushes

Runtime-tested a fresh no-sudo route-source marker build:

```text
EBOOT.d1routesource8443.elf
  --local-https-port 8443
  --ca-cert .d1/certs/d1-local.crt
  --patch-demonware-auth
  --patch-content-manifest-signature
  --patch-content-manifest-defaults
  --patch-bap-route-state-markers
  --patch-bap-route-source-markers
  --patch-bap-route-dispatch-markers
```

Server command used the new discoverability summaries plus the untested
mode4/14/mode16 candidate:

```text
-signon-feature-flags 0
-https-accept-cleartext
-bap-push-mode direct-bootstrap-valid-12d4-14-zero-12d16
-bap-push-trigger first-keepalive
-bap-push-cadence burst
-bap-0a-response id0b-statusc8-token1f7-msg0-handle1-term
-bap-0a-trigger first-keepalive
```

Observed BAP connection summary:

```text
client_messages="0x19(session-login-request) -> 0x79(encrypted-handshake-request) -> 0x12e(nat-report) -> 0xa(generated-completion-request) -> 0xfa(keepalive-request)"
server_messages="0x1a(session-login-response) -> 0x7a(encrypted-handshake-status) -> 0x12f(nat-report-status) -> 0xfb(keepalive-status) -> 0x1b(profile-buffer) -> 0x9(selected-account) -> 0x7b(record-list) -> 0x12d(activity-state) -> 0x14(account-activity-bind) -> 0x12d(activity-state) -> 0xb(generated-completion-response)"
pushes_sent="#1:bap=0x1b(profile-buffer)/len=256 #2:bap=0x9(selected-account)/len=13 #3:bap=0x7b(record-list)/len=25 #4:bap=0x12d(activity-state)/len=116 #5:bap=0x14(account-activity-bind)/len=9 #6:bap=0x12d(activity-state)/len=128"
push_index=6 push_count=6 pending_0a_response=false
```

Marker result:

```text
last_tag                         = 0x0d92 (BAP route-state gate inputs)
route_gate_lr                    = 0x002d2868
route_gate_state_ptr             = 0x700000a0
route_gate_global_ptr            = 0x404b5360
route_activate_value             = 1
route_dispatch_pre_slot_id       = 3
route_dispatch_pre_target        = 0x00302728
route_id0b_scheduler_arg         = 0xa0
route_id0b_scheduler_lr          = 0x0030162c
route_id0b_scheduler_threshold   = 0xffffffff
route_id0b_scheduler_count       = 0xa2
route_id0b_materialize_count     = 0
route_id0b_handler_count         = 0
route_dispatch_init_count_id0a   = 0
route_dispatch_init_count_id0b   = 0
route_source_*                   = 0 / unhit
```

Screenshot:

```text
.d1/screenshots/routesource8443-mode4-14-mode16-final.png
```

Conclusion: the mode4/14/mode16 push variant still reaches the known generated
`0x0b`/centipede boundary but does not select the route-enabled source path.
The id `0x0b` materializer remains gated by threshold `0xffffffff`, so the
server has not yet supplied the lifecycle/progress state that enables
route/profile materialization. This is useful negative evidence, not goal
completion.

Validation/cleanup:

```text
go build -o .d1/d1-server-test ./cmd/d1-server
go test ./cmd/d1-server ./internal/bap ./internal/signon ./internal/http
python3 tools/rpcs3ctl.py status
pgrep -fl d1-server-test
```

The build and tests passed. RPCS3 was stopped through `tools/rpcs3ctl.py stop`;
final status reported RPCS3 not running, and no `d1-server-test` process was
running.

## 2026-05-12 00:26 PDT - BAP Payload Fingerprints In Runtime Logs

Added another log-only BAP discoverability patch for comparing clean runtime
attempts:

- Generated `0x0a`/`0x0b` response queue/send logs now include deterministic
  plaintext payload fingerprints: `payload_sha256_8`, `payload_head`, and
  `payload_tail`.
- Bootstrap push plan logs now include a `payloads` field with each push id,
  optional app id, length, digest prefix, and bounded head/tail hex.
- Individual push-send logs include the same plaintext payload fingerprint
  fields alongside the existing encrypted frame hex.

This does not change frame bytes, response payloads, push ordering, or timing.
It should make the next route-state trial easier to compare against marker
snapshots, especially when two candidate modes have the same message ids and
lengths.

Validation:

```text
go test ./internal/bap ./cmd/d1-server
go test ./cmd/d1-server ./internal/bap ./internal/signon ./internal/http
git diff --check -- cmd/d1-server/main.go internal/bap/server.go internal/bap/server_test.go tools/read_bap0b_markers.py notes/progress-log.md
python3 tools/rpcs3ctl.py status
```

The Go tests and diff whitespace check passed. RPCS3 reported not running. No
emulator runtime was attempted in this pass.

## 2026-05-12 00:30 PDT - Marker Reader Route Summary

Added `tools/read_bap0b_markers.py --route-summary` for the current route/id0b
boundary. Text output can now append a derived summary that calls out:

- whether the route-state gate and route-source path were hit
- `route_dispatch_init_count_id0a` / `route_dispatch_init_count_id0b`
- `route_id0b_scheduler_count` and `route_id0b_scheduler_threshold`
- `route_id0b_materialize_count` and `route_id0b_handler_count`
- a concise blocker conclusion, such as:

```text
conclusion: blocked: id0b scheduler threshold remains default 0xffffffff
```

This is a reader-only diagnostic. It does not change patch generation or server
behavior.

Validation:

```text
python3 -m py_compile tools/read_bap0b_markers.py
python3 tools/read_bap0b_markers.py --help
python3 -c 'import tools.read_bap0b_markers as m; m.print_route_summary({"values":{"route_gate_state_ptr":0x700000a0,"route_gate_global_ptr":0x404b5360,"route_activate_value":1,"route_id0b_scheduler_count":0xa2,"route_id0b_scheduler_threshold":0xffffffff,"route_id0b_materialize_count":0,"route_id0b_handler_count":0,"route_dispatch_init_count_id0a":0,"route_dispatch_init_count_id0b":0}})'
```

The compile/help checks passed, and the synthetic summary reported the expected
default-threshold id0b blocker.

## 2026-05-12 00:39 PDT - Paired Generated 0x0a/0x0b Response Probe

Added a bounded server-side diagnostic mode:

```text
-bap-0a-response 0a-then-id0b-statusc8-token1f7-msg0-handle1-term
```

The new mode sends two generated encrypted responses for the same client
`0x0a` context:

```text
1. BAP id 0x0a, payload from token1f7-msg0-id1-handle1-term
2. BAP id 0x0b, payload from id0b-statusc8-token1f7-msg0-handle1-term
```

Rationale: the route-enabled source builder is registry id `0x0a`
(`0x00302f14`), while the id0b handler path is the adjacent registry id `0x0b`.
Prior runs only sent one generated response id at a time. This paired mode lets
the next marker runtime test whether a schema-valid generated id `0x0a`
response can select/materialize the route-source path before the current id0b
completion response, without changing the baseline behavior.

Implementation details:

- `buildZeroAResponses` now supports multi-response diagnostic modes.
- Single-response modes still use the existing payload builders and message id
  selection.
- Pending first-keepalive responses now queue a response slice instead of a
  single payload.
- Queue/send logs use the new response fingerprint summary so paired attempts
  are auditable from the server log.

Validation:

```text
go test ./internal/bap ./cmd/d1-server
go test ./cmd/d1-server ./internal/bap ./internal/signon ./internal/http
git diff --check -- cmd/d1-server/main.go internal/bap/server.go internal/bap/server_test.go tools/read_bap0b_markers.py notes/progress-log.md
python3 tools/rpcs3ctl.py status
```

The Go tests and diff whitespace check passed. RPCS3 reported not running. No
emulator runtime was attempted in this pass.

## 2026-05-12 00:44 PDT - Paired 0x0a/0x0b Runtime Still Misses Route Source

Runtime-tested the paired generated-response diagnostic against the no-sudo
route-source marker EBOOT:

```text
EBOOT.d1routesource8443.elf
-signon-feature-flags 0
-https-accept-cleartext
-bap-push-mode direct-bootstrap-valid-12d4-14-zero-12d16
-bap-push-trigger first-keepalive
-bap-push-cadence burst
-bap-0a-response 0a-then-id0b-statusc8-token1f7-msg0-handle1-term
-bap-0a-trigger first-keepalive
```

Observed BAP session summary:

```text
client_messages="0x19(session-login-request) -> 0x79(encrypted-handshake-request) -> 0x12e(nat-report) -> 0xa(generated-completion-request) -> 0xfa(keepalive-request)"
server_messages="0x1a(session-login-response) -> 0x7a(encrypted-handshake-status) -> 0x12f(nat-report-status) -> 0xfb(keepalive-status) -> 0x1b(profile-buffer) -> 0x9(selected-account) -> 0x7b(record-list) -> 0x12d(activity-state) -> 0x14(account-activity-bind) -> 0x12d(activity-state) -> 0xa(generated-completion-request) -> 0xb(generated-completion-response)"
pushes_sent="#1:bap=0x1b(profile-buffer)/len=256 #2:bap=0x9(selected-account)/len=13 #3:bap=0x7b(record-list)/len=25 #4:bap=0x12d(activity-state)/len=116 #5:bap=0x14(account-activity-bind)/len=9 #6:bap=0x12d(activity-state)/len=128"
push_index=6 push_count=6 pending_0a_response=false
```

The queued/generated response fingerprints were:

```text
0x0a token1f7-msg0-id1-handle1-term len=47 sha256_8=a63f019fccc0497d
0x0b id0b-statusc8-token1f7-msg0-handle1-term len=21 sha256_8=a1c9381f88043d38
```

Marker result with `--route-summary`:

```text
last_tag                         = 0x0d92 (BAP route-state gate inputs)
route_source_path                = unhit
route_dispatch_init_count_id0a   = 0
route_dispatch_init_count_id0b   = 0
route_id0b_scheduler_arg         = 0x9f
route_id0b_scheduler_threshold   = 0xffffffff
route_id0b_scheduler_count       = 0xa1
route_id0b_materialize_count     = 0
route_id0b_handler_count         = 0
conclusion                       = blocked: id0b scheduler threshold remains default 0xffffffff
```

Screenshot:

```text
.d1/screenshots/paired-0a-id0b-routesource-final.png
```

Conclusion: sending a generated id `0x0a` response immediately before the
current id `0x0b` completion response did not select/materialize the registry
id `0x0a` route-source builder. The flow remains at the same route-state/id0b
threshold boundary, so this paired response mode is useful negative evidence,
not progress through the bootflow goal.

Validation/cleanup:

```text
go build -o .d1/d1-server-test ./cmd/d1-server
go test ./cmd/d1-server ./internal/bap ./internal/signon ./internal/http
git diff --check -- internal/bap/server.go internal/bap/server_test.go tools/read_bap0b_markers.py notes/progress-log.md
python3 tools/rpcs3ctl.py status
pgrep -fl d1-server-test
```

The build, tests, and diff whitespace check passed. RPCS3 was stopped through
`tools/rpcs3ctl.py stop`; final status reported RPCS3 not running, and no
`d1-server-test` process was running.

## 2026-05-12 00:54 PDT - Push Dispatch Marker Summary

Added `tools/read_bap0b_markers.py --push-summary` to turn the existing BAP
push-dispatch marker slots into a concise dispatch/state/parser/handler
boundary report. The summary also always decodes the push marker labels for
derived output even when the current `last_tag` has advanced to a later push
tag, so it can summarize a completed push-handler path from one final marker
snapshot.

Intended next-run command:

```text
python3 tools/read_bap0b_markers.py --all --filter push --push-summary
```

For app-wrapper probes, the key conclusion to watch for is:

```text
blocked: id0x11 app-wrapper push has no state object before parser
```

That result would confirm the raw app payload is rejected at the BAP push-state
boundary before it can reach the raw registered-message dispatcher.

Validation:

```text
python3 -m py_compile tools/read_bap0b_markers.py
python3 tools/read_bap0b_markers.py --help
python3 tools/patch_eboot.py --dry-run --local-https-port 8443 --ca-cert .d1/certs/d1-local.crt --patch-demonware-auth --patch-content-manifest-signature --patch-content-manifest-defaults --patch-bap-push-dispatch-markers
```

The patch dry-run passed and showed no marker-cave conflict for the
push-dispatch marker EBOOT combination.

## 2026-05-12 01:12 PDT - Push Dispatch App-Wrapper Probe Stops At 0x09

Built the push-dispatch marker EBOOT:

```text
EBOOT.d1pushdispatch8443.elf
--patch-demonware-auth
--patch-content-manifest-signature
--patch-content-manifest-defaults
--patch-bap-push-dispatch-markers
```

Runtime-tested the full app-wrapper bootstrap mode:

```text
-bap-push-mode direct-bootstrap-valid-app1d1e-14-zero
-bap-push-trigger first-keepalive
-bap-push-cadence burst
-bap-0a-response id0b-statusc8-token1f7-msg0-handle1-term
-bap-0a-trigger first-keepalive
```

The server sent the intended seven-push plan:

```text
0x1b, 0x09, app-wrapper 0x1d, app-wrapper 0x1e, 0x7b, 0x12d, 0x14
```

The push-dispatch marker snapshot did not reach either app-wrapper push:

```text
last_tag                     = 0x0dc2 (BAP push parser returned)
push_dispatch_entry_count    = 2
push_dispatch_id             = 0x09
push_state_lookup_state_ptr  = 0x0190ae14
push_parser_return_id        = 0x09
push_parser_return_value     = 0
push_parser_stack70_word     = 0x0001e001
push_parser_payload_len      = 0x0d
push_dispatch_id11_count     = 0
```

Added `-bap-push-mode direct-bootstrap-zero-account-app1d1e-14-zero`, which is
the same app-wrapper bootstrap sequence but uses the earlier minimal
zero-account `0x09` payload:

```text
0x09 payload = 01000000000000000000000000
```

That zero-account runtime still stopped at the same marker boundary:

```text
last_tag                     = 0x0dc2 (BAP push parser returned)
push_dispatch_entry_count    = 2
push_dispatch_id             = 0x09
push_state_lookup_state_ptr  = 0x0190ae14
push_parser_return_id        = 0x09
push_parser_return_value     = 0
push_parser_stack70_word     = 0x0001e001
push_parser_payload_len      = 0x0d
push_dispatch_id11_count     = 0
```

The `r1+0x70` word captured by the parser-return marker is not verified as a
consumed length; in these runs it was much larger than the 13-byte payload.
Treat this as a push-dispatch marker/probe boundary: the current marker EBOOT
does not get far enough to answer the app-wrapper state question, and the
parser-return hook should be inspected or isolated with a direct `0x09` marker
trial before using it as payload-shape proof.

Screenshots:

```text
.d1/screenshots/pushdispatch-app1d1e-final.png
.d1/screenshots/pushdispatch-zero-account-app1d1e-final.png
```

Validation/cleanup:

```text
go build -o .d1/d1-server-test ./cmd/d1-server
go test ./internal/bap
python3 -m py_compile tools/read_bap0b_markers.py
python3 tools/rpcs3ctl.py status
pgrep -fl d1-server-test
```

The build, BAP tests, and marker-reader compile check passed. RPCS3 was stopped
through `tools/rpcs3ctl.py stop`; final status reported RPCS3 not running, and
no `d1-server-test` process was running.

## 2026-05-12 01:23 PDT - Isolated Direct 0x09 Push Reaches Handler

Runtime-tested the same push-dispatch marker EBOOT with only the minimal direct
selected-account push:

```text
EBOOT.d1pushdispatch8443.elf
-bap-push-mode direct-9-min
-bap-push-trigger first-keepalive
-bap-push-cadence burst
-bap-0a-response id0b-statusc8-token1f7-msg0-handle1-term
-bap-0a-trigger first-keepalive
```

The server sent exactly one BAP push:

```text
0x09 selected-account len=13 sha256_8=8150a65e854b9bbb
payload = 01000000000000000000000000
```

Marker result:

```text
last_tag                         = 0x0dc3 (BAP push state handler returned)
push_dispatch_entry_count        = 1
push_dispatch_id                 = 0x09
push_state_lookup_state_ptr      = 0x0190ae14
push_state_handler_return_count  = 1
push_state_handler_id            = 0x09
push_state_handler_return_value  = 0
push_state_handler_state_ptr     = 0x0190ae14
push_state_handler_parsed_ptr    = 0x40165500
push_state_handler_stack70_word  = 0x0001e001
```

This confirms the push-dispatch marker EBOOT can carry direct `0x09` through to
the state handler when it is isolated. The earlier app-wrapper bootstrap runs
therefore stopped before the app-wrapper boundary for an ordering/state reason,
not because direct `0x09` is impossible under this marker set. The next focused
probe should test direct `0x1b -> 0x09` and then `0x1b -> 0x09 -> 0x11`
separately, or inspect the `0x09` handler return path around `0x00305484`.

Updated `tools/read_bap0b_markers.py --push-summary` so a reached state handler
is treated as the deeper boundary even if the parser-return counter is not set
in the final snapshot.

Screenshot:

```text
.d1/screenshots/pushdispatch-direct9-final.png
```

Validation/cleanup:

```text
go build -o .d1/d1-server-test ./cmd/d1-server
python3 -m py_compile tools/read_bap0b_markers.py
python3 tools/rpcs3ctl.py status
pgrep -fl d1-server-test
```

RPCS3 was stopped through `tools/rpcs3ctl.py stop`; final status reported RPCS3
not running, and no `d1-server-test` process was running.

## 2026-05-12 01:31 PDT - Profile Then Zero Account Push Ordering Probe

Added `-bap-push-mode direct-profile-zero-account` for a narrow two-push
diagnostic:

```text
0x1b profile-buffer len=256 sha256_8=32b144e646348d1c
0x09 selected-account len=13 sha256_8=8150a65e854b9bbb
0x09 payload = 01000000000000000000000000
```

The mode is covered in `internal/bap/server_test.go` so the intended ordering
and zero-account payload shape remain discoverable.

Runtime-tested the mode under the push-dispatch marker EBOOT in burst cadence:

```text
EBOOT.d1pushdispatch8443.elf
-bap-push-mode direct-profile-zero-account
-bap-push-trigger first-keepalive
-bap-push-cadence burst
-bap-0a-response id0b-statusc8-token1f7-msg0-handle1-term
```

Server sent both pushes, then the generated `0x0b` response:

```text
server_messages="... -> 0xfb(keepalive-status) -> 0x1b(profile-buffer) -> 0x9(selected-account) -> 0xb(generated-completion-response)"
pushes_sent="#1:bap=0x1b(profile-buffer)/len=256 #2:bap=0x9(selected-account)/len=13"
```

Marker result:

```text
last_tag                    = 0x0dc2 (BAP push parser returned)
push_dispatch_entry_count   = 2
push_dispatch_id            = 0x09
push_state_lookup_state_ptr = 0x0190ae14
push_parser_return_count    = 1
push_parser_return_id       = 0x09
push_parser_return_value    = 0
push_parser_stack70_word    = 0x0001e001
push_parser_payload_len     = 0x0d
```

Then runtime-tested the same mode paced one push per keepalive with `0x0a`
responses disabled:

```text
-bap-push-mode direct-profile-zero-account
-bap-push-cadence per-trigger
-bap-0a-response off
```

That run sent only the first `0x1b` push. The client closed before a second BAP
keepalive, so `0x09` was never sent:

```text
server_messages="... -> 0xfb(keepalive-status) -> 0x1b(profile-buffer)"
pushes_sent="#1:bap=0x1b(profile-buffer)/len=256"
push_index=1 push_count=2
```

Marker result after the paced run:

```text
last_tag                    = 0x0dc1 (BAP push state lookup returned)
push_dispatch_entry_count   = 1
push_dispatch_id            = 0x1b
push_state_lookup_id        = 0x1b
push_state_lookup_state_ptr = 0x0190ae18
push_parser_return_count    = 0
push_state_handler_count    = 0
```

Interpretation: isolated direct `0x09` reaches the state handler, but
`0x1b -> 0x09` in one burst fails at the `0x09` parser marker, and pacing the
two pushes does not keep BAP alive long enough to send `0x09`. The next useful
probe is not another app-wrapper guess; it is either the `0x1b` parser/handler
boundary under the push-dispatch marker EBOOT or the `0x09` handler return path
around `0x00305484`.

Screenshots:

```text
.d1/screenshots/pushdispatch-profile-zero-account-final.png
.d1/screenshots/pushdispatch-profile-zero-account-pertrigger-final.png
```

Validation/cleanup:

```text
go build -o .d1/d1-server-test ./cmd/d1-server
go test ./internal/bap
python3 tools/rpcs3ctl.py status
pgrep -fl d1-server-test
```

RPCS3 was stopped through `tools/rpcs3ctl.py stop`; final status reported RPCS3
not running, and no `d1-server-test` process was running.

## 2026-05-12 01:49 PDT - Isolated Profile Push Stops Before Parser

Runtime-tested `-bap-push-mode direct-1b-profile` under the push-dispatch
marker EBOOT to isolate the first push in the previous
`0x1b -> 0x09` ordering probe.

Two setup attempts were intentionally discarded:

- `--headless` is invalid for this local RPCS3 config because the current music
  handler is Qt, so the title exited before networking.
- With default SignOn feature flags, the client reached the `JOIN AND CONQUER!`
  opt-in UI and never opened BAP.

The valid run used the known BAP-reaching SignOn shape:

```text
EBOOT.d1pushdispatch8443.elf
-signon-feature-flags 0
-https-accept-cleartext
-bap-push-mode direct-1b-profile
-bap-push-trigger first-keepalive
-bap-push-cadence burst
-bap-0a-response off
```

Server path:

```text
SignOn -> cleartext Demonware auth -> lobby auth -> /m ->
BAP 0x19/0x1a -> encrypted 0x79/0x7a -> 0x12e/0x12f ->
client BAP 0x0a -> 0xfa/0xfb -> direct 0x1b profile push -> close
```

Observed BAP summary:

```text
client_messages="0x19(session-login-request) -> 0x79(encrypted-handshake-request) -> 0x12e(nat-report) -> 0xa(generated-completion-request) -> 0xfa(keepalive-request)"
server_messages="0x1a(session-login-response) -> 0x7a(encrypted-handshake-status) -> 0x12f(nat-report-status) -> 0xfb(keepalive-status) -> 0x1b(profile-buffer)"
pushes_sent="#1:bap=0x1b(profile-buffer)/len=256"
```

Marker result:

```text
last_tag                         = 0x0dc1 (BAP push state lookup returned)
push_dispatch_entry_count        = 1
push_dispatch_id                 = 0x1b
push_state_lookup_id             = 0x1b
push_state_lookup_state_ptr      = 0x0190ae18
push_state_lookup_payload_len    = 0x00000100
push_parser_return_count         = 0
push_state_handler_count         = 0
```

Screenshot showed visible `chicken` after the single profile push:

```text
.d1/screenshots/pushdispatch-direct1b-flags0-20260512-014731.png
```

Interpretation: isolated direct `0x1b` reaches the push dispatch/state lookup
but does not return through the current parser marker. That makes the previous
paced `0x1b -> 0x09` result less ambiguous: the first profile push is itself a
boundary under this push-dispatch marker set. The next useful probe is a
narrower `0x1b` parser-entry/early-return marker or a corrected profile-buffer
payload, not another app-wrapper ordering guess.

## 2026-05-12 02:18 PDT - Push Readiness Marker Attempt Discarded

Tried to narrow the isolated `0x1b` stop by instrumenting the two state-object
readiness calls between the push state lookup and parser call. Both variants
were rejected as instrumentation failures, not protocol evidence:

```text
wrapped bdnzctrl hooks: 0x0051BE64 and 0x0051BEE0
pre-call mtctr hooks:   0x0051BE60 and 0x0051BEDC
```

Both forms let the server send the direct `0x1b` profile push, then RPCS3
exited with a null-PC/verification failure before a reliable marker snapshot.
The marker reader briefly showed transient `0x0dc4/0x0dc5` labels during this
attempt, but those labels were removed because the backing EBOOT patch was
invasive.

Restored the stable push-dispatch marker set and rebuilt:

```text
EBOOT.d1pushdispatch8443.elf
0x0dc0 push handler entry
0x0dc1 push state lookup returned
0x0dc2 push parser returned
0x0dc3 push state handler returned
```

Next probe should stay on this stable EBOOT and change only server ordering:
answer the pending generated `0x0a` with `0x0b` before sending the first direct
`0x1b` profile push, to test whether the state object is readiness-gated by the
generated route-state response.

## 2026-05-12 02:23 PDT - Generated 0x0b Before Profile Push Does Not Unblock 0x1b

Runtime-tested the stable push-dispatch marker EBOOT with generated `0x0b`
sent before the first keepalive status and before the direct `0x1b` profile
push:

```text
-signon-feature-flags 0
-https-accept-cleartext
-bap-0a-response id0b-statusc8-token1f7-msg0-handle1-term
-bap-0a-first-keepalive-order before-status
-bap-push-mode direct-1b-profile
-bap-push-trigger first-keepalive
```

Server ordering was as intended:

```text
client_messages="... -> 0xa(generated-completion-request) -> 0xfa(keepalive-request)"
server_messages="... -> 0xb(generated-completion-response) -> 0xfb(keepalive-status) -> 0x1b(profile-buffer)"
pushes_sent="#1:bap=0x1b(profile-buffer)/len=256"
```

Marker result remained unchanged:

```text
last_tag                         = 0x0dc1 (BAP push state lookup returned)
push_dispatch_id                 = 0x1b
push_state_lookup_state_ptr      = 0x0190ae18
push_state_lookup_payload_len    = 0x00000100
push_parser_return_count         = 0
push_state_handler_count         = 0
```

Conclusion: the isolated `0x1b` stop is not simply because the pending generated
`0x0a` had gone unanswered before the push. The next cheap timing-only check is
to send the same direct `0x1b` immediately after NAT (`post-nat`) so the push is
not coupled to the first keepalive/generation-completion exchange.

## 2026-05-12 02:27 PDT - Post-NAT Profile Push Timing Also Stops Before Parser

Runtime-tested the same direct `0x1b` profile push immediately after NAT status
instead of on the first keepalive:

```text
-signon-feature-flags 0
-https-accept-cleartext
-bap-push-mode direct-1b-profile
-bap-push-trigger post-nat
-bap-0a-response off
```

Server ordering:

```text
server_messages="... -> 0x12f(nat-report-status) -> 0x1b(profile-buffer) -> 0xfb(keepalive-status)"
pushes_sent="#1:bap=0x1b(profile-buffer)/len=256"
```

Marker result was identical to the first-keepalive and generated-0x0b-before
runs:

```text
last_tag                         = 0x0dc1 (BAP push state lookup returned)
push_dispatch_id                 = 0x1b
push_state_lookup_state_ptr      = 0x0190ae18
push_state_lookup_payload_len    = 0x00000100
push_parser_return_count         = 0
push_state_handler_count         = 0
```

Conclusion: `0x1b` stopping before the parser-return marker is independent of
the tested server-side timing/order. Combined with older non-marker runs that
inferred `0x1b` acceptance from continued keepalives and account-manager memory,
the next useful change is a narrower `0x1b` parser-entry/early-return marker or
a payload-shape correction. Do not spend more runs on first-keepalive vs
post-NAT ordering until that parser boundary is clarified.
