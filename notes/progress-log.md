# Progress Log

This is a running experiment log for the Destiny 1 PS3 private-server bring-up. Keep entries concrete: what changed, what was observed, and what the next blocker appears to be.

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
