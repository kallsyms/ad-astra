# Client Error Conditions: World Controller Predicates

This note describes the v1.24 PS3 default world-controller predicate evaluator at
`0x0035ead4` (body `0x0035eadc`) and its default-code table at `0x012f9c08`.
The evidence comes from the pristine `EBOOT.elf` with SHA-256
`e7f100b38bbaf6c23f71b390fdb103d31b427187c38dcfbd47e09c94c4a44206`.

The evaluator returns `0` for no condition, `1` while recovery should hold the
controller, and `2` for an error transition. It initializes the output code to
`-1`; on return `2`, the caller substitutes the predicate's default-table code
only if the predicate did not choose a more specific code.

## Predicate map

For predicate1, gameplay stage36 selects the older of the selected local user's
last digital-input change and last analog-stick category change. The updater
at `0x008b3b04..0x008b3b50` retains the maximum of that selection and the prior
combined timestamp, so the stored combined clock never regresses.
`0x008b373c` returns its age. Other controller stages select the newer input
timestamp. Consequently, stick-only movement can still reach the gameplay
inactivity limit. Restoration M's last recorded button release preceded its
Orbit return by approximately900 seconds despite movement17 seconds before exit.
See
[`the bounded audit`](../progress_logs/2026-09-17-restoration-inactivity.md)
for the original observation and provenance.

The digital comparison normalizes two prefix bytes, 21 button bytes at source
`+4`, and 21 unsigned pressure shorts at `+0x1a` to zero or one; it compares a
zero-filled 192-byte snapshot. This is not a restricted named-button mask.
The analog comparison detects changes between five dead-zone/hysteresis
categories for each stick. Held buttons, memory aiming and movement within one
stick category need not update the respective clock.

`tools/rpcs3_inactivity_probe.py` reads the selected user's digital, analog and
combined timestamps with exact executable, opcode, user, stage, process and
configuration guards. Use it beside the sole controller's genuine inputs and
confirm all three clocks advance. Short press/release pulses can be missed at
low FPS; actor displacement or requested input duration is not sampling proof.
Thresholds are read from the actual configuration in milliseconds. The effective
substate comes from `0x01abf3ec` only when `0x01abf3e4` equals2, selecting config
`+0x94/+0x98/+0x9c` for values0/1/2. No universal numeric default is established.

When clock-ready byte `0x01a1d670` is zero, the native code calls `0x00106618`
for a thread-local extended millisecond clock. The probe's explicit
`--input-clocks-only` mode can still observe native timestamp advances, but
current clock, ages and threshold predicates are null. It does not call a guest
function or substitute host time. The default mode retains the ready-clock
guard. These observations establish sampled input changes, not guaranteed
long-term inactivity prevention. Independent native spans and guards are in
`captures/rpcs3/analysis/20261009-client-inactivity/native-input-watchdog-contract.json`.

Dread's trial6 qualified one genuine-input interval using Square reload for
1.5 seconds, ordinary forward stick for 1.5 seconds and an L2/R2 attack for
0.5 seconds. The digital, analog and combined clocks advanced by 78,184,
80,000 and 80,000 milliseconds respectively from the guarded baseline. Its
selected user0/stage36/substate0 configuration contained a 60,000ms stage
minimum and 900,000ms inactivity threshold. These are observed trial values.
The cached clock was unavailable, so ages remained null. After18 accepted
rows the probe rejected a clock-ready race from1 to0; it did not bypass that
guard or complete the requested30 seconds. The compact native samples and
failure are preserved in
[`dread-input-feedback-qualified.json`](../captures/rpcs3/analysis/20261009-client-inactivity/dread-input-feedback-qualified.json).
This supports feedback checks around real input at safe spawns and between
combat bursts. Requalify after any rejected guard; no watchdog memory write
is required by this evidence.

`tools/rpcs3_gameplay_liveness.py` packages those feedback checks into a bounded
sole-controller diagnostic for short research intervals on a playable floor.
Each ordinary reload and alternating strafe must advance digital, analog and
combined timestamps. Exact guardian, process and Current-bubble loss, excessive
travel or repeatedly negligible movement stop the loop. Its per-port flock
excludes only another instance of this helper; the supervisor must stop it and
verify pad teardown before using any other controller. With clock-ready0 it
still supplies no age or deadline. Ownership, feedback and teardown tests pass;
native long-term inactivity prevention remains unvalidated.

| Predicate | Default | Native condition and useful observation |
| ---: | --- | --- |
| 0 | `0x010` | The current controller stage exceeded its configured timeout. Observe stage from `0x00355d1c`, elapsed time from `0x003565c0`, selected threshold in `0x00126e64`, player-state presence, and special-mode grace. Stage 28 selects Mongoose `0x011`; stage 32 has a fixed 600-second limit. |
| 1 | `0x012` | In stage 36, both the stage timer and selected-user inactivity timer exceeded their respective thresholds. Stages 23/27 use the user inactivity threshold at config `+0xa0` and select `0x013`. Observe stage elapsed, selected user, user elapsed, and platform-user substate. |
| 2 | `0x002` | A queued error-code latch contains a code while online player state exists. The predicate emits and clears the queued code; its `0x002` default is structurally unreachable. Observe `0x00356554` before it is cleared by `0x00356524`. |
| 3 | `0x091` | Global scoped-operation counter `0x01913bf0` is above zero. Its subsystem name remains unknown; the writers are `0x000bcb00`, `0x000bcdf8`, and `0x000bca80`. |
| 4 | `0x092` | Opaque platform gate `0x0007ddb0(0)` returned nonzero. Break on the gate and record its caller state and return; its subsystem was not recovered. |
| 5 | `0x040` Mulberry | Initialized global object `0x01b558f0` has enum value 2 at `+0xa8`. Observe initialization byte `0x01b559d8`, object pointer, and enum. The subsystem name remains unknown. |
| 6 | `0x08f` | A three-step platform/network readiness chain failed: cached CellNetCtl connectivity, global subsystem presence, or the subsystem object's `+8` and `+0x14` flags. Observe the two `cellNetCtlGetInfo` results and the two flags. |
| 7 | `0x090` Marionberry | Global platform/network readiness predicate `0x00119718` is false. This is distinct from predicate 15, which shares the code. |
| 8 | `0x11a` Raptor | Reported network MTU is below configured minimum `0x00126e74+0x24`, unless bypass byte `0x00126c74+0xe9` is set. Observe CellNetCtl result, reported MTU, minimum, and bypass. |
| 9 | `0x085` | The selected local platform user has no matching nonempty identity record in the seven-record user table. Observe selected-user index and each record's identity and `+0x38` user index. |
| 10 | `0x086` Buffalo | No different nonempty local-user record passes the record readiness/online predicate after resolving the selected identity. Observe the selected identity, candidate identity, and `0x00118d68(record+8)` result. |
| 11 | `0x088` | Active bank-0 session/property flags lack decoded bit `0x4`. Observe bank-0 object `+0x9028` before and after `0x008f6210`. |
| 12 | `0x089` Vulture | Explicit no-op; unreachable through this evaluator. |
| 13 | `0x093` | Explicit no-op; unreachable through this evaluator. |
| 14 | `0x042` Orange | Online player state exists while global platform/account state `0x01c18c50` is not enum 3. |
| 15 | `0x090` Marionberry | Initialized global object `0x01a1d6c0` is in enum state 2 at `+0x198`. This is distinct from predicate 7. |
| 16 | `0x0ac` Chameleon | At least one enumerated player/account entry is neither accepted by its type-4 predicate nor resolvable to a local index. Observe the entry, `0x00c66640(entry,4)`, and the index output from `0x000da374`. |
| 17 | `0x0ae` Weasel | Primary BAP connection slot 0 is not in resolved/connected status 3 while online player state exists. |
| 18 | `0x041` | An enabled player-state deadline at `+0x29b0` is valid and expired. Observe enable byte `+0x29a8`, deadline, and the network/system clock. The 30-second timer only throttles diagnostics. |
| 19 | `0x0af` Chicken | Activity-account result failure. Results 2..6 select Pig through Porpoise as described below. If no mapped result exists, false activity-account readiness at object `+0x41c` selects Chicken. |
| 20 | `0x00c` | Local activity/account identity is partially resolved: base and identity exist, first association lookup succeeds, second association lookup is absent. Observe the identity plus `0x002af24c` and `0x002af698` outputs. |
| 21 | `0x043` Olive | Feature bit 0 and online player state are present; virtual-owner lookup succeeds, but character/data readiness `0x004885c8` is false. |
| 22 | `0x009` | One-shot platform/session notification failure latch at object `+0xc2`; consumed and cleared on emission. The producer sets it for callback result branches 0..3 and 4. |
| 23 | `0x044` Pineapple | Bank-0 session state is absent/outside active states 4..10, or is terminal state 5/7, state 8 with `+0x8470`, or state 9 with `+0x8474`. |
| 24 | `0x046` Peach | Bank-0 requested lower-23 service bits remain unsatisfied and fail the live transport's prerequisite validator. An absent transport returns HOLD. Observe requested, satisfied, remaining mask, manager state, and special callback bits 0/3/8. |
| 25 | `0x045` Panther | In controller stages 26..33, bank 0 has a nonempty lower-20 connection-record mask while its current/generation indices are inconsistent; one branch also requires current-record `+0x140` bit 0. Observe mask, stage, indices `+8/+0x10/+0x5bcc`, and record flag. |
| 26 | `0x047` | Switch hole; unreachable through this evaluator. |
| 27 | `0x048` | Switch hole; unreachable through this evaluator. |
| 28 | `0x007` | Cross-bank identity mismatch: bank-1 target differs from controller target, together with a missing bank-0 active identity or a bank-0/controller identity mismatch. Observe all three 64-bit identities before recovery mutates them. |
| 29 | `0x008` | Identity mismatch is active and the activity-resource object is absent, or its `+0x128` bit `0x100` is set while both the `+0x5028` and final `+8` resource predicates are false. |
| 30 | `0x049` Prune | Bank-1 session state is 0..3 or outside 0..10. Reason category `0xb` may replace Prune with a code from `0x012f9ca0`. Observe state `+0x8468`, reason category `+0x8fe8`, and reason index `+0x8fec`. |
| 31 | `0x04a` Papaya | Bank-1 version of the service-prerequisite mask condition in predicate 24. Requested mask is controller `+0x20`. |
| 32 | `0x04c` Oxen | Bank-1 recovery failure. A secondary/bank-1 identity mismatch selects Skunk `0x04b`; a session translator or reason table may select another code. The recovery machine can return HOLD. Observe both identities, translated code, reason category/index, and `0x00536080` result. |
| 33 | `0x076` Bird | Queued replication diagnostic failure. `SetReplicationDiagnosticFailure` (`0x00895b84`) owns the flag/detail buffer, which the predicate copies into the transition diagnostic. |
| 34 | `0x077` Bison | The activity-resource manager has no active activity resource. |
| 35 | `0x078` Blackbird | Explicit no-op; unreachable through this evaluator. |
| 36 | `0x0b6` Chinchilla | Public-transition controller is active. Phases 8..19 use their specialized phase evaluator; any other active phase selects Chinchilla. Specialized phase codes and writers belong to the public/session-controller analysis. |
| 37 | `0x10f` Mantis | Bank-2 version of the service-prerequisite mask condition. Requested mask is controller `+0x28`; detailed Mantis catalog evidence is maintained with the session-controller family. |

Predicates 26 and 27 are not merely conditions that were not observed. The
switch jumps directly from case 25 to case 28, so both indexes return `0` via
the default arm. Predicates 12, 13, and 35 have explicit return-0 cases.

## Predicate 0 stage watchdog

The stage-to-threshold mapping is useful when instrumenting the controller:

| Stages | Threshold source |
| --- | --- |
| 0 | config `+0x00` |
| 1-2 | `+0x04` |
| 3 | `+0x08` |
| 4 | `+0x0c` |
| 5-7 | `+0x10` |
| 8 | `+0x14` |
| 9-10 | `+0x18` |
| 11 | `+0x8c` |
| 12 | `+0x90` |
| 13 | `+0x1c` |
| 14 | `+0x20` |
| 15 | `+0x24` |
| 16-17 | `+0x28` |
| 18 | `+0x2c` |
| 19 | `+0x30` |
| 20 | `+0x34` |
| 21 | `+0x38` |
| 22 | `+0x80` |
| 23 | `+0x84` |
| 24 | `+0x40` |
| 25 | `+0x44` |
| 26 | `+0x48` |
| 27 | `+0x4c` |
| 28 | `+0x50`, output Mongoose `0x011` |
| 29 | `+0x54` |
| 30 | `+0x58` |
| 31 | `+0x5c` |
| 32 | fixed 600,000 ms |
| 33 | `+0x64` |
| 34 | `+0x68` |
| 35 | `+0x70` |
| 36-37 | `+0x88` |

Every configured timeout receives another 1,800,000 ms when the online
player-state source is absent and 60,000 ms in the special mode reported by
`0x00334c04`.

## Predicate 19 result meanings

The result byte belongs to the activity-data/account object reached through
`0x01ab6384`. Setter `0x002a8704` writes only while the current byte is zero,
so the first failure wins.

| Result | Code | Native producer meaning |
| ---: | --- | --- |
| 2 | `0x0b0` Pig | No matching descriptor among 257 records for the requested type byte and 64-bit identity. |
| 3 | `0x0b1` Pigeon | Descriptor found, but requested subtable/request identifier not found among its six subentries. |
| 4 | `0x0b2` Pony | No requested destination record or free destination slot in the allowed range. |
| 5 | `0x0b3` Porcupine | Destination record identity differs from the requested source identity after copy/install. |
| 6 | `0x0b4` Porpoise | For descriptor state 3 with incoming flag bit 0 clear, the incoming sequence/ordinal is not stored ordinal plus one. Flag-bit-0 initial/full operations take the install/reset path and skip this guard. |

The three handlers at `0x0047dcc8`, `0x0047dff4`, and `0x0047e1c0` produce
results 2-5. Result 6 is written at `0x0047db64`. These meanings are based on
the actual lookup, allocation, identity, and ordinal branches; they are not
derived from the animal names.

Chicken and Chimpanzee have related wrapper checks outside the default
predicate. `0x003661cc` emits Chicken when the activity startup timer reaches
config `0x00126c54+0x20`. `0x003661ec` emits Chimpanzee `0x0b5` when the same
object's `+0x41d` version-incompatibility flag is set; its shipped dialog says
the Bungie account is incompatible with this game version.

The machine-readable entries, including confidence and address evidence, are
in `tools/data/client_error_re/controller.json`.

## Authentication/SignOn result family

The authentication family is a separate producer chain that also requests
stage `0x19`. State-handler table `0x018dca3c` drives context `0x01c18ab0`; its
raw result lives at context `+0x18` (`0x01c18ac8`). The state-2 handler at
`0x00c62b40` consumes the SignOn client result at `0x01aa8a2c` and propagates
the terminal result. `0x00c61528` converts that raw result to authentication
manager state/reason, and `MapSubsystemFailureToWorldControllerError` at
`0x00535cc8` converts manager reasons to UI errors.

| Code | Raw result | Manager reason | SignOn source |
| --- | ---: | ---: | --- |
| `0x079` | 0 | 8 | Boot flow became inactive with no result before manager ready state 3. A separate direct producer at `0x00368484` also selects `0x079` when its context `+0x15c` is at least 1; that field's role is unresolved. UI: Destiny servers unavailable. |
| `0x07a` | 8 | 3 | Decoded SignOn failure-reason enum 1. UI: account banned. |
| `0x0a5` Squirrel | 6 | 6 | HTTP response body was available, but the SignOn payload parser returned false. |
| `0x0a6` Swan | 7 | 7 | Decoded SignOn failure-reason enum outside the handled set 1, 4, 5, 6, 7, 8, 10. |
| `0x114` | 9 | 5 | Decoded SignOn failure-reason enum 4. |
| `0x0a7` Tapir | 11 | 9 | HTTP status 500, or decoded SignOn failure-reason enum 10. |
| `0x0a8` Stingray | 12 | 10 | Decoded SignOn failure-reason enum 5. |
| `0x0a9` | 13 | 11 | Decoded SignOn failure-reason enum 6. UI: this game version is no longer available. |
| `0x0aa` Stork | 14 | 12 | Decoded SignOn failure-reason enum 7. |
| `0x0ab` | 15 | 13 | Decoded SignOn failure-reason enum 8. UI: Destiny servers unavailable. |

The HTTP completion handler is `0x0028e2c4`; the response body parser is
`0x0028dbd4`, and the response failure-reason translator is `0x0028d8f8`.
HTTP status 500 is terminal Tapir. Statuses 503 and 509 select raw result 4 and
the retry state; other unsuccessful HTTP statuses select raw result 5 and the
other retry policy. Neither retry result maps directly to this ten-code error
family.

The binary exposes the SignOn failure reasons only as numeric enum values, so
the table keeps those values rather than assigning guessed server-policy names.
Machine-readable entries are in `tools/data/client_error_re/auth.json`.
