# Selected-Account Activity Message Kinds

The selected-account inner kind used in BAP `0x08/0x09` activity traffic
matches an activity/session message-name table in the 1.24 client. It is a
big-endian `u32` at request payload offset `+9`; the observed small values have
three zero high bytes.

This is distinct from outer BAP packet IDs. For example, selected-account kind
`0x06` is not the outer activity BAP `0x06/0x07` service-select pair, and it is
not Demonware/bdDTLS UDP type `0x06`.

The current C08 codec puts an opaque `UnknownHeader` word at `+17` and the
complete native schema body at `+21`. The declared body length excludes that
word: total length is `21 + BodyLen`, with no trailing envelope word. C09 has a
17-byte header and its body begins at `+17`. See
[the envelope layout](packet-structs/0x08-0x09-selected-account.md) and
`v2/internal/bap/selected_account_envelope.go`. Complete paired14c envelopes
preserve host header2 and guest header1 across ordinary controls and C19/C20;
their hashes and native evidence are in the
[independent review](../progress_logs/2026-10-17-darkness-implementation/ttk-special-story/pair14c-independent-review/review.json).
The old replay logger began request bodies four bytes early and labeled the
last four schema bytes a trailer. Historical comparisons below must be read
with that boundary correction; those tails are not `UnknownHeader`.

## Current 1.24 Table Location

Use `.d1/ps3-capture/EBOOT.1.24.elf` for current 1.24/Taken King RE.

- Message-name pointer table: VA `0x01898168`, file offset `0x01888168`.
- Adjacent OPD/helper pointer table: VA `0x01898238`, file offset `0x01888238`.
- The OPD/helper table entries point to descriptor/comparison helpers, not
  necessarily the semantic network handlers. The name table is the stronger
  evidence for the enum mapping.

Ghidra program names alone do not identify the build. The current 1.24 ELF has
SHA256 `c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`
([patch manifest](../progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json));
an earlier MCP program with the same `EBOOT.elf` name used a stale layout.
For the current ELF, jump to
`0x01898168` and define the area as an array of 32-bit pointers to strings.

For comparison, the stale loaded `EBOOT.elf` has the same table shape at:

- Message-name pointer table: VA `0x0175cfe4`, file offset `0x0174cfe4`.
- Adjacent OPD/helper pointer table: VA `0x0175d0a8`, file offset `0x0174d0a8`.

## Kind Names

The current 1.24 mapping is:

| Kind | Name |
| --- | --- |
| `0x00` | `entity_slots_allocated` |
| `0x01` | `global_activity_state` |
| `0x02` | `world_globals_state` |
| `0x03` | `join_request` |
| `0x04` | `join_result` |
| `0x05` | `sensor_auth_update` |
| `0x06` | `sensor_sense_update` |
| `0x07` | `sensor_message` |
| `0x08` | `request_activity_host` |
| `0x09` | `start_activity_host` |
| `0x0a` | `start_activity_host_response` |
| `0x0b` | `replicate_membership` |
| `0x0c` | `request_peer_reservation` |
| `0x0d` | `release_peer_reservation` |
| `0x0e` | `peer_leave_request` |
| `0x0f` | `activity_client_keepalive_request` |
| `0x10` | `activity_client_keepalive_response` |
| `0x11` | `activity_client_request_state_refresh` |
| `0x12` | `incident` |
| `0x13` | `allocate_entity_indices` |
| `0x14` | `free_entity_indices` |
| `0x15` | `client_authoritative_data_update` |
| `0x16` | `client_identity_update` |
| `0x17` | `claim_authority_over_abandoned_entity_slots` |
| `0x18` | `purge_abandoned_entity_slots` |
| `0x19` | `abandon_entity_slots` |
| `0x1a` | `request_purge_entity_slots` |
| `0x1b` | `reset_entity_slot_authority_mask` |
| `0x1c` | `reset_entity_slot_authority_mask_acknowledgement` |
| `0x1d` | `query_entity_slot_authority_mask` |
| `0x1e` | `query_entity_slot_authority_mask_per_bubble_response` |
| `0x1f` | `query_entity_slot_authority_mask_response` |
| `0x20` | `abdicate_authority` |
| `0x21` | `process_debug_command` |
| `0x22` | `debug_request_migration` |
| `0x23` | `connectivity_failure` |
| `0x24` | `membership_acknowledgement` |
| `0x25` | `send_client_heartbeat` |
| `0x26` | `script_state` |
| `0x27` | `script_event` |
| `0x28` | `request_script_updates` |
| `0x29` | `bug_claw` |
| `0x2a` | `advance_replication_epoch` |
| `0x2b` | `reservations_failed` |
| `0x2c` | `report_lag_switch` |
| `0x2d` | `connection_quality_report` |
| `0x2e` | `speculative_migration` |
| `0x2f` | `high_water` |
| `0x30` | `refresh_inspirations` |

## Tower-Replay Interpretation

The previous "terminal `0x0e`" label should be read as "the client sent
`peer_leave_request`." It is terminal in observed local replay because the
activity selected-account stream closes soon after, but the string table shows
the kind itself is a normal activity/session message, not a generic BAP close
packet.

The successful solo Tower path continuing into `0x24`/`0x06`/`0x12` therefore
means the client remains in normal activity traffic:

- `0x24`: `membership_acknowledgement`
- `0x06`: `sensor_sense_update`
- `0x12`: `incident`

This supports the current model that local replay is driving the client into a
leave/connectivity-failure branch too early. The useful fix direction is to
generate or replay coherent activity membership/world state so the client stays
in the membership/update/incident flow, rather than treating `0x0e` as an
opaque terminal packet that only needs another synthetic status response.

## `incident` Character Identity Triplets

Newer Bungie generated types provide exact FNV1 preimages for character class,
gender, and race names. Bit-level scanning then proves that D1 client-to-server
kind `0x12` bodies repeatedly contain consecutive identity triplets. In
`captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl`, frame
order 15553 has two copies of `titan`, `male`, `exo` at these body bit
positions:

```text
titan  0xd9e0e1e1  bits 1412, 1544
male   0xb976e27e  bits 1444, 1576
exo    0x35931ead  bits 1476, 1608
```

Other bodies in that capture carry `titan`, `male`, `human`, where
`human = 0xe7b516cc`. The repeated fields are bit-packed and move as earlier
variable-width fields change. The two identity records are real; their exact
roles still require the D1 `incident` schema.

Useful D1-family FNV1 values are:

```text
titan   d9e0e1e1    hunter  2809035f    warlock 8767200c
male    b976e27e    female  83651cd5
human   e7b516cc    awoken  a716b3fa    exo     35931ead
```

See `notes/newer-bungie-types-cross-title-re.md` for provenance and confidence
limits.

That related build also exposes an `activity_host_incident` request containing
account and character IDs, a base incident index, up to 25 specialization
incident-definition indices, a 128-bit whitelisted-bucket set, a 64-bit
player-audience set, and an optional ISAT version. Its method hash does not
occur in the D1 EBOOT, so this is a semantic decomposition guide rather than a
D1 layout transplant. It suggests productive names and differential targets
for the variable-width region before the two D1 identity triplets.

## Selected-Account `0x25` Heartbeat Body

String-table naming identifies selected-account kind `0x25` as
`send_client_heartbeat`. The 2026-06-01 solo Tower source capture shows that
the first body word is not a simple "must be one" readiness/success flag:

- In `captures/ps3/traffic/20260601-195044/decrypted/decrypted_bap.jsonl`,
  raw activity connection `conn=2` is the solo Tower branch. All observed
  `0x25` client heartbeats on that branch have body word 0 equal to `0`.
- The derived branch
  `captures/ps3/traffic/20260601-195044/decrypted/decrypted_bap_solo_tower_branch.jsonl`
  preserves the same five heartbeats, also all with word 0 equal to `0`.
- The earlier raw activity connection `conn=1` has early heartbeats with word
  0 equal to `1`, then later returns to `0`. That branch is therefore different
  activity/membership state, not proof that local replay must force word 0 to
  `1`.

The visible first words in the successful solo branch are:

| context | body word 0 | body word 1 | body word 2 | body word 3 |
| --- | --- | --- | --- | --- |
| `5` | `00000000` | `c04017a8` | `00000000` | `1ffffdac` |
| `7` | `00000000` | `c04017a8` | `20000002` | `e0007dac` |
| `12` | `00000000` | `c04017a8` | `20000012` | `60007dac` |
| `98` | `00000000` | `c04017a8` | `2000005d` | `60007dac` |
| `112` | `00000000` | `c04017a8` | `20000074` | `20007dac` |

Local RPCS3 replay can produce live `0x25` heartbeats with word 0 equal to `0`
while the current replay matcher consumes response bursts captured behind a
word-0-`1` heartbeat from the other activity branch. At those rows, body word 2
and sometimes word 3 also differ. Treat this as a branch/phase alignment
problem rather than a single-byte fix.

## Tower Solo Trace Differentials

Use `tools/diff_bap_traces.py` for byte-aware Tower launch/activity
comparison. Unlike the older capture diff, it aligns selected-account packets
by direction/kind, prints changed body byte ranges, and searches changed words
in earlier frames to identify propagated session/account values.

The two important comparison targets are:

- `captures/ps3/traffic/20260601-195044/decrypted/decrypted_bap.jsonl`,
  raw `conn=2`, or the derived
  `captures/ps3/traffic/20260601-195044/decrypted/decrypted_bap_solo_tower_branch.jsonl`,
  `conn=1`. These are equivalent for the later solo Tower activity branch.
- `captures/ps3/traffic/20260604-192525/decrypted/decrypted_bap.jsonl`,
  `conn=1`, a peerful Tower branch comparator. Pcap review found sustained UDP
  to two public `:3074` peers before/during the selected-account stream, so do
  not use it as a solo baseline.

Diffing those streams from selected-account `join_request` kind `0x03` shows
that the derived June 1 solo branch and the June 4 `192525` peerful branch are
not the same branch:

- June 1 solo starts `03 11 25 15 25 30 ...`; it has no early
  `client_identity_update` kind `0x16`.
- Peerful June 4 `192525` starts `03 11 25 16 15 0f 25 ...`; the 40-byte
  `client_identity_update` appears immediately after the first heartbeat.
- June 4 `192149` also follows the June1-style no-`0x16` branch
  (`03 11 25 15 25 30 ...`), so the absence of `0x16` is not simply caused by
  deriving the June 1 branch. Treat no-`0x16` as the current low-delta solo
  branch shape until more confirmed empty-Tower captures are available.

Recurring envelope-header differences correlate with the branch; their bit
semantics remain unresolved:

- June 1 solo selected-account requests mostly use `UnknownHeader=00000000`.
- Peerful June 4 `192525` uses `00000002` through early membership traffic and later
  `00000006` on some `0x12`, `0x15`, `0x24`, `0x25`, `0x2c`, and `0x0e`
  requests.
- `send_client_heartbeat` kind `0x25` keeps the legacy logger's word1
  `c04017a8` and schema tail `011c9dc5`, while its header and small fields at
  legacy parser-relative offsets `0x08`/`0x0c` vary. These are not current
  schema-body offsets.

The changed selected-account envelope/session value is not random payload
noise. The June 1 solo branch carries selected-account/activity token
`f1346a31cbca`, while peerful June 4 `192525` carries `f1346a3287c2`; the byte-aware
diff finds those values in the activity service preamble and earlier main
`0x10`/`0x11` handoff. Main-connection diff from the Tower launch handoff also
shows peerful June 4 `192525` client `0x10` carrying `0000f1346a3287c2`, while the
June 1 derived solo handoff is eight zero bytes. In the same main launch
window, peerful June 4 `192525` has extra `0x7b` rows for keys such as
`40000000054ea24a` and `200000000e8d9679` before the matched selected-character
rows.

Some row bodies are highly stable across branches. For example,
`global_activity_state` response kind `0x01` is a 302-byte body with a common
prefix around `0xa8` bytes and common suffix around `0x60` bytes in the June 1
versus June 4 diff. One middle field is now exact: body `+0xca` is a big-endian
`uint32` equal to `floor(Unix time * 2)` at activity/global-state creation.
The remaining changed bytes are still small setup/resource fields. By
contrast, `replicate_membership` kind `0x0b` snapshots and large
`sensor_auth_update` kind `0x05` bodies have many changed spans and should be
treated as generated/coherent branch data, not as copyable static rows.

Practical implication: do not splice a June4 `192525` main/activity handoff
with the June1 no-`0x16` selected-account branch without rewriting the
selected-account token, opaque envelope header, and branch-specific response
bursts. Do not use `192525` as a solo Tower corpus. If a no-`0x16` solo branch
is desired for lower-delta experiments, June4 `192149` is a better same-day
comparator than the derived June1 branch, but it should still be checked
against pcap UDP before being promoted to a baseline.

Raw byte-mode diffing with `tools/diff_bap_traces.py bytes` adds these field
level details:

- The selected-account envelope token is different in every matched
  selected-account packet. Same-day June4 `192149` uses
  `0000f1346a3287c3`; peerful June4 `192525` uses `0000f1346a3287c2`; the derived
  June1 solo branch uses `0000f1346a31cbca`. The token first appears before
  `join_request`, in the activity service-select `0x07`, then recurs in the
  selected-account envelope and inside selected-account bodies. Rewriting only
  the envelope token is not enough when splicing captures.
- Peerful June4 `192525` main-connection `0x10`/`0x11` carry the activity token
  `0000f1346a3287c2`. The derived June1 solo branch has zeroes in the same
  main handoff. Treat that as another concrete reason not to mix June1 main
  and June4 activity traffic.
- The changed `join_request` body blobs are echoed by `join_result`. The
  peerful `192525`-only `client_identity_update` (`0x16`) carries the changed
  identity nonce `68d06a9004d32c4c`, the account key
  `4000000007bad13f`, the character key `200000000ef35ec8`, and the run's
  activity/random value `fa7892c92db4ec49` within the schema body, split by the
  old logger's erroneous body/trailer boundary. That
  makes `0x16` a coherent branch packet tied to the join fields, not an
  isolated optional keepalive.
- `global_activity_state` (`0x01`) is highly stable across same-day solo
  branches: body length `302`, identical body except byte offsets
  `0x00a8`, `0x00b1`, `0x00b9`, `0x00c1`, and `0x00cd`. `world_globals_state`
  (`0x02`) bodies are identical in the same comparison. The apparent one-byte
  change at `+0xcd` is the low byte of the four-byte creation epoch beginning
  at `+0xca`; its upper bytes happened to match in that narrow same-day diff.
  Offsets `+0xa8`, `+0xb1`, `+0xb9`, and `+0xc1` remain unresolved
  setup/resource state.
- The opaque request envelope header varies by branch. June4
  `192149` stays at `00000000`. Peerful June4 `192525` starts at `00000002` after the
  early `0x16` branch, then later sends `00000006` on membership,
  authoritative-data, incident, heartbeat, and peer-leave requests. This does
  not establish a schema selector or destination/authority permission.
- Most body byte differences are in server `sensor_auth_update` (`0x05`) and
  `replicate_membership` (`0x0b`) rows. Same-day `192149` versus `192525`
  accounted for about `19.8k` changed bytes in `0x05` and about `3.7k` in
  `0x0b`. Those rows contain server-issued sensor/entity/authority values
  such as `31986286c0` versus `2815d7f203`, which then recur in client
  `sensor_sense_update` (`0x06`). Treat them as coherent branch state to replay
  or decode, not as small counters to patch byte-by-byte.
- After the early common path, same-day `192149` and peerful `192525` are
  structurally different. `192149` has a long client-heavy
  `sensor_sense_update` run; `192525` has longer server-heavy `0x05`/`0x0b`
  bursts before similar membership/incident traffic. Byte alignment past that
  point should be read as solo-vs-peer branch comparison, not as a list of
  independent substitutions.

## Tower Branch Replay TODOs

The active `tower-solo-gold` alias points at the confirmed no-peer June 8
capture `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl`.
The aliases `tower-solo-20260608-231100` and `tower-solo-20260608-231354` are
same-day no-peer comparison captures. `20260608-231100` is confirmed no-peer,
but it puts the selected-account `0x12` state response at the end of the
post-`0x15` large `0x25` burst. Current hardware runs ask for the `231701`
branch shape, where that `0x12` response follows `0x30`, so `231701` is the
active replay base. The historical
`captures/ps3/traffic/20260604-192525/decrypted/decrypted_bap.jsonl` capture is
peerful and should be used only as a branch comparator. Concrete remaining
discrepancies from byte-mode diffing:

- [x] Rewrite selected-account service tokens at send time. The active server
  replaces the captured 8-byte selected-account response envelope token and the
  recurring 8-byte or 6-byte token values inside `0x09` bodies/trailers with
  the live selected-account token.
- [x] Rewrite selected-account setup request spans at send time. The active
  server applies `request-spans` rewriting to selected-account `join_result`
  and state responses using the matched live `kind=0x03` request provenance,
  including the run-local setup fields mirrored in the June 8 solo captures.
- [x] Rewrite setup-derived bit-packed selected-account response fields. The
  first setup `sensor_auth_update` (`0x05`) contains the selected-account token
  suffix left-shifted by 2 bits, and the first setup
  `replicate_membership` (`0x0b`) contains setup request fields encoded as
  `body[0x18:0x20] << 6 | 0x10`, `body[0x30:0x38] << 6 | 0x39`, and
  `body[0xd1:0xda] >> 4`. The server now rewrites those encodings and tests
  them pairwise across the June 8 no-peer captures. Hardware run
  `captures/ps3/traffic/20260609-145012` loaded into the Tower with these
  rewriters enabled; the server log shows setup `0x04` and `0x0b` rewriting on
  the activity connection. Setup `0x05` did not require mutation in that run
  because the captured token-derived bytes already matched the live token.
- [x] Match selected-account polling/content requests by request content where
  the field shape is understood. The replay index now keys token-insensitive
  content for `sensor_sense_update`/`0x06` and short control records such as
  `0x11`, `0x13`, `0x24`, `0x25`, and `0x30`, while preserving broader
  compatibility for run-local setup and batching-sensitive `0x15` requests.
- [ ] Decode or generate the `join_request`/`join_result` state blobs. The
  changed join body bytes are echoed by `join_result` and are tied to the
  early `0x16` branch. In the `20260609-134103` custom-server run the first
  setup `0x04` echo was rewritten correctly, and the known setup `0x05`/`0x0b`
  bit-packed derivations are now rewritten too. `0x04` still contains
  response-owned dynamic spans at body offsets around `0x00fd`, `0x0103`,
  `0x0120`, and `0x0170` that do not yet have a field-level model.
- [ ] Model `client_identity_update` kind `0x16`. The `192525` branch carries
  nonce `68d06a9004d32c4c`, account key `4000000007bad13f`, character key
  `200000000ef35ec8`, and activity/random value `fa7892c92db4ec49`; the server
  still treats this as captured branch state rather than generated state.
- [ ] Preserve the opaque selected-account envelope header coherently. It can
  be `00000000`, `00000002`, or `00000006` in those branches; it is outside
  the schema body and must not be rewritten by request-span substitution.
- [ ] Decode/generate later large `sensor_auth_update` (`0x05`) and
  `replicate_membership` (`0x0b`) rows. The initial setup-row bit-packed fields
  are rewritten, but most later same-day byte diffs still live here, including
  sensor/entity/authority values that recur into client `sensor_sense_update`
  (`0x06`).
- [x] Identify the time-dependent `global_activity_state` (`0x01`) field whose
  low byte appeared at `+0x00cd` in the same-day diff. It is a big-endian u32
  at body `+0x00ca`: `floor(Unix time * 2)` at activity/global-state creation.
  `tower-solo-gold` freezes it at `0xd44f609c` in all 11 repeated rows.
- [ ] Identify the remaining run-specific `global_activity_state` bytes at
  `+0x00a8`, `+0x00b1`, `+0x00b9`, and `+0x00c1`. They remain distinct from
  the epoch field; `world_globals_state` (`0x02`) is stable in the comparison.
- [ ] Replace remaining selected-account replay fallbacks with structured
  handlers as field meanings become known. The current fallbacks are acceptable
  diagnostics only when they stay within the single gold trace. The
  `20260609-145012` Tower-load milestone validates the current replay shape on
  physical hardware, but it does not turn the compatibility profile into a
  semantic model; later work should keep replacing fallback rows with generated
  selected-account state.

## Current 1.24 `allocate_entity_indices` / `client_identity_update` RE

The selected-account sender for kind `0x13` (`allocate_entity_indices`) is
`0x00272d18`, with the actual send call at `0x00272de4..0x00272e0c`:

- `0x00272d30..0x00272d50` requires the selected-account transport-ready
  vtable call to return true.
- `0x00272d54` stores the caller-provided word argument on the stack for the
  small `0x13` schema body. The current server decodes this four-byte body as
  a sign-biased allocation count (`entity_slots.go`); the old logger's leading
  zero was the envelope header.
- `0x00272d90..0x00272dbc` builds the body through helper `0x0027673c`.
- `0x00272de4` loads the selected-account transport from `state+0x0df0`.
- `0x00272dec` loads `state+0x6ba4` into `r8`.
- `0x00272df4` sets selected-account kind `0x13`.
- On successful send, `0x00272e4c` updates `state+0x0de8`, and
  `0x00272e54` stores `state+0x6441 = 1`.

The only direct caller found in the current ELF is `0x008df60c`, inside the
entity-index allocation helper at `0x008df400`. That helper first calls
`0x002730a4`, which skips allocation when `state+0x6441` is already set or
when the local `state+0x5e40`/`0x3000` bitmap helper reports pending content.
When allocation continues, the helper either sends a bitmap update through
kind `0x14` (`0x00272e60`) or sends the compact count form through kind `0x13`.

The `0x13` body builder is separate from the sender's final metadata argument.
Every selected-account sender in the `0x00272100..0x00276300`
cluster passes `state+0x6ba4` as the final send argument (`r8`) before calling
the transport vtable slot `+0x18`. The local mutator at `0x00276138` sets or
clears individual bits in `state+0x6ba4`; if setting a previously clear bit, it
also marks byte `state+0x0d = 1`. Its direct caller is `0x0033b1cc`, in the
mode-driven helper at `0x0033aed0`. That helper uses the mode word at
`object+0x8468`: modes `4..10` take the bit-update path, while modes `0..3`
skip it. The update also uses per-index session/timestamp checks. The narrower
bit meaning remains opaque. The exact transport callback implementation that
serializes this argument into C08 was not recovered in the bounded review;
keep that native join separate from the codec/capture proof of the `+17` word.
In particular, old logged tails `800000fa` and `800000fb` are schema allocation
counts, not evidence about bit0 of this sender mask.

The selected-account sender for kind `0x16` (`client_identity_update`) is
`0x002721d4`, with the actual send call at `0x002722b4..0x002722dc`:

- `0x002721f4` requires pending byte `state+0x6b50 != 0`.
- `0x00272200..0x0027221c` requires the selected-account transport-ready
  vtable call to return true.
- `0x00272220..0x0027222c` requires `state+0x0128 & 0x0100`.
- `0x00272284..0x00272290` serializes the pending 0x28-byte identity block at
  `state+0x6b28` through helper `0x0027673c`.
- `0x002722b8` again passes `state+0x6ba4` as the final metadata argument;
  this is separate from the schema body and is not a trailing envelope word.
- `0x002722c4` sets selected-account kind `0x16`.
- On successful send, `0x00272344` clears `state+0x6b50`, and
  `0x0027235c` updates `state+0x66d8`.

The periodic selected-account tick at `0x002724f4` calls this sender at
`0x00272550` after broad activity/transport readiness checks, but the sender is
a no-op unless the pending byte and `0x0100` flag gates above are true. The
pending identity setter is `0x00273ed0`: it copies a 0x28-byte block into
`state+0x6b28` and sets `state+0x6b50 = 1`. Its direct caller is
`0x0033c66c`, inside helper `0x0033c358`. That helper only reaches the setter
after resolving an active selected-account object, requiring helper
`0x002721bc`, and dispatching on `object+0x8468`; modes `4..9` take the
identity-update path, while modes `0..3` and `10` skip it.

Practical implication: `0x16` is not an independent server response to add. It
is the client flushing a pending identity block that was made dirty by the
activity/session mode path. If local replay enters the `0x16` branch while the
gold no-peer captures do not, the immediate RE targets are the mode word at
`object+0x8468`, the selected-account `+0x0128` flags, and the identity block
written through `0x00273ed0`, not the `0x16` packet send itself.

## Current 1.24 `peer_leave_request` RE

The direct selected-account sender for kind `0x0e` is in the current 1.24 ELF
at `0x002743fc`, with the actual send vtable call at `0x002745a0`:

- `0x0027457c` serializes/builds the leave body through helper `0x0027673c`.
- `0x002745a0` loads the selected-account transport from `state+0x0df0`.
- `0x002745b0` sets selected-account kind `0x0e`.
- `0x002745c8` calls the transport vtable slot that sends the selected-account
  message.

The sender is not the semantic decision point. Direct callers at `0x003352bc`
and `0x00335754` call it only after the activity/session state object reaches
state word `object+0x04e0 == 6`. Both caller paths have the same gate shape:

- require `object+0x04e0 == 6`;
- resolve the selected-account/activity client object via helper `0x00335124`;
- require bit `0x0008` in `selected_account+0x0128`;
- require helper `0x002727dc` to return true, which is an indirect transport
  state call through `selected_account+0x0df0`;
- call the `0x0e` sender, then store `object+0x04e0 = 7`.

The `0x00335754` path was rechecked with forced disassembly in the 1.24
headless Ghidra project. The branch from `0x00335620` computes the activity
slot from the event indices, requires `slot+0x04e0 == 6`, then checks
`selected_account+0x0128 & 0x0008` at `0x00335718..0x00335724` before calling
`0x002727dc` and the `0x0e` sender. This confirms that `0x0008` is a
post-state-6 leave-send gate, not the gate that originally moves the slot into
state `6`.

If those gates fail and `object+0x04e0` is not already `7` or `8`, the same
state-machine code calls `0x0092c4d4` and stores `object+0x04e0 = 8` instead.
Nearby setup code at `0x00335300` stores `object+0x04e0 = 6` when helper
`0x0071aba4` succeeds, then calls `0x0033cd88`. That is the higher-value RE
target for understanding why local replay enters the leave-pending state.

Practical implication: server work should not focus on synthesizing a better
response to `peer_leave_request`. The replay is already past the meaningful
branch point by then. The next useful target is the activity/session state that
prevents `object+0x04e0` from becoming `6` and lets the client continue into
`membership_acknowledgement`, `sensor_sense_update`, and `incident` traffic.

### Authority snapshots after a legitimate leave

That earlier replay-failure advice is not a rule that every state6/C0e is an
error. The general snapshot builder `0033bde0` has no state7 exclusion: while
its mapped handle/session gates remain valid, it can update the selected-
account cache through `00273e50`. Serializer `0027203c` compares sent baseline
`+66e0`, new cache `+6900` and dirty mask `+6b20`; `002720e4` sends the resulting
C15 delta on the existing transport. Sparse Requested/Flags without Current
or State can therefore follow C0e. This is neither new service admission nor
proof that the reporting service owns the described destination. It need not
be a pre-leave queued packet or a fully cleared terminal record. The byte named
Flags has since been qualified as the requested-slice transition generation;
see the [captured transition contract](bubble-transitions.md#captured-sequence).

The general state7 timer can independently expire that old transport. Its
`00126bf4()+2c` timeout was observed as100ms; the recovered event0x1f cleanup
chain reaches native socket close. Queen18's two auxiliary closures roughly
100ms after their own leaves are consistent with that path, not proof that one
server rejection caused both closures. Consuming an inert descriptive tail
cannot promise indefinite transport retention. See the
[producer/transport receipt](../progress_logs/2026-10-17-darkness-implementation/ttk-special-story/queen18-native-postleave/receipt.json)
and [conditional replacement gates](../progress_logs/2026-10-17-darkness-implementation/ttk-special-story/queen18-native-postleave/replacement-boundary.json).

## Current 1.24 `object+0x04e0` State Machine RE

The main per-activity state dispatcher is `0x0033aba4`. It loops three
activity/session slots, each with stride `0x170`, and dispatches on
`slot+0x04e0`.

Current state interpretation:

- `-1`: inactive/no slot.
- `4`: `ProcessActivitySlotSetupState` at `0x0033944c`. For activity role 1 it
  requires global-state readiness bit `0x40`, reads
  `GlobalActivityStateTail1528.nActiveActivityIndex` through
  `GetSelectedAccountGlobalActivityStateTail` (`0x00273e04`), and substitutes
  that index into the outgoing `ActivityDescriptor52`. It calls
  `BeginSelectedAccountActivityConnection` (`0x0027382c`), which submits
  selected-account transport message kind `8`. Missing global state/index or
  submission failure stores state `0x15`; success can advance the slot toward
  state `5`.
- `5`: connection/membership progression handler `0x003388b8`; this is the
  main path that can advance to state `6`.
- `6`: leave/cleanup pending. The main dispatcher does not process it directly;
  event handlers at `0x003351fc` and `0x00335620` notice state `6`, send
  selected-account kind `0x0e` (`peer_leave_request`), then store state `7`.
- `7`: leave request sent / waiting. The dispatcher starts a timer in
  `slot+0x540`/`slot+0x548`; on timeout it calls `0x0092c4d4` and stores state
  `8`.
- `8`: failed/closed terminal state.

Known state-6 writers:

- `0x00335300`, reached through callback table row `0x0187a710` whose handler
  adapter is `0x0092c868`. The adapter reads three signed bytes from the event
  payload and calls `0x00335300`. That function computes the slot from the
  first byte and stores `slot+0x04e0 = 6` when predicate `0x0071aba4` returns
  true. It then marks the activity table entry byte at `+0x10` and calls
  `0x0033cd88`, which also writes state `6` into the related activity mapping
  table at `0x01acc7ac`.
- `0x00338010`, during activity-slot initialization/restore, when the global
  mapping entry at `0x01acc79c + 0x14` is not `-1`.
- `0x0033925c`, inside the state-5 handler `0x003388b8`. This path reads an
  external mode word from the object returned by `0x00349634`/`0x00349adc` at
  offset `0x8468`. Modes `6`, `7`, `8`, or `9` are treated specially; if the
  selected-account helper `0x002721bc` says the account/session flag is set,
  the slot advances to state `6`.
- `0x00339440`, also inside `0x003388b8`. This is reached when helper
  `0x0027284c` returns true. This helper is the writer hit in the historical
  local RPCS3 failure trace described below.

`0x0027284c` is a narrow selected-account predicate, not a teardown sender. Its
known return-true gates are:

- `selected_account+0x0df4` is non-null. Helper `0x001d9010` unwraps this
  object by returning the pointer stored at `aux+8`.
- byte `unwrapped_aux+0x50a8` is non-zero. This comes from helper
  `0x001da7a0` and is stored in the helper's `r29` path.
- the status structure at `unwrapped_aux+0x50b0` passes a readiness check. The
  helper accepts it when byte `+0` is non-zero and either byte `+1` is zero, or
  byte `+1` is non-zero and word `+0x10` is positive.
- selected-account transport readiness is true via the selected-account vtable
  slot `+0x0c` call. This is the same transport-ready helper exposed directly
  by `0x002727dc`.
- `selected_account+0x6442 != 0`.
- `selected_account+0x0128 & 0x0100` is set.

The `0x0100` flag is set intentionally by the selected-account response
kind-`0x0b` snapshot/materializer path (`0x00271618 -> 0x00271494`, specifically
`0x002715c8..0x002715d4`). That is different from the leave sender's `0x0008`
gate above. In other words, a normal profile/snapshot response likely makes
`0x0100` true; the suspicious part of the failed local replay is that the
`+0x0df4` aux session/status path also says ready at the same time.

Predicate `0x0071aba4` is small and global-state based. It returns true only
when:

- global pointer `0x01b28860` is non-null;
- byte `global[0]` or `global[1]` is non-zero;
- global pointer `0x01b28864` points at a structure whose first word is
  non-zero.

Setter `0x0071abec` writes that last global word. It is called by
`0x0091cccc`, which obtains the activity/world connection object via
`0x00896c54` and uses `connection+0x04` as a mode: mode `1` sets the global
word non-zero, and mode `2` clears it. That makes the direct `0x00335300`
transition look like "activity/world connection became available" rather than
a direct decode of any `peer_leave_request` payload.

Practical implication: state `6` is not selected-account kind `0x06`
(`sensor_sense_update`). It is an internal "leave/cleanup pending" activity
state. To debug the Tower porpoise/weasel path, set breakpoints or watchpoints
on `0x0033535c`, `0x0033925c`, `0x00339440`, and `0x00338010`, then record the
slot index, the `0x8468` mode, selected-account flags at `+0x0128`, byte
`+0x6442`, and the aux object/status fields under `+0x0df4 -> +8 -> +0x50a8`
and `+0x50b0`. The useful comparison is which state-6 writer fires in the
failed local replay versus the solo retail Tower capture, and for the
`0x00339440` writer whether a successful capture keeps the aux `+0x50a8`
readiness byte clear until later.

## 2026-06-02 RPCS3 Tower Trace Result

RPCS3 run `flow-rpcs3-activity-state-debug-signedmanifest` used the custom GDB
trace ring against `EBOOT.1.24.signon8443.signedmanifest.elf`, with local
server replay `tower-solo-20260601` plus activity replay
`tower-solo-raw-20260601` connection `1` and terminal mode
`minimal-poll-post15-state`. It reproduced the visible `porpoise` failure.
This is a historical June 1 mixed/derived replay result. The later
`20260604-192525` capture is now classified as peerful, so it should not be
used as a solo verdict replacement.

Trace counts at the end:

- `0x00339440`: 1 hit.
- `0x00335754`: 1 hit.
- `0x00335620`: 21 hits.
- `0x0033535c`, `0x00338010`, `0x0033925c`, `0x003351fc`,
  `0x003352bc`, `0x0071abec`, and `0x0091cccc`: 0 hits.

The decisive hit is `0x00339440`, not the direct world predicate path. At that
hit:

- `r23` is the activity slot base `0x3073db40`.
- captured `r23+0x04e0` is still `5`;
- `r3` already contains `6`, so this hit is the state-5-to-state-6 transition;
- `r30` is the selected-account object `0x33ba9300`, containing the string
  `PRIVATE CURRENT`;
- live memory after the transition still shows `selected_account+0x6442 == 1`.

The following `0x00335754` hit confirms the leave path: the same slot then has
`slot+0x04e0 == 6`, `r3/r31` point at the selected-account object, and the
client emits the selected-account kind `0x0e` terminal/leave request. The
activity BAP connection then closes after that `0x0e` request, while the main
BAP connection continues briefly with keepalives and finally disconnects.

Current interpretation: local replay is not failing because
`0x0071aba4`/`0x0091cccc` marked an activity/world connection as available.
It is failing because the state-5 membership/transport handler decides the
selected-account transport is ready to terminalize and advances the slot to
cleanup. The current narrowed target is the aux session/status object behind
`selected_account+0x0df4`: compare its `+0x50a8` byte and `+0x50b0` status
fields in local replay against a successful retail solo Tower trace. If those
fields differ, the next server-side question is which selected-account
responses or launch/activity records caused the aux object to enter the ready
state too early.

Run415 extends this historical Tower-local finding to the current
Plains/Oasis server-driven load. In a fully valid target lifecycle, passive
trace records four returns at `0x002728dc`: transport readiness is `1` every
time, while the aux status/readiness pair progresses from `(0,0)` to `(1,1)`.
The helper then reaches `0x00272910`, and `0x00339440` stores state `6` before
the target world-controller setter, producer, or transition runs. The later
queued carrier ordinal `0x91` and role-6 setter occur after state 6, so they
are not the upstream trigger. The phase-matched next control remains a valid
native Mars load with the same passive PCs; current retained native traces do
not prove whether successful progression avoids this early aux overlap.

Run416 proves successful native Mars does not avoid the overlap. It records
the same four helper tuples, all-gates PC, and `0x00339440` state-6 store, then
renders with no peer leave and retains activity TCP. In this lifecycle, state
6 is a shared intermediate state whose later event handling depends on
coherent role/activity progression; it is not sufficient by itself to predict
cleanup. Native subsequently produces and transitions `0x91` in both role-2
and role-6 stages. The target produces `0x48` only in role 2, then its original
Mars launch event reinstalls `0x91` for role 6 and no second producer follows.
Keep the older cleanup-state description for paths that actually reach the
peer-leave handler, but do not use the state-6 writer alone as a failure test.

Follow-up instrumentation note: `tools/rpcs3_rsp_probe.py` has both the broad
`activity-state-v124` preset and a narrower `activity-terminal-helper-v124`
preset. Use the narrow preset when focusing on helper `0x0027284c`; the broad
preset includes very hot world-predicate tracing and can be too invasive during
normal startup. For passive ring queries, use `--trace-dump-only
--trace-counts-only`; `--trace-counts-only` by itself still enters the active
breakpoint path.

## Refresh input state

C11 is eight bytes: unsigned membership revision followed by biased signed
resource-map index (-1 unloaded,0..63). Native00274620 reads revision from
the persistent membership object;0014dcf4/00158dbc converts current packed
slice to `(slice>>3)&63`. Neither word is the S05 sensor epoch. A refresh
request alone does not establish which adjacent server publication it caused.
In July28 handoff14262–14277, ownership withdrawal follows preceding empty
C20, while own Current later enables reacquisition and full scene publication.
Auxiliary sparse readiness cannot consume that pending handoff. See
[the bounded window evidence](../captures/ps3/analysis/peer-parity-20260929/ishtar-committed-window.json).
