# 2026-06-14 v2 destination unlock probes

## May 29 level-2 resource overlay

Run directory:
`.d1/runlogs/v2-dest-unlock-may29-overlay/`

Purpose: test whether the May 29 level-2 character/account resource snapshots
unlock Earth activities when overlaid onto the current `tower-solo-gold` v2
startup path.

Change under test: added a development-only `D1_V2_RESOURCE_MUTATIONS`
operation, `op=body-from-fixture`, that keeps the live packet framing,
sequence, context, token, and key, but replaces a matching child body from a
named resource fixture. The broad overlay replaced early `b5df2907`,
`eb4b8439`, `e274e8af`, and `30d274d2` bodies with May 29 level-2 bodies from
`captures/ps3/traffic/20260529-001245/decrypted/decrypted_bap.jsonl`.

Result:

- RPCS3 reached orbit and opened the Solar System map.
- Earth still opened into the Old Russia detail map.
- Unlike the default v2 Earth-click baseline, the Earth activity markers were
  not visible after the broad overlay.
- Pressing Cross at the prior inactive Divide-node target produced no
  `0x2a`, `0x2b`, `0x10`, or `0x11`.

Screenshots:

- `.d1/runlogs/v2-dest-unlock-may29-overlay/old-russia-map-open.png`
- `.d1/runlogs/v2-dest-unlock-may29-overlay/old-russia-map-after-wait.png`
- `.d1/runlogs/v2-dest-unlock-may29-overlay/hidden-divide-target.png`
- `.d1/runlogs/v2-dest-unlock-may29-overlay/after-hidden-node-cross.png`

Trace:
`.d1/runlogs/v2-dest-unlock-may29-overlay/decrypted_bap.jsonl`

Trace summary after the hidden-node click:

```text
frames=813
C>S 0x2a: 0
S>C 0x2b: 0
C>S 0x10: 0
S>C 0x11: 0
S>C 0x7b: 10
```

Interpretation: the broad May 29 level-2 state overlay is a negative result.
It removes visible Earth markers rather than enabling activity launch. The
destination-unlock work should narrow specific resource fields/rows instead of
wholesale replacing the early selected-character/account snapshots.

## Offline row comparison

Baseline v2 Earth-click trace:
`.d1/runlogs/v2-earth-click-probe-20260614-0310/decrypted_bap.jsonl`

The v2 baseline and the overlay both sent the same later small Director-phase
rows after character selection:

- `e274e8af` len `5`, sha `6a1da134`
- `eb4b8439` len `87`, sha `8e03e37d`
- `eb4b8439` len `20`, sha `9f4a64e8`
- `e274e8af` len `4`, sha `bd23173e`
- `eb4b8439` len `62`, sha `cf212345`

The only changed rows before the Earth map were the broad early snapshots:

- `b5df2907` bootstrap body changed from Tower-solo len `17244`, sha
  `2b45a6ee`, to May 29 len `17230`, sha `18949ec9`.
- `b5df2907` selected-character body changed from len `12`, sha `c055e46c`,
  to May 29 len `36`, sha `5c912c5f`.
- `eb4b8439` selected-character body changed from len `20416`, sha
  `63c23a97`, to May 29 len `20416`, sha `c4a2bcc4`.
- `e274e8af` ack-gate body changed from len `39`, sha `31fcc698`, to May 29
  len `39`, sha `1ac0f012`.
- `30d274d2` ack-gate body changed from len `1954`, sha `46a8b3ba`, to May 29
  len `1954`, sha `8c574a0c`.

This points the marker/admission state at early account/selected-character
resource bodies, but the May 29 body values are not directly usable as an
unlock-all patch.

## `eb4b8439` selected-character body only

Run directory:
`.d1/runlogs/v2-dest-unlock-eb4b-only/`

Purpose: narrow the broad May 29 overlay by replacing only the early
selected-character `0xeb4b8439` child in
`tower-solo-gold-character-select-inventory`.

Mutation:

```sh
D1_V2_RESOURCE_MUTATIONS='fixture=tower-solo-gold-character-select-inventory,token=0xeb4b8439,key=0x200000000ef35ec8,op=body-from-fixture,source_fixture=may29-level2-selected-character-inventory'
```

Result:

- RPCS3 reached orbit, opened the Solar System, and opened Earth/Old Russia.
- The Old Russia activity markers disappeared, matching the broad overlay
  regression.
- Pressing Cross at the prior Divide-node target produced no `0x2a`, `0x2b`,
  `0x10`, or `0x11`.

Screenshot:
`.d1/runlogs/v2-dest-unlock-eb4b-only/old-russia-map.png`

Trace:
`.d1/runlogs/v2-dest-unlock-eb4b-only/decrypted_bap.jsonl`

Trace summary:

```text
frames=233
S>C 0x7b: 10
C>S 0x2a: 0
S>C 0x2b: 0
C>S 0x10: 0
S>C 0x11: 0
```

Interpretation: the marker visibility/admission state is in the early
selected-character `0xeb4b8439`/`0x200000000ef35ec8` body, not in the broad
resource group as a whole. May 29's whole selected-character body still is not
usable as the unlock value for the current Tower-solo startup branch.

## Targeted range-copy mutation support

Added `op=range-from-fixture` to `D1_V2_RESOURCE_MUTATIONS` so follow-up probes
can copy a byte range from a known fixture into the live fixture while keeping
packet framing, context, token, key, and the rest of the body unchanged.

Example:

```sh
D1_V2_RESOURCE_MUTATIONS='fixture=tower-solo-gold-character-select-inventory,token=0xeb4b8439,key=0x200000000ef35ec8,op=range-from-fixture,offset=0x2c,len=0x60,source_fixture=may29-level2-selected-character-inventory'
```

`source_offset` defaults to `offset`; set `source_offset=0x...` when copying
from a different source range. This should support binary-searching the 215
Tower-vs-May29 differing bytes in the 20,416-byte `eb4b8439` body.

Verification:

```sh
go test ./v2/...
```

Passed after adding `body-from-fixture`, `range-from-fixture`, and May 29
level-2 fixture aliases.

## 2026-06-16 account field-5 init probes

Goal: continue destination-unlock research with init-time packet mutation,
without using the debug API to push runtime events.

### Account route/progression schema correction

Descriptor and payload decoding showed the old account route-block assumption
was off by two fields. For `0xb5df2907` account rows decoded as
`0x80801803 -> 0x808018c7`, the nested `0x80801716` route/progression-shaped
field is account field `5`, not field `3`.

In the Tower solo bootstrap body from
`captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl`, context
`1`, child `0xb5df2907/0x4000000007bad13f`:

- `root.0.3` is absent at bit `0x87`.
- `root.0.4` is present at bit `0x88`, with its only child absent at bit
  `0x89`.
- `root.0.5` is absent at bit `0x8a`.
- `root.0.6` begins at bit `0x8b`.

Updated the experimental `b5df-account-route-block` resource mutation to splice
at field `5` and fixed stale field-3 comments in the account-embedded helper.

Verification:

```sh
go test ./v2/...
```

Passed.

### Synthetic field-5 route block is unsafe

Run directory:
`.d1/runlogs/v2-dest-unlock-b5df-field5-route-block-20260616-0001/`

Mutation:

```sh
D1_V2_RESOURCE_MUTATIONS='fixture=tower-solo-gold-bootstrap-resource,token=0xb5df2907,key=0x4000000007bad13f,op=b5df-account-route-block'
```

Result:

- The server applied the field-5 splice:
  `old_len=17244 new_len=18305`, then sent bootstrap `0x7b` context `1`.
- The client stayed in `0x00fa` polling and never reached character select.
- Screen state was first-run setup, not Director:
  `.d1/runlogs/v2-dest-unlock-b5df-field5-route-block-20260616-0001/stalled-after-field5-route-block.png`.

Interpretation: fixing the field index did not make the synthetic Stage20
route/progression payload valid for the bootstrap account row.

### Captured field-5 rows

Scanned tracked decrypted captures for `0xb5df2907/0x4000000007bad13f`
account rows with `root.0.5` present.

Findings:

- Early full bootstrap rows in
  `captures/ps3/traffic/20260527-002932/decrypted-retail-preface/decrypted_bap.jsonl`
  and `captures/ps3/traffic/20260528-235221/decrypted/decrypted_bap.jsonl`
  have field `5` present, but both `0x80801716` children are absent.
- Small later deltas have real field-5 subpayloads:
  - `20260528-235922`, context `21`, frame order `972`, body
    `0680080000000040000000000000000000000000`, decodes
    `root.0.5.0.1.0 = 0x00100000`.
  - `20260528-235922`, context `40`, body
    `0680a80000000040000000000000000000000000`, decodes
    `root.0.5.0.1.0 = 0x01500000`.
  - `20260529-001245`, context `9`, body
    `0680b800000000c4000000000000000000000000`, decodes
    `root.0.5.0.1.0 = 0x01700000` and a field-20 value.

Added a narrower `b5df-account-route-counter` bootstrap mutation that writes
the captured field-5 counter shape:

- field `5` present.
- `0x80801716.0` present.
- `0x8080172c.0` absent.
- `0x8080172c.1.0` set to a configured `uint32`.
- `0x80801716.1` absent.

Also added fixture
`cosmodrome-first-mission-b5df-route-counter-0x00100000` for the captured
May 28 context-21 delta.

Verification:

```sh
go test ./v2/...
```

Passed.

### Captured counter inserted into bootstrap is unsafe

Run directory:
`.d1/runlogs/v2-dest-unlock-b5df-route-counter-01700000-20260616-0001/`

Mutation:

```sh
D1_V2_RESOURCE_MUTATIONS='fixture=tower-solo-gold-bootstrap-resource,token=0xb5df2907,key=0x4000000007bad13f,op=b5df-account-route-counter,value=0x01700000'
```

Result:

- The server applied the splice:
  `old_len=17244 new_len=17249`, then sent bootstrap `0x7b` context `1`.
- The client stayed in `0x00fa` polling and remained in first-run
  screen-bounds/brightness setup.
- Screenshots:
  - `.d1/runlogs/v2-dest-unlock-b5df-route-counter-01700000-20260616-0001/stalled-after-counter.png`
  - `.d1/runlogs/v2-dest-unlock-b5df-route-counter-01700000-20260616-0001/manual-after-brightness-circle-2.png`

Interpretation: even the captured-shape field-5 counter cannot be inserted into
the large Tower bootstrap body by shifting bits. The current schema decoder
only walks through the account fields near bit `0x9f` and leaves a large
opaque tail; insertion before that tail likely corrupts account/settings data.

### Captured counter as after-select init fixture is phase-unsafe

Run directory:
`.d1/runlogs/v2-dest-unlock-b5df-route-counter-initfixture-20260616-0001/`

Server env:

```sh
D1_V2_INIT_RESOURCE_FIXTURES='phase=after-select,name=cosmodrome-first-mission-b5df-route-counter-0x00100000,preserve_sequence=false'
```

Result:

- Normal bootstrap reached selected-character flow, proving the first-run UI
  loop came from bootstrap-body mutation rather than local RPCS3 state.
- The server queued and sent the captured route-counter fixture after select:
  `id=0x007b context=21 payload_len=61`.
- The client then sent `0x00ab`, the main BAP session closed, and the screen
  showed character-server disconnect `porpoise`.
- Screenshot:
  `.d1/runlogs/v2-dest-unlock-b5df-route-counter-initfixture-20260616-0001/after-session-close.png`

Interpretation: the captured `b5df` field-5 counter is real state, but it is
not safe as an unsequenced after-select init fixture. Future work should either
model the account bootstrap's large opaque tail enough to update in place
without bit-shifting, or replay the captured counter in its proper surrounding
phase with adjacent selected-character/account deltas.

## 2026-06-16 Addendum: Director Runtime Tracing And v1.24 Address Correction

Run directories:

- `.d1/runlogs/v2-dest-unlock-director-materializer-20260616-124531/`
- `.d1/runlogs/v2-dest-unlock-director-materializer-v124-20260616-130449/`

Added `tools/dump_director_runtime_table.py` as a read-only PINE diagnostic and
extended `tools/rpcs3_rsp_probe.py` with Director materializer probes.

Important correction: the earlier Director materializer addresses
`0x00307544/0x00307cec/0x00259300` are for the older `EBOOT.elf` address map,
not the booted 1.24 client. Tracing those addresses during a full
Titan-to-Director flow produced zero hits.

Ghidra and raw branch scanning located the 1.24 equivalent:

- owner/profile function: `FUN_0033944c`
- compact Director materializer callsite: `0x00339c00`
- return site: `0x00339c04`
- materializer function: `FUN_0027382c`
- row object resolver: `FUN_001d585c(row_id) = DAT_01a20b78 + (row_id & 0x1fff) * DAT_01a20b7c`
- current live row globals observed before PINE wedged:
  `DAT_01a20b78=0x33ba9300`, `DAT_01a20b7c=0x6bc0`,
  `DAT_01abc79c=0x601548e0`.

This also changes the runtime table model for 1.24:

- the old `selected+0xbb8` / `0x250`-stride table is not the 1.24 structure;
- `FUN_0027382c` writes a compact Director block to its selected-row object:
  `selected+0x770`;
- the block starts with a count, followed by up to twenty `0x28`-byte entries
  copied from the static Director list built in `FUN_0033944c`;
- selected row flags at `+0x128` still gate state, but the known predicates
  around this path test bits `0x0002`, `0x0004`, and `0x0040`.

Two corrected 1.24 traces were run against the same deterministic
`select_titan_destination_map.yml` flow:

- non-stopping D1 tracepoints:
  `.d1/runlogs/v2-dest-unlock-director-materializer-v124-20260616-130449/rsp-director-materializer-v124-trace.log`
- software breakpoints:
  `.d1/runlogs/v2-dest-unlock-director-materializer-v124-20260616-130449/rsp-director-materializer-v124-softbp.log`

Both runs reached the Director successfully, but both recorded zero hits at
`0x0033944c`, `0x00339c00`, `0x00339c04`, and `0x0027382c`. Final screenshots
still showed the baseline map with only Tower/Earth available:

- `.d1/runlogs/v2-dest-unlock-director-materializer-v124-20260616-130449/flow/016-screenshot.png`
- `.d1/runlogs/v2-dest-unlock-director-materializer-v124-20260616-130449/flow-softbp/016-screenshot.png`

Interpretation: the decompiled 1.24 compact materializer is real and useful for
the structure layout, but it is not executing on the current replayed
startup-to-Director path. Future work should trace the handlers that process
the `0x7b` selected/profile resource pushes directly into the row store, using
the 1.24 row-store globals above. Avoid further work on old Stage20 routebits,
old `selected+0xbb8`, or the packet-side `root.0.3.1.125 off=0xbb8` progress
array unless comparing them as negative controls.

## 2026-06-16 Addendum: 0x7b Row Apply And Selected-b5df Narrow Probe

Run directories:

- `.d1/runlogs/v2-dest-unlock-bap7b-v124-20260616-continue/`
- `.d1/runlogs/v2-dest-unlock-bap7b-v124-singlepc-20260616-continue/`
- `.d1/runlogs/v2-dest-unlock-selected-b5df-body-20260616-continue/`

The first two runs attempted to trace the v1.24 `0x7b` decoded-row checkpoint
at `0x0047df74`. A broad non-stopping trace with memory capture reset the RSP
connection and RPCS3 exited with a fatal emulator error. A narrower single-PC
trace armed `0x0047df74`, but left RPCS3 paused under the RSP session and the
input flow failed at the first title gate. Do not repeat that exact RSP shape;
use a filtered software breakpoint after the client is already at character
select, or patch the probe to explicitly resume after arming D1 tracepoints.

Static disassembly of `.d1/ps3-capture/EBOOT.1.24.elf` confirmed the 1.24
resource-apply path:

- parent child applicator: `0x005b40e8`
- nonzero child apply callsite: `0x005b4210 -> 0x0047dcc8`
- decoded row-key check: `0x0047df74`
- new-row notification: `0x0047dfa8 -> 0x0047efb0`
- existing-row update: `0x0047dfe0 -> 0x0048024c`

At `0x0047df74`, the handler has decoded the child payload into the runtime
row pointer in `r28` and verifies `*(u64 *)r28 == child_key` in `r27`. This is
the better live tracing hook for init-time row mutation than the non-hit
Director materializer path.

Traffic diff narrowed one valid selected-character candidate. In the early
selected-character inventory `0x7b` frame:

- Tower-solo `b5df2907` selected child is 12 bytes:
  `1200000000ef35ec80000000`.
- May 29 level-2 extends it to 36 bytes with a captured tail containing
  `...000001cc...4e7b3793c0`.
- May 29 light-8 extends it similarly but with `...000001e0...4e7b3793c0`.

Schema decode with handle `0x80801803 -> 0x808018c7` shows the 12-byte Tower
body contains only selected-character key field `root.0.3`. The 36-byte May 29
bodies additionally set `root.0.8` and `root.0.12`; `root.0.12.0` differs
between level-2 (`0xe600000000`) and light-8 (`0xf000000000`).

Narrow visual probe:

```sh
D1_V2_RESOURCE_MUTATIONS='fixture=tower-solo-gold-character-select-inventory,token=0xb5df2907,key=0x4000000007bad13f,op=body-from-fixture,source_fixture=may29-light8-selected-character-inventory,source_token=0xb5df2907,source_key=0x4000000007bad13f'
```

Result: the server applied only the selected-frame `b5df2907` replacement and
the deterministic `select_titan_destination_map.yml` flow completed normally.
The final Director screenshot still showed the baseline Tower/Earth-only map:

- `.d1/runlogs/v2-dest-unlock-selected-b5df-body-20260616-continue/flow/016-screenshot.png`

Interpretation: the valid selected-frame route/progression tail is not
sufficient to unlock destinations by itself. The current highest-value next
step is to trace `0x0047df74` or nearby row notifications after character
select, with filtering on tokens `b5df2907`, `eb4b8439`, `e274e8af`, and
`30d274d2`, then correlate which runtime rows feed the Director's static row
resolver callers around `0x003351e8..0x0033c904`.

## 2026-06-16 Addendum: May 29 Second-Branch And Synthesized EB4B Presence Probes

Run directories:

- `.d1/runlogs/v2-dest-unlock-may29-second-eb4b-20260616-continue/`
- `.d1/runlogs/v2-dest-unlock-may29-second-packetset-20260616-continue/`
- `.d1/runlogs/v2-dest-unlock-eb4b-top-presence-20260616-continue/`

The May 29 level-2 capture has two character-select branches. The existing
`may29-level2-selected-character-inventory` fixture points at the first branch
(`frame_order=332`), but the LOG's later "open director" action follows a
second selected-character inventory at `frame_order=520`. Added fixture aliases
for that second branch:

- `may29-level2-second-selected-character-inventory` (`frame_order=520`)
- `may29-level2-second-0x02be-first-resource` (`558`)
- `may29-level2-second-ack-gate-type0-resource` (`565`)
- `may29-level2-second-ack-gate-type2-resource` (`567`)
- `may29-level2-second-0x02be-deferred-resource-1` (`573`)
- `may29-level2-second-0x02be-deferred-resource-2` (`574`)
- `may29-level2-second-0x0068-director-resource` (`582`)

Probe 1 replaced only the Tower selected-character `eb4b8439` body with the
May 29 second-branch body (`sha=d6d41948`). The deterministic
`select_titan_destination_map.yml` flow completed, and the Director runtime
profile remained unchanged:

```text
present_mask=0x00000001
destination_mask=0x00000001
slot0 status=0x0000000a
```

Probe 2 transplanted the May 29 second-branch pre-Director packet set into the
Tower startup path: selected `eb4b8439`, first `0x00cd` summary
(`frame_order=549`), first `0x02be` resource, ack-gate type0/type2 rows, and
deferred `0x02be` rows. The flow again completed, but the Director masks still
remained `0x1/0x1`. The run also showed that this script reaches the map before
the normal v2 `0x0068` resource branch emits, because the early `0x20`/`0x12`
pair can arrive before `ackGateResourcesSent` becomes true.

Probe 3 stopped relying on available captures and set the selected `eb4b8439`
top-level optional-field presence bits `0x1ce..0x1d7` with:

```sh
D1_V2_RESOURCE_MUTATIONS='fixture=tower-solo-gold-character-select-inventory,token=0xeb4b8439,key=0x200000000ef35ec8,op=bit-set,offset=0x1ce,len=10'
```

This synthesized body was accepted by the client; the flow completed, emitted
the normal `0x0068` resource and post-Director resources, and still produced the
baseline Director masks:

```text
present_mask=0x00000001
destination_mask=0x00000001
slot0 status=0x0000000a
```

Interpretation: capture substitution across the available May 29/Cosmodrome
selected and pre-Director rows is not enough to unlock destinations, and simply
setting the shallow `eb4b8439` optional field presence bits does not feed the
Director present-bitset. The stronger next step remains row-apply/runtime RE:
trace the decoded `0x7b` row objects around `0x0047df74` or row notifications,
then correlate decoded `b5df2907`/`eb4b8439`/`e274e8af`/`30d274d2` runtime row
fields with the Director profile's `activity_list+0x2c` writer.

## 2026-06-16 Addendum: 0x0068 And Selected-b5df Field-5 Probes

Run directories:

- `.d1/runlogs/v2-dest-unlock-may29-second-0068-replace-20260616-cont/`
- `.d1/runlogs/v2-dest-unlock-cosmo-0068-replace-20260616-cont/`
- `.d1/runlogs/v2-dest-unlock-rowapply-trace-20260616-cont/`
- `.d1/runlogs/v2-dest-unlock-selected-b5df-route-counter-01700000-20260616-cont/`
- `.d1/runlogs/v2-dest-unlock-selected-b5df-route-block-20260616-cont/`

Two follow-up probes tested `0x0068` as a late Director delta instead of a
larger selected/pre-Director substitution:

- May 29 second-branch `0x0068` replaced the Tower `0x0068` body at context 8.
  The sent `eb4b8439` child was 20 bytes, `sha=df958cce`.
- Cosmodrome first-mission `0x0068` replaced the Tower `0x0068` body at
  context 8. The sent `eb4b8439` child was 40 bytes, `sha=897e151a`.

Both deterministic `select_titan_destination_map.yml` flows completed and still
showed the baseline Solar System map. Runtime dump for both:

```text
present_mask=0x00000001
destination_mask=0x00000001
slot0 status=0x0000000a
```

The row-apply trace attempt used the run-local
`.d1/runlogs/v2-dest-unlock-rowapply-trace-20260616-cont/title_to_charselect.yml`
to stop at character select, then armed a single non-stopping D1 tracepoint:

```sh
python3 tools/rpcs3_rsp_probe.py bap7b-child-apply-v124 \
  --only 0x0047DF74 \
  --trace-only \
  --trace-no-default-memory \
  --trace-dump-filter-pc 0x0047df74 \
  --trace-dump-limit 300 \
  --trace-dump-memory-reg 28 \
  --trace-dump-memory-len 0x100 \
  --trace-dump-memory-pc 0x0047df74 \
  --wait-timeout 180 \
  --timeout-ok \
  --resume-target-on-exit
```

The tracepoint armed successfully, but both trace windows recorded
`counts;0047df74=0` because the manual/cursor selection did not occur before
the windows expired. This is an input orchestration failure, not evidence
against the `0x0047df74` hook. Future row-apply tracing should either start the
trace immediately before the known-good YAML click step or use a longer
non-stopping trace window around the full `select_titan_destination_map.yml`
flow.

The next two probes targeted the selected-character `b5df2907` row's field-5
route/progression-shaped block instead of the unsafe large bootstrap `b5df`
row:

```sh
D1_V2_RESOURCE_MUTATIONS='fixture=tower-solo-gold-character-select-inventory,token=0xb5df2907,key=0x4000000007bad13f,op=b5df-selected-route-counter,value=0x01700000'
```

This produced a 17-byte selected `b5df` body:

```text
1200000000ef35ec8680b8000000000000
```

The flow reached the Director, but the runtime masks stayed `0x1/0x1`.

```sh
D1_V2_RESOURCE_MUTATIONS='fixture=tower-solo-gold-character-select-inventory,token=0xb5df2907,key=0x4000000007bad13f,op=b5df-selected-route-block'
```

This produced a 1073-byte selected `b5df` body (`sha=ed259879`) and also
reached the Director cleanly. It still showed only Tower/Earth and the same
runtime masks:

```text
present_mask=0x00000001
destination_mask=0x00000001
slot0 status=0x0000000a
```

Interpretation: late `0x0068` body substitution and selected `b5df` field-5
counter/block insertion are not the Solar System destination unlock source.
They are now negative controls. The next useful work is still to capture the
decoded row-apply objects during the known-good full YAML flow or statically
follow the writer of the Director profile bitsets used by `FUN_0034a84c`.

## 2026-06-16 Addendum: Moon-Unlocked Selected Inventory

New comparator capture:

- `captures/ps3/traffic/20260616-172247/LOG`
  - `17:24:03 titan select (now rank 6, light/power level 23, last area travelled to was the moon so its now where the ship is)`
  - `n.b. moon is now unlocked in destinations for the dark beyond quest`
  - `17:24:37 launch to mission "the dark beyond" on moon`

Related transition capture:

- `captures/ps3/traffic/20260616-161919/LOG`
  - `17:09:03 moon now unlocked in director at least for "the dark beyond" story mission`

The 20260616-161919 unlock transition around `17:08:53` sends
client `0x20`, `0x12`, `0x0a`, then server `0x21`, `0x13`, `0x7b` p2/p4, and
the `0x0b` completion. The transition p2 row is:

```text
p2 key=0x4000000007bad13f seq=0x38 flags=0x0
child e274e8af key=0x200000000ef35ec8 len=8 body=5fffd33f3277f400
```

The transition p4 row is:

```text
p4 key=0x4000000007bad13f seq=0x13e flags=0x0
child b5df2907 key=0x4000000007bad13f len=8 body=0000004e7b3793c0
child eb4b8439 key=0x200000000ef35ec8 len=45 body=02fffeffff0000000100000000000000000000000026000062870000150b000000006a31e59500267e64efe800
```

v2 gained a `before-director` init-resource phase so transition resources can
be queued just before the normal `0x0068` Director resource. The first
`before-director` probe exposed a sequencing bug: dynamic sequence assignment
for `preserve_sequence=false` was seeding from `parent.Flags`, so the captured
p2 row was rewritten to sequence `0x1`. After fixing that to seed from
`parent.Sequence`, the injected p2 used sequence `0x38`.

Both transition-resource probes were still negative and phase-unsafe:

- `.d1/runlogs/v2-dest-unlock-moon-before0068-probe-20260616/`
  - sent p2 sequence `0x1`
  - disconnected with `porpoise` after selecting Titan
- `.d1/runlogs/v2-dest-unlock-moon-before0068-seqfix-probe-20260616/`
  - sent p2 sequence `0x38`
  - still disconnected with `porpoise` after selecting Titan

Conclusion: the transition p2/p4 rows are real captured state transitions, but
injecting them at login/Director time is not the init-time unlock source.

The useful positive came from replacing the full selected-character inventory
list with the Moon-unlocked login fixture:

```sh
D1_V2_RESOURCE_MUTATIONS='fixture=tower-solo-gold-character-select-inventory,op=list-from-fixture,source_fixture=moon-unlocked-selected-character-inventory'
```

Run:

- `.d1/runlogs/v2-dest-unlock-moon-selected-full-probe-20260616/`
- positive screenshot:
  `.d1/runlogs/v2-dest-unlock-moon-selected-full-probe-20260616/director-after-click.png`
- runtime dump:
  `.d1/runlogs/v2-dest-unlock-moon-selected-full-probe-20260616/director-runtime-after-click.json`

The client accepted the full selected-inventory replacement, reached orbit, and
opened the Director with a visible Moon node. The runtime dump still reported:

```text
present_mask_0x2c=0x00000001
destination_mask_0x1c54=0x00000001
```

So these currently named mask fields are not sufficient to determine visual
destination presence once the Director UI has populated.

Child-level selected-inventory diff:

```text
tower-solo-gold-character-select-inventory:
  frame_order=152 parent type=4 key=0x4000000007bad13f seq=0x37 flags=0x0 children=22

moon-unlocked-selected-character-inventory:
  frame_order=153 parent type=4 key=0x4000000007bad13f seq=0x1af flags=0x0 children=47

changed shared children:
  b5df2907/0x4000000007bad13f: len 12 -> 16
  eb4b8439/0x200000000ef35ec8: len 20416 -> 20416, body changed
  0eb6ac38/0x60000019d42416a9: raw kind remains 0x82c6, body changed

item-row count differences:
  25 Moon-only 0eb6ac38 item rows
  3 Tower-only 0eb6ac38 item rows removed
```

Moon-only runtime item raw kinds observed in the positive fixture:

```text
8145 954f 80cf 80d0 80e2 954b 954b 80e5 80e5 8149 80e8 8164
87ee 87ee 87f1 87ea 87e7 87e2 87f0 8dbe 8dc9 98ba 9775 98c1
97c2 972c 98f3 9887
```

Two follow-up isolation probes were accepted but negative.

1. Moon item rows only, with Tower `b5df2907` and Tower `eb4b8439` restored:

```sh
D1_V2_RESOURCE_MUTATIONS='fixture=tower-solo-gold-character-select-inventory,op=list-from-fixture,source_fixture=moon-unlocked-selected-character-inventory;fixture=tower-solo-gold-character-select-inventory,token=0xb5df2907,key=0x4000000007bad13f,op=body-from-fixture,source_fixture=tower-solo-gold-character-select-inventory,source_token=0xb5df2907,source_key=0x4000000007bad13f;fixture=tower-solo-gold-character-select-inventory,token=0xeb4b8439,key=0x200000000ef35ec8,op=body-from-fixture,source_fixture=tower-solo-gold-character-select-inventory,source_token=0xeb4b8439,source_key=0x200000000ef35ec8'
```

Run:

- `.d1/runlogs/v2-dest-unlock-moon-items-only-probe-20260616/`
- screenshot:
  `.d1/runlogs/v2-dest-unlock-moon-items-only-probe-20260616/flow/016-screenshot.png`

Result: Director showed Earth/Tower only, no Moon.

2. Moon `b5df2907` plus Moon `eb4b8439`, with Tower item rows retained:

```sh
D1_V2_RESOURCE_MUTATIONS='fixture=tower-solo-gold-character-select-inventory,token=0xb5df2907,key=0x4000000007bad13f,op=body-from-fixture,source_fixture=moon-unlocked-selected-character-inventory,source_token=0xb5df2907,source_key=0x4000000007bad13f;fixture=tower-solo-gold-character-select-inventory,token=0xeb4b8439,key=0x200000000ef35ec8,op=body-from-fixture,source_fixture=moon-unlocked-selected-character-inventory,source_token=0xeb4b8439,source_key=0x200000000ef35ec8'
```

Run:

- `.d1/runlogs/v2-dest-unlock-moon-summary-bodies-probe-20260616/`
- screenshot:
  `.d1/runlogs/v2-dest-unlock-moon-summary-bodies-probe-20260616/director-after-manual-click.png`

Result: Director showed Earth/Tower only, no Moon.

Current interpretation: the Moon Director node is controlled by a coherent
selected-character inventory/state snapshot sent in the init-time `0x7b`
selected-inventory resource list. Neither the Moon item-row set alone nor the
Moon `b5df2907`/`eb4b8439` summary-body pair alone is sufficient. The positive
requires both groups together. This explains why earlier `b5df`-only and
`eb4b`-only probes were negative, and why `eb4b` can change the orbit/last
location backdrop without unlocking the Director map.

## 2026-06-17 Addendum: Synthetic Destination Row Sweep

The reference image for `tools/input_examples/select_titan_destination_map.yml`
was updated so the deterministic flow can open destinations even when the ship
is idling over the Moon backdrop. The flow reached the Director again for all
chunked probes below.

Targeted raw-kind candidates came from destination package tags in
`.d1/runlogs/destination-unlock/named-tags-20260617.txt`:

```text
Cosmo/Earth 80cd
Venus 8100
Mars 80d2
Reef 811b
Moon 80d6
Dreadnaught/Hiveship 8128
Mercury variants 814d 8155
```

The runtime item-row mutation used the positive Moon selected-inventory list as
the base:

```sh
D1_V2_RESOURCE_MUTATIONS='fixture=tower-solo-gold-character-select-inventory,op=list-from-fixture,source_fixture=moon-unlocked-selected-character-inventory;...'
```

It then cloned `0x0eb6ac38` rows with `op=eb4b-high-list-fill`, dynamically
assigning new keys and matching `eb4b8439` item references. The common low
destination/support raw-kind set was:

```text
80cd 80d2 80d5 80d6 80d7 80fe 8100 8108 810a 810b 811a 811b 8127 8128 814d 8154 8155
```

Broad probe:

- Run: `.d1/runlogs/v2-dest-unlock-broad-family-sweep-20260617-055328/`
- Mutation summary: low `17`, support87 `26`, support8d `30`, support95 `30`,
  high `522` (`0x9700..0x9910`), spec length `12235`.
- Result: rejected after selected-character inventory; the client reached an
  error screen with `weasel`.
- Screenshot:
  `.d1/runlogs/v2-dest-unlock-broad-family-sweep-20260617-055328/live-after-select-wait.png`

Chunked paired probes:

| Run | Added high raw-kind range | Result |
| --- | --- | --- |
| `.d1/runlogs/v2-dest-unlock-paired-low-98a5-98bf-20260617-055959/` | `0x98a5..0x98bf`, excluding existing `0x98ba` | Flow completed; Director still showed Earth, Moon, and Tower only. |
| `.d1/runlogs/v2-dest-unlock-paired-low-9700-978f-20260617-060507/` | `0x9700..0x978f`, excluding existing `0x972c`/`0x9775` | Flow completed; Director still showed Earth, Moon, and Tower only. |
| `.d1/runlogs/v2-dest-unlock-paired-low-98c0-9910-20260617-060953/` | `0x98c0..0x9910`, excluding existing `0x98c1`/`0x98f3` | Flow completed; Director still showed Earth, Moon, and Tower only. |
| `.d1/runlogs/v2-dest-unlock-paired-low-9790-98a4-20260617-061456/` | `0x9790..0x98a4`, excluding existing `0x9887` | Flow completed; Director still showed Earth, Moon, and Tower only. |

Final screenshot evidence:

- `.d1/runlogs/v2-dest-unlock-paired-low-98a5-98bf-20260617-055959/flow/017-screenshot.png`
- `.d1/runlogs/v2-dest-unlock-paired-low-9700-978f-20260617-060507/flow/017-screenshot.png`
- `.d1/runlogs/v2-dest-unlock-paired-low-98c0-9910-20260617-060953/flow/017-screenshot.png`
- `.d1/runlogs/v2-dest-unlock-paired-low-9790-98a4-20260617-061456/flow/017-screenshot.png`

Interpretation: blind cloning of Moon-shaped runtime item rows plus destination
package raw kinds is not enough to synthesize unlock-all state. The full
`0x9700..0x9910` high-row neighborhood was covered in accepted chunks and
remained visually negative; the broader support-family sweep was rejected by
the client. The next useful step is to stop guessing item raw kinds and trace
the decoded `0x7b` row-apply path at `0x0047df74` after character select, or
statically map the selected-inventory rows that feed Director node materializer
state.

## 2026-06-18 Addendum: Moon Capture Diff, Static Director Gate, Trace Blocker

The user supplied a progressed-character capture with Moon unlocked:

- `captures/ps3/traffic/20260616-172247/LOG`
- `captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl`

That capture is a Titan rank 6/light 23 branch whose last location/orbit
backdrop is the Moon and whose Director visibly unlocks at least The Moon /
The Dark Beyond path. It is a useful positive control for destination visibility
but still not an all-destinations capture.

Offline selected-inventory diff details:

- Tower baseline selected-inventory frame: frame `152`, context `2`, from
  `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl`, with
  22 children and payload len `23905`.
- Moon-unlocked selected-inventory frame: frame `153`, context `2`, from
  `captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl`, with
  47 children and payload len `28184`.
- Correction to the earlier count: the Moon capture adds 28 Moon-only
  `0x0eb6ac38` runtime item rows, not 25.
- Tower-only raw kinds removed: `0x8dbd`, `0x975b`, `0x9773`.
- Shared changed row: runtime key `0x60000019d42416a9`, raw kind remains
  `0x82c6`.
- Shared changed summary children: `b5df2907` selected/account body grows
  12 bytes to 16 bytes; `eb4b8439` selected-character body stays 20416 bytes
  but changes content.

Moon-only `0x0eb6ac38` raw kinds, in positive-capture child order:

```text
0x87ee 0x80e5 0x954b 0x80e2 0x87ee 0x87ea 0x87e2 0x80e5
0x8145 0x98f3 0x8149 0x87f0 0x9887 0x8dbe 0x954f 0x98c1
0x954b 0x972c 0x87f1 0x80d0 0x80e8 0x98ba 0x97c2 0x9775
0x8164 0x80cf 0x87e7 0x8dc9
```

An optimized bit-string scan showed that all 28 Moon-only runtime rows are
coherently referenced in the Moon `eb4b8439` tail. This is the most likely
reason the synthetic row sweep stayed negative: cloning one Moon source body
across unrelated raw-kind families creates rows whose decoded triplet and opaque
tail data no longer match the references in `eb4b8439`. Representative decoded
`root.2` triplets in the Moon-only rows include `(3,3,5)`, `(4,4,5)`,
`(5,5,5)`, `(5,2,0)`, `(6,6,0)`, and `(4,4,0)`; high/support rows often use
`(0,0,0)` or `(0,40,0)`.

Static Ghidra work used the v1.24 project at `.d1/ghidra-v124-headless`
(`destiny_v124`, program `/EBOOT.elf`). Ghidra 12 headless refused the previous
Python dump script without PyGhidra, so `tools/GhidraDumpRange.java` was added
as a Java fallback for dumping instruction ranges in headless mode.

The useful static finding is the v1.24 destination-bitset membership predicate:

```text
FUN_003891c0(r3=bitset_object, r4=destination_id)
  word = *(r3 + 0x2c + ((destination_id >> 5) * 4))
  return word & (1 << (destination_id & 31))
```

Known direct callers are:

```text
0x00387680 0x00387ad4 0x00387e48 0x00388120 0x0038818c 0x003883dc
```

`FUN_00387900` appears to materialize/filter candidate Director entries. It
iterates a static candidate list (`arg4`/`r24`, count at `+0x320`; candidate id
byte at `list + index*8 + 0x306`; row pointer via halfword at `+0x304`) and
gates each id through the bitset object (`arg3`/`r25`) at callsite
`0x00387ad4 -> FUN_003891c0`. Upstream around `0x00377308`, the selected /
Director object is in `r29`; `lbz r4,0x174(r29)` and `lwz r3,0x100(r29)`
resolve a state row/object, `r29+0x20` plus a stack output are passed into
`FUN_00387900`, and the loop at `0x003774a8..0x003774d0` sets output bits for
accepted destination IDs. Current interpretation: `0x2b` supplies static
candidate lists, while selected-inventory/progression state gates visibility.

RPCS3/UI findings from the interrupted trace attempt:

- The Moon-backdrop reference image used by the destination-select input flow
  was fixed locally. `.d1/runlogs/ref-orbit-set-destination-moon.png` is now a
  cropped 1280x752 RPCS3-window reference instead of a full-desktop screenshot
  polluted by Ghidra UI. The previous full screenshot was kept at
  `.d1/runlogs/ref-orbit-set-destination-moon-fullscreen-source.png`.
- Starting v2 with
  `D1_V2_RESOURCE_MUTATIONS='fixture=tower-solo-gold-character-select-inventory,op=list-from-fixture,source_fixture=moon-unlocked-selected-character-inventory'`
  and then running `tools/input_examples/select_titan_only.yml` reached orbit
  cleanly before tracing. Evidence:
  `.d1/runlogs/v2-dest-unlock-bitset-trace-moon-20260618/flow-select/007-screenshot.png`.
- The first live RSP trace attempt at `0x003891c0` recorded zero hits because
  the deterministic flow failed to activate `SET DESTINATION`; the final
  screenshot was still orbit, not the Director.
- Attaching `tools/rpcs3_rsp_probe.py` in the normal way paused RPCS3
  (`tools/rpcs3ctl.py status` reported PINE status `paused`). While paused,
  remote-pad and keyboard/cursor input were not consumed. `resume-only`
  detached; `continue-only` did not keep the game running once the RSP socket
  closed. Holding `continue-only --no-interrupt-on-timeout` kept the GDB
  session alive but still did not make the UI input usable.
- Static inspection of `.d1/rpcs3-src/rpcs3/Emu/GDB.cpp` found the local custom
  RPCS3 envs `RPCS3_D1_GDB_NO_PAUSE_ON_ATTACH=1`, `RPCS3_D1_TRACE`, and
  `RPCS3_D1_TRACE_MEM`. Future trace runs should prearm tracing when RPCS3 is
  launched, for example:

```sh
RPCS3_D1_GDB_NO_PAUSE_ON_ATTACH=1 \
RPCS3_D1_TRACE=003891c0 \
RPCS3_D1_TRACE_MEM=003891c0:r3:0:80 \
python3 tools/rpcs3ctl.py start --wait-pine 20
```

Then run the normal UI flow and dump with
`tools/rpcs3_rsp_probe.py continue-only --trace-dump-only ...` or equivalent.
This avoids the attach-time pause that blocked input.

After restarting RPCS3 with `RPCS3_D1_GDB_NO_PAUSE_ON_ATTACH=1`, the client
reached title/character-select but got stuck at character select. PINE retained
remote pad state (`pad get` showed connected plus Cross), but the UI did not
select. RPCS3 remained `running` and logged repeated SPU fatal errors, so treat
that restarted client as a dirty emulator/client state rather than protocol
evidence. Computer Use could inspect the RPCS3 window but not click it
(`AXError.notImplemented`); System Events click was blocked with `-25208`;
Swift/Quartz click injection executed, but the user interrupted before that
could be verified.

The final manual/user-provided visual check showed Earth, Tower, and Moon
visible/unlocked in the Director, but Venus, Mars, Reef, and Dreadnaught were
still absent/grey. Evidence was local-only screenshots:

- `.d1/runlogs/current-after-user-there.png`
- `.d1/runlogs/current-user-there-check.png`

Current stop state: all-destination unlock is not complete. The positive Moon
selected-inventory snapshot proves the path is init-time state driven, but does
not identify the all-destination bit source. Live RPCS3 was stopped and the v2
server was killed before handoff. Next session should start with a clean RPCS3
launch using the prearmed non-pausing trace env above, manually or
deterministically open the Director, and dump `0x003891c0` hits plus the
`r3+0x2c` bitset words for each candidate destination ID.
