# Cross-destination admission audit

This is bounded loading/roster evidence, not packet parity or gameplay acceptance.
`comparison.json` contains 61 admissions from eight independent retail runs,
source hashes, exact connected slot rosters, response order, raw/typed initial
scoreboards, later raw scoreboard updates, direct before/after differences, and
ten actual-handler traces summarized with their full-file hashes. Later scene
record inventories remain in the hashed remote audits; this compact report
retains their record counts and scoreboard boundaries. Direct solo construction
is explicitly not a reconstruction of occupied retail rooms.

| Coverage | Independent runs | Scope |
| --- | --- | --- |
| City | May28 23:59:22, July30 22:23:58 | Two primary admissions, early scene publication, actual dispatch |
| Solo Tower | June8 23:17:01, June16 16:19:19, July28 12:24:04, July30 22:23:58, September11 21:45:10 | Initial ownership/scoreboard; actual dispatch June8 and July28 |
| Occupied Tower guests | June16 16:19:19, September11 21:45:10 | Nine admissions across two runs, 3–9 connected characters; current-state behavioral tests, historical host input not reconstructed |
| Moon | June16 16:19:19 and 17:22:47 | Two primary admissions and actual dispatch |
| Restoration, Dark Within, Warmind | June16 16:19:19 | Primary and auxiliary structural comparison; one independent run per mission |
| Patrol, Mars | July30 22:23:58 | Primary and auxiliary structural comparison; primary actual dispatch |
| Venus | July28 12:24:04 | Primary and auxiliary structural comparison; primary actual dispatch |
| Devil's Lair | July29 22:15:14 startup extract | Primary and auxiliary structural comparison; primary actual dispatch; no independent second strike run here |
| Other indices 164, 192, 190, 197, 39 | June16 / July30 | Reference-only observations; unsupported activities are not silently generated |

May City's extract and the earlier Guardian full-mission capture are one run.
The two September Tower connections are one run. September11 provenance was
checked against `capture_metadata.json`, `LOG`, and TCP SYN endpoints in its
pcap: physical PS3 192.168.1.195 connects to retail 172.97.56.156:30001 and
172.97.56.77:7501; local .196 handles intercepted HTTPS only. It is not the later
September13 generated multiplayer trial.

City's 243-bit board explicitly contains empty player statistics, totals and
team statistics, one admitted character, rewards clear and present empty
Unknown4438. Cinematic-only indices164/192 independently corroborate this
layout. Stories that initially load cinematics still have 23 player statistics
and 20 totals. The shared constructor now follows the authored activity category:
City changes 1565→146bits. Both City comparisons now differ only in the known
97-bit Unknown4460 block and original sequence, including raw bytes/extent.
All supported solo primary initial boards have that same narrow mismatch set.

Occupied Tower first streams start with current owners and reset scoreboards.
Their character sets equal connected membership masks, but vector order differs
from slot order. The generator preserves its existing slot order and does not
invent historical insertion order. Guest admission now starts its own stream
with the room's typed initialized board and current roster; duplicate joins
retain grants/sequence/revision, and later scenes retain room statistics/reference.
The room survives host promotion. No retail statistics, token, clock, roster or
ordering is seeded into server state. There is currently no Tower scoring
producer beyond initialization; nonzero retention tests exercise ownership,
not historical-counter reconstruction.

Seven actual-dispatch runs accept 30 inputs. Patrol, Venus and Lair accept 26,
25 and26 inputs respectively before an attempted input lacks the companion
world service lease. Their initial admission is comparable; later multi-stream
input reconstruction is incomplete. No authorization was bypassed. All ten
still first differ in response kind at ordinal 8: retail S01 vs generated S0b.
The harness now retires its world publication inside the virtual-time bubble.

Remaining unexplained fields are Unknown4460's required scalar/lifecycle and
host metadata/global predicate semantics. Historical inputs not reconstructed
include room history, counters, profiles, original bootstrap epoch and companion
world streams. These are distinct from corrected layout/ownership defects.
Unknown4460's shared reference belongs to the existing world, not the guest
service token; it remains omitted rather than fabricated. Native next-RE pointer:
808008d0/root011fe8b8+4460 →8080055b/root011f021c, required signed32+00 and optional
u64+08. Existing descriptor provenance is in the neighboring admission audit.

Commands, exact source manifests, checks and limitations:
`progress_logs/2026-09-27-offline-destination-admission.md`.
