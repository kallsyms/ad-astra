# Session-Reason and Public-Transition Client Errors

This note covers the v1.24 session-reason tables and the public-transition errors selected by world-controller predicate 36, plus predicate 37's default `mantis`. The machine-readable entries are in `tools/data/client_error_re/session_public.json`.

## Session-reason provenance

The three tables at `0x012f9ca0`, `0x012f9ccc`, and `0x012f9cf8` are renderings of one shared reason vocabulary for domain 0, public-primary, and public-secondary contexts. They are not independent local diagnoses.

`0x0035dd14` first reads the selected activity-slot state. Its reason-table path is available when the slot is state 31 and the session object has category 11 at `+0x8fe8`, or when the slot is state 35 and helper `0x00335940` supplies the reason. A zero reason is rejected before the table lookup. This makes the apparent reason-0 rows (`badger`, and the reason-0 aliases of `emu` and `koala`) unreachable through this translator in v1.24.

The category and reason fields have two generic setters:

- `0x00900344` writes category `+0x8fe8`, reason `+0x8fec`, event time `+0x8ff0`, a deadline at `+0x8ff8`, and clears `+0x9000`.
- `0x00900454` writes those current-session fields when the selected member is the current member; otherwise it writes the corresponding per-member fields at `+0x5fe8/+0x5fec`.

The concrete category-11 producer is the replicated activity-membership path at `0x0033b5f0..0x0033b734`. It reads a signed reason byte with `0x001dabb8` from member-record-relative `+0x248`, then calls `0x0090044c/0x00900454` with category 11. `0x00271604` reads the same byte and places it in an outbound member/session event, confirming that the value is carried through membership traffic. A second ingress at `0x0090d720` installs category, reason, and timestamp from an event record through `0x0090033c/0x00900344`.

Initialization and reset paths at `0x008f9c2c`, `0x008fa4d8`, and `0x00902d28` restore category `-1` and reason `0`. No local switch or immediate-value writer assigning meanings to reasons 1 through 10 was recovered. The only direct store to membership-record `+0x248`, at `0x00519c64`, is zero initialization in a constructor. Consequently, the following context and aliasing are proven, while the individual wire-subtype labels remain unresolved:

| Context | Reason mapping |
| --- | --- |
| Domain 0 | `badger` 0 (unreachable row), `otter` 1/2, `barracuda` 3, `basilisk` 4, `bass` 5, `beaver` 6, `bee` 7, `beetle` 8, `monkey` 9, `bat` 10 |
| Public primary | `emu` 0/9 (reachable as 9), `falcon` 1/2, `finch` 3, `fish` 4, `firefly` 5, `flatworm` 6, `fly` 7, `ferret` 8, `flamingo` 10 |
| Public secondary | `koala` 0/9 (reachable as 9), `krill` 1/2, `lamb` 3, `leech` 4, `lemming` 5, `leopard` 6, `lion` 7, `lionfish` 8, `lemur` 10 |

Thus `bee`, `beaver`, `beetle`, and their other-bank equivalents mean an authoritative replicated member/session termination reason rendered in a particular activity context. The client image proves the source and routing but does not name why reason 6, 7, or 8 was chosen.

## Public transition phase producers

`0x00350648` returns signed byte `manager+0x89`; `0x00350698` accepts values above 6. Predicate 36 at `0x0035eadc` dispatches phases 8 through 19 through table `0x012f9a90`. Every direct byte store to `+0x89` and every word/halfword store overlapping `+0x89` was audited.

| Code | Phase | Recovered producer meaning |
| --- | ---: | --- |
| `chinchilla` `0x0b6` | default | Defensive result for a phase above 6 but outside 8..19. No such producer was found. |
| `chipmunk` `0x0b7` | 8 | Selected activity-slice-set resolution cannot proceed. `0x00354144` maps resolver status 5/6; `0x00354e70` maps status 5/6/7. These mean invalid or missing backing/resource data, membership in set `+0x1154`, or recorded instantiation failure. |
| `clam` `0x0b8` | 9 | Matchmaking/controller slot 2 satisfies the failure predicate >3 after the special status-5 local-host fallback branch (`0x00354acc..0x00354d7c`). The inspected getter produces 0/1/2/3/5; a reachable status-4 producer remains unproven. `0x00340c08(2)` is a slot lookup, not goal member 2. |
| `chupacabra` `0x0b9` | 10 | Alternate-mode primary-public translator fallback. No phase-10 writer was found. |
| `cobra` `0x0ba` | 11 | Alternate-mode secondary-public translator fallback. No phase-11 writer was found. |
| `cockatiel` `0x0bb` | 12 | Configured timer expired while the resolved current session member remained in numeric state 10 (`0x00354980..0x00354ab8`). The state-10 symbolic label is unresolved. |
| `lobster` `0x10c` | 13 | Selected slice ordinal is invalid, lacks its backing activity/resource entry, or reaches the defensive status-0 branch. |
| `lynx` `0x10d` | 14 | Selected slice ordinal is present in resolver set `+0x1154`; the set's higher-level policy name is unresolved. |
| `manatee` `0x10e` | 15 | Selected slice ordinal is in per-slice failure set `+0x1194`, which is marked after failed instantiation. |
| `cockatoo` `0x0bc` | 16 | Cached `Current.Peer.Owner` service identity differs from the live target public service identity. Static writer `0x00351014` and `progress_logs/evidence/20260914-strike-pair-live/identity-mismatch.json` agree. |
| `cockroach` `0x0bd` | 17 | Primary public activity slot state is above 8, the translator's error-state range. Predicate 36 tries the normal-mode session/slot translator first, then uses this fallback. |
| `fox` `0x0e4` | 18 | Secondary public activity slot state is above 8, the translator's error-state range. Predicate 36 tries the normal-mode session/slot translator first, then uses this fallback. |
| `llama` `0x10b` | 19 | Admission lacks a usable public target membership/session reference: the backing object is absent, or cached/live identity references cannot be resolved or matched. This semantic label is inferred from the bounded branch set at `0x00350cd8`. |

`ResolveActivitySliceSetStatus` at `0x0014db90` supplies the phase-8 and phase-13-through-15 status vocabulary. Status 5 is invalid ordinal, missing backing activity, or missing resource-table entry; status 6 is membership in `+0x1154`; status 7 is membership in failure set `+0x1194`.

Phase 10 invokes `0x0035dd14(1,0,session,1,out)` before `chupacabra`; phase 11 invokes `(1,1,session,1,out)` before `cobra`. Phase 17 and 18 use the same primary/secondary banks with translator mode 0. The complete direct and overlapping-store audit found no phase-10 or phase-11 producer, so those two upstream triggers remain reserved, indirect, or unreachable in this image.

## Predicate 37

`mantis` `0x10f` is not a public phase. Predicate 37 takes the requested dependency mask at `param+0x28`, removes bits reported satisfied by `0x008c0e70(...,2)`, and restricts the result to the lower 23 bits. No remaining bits means success. A missing transport/session object at `0x0034b448(2)` holds rather than fails. With the object present, `0x0034c19c(2,remaining)` runs callbacks for bits 0, 8, and 3 while the manager is in states 6 through 9; predicate 37 emits `mantis` only when lower-23 dependency bits remain afterward. The names of those three dependency bits are unresolved.
