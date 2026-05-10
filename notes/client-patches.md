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

## Current Login Diagnostic Patches

The private-server bring-up currently uses additional diagnostic patches to get past local TLS/auth/content checks and into the post-manifest bootflow:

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
  --patch-bap-resource-waits \
  --keep-bap-substate-workflow
```

The BAP-related patches are diagnostic, not final protocol work:

| VA | Original | Patched | Purpose |
| --- | --- | --- | --- |
| `0x0032a918` | `3860000c` | `3860000d` | after starting BAP async slot 3, advance to substate `0x0d` instead of waiting at `0x0c` |
| `0x004b2168` | `38600005` | `38600000` | treat missing optional BAP resource lookup as idle/success-ish state `0` instead of failure `5` |
| `0x004b2174` | `38600004` | `38600000` | treat optional BAP resource scheduling failure as state `0` instead of failure `4` |
| `0x0032ac40` | `40820018` | `60000000` | while stage-18 aux state is `2`, skip the `connection_state != 3` timeout branch |
| `0x0032ab8c` | `41820010` | `4182013c` | optional direct transition to stage 19; current trials usually pass `--keep-bap-substate-workflow` to leave this original so the BAP aux setup runs |
| `0x0032abec` | `4082001c` | `4800001c` | skip the first direct BAP setup cleanup with error `0xa0` and continue into aux/timer setup |
| `0x0032acb4` | `38600018` | `48000014` | skip the second direct BAP timeout cleanup with error `0xa0` and jump to the original success transition |
| `0x0032acc8` | `38600013` | `38600014` | optional `--patch-bap-to-profile-setup`: skip the BAP child/readiness stage and transition to manager decimal stage `20`; the name is historical and should not be read as the real profile-setup function name |
| `0x0032c9c8` | `41820010` | `60000000` | in the BAP global tick, ignore the branch from completed-but-failed BAP sign-in to cleanup and fall through to the original success transition |
| `0x0032cf78` | `41820164` | `48000164` | in the BAP child tick, force the original success path instead of waiting for child aux state `3` |
| `0x0032ca70` | `41820010` | `60000000` | in stage 19, ignore the branch from completed-but-failed investment sign-in to cleanup and fall through to the original success transition |
| `0x00327e38` | `38600018` | `48000014` | optional `--patch-bap-task-error-cleanup`: skip direct stage-18 cleanup from the BAP task-error aggregator and continue scanning task bits |
| `0x0032cdfc` | `4bec78fd` | `48000048` | optional `--patch-bap-child-state5-advance`: force stage-19 substate `5` to advance to substate `6` |
| `0x0032cf24` | `4bec77d5` | `48000010` | optional `--patch-bap-child-state6-advance`: force stage-19 substate `6` to advance to substate `7` |
| `0x00b0d33c` | `7c0802a6 48178a7d` | `38600001 4e800020` | optional `--patch-bap-hmac-verify`: diagnostic only; force the BAP encrypted-session record HMAC/SHA256 verifier to return success so failure `0x25` can be split between signature mismatch and decrypt/plaintext validation |
| `0x007c7778` | `480d3c05` | `38600000` | optional `--patch-bap-preserve-failed-record`: diagnostic only; skip the failed-record zeroing call in `0x007c7660` while still returning failure, so `entry+0x1035` can be inspected after error `0x25` |
| `0x0032bbe0` | `4182000c` | `4800000c` | optional `--patch-stage8-error7-gate`: ignore the stage-8 local predicate that maps to stage-24 error `0x7c` |
| `0x0032e6ec` | `38600001` | `38600002` | optional `--patch-post-bap-ui-waits`: in stage 20, skip local wait substate `1` |
| `0x0032e710` | `38600003` | `38600004` | optional `--patch-post-bap-ui-waits`: in stage 20, skip local wait substate `3` |
| `0x0032e738` | `38600005` | `38600006` | optional `--patch-post-bap-ui-waits`: in stage 20, skip local wait substate `5` |
| `0x0032f788` | `408200d8` | `60000000` | optional `--patch-stage22-readiness`: continue into the stage-22 local state machine while the external gate is busy |
| `0x0032f830` | `40820030` | `60000000` | optional `--patch-stage22-readiness`: treat stage-22 readiness code `6` as satisfied |
| `0x0032f854` | `4082000c` | `60000000` | optional `--patch-stage22-readiness`: fall through to the original stage-23 transition regardless of final status `5/6` |
| `0x00330c3c` | `489f5e05` | `60000000` | optional `--patch-stage24-ui-wait`: skip the stage-24 UI mask update/synchronizer call |
| `0x00330c4c` | `41820010` | `48000010` | optional `--patch-stage24-ui-wait`: force stage 24 through the original `state+0x498` transition path instead of waiting for UI masks to match |
| `0x00330c64` | `7c6307b4` | `2c030004` | optional `--patch-stage24-ui-wait`: compare the forced stage-24 transition target with `4` before calling the transition helper |
| `0x00330c68` | `7c8407b4` | `40810010` | optional `--patch-stage24-ui-wait`: skip the forced transition helper call when `state24+0x498 <= 4` to avoid returning to title |
| `0x00330c4c` + cave `0x012724e0` | `48000010` | branch to param-gated trampoline | optional `--patch-stage24-param39-mask-wait`: keep the forced stage-24 transition for most params, but restore the original `ld 0x480/0x470; cmpd; beq` mask wait when constructor/current param is `0x39`; latest corrected BAP-trigger run still parked here with desired `00001800 6c7de7ef` and current `00001000 047da587` |
| `0x00330c3c`, `0x00330c64`, `0x00330c68` | stage24 forced-wait edits | original call/sign-extends | optional `--patch-stage24-restore-ui-sync`: restore the UI mask updater call and original sign extensions while leaving the current mask-branch patch in place; latest param-39 run showed this changes current-mask bits but does not satisfy the wait |
| `0x00330c4c` / `0x00330c3c..0x00330c68` | forced-wait edits | original bytes | optional `--patch-stage24-restore-ui-mask-wait` / `--patch-stage24-restore-ui-wait`: derived-build diagnostics that undo the broad stage24 UI wait force either partially or fully |
| `0x011eb540` | `003300d8` | `003300f0` | optional `--patch-stage24-param0-clear-wait-flags`: retarget the stage-24 param-0 constructor table entry so it skips the block that sets wait flags `4|2`, while leaving the normal target computation path intact |
| `0x011eb554` | `003300d8` | `003300f0` | optional `--patch-stage24-param5-clear-wait-flags`: same constructor-table retarget for stage-24 parameter `5`; latest runtime proved this turns stage 24 param `5` into target stage `0x19`/param `5` instead of parking |
| `0x003360a0` | `3860001a` | `3860001b` | optional `--patch-stage25-skip-stage26`: change stage-25's successful handoff target from decimal stage `26` to decimal stage `27` |
| `0x003360a0` | `3860001b` | `3860001a` | optional `--patch-stage25-restore-stage26`: undo the stage-25 skip in derived diagnostic builds so stage 26 can run again after profile/selected-data state has been populated |
| `0x003355bc` | `40820828` | `60000000` | optional `--patch-stage26-profile-gate`: continue past stage-26's early profile/global busy branch |
| `0x00333410` | `489f3f39` | `60000000` | optional `--patch-stage27-mask-wait`: skip stage-27 current-mask recomputation |
| `0x00333420` | `41820010` | `48000010` | optional `--patch-stage27-mask-wait`: force stage 27 through its existing transition path |
| `0x00333450` | `40820010` | `48000010` | optional `--patch-stage27-ready-handoff`: force stage 27 past the post-mask `FUN_00318ed8(1,7)` gate that parks local state `2` |
| `0x00334b14` | `41820014` | `4800001c` | optional `--patch-stage28-final-gate`: force stage 28 past its final state-`0x23` gate into decimal stage `29` |
| `0x00332f40` | `41820034` | `48000034` | optional `--patch-stage29-async-wait`: continue past stage-29's local async/UI wait instead of staying in local state `2` |
| `0x00332f40` | `41820034` | `4800023c` | optional `--patch-stage29-force-stage30`: skip directly to stage-29's `FUN_00320ba8(0x1e)` call; mutually exclusive with `--patch-stage29-async-wait` |
| `0x00336600` | `41860010` | `48000010` | optional `--patch-stage30-suppress-error-loop`: keep stage 30 ticking instead of immediately looping back to stage 24 with error `0x36` |
| `0x00336328` | `3ba00001 807f0030 2c030001` | `38600003 907f0030 480002b4` | optional `--patch-stage30-force-stage31-on-account-miss`: when stage 30's initial account-string lookup falls into the shared failure block, set local state `3` and jump to the existing final check so the original stage-31 transition fires |
| `0x00333d14` | `4182001c` | `48000084` | optional `--patch-stage32-force-stage33`: bypass stage-32's first local activity-state gate and jump to the existing decimal stage-33 transition block; latest runtime trial black-screened and made PINE unresponsive, likely because this skips stage-32 finalization |
| `0x00333d14` | `4182001c` | `48000064` | optional `--patch-stage32-force-success-wait`: bypass stage-32's first local activity-state cleanup but keep the original `0x00333d78` updater/wait block before the stage-33 transition |
| `0x00333d14`, `0x00333d94` | `4182001c`, `40820010` | `48000064`, `60000000` | optional `--patch-stage32-force-after-update`: keep the stage-32 updater/finalization helper, then force the existing stage-33 transition after one helper pass |
| `0x003348a8` | `38600000` | `48000288` | optional `--patch-stage33-force-stage29`: branch early in a stage-33-related tick to its existing decimal stage-29 transition block at `0x00334b30`; latest runtime showed this is not the live object at manager stage `0x21`, so prefer `--patch-stage33-async-wait` |
| `0x00328200` | `4082000c` | `60000000` | optional `--patch-stage33-async-wait`: force the live manager stage-33 object's async/progress wait through to its existing decimal stage-34 transition |
| `0x003296b8` | `41810014` | `48000044` | optional `--patch-stage34-timer-handoff`: skip stage 34's countdown/readiness wait and jump to its existing decimal stage-35 transition |
| `0x00317544` | `80857eb8` | `4800002c` | optional `--patch-profile-wrapper-ready`: make `FUN_003174c8` return `profile+0x63b0` even while `profile+0x7eb8` is still `0`; useful only as a diagnostic bypass |
| `0x003170e8`, `0x0080f2f8`, `0x0080f304`, `0x0080f470` | function starts | `38600001 4e800020` | optional `--patch-profile-ready-helpers`: force the profile/wrapper readiness helpers to return true; broad diagnostic substitute for the profile/activity state that server payloads should populate |
| `0x00320380` | `4182001c` | `60000000` | optional `--patch-activity-setter-profile-gate`: let `FUN_00320358(slot,state,param)` call the wrapper activity setter even when `FUN_003170e8(slot)` says the profile is not ready |
| `0x00329908` | `38600000` | `48000218` | optional `--patch-stage35-force-state3-setup`: skip stage-35's state-1 slot/account lookup and branch to its existing state-3 setup block at `0x00329b20`; diagnostic only, because it bypasses the likely account/character record dependency |
| `0x003291f8` | `4082001c` | `60000000` | optional `--patch-stage35-force-stage24-handoff`: in the active stage-35 tick, bypass the `FUN_00320438(0) == 0x1a` wait and fall through to the existing stage-24 handoff |
| `0x00329160` | `41820070` | `48000050` | optional `--patch-stage35-force-activity26`: route the active stage-35 not-ready branch to its existing `FUN_00320358(0, 0x1a, 5)` activity setter before the handoff checks |
| `0x00329160` | `41820070`, `48000050`, or `48000064` | `48000010` | optional `--patch-stage35-force-selected-block`: route the active stage-35 not-ready branch through the selected-wrapper/global-selected block before the `FUN_00320358(0,0x1a,5)` activity setter; proved `global_selected` can be populated, but it also forces the activity-launch loop |
| `0x00329160` | `48000050` | `48000064` | optional `--patch-stage35-force-activity26-state-only`: retarget an already-applied stage-35 activity-26 patch from `FUN_00320358(0,0x1a,5)` to the nearby state-only `FUN_003203a8(0,0x1a)` path |
| `0x00329160` | `48000064`, `48000050`, or `48000010` | `41820070` | optional `--patch-stage35-restore-activity-gate`: restore the original stage-35 activity-ready branch after force-activity trials; latest runtime parks at stage `0x23` instead of looping through stage 24 |
| `0x00329204` | `60640000` | `38800005` | optional `--patch-stage35-force-stage24-param5`: force the stage-35 handoff to stage 24 to carry parameter `5` |
| `0x003254ec` | function prologue | `li r4,1; sth r4,0(r3); blr` | optional `--patch-stage35-current-selection-id1`: force the current-selection helper to return selected id `1`; by itself this did not populate `global_selected` while the state-only stage-35 force was active |
| `0x003055d8` | function prologue | `li r3,1; blr` | optional `--patch-stage35-render-mode-ready`: force `FUN_003055d8()` true so active stage 35 arms the render/list descriptor bit; runtime then enters the character-list render descriptor |
| `0x00329318` + cave `0x01213500` | `3b80ffff` | seed cave | optional `--patch-stage35-render-seed-list`: after `FUN_00317288(1)` returns, seed the returned `profile1+0x10` render object with a synthetic selected slot/list entry and clear stage-35 descriptor busy/completed bits; runtime makes the render helper return `1`, but frontend attach still remains false |
| `0x00305608` | function prologue | `li r3,1; blr` | optional `--patch-stage35-activity-detail-ready`: force the selected/activity detail predicate true; by itself this did not populate `global_selected` while the state-only stage-35 force was active |
| `0x00328e38`, `0x00328e50` | `40820124`, `4082010c` | `60000000`, `60000000` | optional `--patch-stage35-profile-update-gates`: bypass early busy/state exits in the stage-35 profile update helper at `0x00328e10`; latest runtime still parked at stage `0x23` |
| `0x00328e38`, `0x00328e50` | `40820124`, `4082010c` | `60000000`, `480000f8` | optional `--patch-stage35-profile-update-force-final`: force the helper to call `FUN_007f7d7c(profile1, -1, 2, 1)`; latest runtime still parked at stage `0x23`, even after live-seeding slot-1 state/selected wrapper |
| stage-35 active tick + cave `0x00f2d240` | several branches/calls | marker trampoline | optional `--patch-stage35-flow-markers`: write stage-35 gate returns and wrapper pointers at `0x01a72b80`; requires `--patch-profile-wrapper-ready` and is mutually exclusive with the stage-35 force flags |
| `0x00329918`, `0x0032993c`, `0x00329950`, `0x0032995c` + cave `0x00f2d2e4` | stage-35 selected lookup path | marker trampolines | optional `--patch-stage35-selected-lookup-markers`: record selected-data pointer, selected halfword, `FUN_002885b0` output, `record+0x28`, and `FUN_001f3a90` result at `0x01a72be0`; mutually exclusive with `--patch-bap7b-child-markers` because they share the same cave |
| `0x0032989c`, `0x003298f4`, `0x003299a4`, `0x00329b2c` | stage-35 local state load/store | `lwz/stw` -> `lbz/stb` | optional `--patch-stage35-byte-state`: diagnostic for the stage-35 state field at object `+0x30`, which was observed as bytes `01 00 00 00` while the tick compared the loaded value with constants `1/2/3`; latest runtime reached black-screen BAP startup but still did not hit the selected-lookup marker block |
| `0x00305128`, `0x0030513c`, `0x0030515c`, `0x00305190`, `0x00305298` + cave `0x00f2d240` | profile-bind branches/store | marker trampoline | optional `--patch-profile-bind-markers`: preserve `FUN_003050dc` branch/store behavior while recording profile-bind progress at `0x01a72ba0`; mutually exclusive with `--patch-stage35-flow-markers` because they use the same cave |
| `0x0051cbe0` + cave `0x00f2d204` | BAP `0x14` handler/cave | preserved-auth cave plus `0x00813d04(profile0)` | optional `--patch-bap14-profile-update`: after the raw auth/profile-bind proof, call the client profile update helper for the slot-0 profile; sets `profile0+0x7eb8` to `9` but does not populate selected-character data by itself |
| `0x0051cbe0` + cave `0x00f2d204` | BAP `0x14` handler/cave | preserved-auth cave plus two `0x00813d04` calls | optional `--patch-bap14-profile-update-secondary`: call `0x00813d04` for both `profile_global+0x10` and `profile_global+0x23280`; both profiles reach state `9`, but selected data remains invalid unless the live selected tuple exists |
| `0x0051cbe0` + cave `0x00f2d204` | BAP `0x14` handler/cave | preserved-auth cave, selected-tuple seed, profile updates | optional `--patch-bap14-seed-selected-tuple`: diagnostic only; resolves the live profile object from `account_mgr+0x8e0` with `0x001c4994`, seeds `live_profile+0x6910` with selected id/values `1`, then runs profile updates for active and slot-0 profiles |
| `0x0051cbe0` + cave `0x00f2d204` | BAP `0x14` handler/cave | selected-tuple seed plus raw `0x2c` type4 bind | optional `--patch-bap14-seed-selected-tuple-type4-bind`: extends the selected-tuple seed cave by calling `0x0041c554` with `{type=4,key=1,state_arg=2}`; runtime with `direct-bootstrap-valid-14bind-7b4` proved parent type4 reaches key `1`, state `3`, sequence `0` after the follow-up `0x7b` snapshot |
| `0x0051cbe0` + cave `0x00f2d204..0x00f2d354` | BAP `0x14` handler/cave | selected-tuple seed, selected-wrapper seed, raw `0x2c` type4 bind | optional `--patch-bap14-seed-selected-wrapper-type4-bind`: extends the type4-bind diagnostic by directly marking slot-0 and active `profile+0x6ba8` selected-data wrappers valid with selected id `1`; overlaps the stage-35/BAP7B marker cave at `0x00f2d2e4`, so do not combine with those marker flags; latest runtime still black-screen looped |
| `0x0051cbe0` + cave `0x0120ed90..0x0120ef44` | BAP `0x14` handler/cave | all-slot selected-tuple/wrapper seed, raw `0x2c` type4 bind | optional `--patch-bap14-seed-all-selected-wrapper-type4-bind`: seeds slot 0, slot 1, and slot 2 selected tuple/wrapper state after BAP auth; slot 1 is forced to state `6` while slots 0/2 are state `9`; latest runtime reached the final stage-35 profile update call but still did not enter the character-list render descriptor |
| `0x0120ef2c` + cave `0x01270d04` | all-slot BAP `0x14` cave return branch | forced render-entry tail cave | optional `--patch-bap14-seed-all-selected-wrapper-type4-bind-render-entry`: preserves the known-good all-slot selected-wrapper/type4-bind cave, then diverts its return through a diagnostic call to `FUN_00805288(*(0x018ea68c)+0x11958, 1, 0, key, data, 1, 1, 0)` before resuming BAP `0x14`; runtime marker `0x01a72de0=0x7f53` confirms the call runs |
| `0x0120ef2c` + code cave `0x01270d04` + scratch record `0x01a73000` | all-slot BAP `0x14` cave return branch | synthetic character-record writer cave | optional `--patch-bap14-seed-all-selected-wrapper-type4-bind-render-record`: preserves the all-slot seed cave, builds a synthetic selected-record-shaped blob in scratch RAM, seeds minimal profile capacity-wrapper bytes, and calls `FUN_007fd628(*(DAT_018ea68c)+0x11948, record+0x20, record, 0)`; latest runtime made task `0x8a/9` send handle `6` but `FUN_007fd628` returned `0x0c` and the UI stayed on the black spinner; the table-derived key variant collides in the early `FUN_00804a78` duplicate check |
| `0x007fd204`, `0x007fd548`, `0x007fd574`, `0x007fd5b8`, `0x007fd5e4`, `0x007fd618` + cave `0x01271510` | `li r21,6` return setup sites in `FUN_007fd188` | branch to marker slots, then preserve return `6` | optional `--patch-fun-007fd188-markers`: records return-code-6 reason tags `0x7601..0x7606` plus live registers at `0x01a72e20`; latest runtime used this to find the bad `r3=0` context, and no `0x760*` tag appeared after switching the render-record cave to context `+0x11948` |
| `0x00804d80` + cave `0x01271690` | final return-value move in `FUN_00804bcc` | branch to return-state marker, then preserve the returned slot index | optional `--patch-fun-00804bcc-markers`: records tag `0x84bc`, returned slot index, render/list pointer, active count/mask, computed lookup key, and slot-0 key at `0x01a72e80`; latest table-key render-record run did not hit this marker, proving that run's `FUN_007fd628` return `0x0c` came from the earlier `FUN_00804a78` duplicate-key branch instead of the final `FUN_00804bcc` miss |
| `0x007fdc70` + cave `0x0127235c` | final lookup miss in `FUN_007fd628` | record marker and reuse the slot just written | optional `--patch-fun-007fd628-final-lookup-bypass`: diagnostic-only bypass for the unique-key synthetic record path; records tag `0x7f0c` at `0x01a72f20`, then makes the final lookup miss continue through the original success path. Latest runtime moved the after-call marker from return `0x0c` to `0x8b70`, created/stored one character-list UI task object, but still stayed on the black spinner |
| `0x00317e2c`, `0x00317eb4` + caves `0x00f2d260`, `0x00f2d280` | profile update helper branches | marker trampolines | optional `--patch-profile-update-markers`: records `FUN_00317db8`/profile-update helper pointers and state-gate returns at `0x01a72ba0..0x01a72bbc`; mutually exclusive with the BAP `0x14` profile-update cave variants |
| `0x003292f4` sites + cave `0x0120ebf0..0x0120ed90` | stage-35 character-list render descriptor | marker trampolines | optional `--patch-stage35-render-markers`: records whether the render/list descriptor is entered and captures list/render pointers at `0x01a72c20`; with `--patch-stage35-render-mode-ready` and `--patch-stage35-render-seed-list`, marker tag reaches `0x353c` and final result reaches `1` |
| `0x00328e28`, `0x00328e34`, `0x00328e4c`, `0x00328e5c`, `0x00328e68` + cave `0x0120ef44..0x0120efe4` | stage-35 profile update helper | marker trampolines | optional `--patch-stage35-update-markers`: records the early readiness gates, slot-1 profile state, and `FUN_00317288(1/0)` results at `0x01a72c80`; latest runtime showed the normal path is blocked by `FUN_00318480()!=0`, then by slot-1 state until the all-slot BAP seed applies |
| `0x00328e38` | `40820124` | `60000000` | optional `--patch-stage35-profile-update-busy-gate`: bypass only the `FUN_00318480()` busy exit in `0x00328e10`; this is narrower than `--patch-stage35-profile-update-gates` and preserves the real slot-1 state gate |
| `0x00317344`, `0x00317354`, `0x00317364` + cave `0x012133f0` | `FUN_00317288` profile/list object helper | marker trampolines | optional `--patch-profile-list-helper-markers`: records the `FUN_004cb108`, `FUN_007fb700`, and `FUN_001c9290` results at `0x01a72cc0`; latest runtime proved the first two validators return `0` with synthetic profile data |
| `0x00317348` | `41820020` | `60000000` | optional `--patch-profile-list-helper-first-validator-gate`: bypass the first `FUN_00317288` validator branch after `FUN_004cb108(profile)`; diagnostic only |
| `0x00317358` | `41820010` | `60000000` | optional `--patch-profile-list-helper-second-validator-gate`: bypass the second `FUN_00317288` validator branch after `FUN_007fb700(profile)`; with both validator bypasses, `FUN_00317288(0/1)` returns object pointers but the screen still remains black/spinner |
| `0x00328e74`, `0x00328e88`, `0x00328f48` + cave `0x012127f0` | late stage-35 profile update helper | marker trampolines | optional `--patch-stage35-late-update-markers`: records `FUN_003174c8(0)`, slot-1 object pointer before the matching loop, and the final `FUN_007f7d7c(profile1,-1,2,1)` call inputs at `0x01a72ce0`; latest runtime reached tag `0x3593`, confirming the final call fires |
| `0x0032901c`, `0x00329024`, `0x00329030`, `0x00329040`, `0x003290cc`, `0x00329120`, `0x0032915c`, `0x00329168`, `0x003291d8`, `0x00329288`, `0x00329298` + cave `0x00f2d204` | active stage-35 post-update tick | marker trampolines | optional `--patch-stage35-active-post-update-markers`: records active stage-35 gates at `0x01a72d20`; use on EBOOTs where the old BAP `0x14` cave is no longer referenced after all-slot seeding. Latest `EBOOT.d1funmark.elf` runtime reached UI/render registration and recorded `FUN_00819534()=1`, but the visible UI still stayed on the black spinner |
| `0x0032929c` | `41820024` | `60000000` | optional `--patch-stage35-final-ready-gate`: force the existing activity-`0x39`/stage-24 handoff setter path after UI/render registration even when `FUN_00819534()` is false; latest runtime set slot-0 activity to `0x1a` but still did not enter the character-list render descriptor |
| `0x0051c7d4`, `0x0041bac8`, `0x0041bc80`, `0x0041bc8c`, `0x0041bc98` + cave `0x00f2d2e4` | BAP `0x7b` child replay/decode path | marker trampolines | optional `--patch-bap7b-child-markers`: records child replay progress at `0x01a72bc0`; latest runtime showed child header `0x80801732` fails class lookup, while `0x264e4bef` reaches schema decode and writes type4/class2 row0 key `1` |
| `0x00320ba8` | function body | marker tail-call | optional `--patch-transition-probe`: record success-transition LR/stage at `0x01a72b20` and tail-call the original transition helper |
| `0x00320bd0` | function body | marker tail-call | optional `--patch-cleanup-probe`: record cleanup LR/state/error at `0x01a72b00` and tail-call the original transition helper |
| `0x003204a8` + `0x00320ba8` | helper/trampoline | marker trampoline | optional `--patch-transition-helper-probe`: record every transition-helper LR/stage/error at `0x01a72b40`; replaces the transition/cleanup wrapper probes |
| `0x008bcf80` | `80810070` | `38800003` | force the caller's `cellNetCtlGetState` result to `CELL_NET_CTL_STATE_IPObtained` |
| `0x00818d3c`, `0x00818d44`, `0x00818d60`, `0x00818d64` | frontend attach mode-7 path | branch/call-preserving cave | optional `--patch-frontend-mode7-attach-gates`: diagnostic frontend attach bypass for the parked character-list path; sets the mode-7 attach side effects including `DAT_01a04c98=7` and calls `FUN_0082c37c`. Latest runtime confirmed mode `7` and attached bytes are set, so this is no longer the sole blocker |
| `0x0032929c` | final-ready handoff branch | suppress handoff | optional `--patch-stage35-suppress-final-handoff`: keep the client parked in stage 35 after UI/render registration instead of handing back into the activity/stage-24 loop |
| `0x0032929c` | `48000024` | `41820024` | optional `--patch-stage35-restore-final-handoff`: restore an already-suppressed stage-35 final handoff branch in derived diagnostic builds; latest runtime moved the manager from stage `0x23` to `0x19` but reintroduced a continuous task `0x8a/9` loop |
| `0x003291f8` | `4082001c` or forced handoff edit | `4800001c` | optional `--patch-stage35-suppress-activity-handoff`: skip the earlier active-stage35 activity handoff once slot-0 activity is already `0x1a`; useful for isolating the final `0x39` handoff |
| `0x003292b0` | `38600018` | branch to `0x003292c0` | optional `--patch-stage35-final-activity-only`: let the final `FUN_00320358(0,0x1a,0x39)` activity setter run but skip its manager `FUN_003204a8(0x18,0x39,0)` handoff; latest run stopped the task-9 flood but did not show the character list |
| character-list UI global reads | original key source | fixed key | optional `--patch-character-list-ui-key`: force the UI character-list task key to the observed `0x30591709` while reverse-engineering service `0x8a/9` |
| character-list UI task path | no markers | marker writes | optional `--patch-character-list-ui-markers`: records the UI task key, task object, and `DAT_019d75c8/d0` state at `0x01a72d80` |
| `0x00329318` + cave `0x01213500` | `3b80ffff` | data-only seed cave | optional `--patch-stage35-render-seed-list-data-only`: seeds the same synthetic selected slot/list entry as `--patch-stage35-render-seed-list`, but does not rearm descriptor pending/completed/busy masks; latest run avoids the service `0x8a/9` flood and proves holding that task open keeps `DAT_019d75c8=1` and render result `1` while the screen still waits on the spinner |
| `0x01213548..0x0121355c` | `f97f1d40 ... f97f1d68` | `f95f1d40 ... f95f1d68` | optional `--patch-stage35-render-seed-nonzero-qwords`: changes the existing stage-35 data-only seed cave item-data qword stores from zero register `r11` to one register `r10`; latest request changed task `0x8a/9` from `0a0000000000000000` to `0a0100000000000000`, but still remained on the black spinner |
| `0x01213548..0x0121355c` | `f97f1d40 ... f97f1d68` or `f95f1d40 ... f95f1d68` | `60000000 ... 60000000` | optional `--patch-stage35-render-seed-preserve-qwords`: NOPs the six stage-35 data-only seed qword stores so qwords written by `FUN_007fd628`/`FUN_00805288` are not overwritten by the diagnostic seed cave; latest natural-writer trial preserved handle `6` in task `0x8a/9` |

Latest runtime check confirmed those patched instructions are visible through PINE memory reads. File-level EBOOT patching is preferred for instructions; live PINE writes are useful for data/config toggles but can miss code that has already executed or been translated.

Executable cave caution: the decrypted EBOOT's executable LOAD segment ends at
virtual address `0x01706078`. Code caves beyond that point can crash under
RPCS3 with an illegal opcode even if the file contains bytes there. Keep new
executable trampolines in known executable slack such as `0x01270d04`, and use
later RW space such as `0x0178a3b0` only for synthetic data blobs.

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
