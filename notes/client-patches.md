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
| `0x003360a0` | `3860001a` | `3860001b` | optional `--patch-stage25-skip-stage26`: change stage-25's successful handoff target from decimal stage `26` to decimal stage `27` |
| `0x003355bc` | `40820828` | `60000000` | optional `--patch-stage26-profile-gate`: continue past stage-26's early profile/global busy branch |
| `0x00333410` | `489f3f39` | `60000000` | optional `--patch-stage27-mask-wait`: skip stage-27 current-mask recomputation |
| `0x00333420` | `41820010` | `48000010` | optional `--patch-stage27-mask-wait`: force stage 27 through its existing transition path |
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
| `0x00329908` | `38600000` | `48000218` | optional `--patch-stage35-force-state3-setup`: skip stage-35's state-1 slot/account lookup and branch to its existing state-3 setup block at `0x00329b20`; diagnostic only, because it bypasses the likely account/character record dependency |
| `0x003291f8` | `4082001c` | `60000000` | optional `--patch-stage35-force-stage24-handoff`: in the active stage-35 tick, bypass the `FUN_00320438(0) == 0x1a` wait and fall through to the existing stage-24 handoff |
| `0x00329160` | `41820070` | `48000050` | optional `--patch-stage35-force-activity26`: route the active stage-35 not-ready branch to its existing `FUN_00320358(0, 0x1a, 5)` activity setter before the handoff checks |
| `0x00320ba8` | function body | marker tail-call | optional `--patch-transition-probe`: record success-transition LR/stage at `0x01a72b20` and tail-call the original transition helper |
| `0x00320bd0` | function body | marker tail-call | optional `--patch-cleanup-probe`: record cleanup LR/state/error at `0x01a72b00` and tail-call the original transition helper |
| `0x003204a8` + `0x00320ba8` | helper/trampoline | marker trampoline | optional `--patch-transition-helper-probe`: record every transition-helper LR/stage/error at `0x01a72b40`; replaces the transition/cleanup wrapper probes |
| `0x008bcf80` | `80810070` | `38800003` | force the caller's `cellNetCtlGetState` result to `CELL_NET_CTL_STATE_IPObtained` |

Latest runtime check confirmed those patched instructions are visible through PINE memory reads. File-level EBOOT patching is preferred for instructions; live PINE writes are useful for data/config toggles but can miss code that has already executed or been translated.
