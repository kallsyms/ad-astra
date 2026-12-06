# Client error codes (PS3 1.24)

> Historical PS3 research. For the PS4 build and current service configuration, see the [PS4 port notes](ps4-port.md).

An animal name identifies a client failure category, not necessarily its root
cause. A missing server update can cause the same timeout as lost traffic.
These findings come from the binary and package definitions, rather than the
generic networking advice in error dialogs.

## Lookup

```sh
python3 tools/client_error_catalog.py lookup baboon
python3 tools/client_error_catalog.py lookup 0xae
python3 tools/client_error_catalog.py lookup olive --json
python3 tools/client_error_catalog.py trace /path/to/saved-native-trace.txt
python3 tools/client_error_catalog.py coverage
```

Lookup needs no game files or emulator. `tools/data/client_errors_124.json`
contains all **284 numeric slots**, **238 named codes**, **153 activity/session
translation entries**, and default assignments for **38 world-controller
predicates**. Investigated conditions are maintained by family in
`tools/data/client_error_re/*.json`, with evidence addresses and explicit
`proven`, `inferred`, or `unresolved` annotations. Names can repeat: `0x2a` and
`0x4c` both map to Oxen. Lookup returns every match.

`coverage` reports the strongest annotation for each code, **not** proof that
every producer or ultimate cause is understood. A proven path can coexist with
an unresolved detail; Bee's replicated reason-7 route is proven, for example,
but the upstream meaning of reason 7 is still unknown. Internal transition
reasons and defensive branches are also included in the 284 slots.

The detailed investigations are:

- [Activity-slot states and matchmaking specials](client-errors-activity-slots.md).
- [All 38 controller predicates and character-data failures](client-errors-controller.md).
- [Replicated session reasons and public-transition phases](client-errors-session-public.md).
- [Startup, content, and direct transition failures](client-errors-startup-transitions.md).

`trace` reads saved custom RPCS3 `hit,...` records at `0x00355d54` and
`0x00535ee4`, emits JSONL, and omits normal transitions and unrelated register
or memory contents. It does not attach to a client. A transition-hook hit is a
**request**, not proof the central guard accepted it. Repeated trace snapshots
remain repeated records. Traces without these hooks cannot retrospectively
reveal their arguments.

## Useful diagnoses

| Code | Name | Native condition / next inspection |
| --- | --- | --- |
| `0x68` / 104 | Baboon | Primary activity slot reaches failure state 36 (`0x24`), translated through `0x012f9d9c[36-9]`. A proven writer at `0x0033ab60` changes state 6 to 36 when activity transport elapsed time exceeds configured timeout plus grace and the diagnostic gate passes. Inspect missing activity readiness/progression before this timeout. |
| `0x43` / 67 | Olive | Predicate 21: `0x0035cdec()` returns 5 because the character/data readiness test at `0x004885c8` returned **false**. Outstanding tracked requests or a manager problem can cause it. Wrong peer account lookup and absent public snapshots caused this in the strike trial. |
| `0xbc` / 188 | Cockatoo | Predicate 36: public-world transition phase 16. One demonstrated writer at `0x00351014` follows a mismatch between cached peer-owner service identity and the target public service. This does not prove every phase-16 failure is that mismatch. |
| `0xae` / 174 | Weasel | Predicate 17: primary BAP service slot 0 does not return status 3 from `0x00475d50`. Status 3 requires a resolved connection whose internal `+0x10f8` state is 8. Missing handles, missing objects and other connection states fail this gate. |
| `0xad` / 173 | Centipede | Primary outbound BAP start failure (`0x003631e0`) or configured connection timeout (`0x003632b8`). Record the call site to distinguish them. |
| `0xa3` / 163 | Artichoke | IP-resolution timeout before Demonware connection, `0x003626b4`. |
| `0x95` / 149 | Cattle | Demonware lobby connection timeout, `0x003626e4`. |
| `0x96` / 150 | Walrus | Could not initiate the player's Demonware connection, `0x003625d0`. |
| `0x17` / 23 | Banana | World-transition DLC/dependency check failed, `0x0036ea24 -> 0x0036ea38`. |
| `0x18` / 24 | Urchin | Separate world-transition permission check failed, `0x0036ea70`. |
| `0x37` / 55 | Lime | Transition completed without an active activity (`0x0036ebb0`), or with a different 0x28-byte activity identity (`0x0036ebf0`). |
| `0xaf..0xb4` | Chicken, Pig, Pigeon, Pony, Porcupine, Porpoise | Character-data readiness or startup timeout (Chicken); missing descriptor (Pig); missing requested subentry (Pigeon); missing destination/free slot (Pony); installed identity mismatch (Porcupine); incoming ordinal is not stored ordinal + 1 (Porpoise). See the controller note for producer addresses. |
| `0x7d..0x80` | Termite, Toad, Turkey, Turtle | Configuration-download URL missing, HTTP 404, GUID mismatch, and signature failure, respectively. Native diagnostic strings distinguish these cases. |
| `0x11a` | Raptor | Platform-reported network MTU below the configured minimum, unless the bypass setting is enabled. |

For Baboon, `0x00275a5c` returns elapsed time from the activity transport's
timestamp, or zero if it is `-1`. The state-6 handler distinguishes invalid
client/vtable readiness (state 34), explicit activity-client failure (state 35,
detail at slot `+0x4e4`), and elapsed-time timeout (state 36). The earlier
Mars/Oasis run 317 directly observed the state-36 store; see its existing
progress log. Suppressing the timeout hides the preceding failure.

For Olive, readiness can be false for **pending** work. Its return is Boolean,
not a failure enum value 3. The outer helper then returns 5, and predicate 21
chooses error `0x43`.

## Translation layers

`TransitionWorldControllerState`, `0x00355d54`, receives:

```text
r3 = requested world-controller stage (often 25 / 0x19, orbit loading)
r4 = numeric error, or -1 for no error
r5 = not established as a consumed argument by this entry point
```

It conditionally accepts the transition and writes manager `+0x128` = requested
stage and `+0x12c` = error. **`+0x128` is not a timestamp.** The store at
`0x00356120` uses `r26`, saved from input `r3` at `0x00355d68`; the tick
compares it with current stage `+0x118`. The old Ghidra annotation
`dwTransitionTimestamp` is stale.

The function preserves entry r3/r4 but not r5 before its first call. Its
24-byte diagnostic is built later by the current-stage callback at3561d4,
then passed to344af4 at356460. Do not interpret an entry r5 snapshot as that
constructed diagnostic.

Before this hook, `0x0035ead4` (body `0x0035eadc`) evaluates enabled predicates
0..37. Return 0 means no failure, 1 defers/holds progress, and 2 reports failure.
If its error output remains `-1`, it selects `0x012f9c08[predicate]`. Several
cases supply more specific errors. Predicate index, numeric error, connection
state, activity-slot state and public-transition phase are different enums.

`0x0035dd14` translates activity/session failures. Capture these inputs:

```text
r3 = domain (0 primary activity, 1 public activity)
r4 = primary/secondary bank selector
r5 = session object; +0x8fe8 reason category, +0x8fec reason value
r6 = alternate/startup mapping selector for domain 0
r7 = output error pointer
```

`0x0033502c(domain, bank)` obtains the slot state: manager from `0x003401f0`,
index table `0x01abc79c`, index offset `bank*8 + domain*4`, record stride
`0x170`, state at record `+0x4e0`.

| Table VA | Selection | Index |
| --- | --- | --- |
| `0x012f9d24` | Domain 0, alternate/startup selector set | slot state minus 9 |
| `0x012f9d9c` | Domain 0, selector clear | slot state minus 9 |
| `0x012f9e14` | Domain 1, primary bank | slot state minus 9 |
| `0x012f9e8c` | Domain 1, secondary bank | slot state minus 9 |
| `0x012f9ca0` | Domain 0, session-reason mapping | reason value |
| `0x012f9ccc` | Domain 1, primary bank, session-reason mapping | reason value |
| `0x012f9cf8` | Domain 1, secondary bank, session-reason mapping | reason value |

States 31 and 35 can take a more specific session-reason path. Table entries
are not proof that every entry is reachable in every phase. Bee is primary
session reason 7, Beaver reason 6, and Beetle reason 8. The value comes from
replicated membership/event data (member-record `+0x248`) through category-11
setters; the numeric values' individual meanings remain unresolved. Reason 0
is rejected before indexing, so some apparent table rows are unreachable
through this translator. See the session/public note.

Public-transition predicate 36 uses `0x012f9a90` to dispatch phases 8..19.
Some phases call the activity/session translator and use their named fallback
only if it supplies no specific error. The catalog records this distinction
for Chupacabra, Cobra, Cockroach and Fox.

## Names and provenance

The executable contains no plain `baboon` string. Constructor `0x00356c00`
initializes 284 eight-byte entries at `0x01abcac0`: a common `unavailable`
string pointer and a hashed dialog ID. `0x00356630(out, code)` returns the hash
at `0x01abcac4 + code*8`, or `0x811c9dc5` for `-1`.

The hash selects a 32-byte dialog record in UI globals, class `0x80802ae1`.
The body-string hash is at record `+0x0c`. The table pointer at globals
`+0x198` uses count/relative-offset encoding: data starts at
`0x19c + signed_offset + 16`. English containers use class `0x8080035a`,
combining hashed strings with shifted text fragments.

The catalog records SHA256s and tags for the pristine ELF, dialog row
`80814001` from `ps3_ui_core_000a_5.pkg`, and English data `80aad8a5` through
container `80aa24d6` from the patch-4 package set. Joining uses exact hashes,
not ordinals or guessed names. The patch-5 string export returned zero-filled
headers for several globals containers, so this pass uses the readable
patch-4 English bank and explicitly marks unresolved strings. Fixing that
extraction issue is separate work. Old package text is not proof of current
dialog wording. The name extractor accepts both "searching for" and "search
for" variants, plus the bare "search" wording used by Oyster. This recovered
20 names that the first catalog pass incorrectly classified as non-codename
dialogs.

All numeric slots are extracted; not every failure producer has a semantic
annotation. The catalog distinguishes named dialogs, dialogs without animal
names, missing dialog rows and missing strings. Many low numbers are normal
transitions. These codes are not HTTP, Demonware or BAP wire status numbers.

The Ghidra project image differs from the pristine ELF in bootstrap bytes.
The inspected error functions, constructor and translation tables were
compared byte-for-byte against the pristine image before catalog generation.
No client patch or live memory change was made.

Saved Cockatoo and Olive traces from the strike trial validate the lookup.
Small decoded results live in `progress_logs/evidence/20260914-client-errors/`;
raw traces and game assets stay local. Regeneration commands are in
`tools/README.md`.


## Read-only LLVM-compatible transition snapshots

`tools/rpcs3_transition_state.py` reads the following bounded v1.24 fields via
PINE. It requires the expected Linux emulator PID (checked against the Unix
socket peer) and the known executable UUID, and never pauses or attaches a
debugger. Owner-run polling can retain a reason that the BAP trace lacks.

| Source | Address/offset | Meaning established by the writer |
| --- | --- | --- |
| Controller | pointer at01abc89c |340194 singleton accessor|
| Controller |+118 signed32|current stage, getter355d1c|
| Controller |+128/+12c signed32|accepted pending stage/error, stores356120/128|
| Error latch |base01abffc8,+2 signed16|most recent535ee4 error input|
| Error latch |+8 u64,+44 u32|raw timestamp and update count|
| Error latch |+40 signed16|error copied while processing latch,536108|
| Copied diagnostic |01aa9400 u64|raw diagnostic timestamp|
| Copied diagnostic |01aa9408/940c signed32|stage before transition / numeric error|
| Copied diagnostic |01aa9410 u32|dialog hash for error|
| Copied diagnostic |01aa9418..942f|three opaque64-bit diagnostic words|

The copied diagnostic writer is344af4 (stores344c0c..344c24), called from
355d54 only on the error-reporting path. It is not a history of every normal
transition. Zero-initialized or unchanged globals must not be treated as a
new failure; compare samples/timestamps/counters. Pending fields can reset
quickly. The latch is written through the state-bit32 recovery path, not every
world error. The timestamp clocks/units and diagnostic word meanings are
left raw. Double-read stability reduces torn observations but cannot make a
non-pausing sample atomic or ensure short events are caught.

The existing RPCS3_D1_TRACE path is interpreter-only and is not an alternative
for an LLVM-required trial. Static provenance and exact writer anchors:
`progress_logs/2026-09-17-transition-memory-sampler.md`.
