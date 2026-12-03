# 2026-12-02 Orbis gameplay input clock audit

The third Hunter Plaguelands recovery reached the Bunker with six earned
stages, 31 kills and 13 deaths. The receipt for the shot ending at
20:32:25.433778 UTC records an ordinary Golden
Gun R2 input. The seven subsequent action batches record only W and K. The
last batch moved the live Hunter to
`(274.250305, 172.499390, 1.545908)` at 20:47:21.564963 UTC. The first native
activity C0E followed at 20:47:24.838561 UTC, frame 7954 of connection 002.
The observed intervals are 899.405 seconds after the shot receipt and 3.274
seconds after the last position sample. Console lines 7773868–7773869 record
prerequisite 1 failing with `error.inactivity_timed_out` before cleanup.
The UI displayed
STILL THERE? after returning to Orbit. The game was controlled solely by the
campaign operator. A bounded health-only assist was active at departure.

The original records remain on the private lab host. The scoped action/trace
correlation `third-idle-correlation-private.json` has SHA-256
`49695a043e481ba70c5c1949326b0b314e6c981db8a505fa36cdedbe11f120a2`.
The original `recovery-third-bunker-golden-shank-shot.jsonl` has SHA-256
`cb5a4a991e6c2c5dc9381f338149e6990e99913fe65641ce46ae5483729089bc`.
Input journal times bracket host operations and the C0E timestamp is from
server receipt. Neither is a direct observation of the guest clock.

## Guest source

The installed 56578 image SHA-256 is
`8f0009a268f5ebd13ae38bac0dd752a95df737574af720e01ac97570d535b660`.
Use the ELF virtual offsets below. The executable LOAD begins at file offset
0x4000. The existing Orbis image reader verifies the image hash and uses the
ELF unwind index for disassembly.

| Virtual offset | Observed behavior |
| --- | --- |
| `0x792f2e` → `0x793a00` | Prerequisite table entry 1 calls the inactivity predicate. |
| `0x793a7c`–`0x793b47` | Stage 36 requires elapsed stage time greater than config +0x7c, then selected-user age greater than the chosen nonzero threshold. The default branch reads config +0x94. Other branches select +0x98, +0x9c or +0xa0. |
| `0x34e5c0`, `0x352579`, `0x352583` | The config view starts 0x3180 bytes into the initialized object. Its ordinary +0x7c and +0x94 defaults are 60,000 ms and 900,000 ms. |
| `0x783960`, `0x7859dc`–`0x7859ea` | Reason table slot 0x12 resolves to `error.inactivity_timed_out`. |
| `0xb1b153`–`0xb1b25e` | The updater normalizes two prefix bytes, 21 button bytes and 21 pressure shorts and compares a 192-byte snapshot. A changed snapshot updates digital time at per-user offset +0x1a0. A stage-36 branch gated by the activity predicate at `0x3dd730` also checks two normalized button bytes. |
| `0xb1b266`–`0xb1b49a` | The updater compares neutral or one of four non-neutral categories per stick with hysteresis. A category change updates analog time at +0x1b0. |
| `0xb1b4b1`–`0xb1b4ed` | Stage 36 chooses the older input timestamp. Other stages choose the newer. The updater retains the maximum of the selected timestamp and the prior combined timestamp at +0x1b8. |
| `0xb1bb00` | The predicate's reader validates the user index and returns current clock minus the user's combined timestamp. |
| `0xae117` | The regular pad update calls the imported `scePadReadState`. The other `scePadRead` call uses one sample in a separate boot input check. |

The trial's `default.ini` maps W/A/S/D and I/J/K/L to stick axes and maps O
to R2. The profile's `global.ini` supplies no override for these controls.
Emulator R2 produces both a button flag and trigger pressure. The accepted
shadPS4 build
`9a5b1f07f2e96e0749fc095ee83ac96106692b9746b6070b0f0130722edb7b79` copies
those values independently for the connected current report. The source
and Hunter timing explain the departure via the unmodified guest's ordinary
dual-input rule. The audit found no evidence of a server kick or a pad-mapping
fault in these particular movement batches.

The pad observer gained raw button and report-timestamp sampling. The
existing byte fingerprints were extended to cover the compiled field layout
and pad-copy instructions. Two offline regressions passed locally and on
epyc2. The observer uses the already accepted emulator. The investigation
made no changes to the client, SDK input path, server, or a running trial.
