# Venus World-Loading Fixture Audit

This note records what the current Venus experiments have been approximating
with replay ordinals, timing gates, cross-capture fixtures, and omitted state
updates. It is a reverse-engineering audit, not a server implementation plan.
No server source was changed during this pass.

## Bottom Line

The client is not waiting for one magic "load Venus" packet. It is reconciling
several independently versioned inputs:

- Director activity selection and peer/no-peer topology;
- activity-service endpoint handoff;
- correlated join request/result and host-session groups;
- global activity and world-global snapshots;
- membership/session snapshots and deltas;
- sensor authorization and sensor/sense state;
- entity allocation and per-bubble/domain authority;
- resource-row activity-preparation state;
- local activity definition, initial slice-set, map slice-set, spawn, client
  bundles, facets, and sensors.

The blind spots in the current path are places where a capture timeline is
being treated as the protocol state machine. The repeated "barrier", "head",
"atomic", "ordered", and "authority" experiments were searching for real
commit dependencies without naming the underlying revisions.

## Evidence Reviewed

- Current protocol and architecture notes under `notes/`, especially the
  selected-account, Director/activity, activity-state, resource-list, and
  schema-bitstream notes.
- Durable Tower and Venus hardware captures:
  - `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl`;
  - `captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl`;
  - `captures/ps3/traffic/20260728-122404/decrypted/decrypted_bap.jsonl`.
- The current v2 fixture selection and replay paths, read-only.
- About 250 ignored local run directories named `venus-mission-*`, through the
  2026-08-10 `resume220` work. These are not durable evidence; their experiment
  names and trace patterns are summarized here so future work does not depend
  on the ignored directories.
- Static `EBOOT.1.24.elf` schema and call-path analysis in Ghidra.

The late August runs used an experimental local binary with many Venus-specific
phase and timing gates not all present in the current checked-out source. The
run traces are therefore evidence about what was tried, not a declaration of
current source behavior.

## What Was Being Patched Over

| Experiment family | What it changed | Missing semantic state |
| --- | --- | --- |
| `native-peerprep-request`, `peerprep-subtype2-barrier`, `direct-batches`, `native-complete-sequence` | Reordered subtype-2 peer preparation, selected-account bursts, and completion. | Peer-preparation state and the dependency between Director topology selection and activity membership. |
| `world-gated-wait`, `causal-world-state`, `first-post-authority-state` | Held or released world state based on observed world traffic. | A world-connection-ready event tied to a concrete activity session and revision. |
| `atomic-paired-commit`, `zero-head-atomic`, `head-commit-barrier` | Released two response heads together or held a zero/setup response. | Cross-connection commit of membership, world state, sensor epoch, and authority. |
| `application-challenge`, `captured-activity-endpoint`, NAT/source variants | Swapped challenge and captured endpoint inputs. | Locally generated peer/session identity and transport credentials, rather than endpoint-only rewriting. |
| `immediate-native-authority`, `world-authority-head`, `dual-authority-head` | Moved entity-authority responses earlier and between connection roles. | Explicit authority epoch, bubble/domain selector, and ownership-mask revision. |
| `resource-anchored-head`, `kind12-resource-barrier`, `venus-resource-sequences` | Used resource rows or an incident row as timing triggers. | A named activity-preparation phase revision shared by resource and activity-client state. |
| `ordered-initialization`, `venus-prep`, `live-late-versions` | Replayed captured initialization order and captured version-like values. | Monotonic snapshot/delta revisions generated from one local world-session model. |

The useful conclusion is not which delay happened to advance furthest. The
client requires a coherent transaction across these domains. Timing only masks
the mismatch until a later validator observes it.

## Current Cross-Capture Substitutions

Three substitutions deserve special caution:

1. The first Venus selected-account join currently uses the solo Tower setup
   burst because the live local join has zero peer identity and a different
   allocation mask. Setup spans are rewritten, but the burst still contains a
   Tower-derived host/session result and large membership snapshot.
2. Direct activity state `0x12d` is loaded from the peerful June 9 capture,
   while Venus activity selection and selected-account state come from July
   28. Only socket addresses and the world IP are rewritten; the prefix,
   three state blocks, and world token remain foreign.
3. Two retail Venus resource deltas after generated `0x02be` are omitted because
   replaying them causes client `0xab NO CONNECTION`. Omission avoids an early
   validator but also suppresses a real activity-preparation transition.

These are compatibility bridges, not interchangeable representations of the
same destination.

## Selected-Account Burst Inventory

The captured Venus activity setup releases multiple typed rows per request:

| Trigger | Response rows (`kind/body_len`) |
| --- | --- |
| Join | `join_result 0x04/398`, `sensor_auth_update 0x05/261`, `entity_slots_allocated 0x00/1536`, `replicate_membership 0x0b/7297` |
| Heartbeat 1 | `global_activity_state 0x01/342`, `world_globals_state 0x02/5`, `sensor_auth_update 0x05/339` |
| Heartbeat 2 | `sensor_auth_update 0x05/6736`, `global_activity_state 0x01/342`, `world_globals_state 0x02/5`, `replicate_membership 0x0b/26`, another global/world pair, `incident 0x12/62` |
| Authoritative update 3 | `replicate_membership 0x0b/1694`, global/world pair, `sensor_auth_update 0x05/6` |
| Authoritative update 4 | `replicate_membership 0x0b/38`, global/world pair |
| Authoritative update 5 | `replicate_membership 0x0b/1680`, global/world pair |
| Authoritative update 6 | `replicate_membership 0x0b/116`, global/world pair |
| Membership acknowledgement 5 | `replicate_membership 0x0b/18`, global/world pair |

Recent experimental world-role traces added analogous bursts, including:

- initial world setup with `0x04/398`, `0x05/43`, `0x00/1536`, `0x0b/7297`;
- world initialization with `0x05/6`, `0x0b/117`, `0x01/195`, `0x02/5`, and a
  `0x05/29108` sensor update;
- small membership snapshots/deltas of 19, 28, 74, and 137 bytes paired with
  global/world rows;
- `0x17/1538`, `claim_authority_over_abandoned_entity_slots`, after a
  client-authority request family.

This proves that an ordinal-to-fixture map is selecting a captured phase, not a
single response schema. A semantic server should choose rows from explicit
phase/revision changes and allow an empty delta when nothing changed.

## Structures Recovered or Bounded

### `join_result` is no longer a 398-byte blob

Across the Tower join and all six checked Venus joins:

```text
JoinResult398 {
    EchoedRequestWithoutLeadingWord [234]byte // request body[4:238]
    ResultCode                      uint32    // zero on checked successes
    HostSessionTail                 [160]byte
}
```

The echo is byte-exact. Static code names `SendSelectedAccountJoinRequest` at
`0x002742dc`; it stores a `0xfe`-byte native request snapshot for the later
join-result correlation. The result decoder materializes 424 bytes, after
which the consumer installs fireteam, current-group, and target-group
connection/session state. Only the 160-byte tail's inner fields remain opaque.

The related world-controller join object is no longer opaque. Both
atomic-cascade join data and requested/accepted remote-join data embed this
native record:

```text
WorldJoinDataBase60 {
    SecurityId   [8]byte
    PeerAddress  DemonwarePeerAddress36 // private/public endpoints + metadata
    SecurityKey  [16]byte
}
```

This exactly matches the 60-byte Demonware peer/security record blindly
scanned and rewritten in captured `0x2b` rows. It should be treated as one
security/session object: security ID, both NAT endpoints and their metadata,
and security key must belong to the same peer. Replacing endpoints while
retaining captured identity/key material is useful only as a targeted probe,
not as evidence of a coherent generated session. The separate schema codec
also has an optional 18-byte legacy/compat address field, but the retail
encoder observed here always emits it absent.

Activity identity has a similarly important split. `ActivityDescriptor52`
contains five bytes of local resolver state, then a 40-byte durable activity
identifier and a 32-bit hash. When copying the current activity into the
desired-activity goal, the client copies only the identifier and hash and
reconstructs the resolver fields from defaults. Destination fixture work
should therefore compare and generate the 40-byte identity/hash pair across
Tower and Venus, rather than replaying client-local resolved indices from one
activity as if they were portable identifiers.

### Activity-preparation is mirrored through two `0x7b` schemas

Venus frames 13798 and 13799 carry bodies `0e020104` and
`01780804100000`. Static schema decoding resolves both to the same leaf
`0x808018e5` and the same values `(0,0,2,1)`:

```text
compact: 0x80801810 -> root.4 -> 0x808018db -> 0x808018e5
broad:   0x80801743 -> root.0.7.1.0 -> 0x808018db -> 0x808018e5
```

Call this the activity-preparation phase tuple until differential evidence
names its enum fields. The duplicated update must remain coherent across the
compact and broad selected rows.

### Selected-account row bounds

| Row | Concrete bound | Remaining work |
| --- | --- | --- |
| `entity_slots_allocated` | Three contiguous `0x200`-byte masks, 4096 bits each. | Identify each mask's authority/allocation role. |
| `global_activity_state` | Exact `0x658` decoded bytes: `0x68`-byte header/globals, 50 initialized records at 24-byte stride, and `0x140`-byte tail. | Recover record schema and initial activity/slice-set fields. |
| `world_globals_state` | Five wire bytes decode into a 76-byte object and set a separate readiness flag. | Recover compressed/default fields and world/slice-set selectors. |
| `join_result` | 234-byte request echo, `u32` result, 160-byte server tail; 424 decoded bytes. | Split the server tail into host/session/group fields. |
| `sensor_auth_update` | Raw body forwarded to activity-client vtable slot `+0x198`. | Decode sensor/bubble/authority epoch and snapshot/delta headers. |
| `replicate_membership` | Exact `0x5038` decoded object: 8-byte header, 20×`0x250` records, 40×`0xd8` records, and a `0x30`-byte tail. Decoder starts from a copy of persistent state, applies the schema row, and sets readiness `0x0100`. | Name fields in the group-like/member-like records, revision, endpoints, and removals. |

`replicate_membership` body lengths from 18 bytes through 7297 bytes should not
be described as one flat roster structure. They are a typed snapshot/delta
family with a shared persistent destination. This is statically confirmed, not
only inferred from lengths: `DecodeAndApplyReplicatedMembership` copies the
existing object before schema-decode and commits the patched copy afterward.

Bubble transition state is also more concrete than the fixture model assumed.
The client keeps current and previous 65-bit masks: bubble indices `0..63`
plus a separate domain-wide index `0x40`. A helper explicitly rebuilds a
newly-active mask over all 65 indices. A transition can therefore require both
an ordinary bubble bit and/or the domain bit to change coherently with the
slice-set and authority rows; treating `0x40` as padding or merely the numeric
limit loses real state.

## `0x12d` Static Attribution Correction

The existing patch markers for a supposed direct `0x12d` builder/handler are
stale for the current ELF:

- `0x003050dc` is `stw r4,0x6f0(r3)`, not the patcher's expected `mflr r0`;
- `0x003052b8` is the start of another function, not the claimed builder exit;
- `0x0051ca88` is an `rlwinm`, not the expected `ori r31,r7,0`.

The surrounding functions are now conservatively named in Ghidra:

- `AppendUniqueResolvedThreeWordRecord` at `0x00305014`;
- `ApplyResolvedSubrecords68And74` at `0x0051ca48`.

They do not prove the `0x12d` wire codec. A fresh dispatch-table trace did find
the real path:

- `GetBapIdActivityStateReport12c` `0x00478acc`;
- exact 40-byte `0x12c` encode/decode helpers `0x00478ad4`/`0x00478b20`;
- `GetBapIdActivityState12d` `0x00478b78`;
- `DecodeBapActivityState12d` `0x00478b80`;
- `HandleBapActivityState12d` `0x005b45a0`.

The decoder splits the common wire region into 16-byte, 8-byte, embedded
40-byte report, 16-byte, 8-byte, and 16-byte blocks. It then reads a 16-bit
prefix and a signed 16-bit mode. Mode `4` reads one 32-bit value followed by a
final 32-bit word, totaling 116 wire bytes; mode `16` reads eight 16-bit values
followed by the final word, totaling 128 bytes. This proves that captured raw
bytes `0x0c020004` are `ModePrefix=0x0c02` and `Mode=4`, not one opaque marker.
For captured mode 4, the following word is the world IPv4 address and the final
word is the world UDP token/cookie. The remaining header/state-block meanings
are open, but their exact boundaries and handler inputs are now static.

The apply path is also more concrete. `FindOrAddBapActivityStateRecordByKey36`
at `0x002a78f0` maintains 38 active records of stride `0x6c`; the array ends at
`+0x1008`, exactly where its two-word active mask begins. Each record contains:

```text
+0x00 final/token word
+0x04 five mode/control words
+0x18 36-byte match key copied from decoded/wire +0x1a
+0x3c first 8 bytes of block +0x00
+0x44 8-byte block +0x10
+0x4c first 8 bytes of block +0x40
+0x54 8-byte block +0x50
+0x5c 16-byte block +0x58
```

The client matches on the full 36-byte key, not only on IP/token. A June 9
fixture with rewritten endpoints therefore still imports the captured key's
other bytes, common session/state blocks, mode/control words, and token. This is
the most concrete reason endpoint-only `0x12d` projection is insufficient.

Capture comparison also proves where the key originates. Every checked
server `0x12d` embeds an exact 40-byte client `0x12c` report at wire
`0x18:0x40`; the table key is that report's bytes `[2:38]`. June 9 server
frames 723/724 distribute the two exact client reports sent at frame order 716,
and frame 3554 distributes the exact report from 3541. Across the tracked
corpus, all 23 client reports end with the separately decoded `u16` value `2`.

The resulting high-level behavior is concrete: clients publish endpoint and
peer-state reports with `0x12c`; the service wraps/distributes those reports as
`0x12d` records with server/session blocks, a mode-specific world endpoint,
and a token/cookie. It is not a generic world bootstrap blob.

The record handle is later resolved back to one of 38 live activity-client
objects by comparing the same 36-byte key at client offset `+0x1bcc`.
Processing then reaches that client's connection object at `+0x1b98` and
updates connection masks/timestamps. This statically explains why a foreign
row can decode and enter the table yet still produce `NO CONNECTION`: the
record is supposed to bind to an existing local activity-client connection.

## Better Server-Side State Vocabulary

The static error-path pass in `notes/client-world-debug-tripwires.md` adds a
useful client-side discriminator before server behavior is changed again. The
activity world-transition tick keeps a requested 0x28-byte activity descriptor
at owner `+0x600`, then forces stage `0x19`, error `0x37`, at two separate
sites:

- `0x0036ebb0`: transition completed without any active activity;
- `0x0036ebf0`: an active activity exists, but its descriptor does not match
  the requested activity.

This directly tests two assumptions that Venus experiments had been patching
around: whether a preload became the active world at all, and whether the
result is actually Venus rather than a Tower-derived activity that merely
advanced the loading UI.

The next local gate is also concrete.
`ValidateAndInstallActivityClientBubbleState` at `0x001d8468` rejects invalid
host activity state, differing bubble counts, and invalid/mismatched
per-bubble state indexes, then clears the installed activity handle and bubble
table. A foreign `global_activity_state` fixture can therefore fail even after
the correct activity and local slice-set are loaded.

Use the central `TransitionWorldControllerState` breakpoint at `0x00355d54`
and the activity/bubble sites above before adding more response-ordering modes.
They expose the failed predicate before the eventual animal error obscures it.

Also distinguish the shell/fallback precache at `0x0036b9d0` from the Venus
activity-selection path. It only chooses registered name `orbit` when
controller field `+0x530 == 0x1a`, otherwise `ambient_bootstrap`. Its failure
sites at `0x0036ba5c/0x0036bb84` deliberately write through address `1` after
logging when no diagnostic callback is installed. A patch that suppresses
that store has not made Venus active; it has only allowed the client to proceed
without satisfying the resource-registration or preload-validation gate.

Two later traps classify teardown debt that can otherwise look like a bad
destination response: `0x0036c600` is the system-memory-container release
timeout after more than `0x3e9` ticks, and `0x0036c78c` is a rejected
patchable-package unregistration result. Check these before interpreting every
black loading stall as selected-account packet ordering.

Future implementation work should replace ordinal/timing names with explicit
state records, even while some payload bytes remain fixture-backed:

```text
ActivitySelection {
    activity_definition
    requested_slice_set
    requested_spawn
    peer_mode
}

ActivitySession {
    join_correlation
    host_session_revision
    membership_revision
    world_globals_revision
    sensor_epoch
    replication_epoch
    current_bubble
    authority_revision
    preparation_phase
}
```

The fields are architectural roles, not proposed wire layouts. They provide a
place to express the dependencies the current barriers are approximating.

## Highest-Value Next RE Targets

1. Split the 160-byte `join_result` server tail by tracing decoded offsets used
   for fireteam/current/target groups and endpoint/session IDs.
2. Split the known 20×`0x250` and 40×`0xd8`
   `replicate_membership` arrays; compare 18/26/38/116-byte deltas against the
   7-KiB setup snapshot to locate revision, endpoints, and removals.
3. Recover the `sensor_auth_update` entry point behind activity-client slot
   `+0x198`, beginning with the 6-byte status, 261/339-byte setup forms, and the
   6736/29108-byte full forms.
4. Resolve `global_activity_state` and `world_globals_state` descriptor fields
   that feed `activity-slice-set-identifier`, `initial-slice-set-status`, and
   `peer-slice-set-status`.
5. Trace consumers of the real `0x12d` record table to name blocks
   `+0x00/+0x40`, compare the 36-byte keys across peers, and name the remaining
   mode-16 values; do not relocate stale patch markers by nearby-string
   guessing.
6. Capture a real bubble boundary and align sensor, membership, global/world,
   authority-mask, epoch, script, and incident rows against the local
   slice-set state transition.
