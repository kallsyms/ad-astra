# 2026-12-02 — SIVA attachment and Aksis target attribution

The original Foundry episode 021 supplies a grounded miss. The original
activity stream has player incident 717 at frame 3003, R2-associated player
incident 1920 and header-only 843 at frames 3012–3013, and no qualifying
combat incident in the release window. The concurrent ground-charge sample
includes both a retired and reused handle and a second handle temporarily
absent from enumeration. A positive release or target attribution could not
be recovered from those samples. [Original wire audit](roi-raid-charge-ownership-observation.md) · [Curated receipts](roi-raid-native-charge-wire.json.gz)

The Foundry 717 query now asks for `244e6500`, observed on the held SIVA
child `817ec390` through component `817ec399`. The original `4d0ea064`
attachment also occurs on the cannon release child. The source-backed query
and reducer accept only the new identifier for that diagnostic. The sampled
current player, full query publication, timely echoes and restoration are
still required. The shared marker rejects with no change to a station, held
item or encounter. [Held attachment source](roi-raid-charge-lifecycle-source-v4.json.gz) · [Cannon release overlap](roi-raid-aksis-serving-reachability.md#cannon-and-applied-hit-findings) · [Probe](../../v2/internal/bap/roi_raid_foundry_station_probe_scope.go)

The seven containment vents each have a separate installed F4 controller
and one placement. The target publisher requests a bound-entity getter for
each selected vent and restarts allocations for the next round. Guard's C06
ingress accepts only selected live generations and current committed records.
The same record batch may contain both the positive and later explicit bound
dead observations. The reducer retains the original load, admission, join,
generation and sequence and clears the ledger on a new round. The target
observation supplies no cannon, projectile, charge consumption or progress.
The type 4 vent damage rule remains installed independently of the bound
object getter. [Vent ingress](../../v2/internal/bap/roi_raid_aksis_vent_input.go) · [Installed controls](roi-raid-aksis-source.json.gz) · [Damage source](roi-raid-aksis-impact-source-v2.json.gz)

The contact action18 registration selects `80802788` / GUID `62cd3df5`.
The native registry entry `019d51f0` and GOT entry `019b3488` resolve the same
`028fea60` runtime type. The start callback `004cb8a0` starts with its emitter's
object allocation at component `+2c` and looks for the linked interface via
`0030c5c0` → `00337fe0`. The missing-link branch skips dispatch. The dispatch
wrapper `00353640` reads an implementation at `+48` and context adjustment at
`+50` from the selected interface binding. The actual concrete method and its
association with a damage victim remain open. Four nonexecuted byte changes
reject in the read-only checker. They change the lookup call at `004cb8f1`,
missing-link branch at `004cb8fc`, dispatch offset at `00353654`, and registered
GUID at `019d51f8`. Regenerate the new artifact with
`roi_raid_aksis_impact_contract.py --dispatch-receiver` and the same private
image and vent/contact tags. [Exporter](../../tools/ps4/roi_raid_aksis_impact_contract.py) · [Exact witnesses](roi-raid-aksis-impact-source-v2.json.gz)

The optional read-only observer mode mirrors `00072050` under its native
fingerprint. `EntityRef+0` follows the bank and member lookup rooted at
`01a23898`. `EntityRef+4` preserves the full current owner handle. Both words
must re-read consistently with the original object lifetime. The sampled
charge, its resolved carrier and contact entity carry their own refs. For
Aksis's Current 72, the same observer uses independently sourced elemental
cannon and projectile component definitions. The two generic held-cannon
effects remain insufficient to identify the element. The observer never sends
these private memory readings to the serving adapter. [Observer](../../tools/ps4/roi_siva_carry_observe.py) · [Carry source](roi-raid-aksis-carry-source-v4.json.gz) · [Projectile source](roi-raid-aksis-projectile-source-v5.json.gz)

Tests exercise the actual selected-account C06 ingress and a decoded 717
query, including fresh same-batch vent chronology, first zero, wrong target,
placement, load, generation and join, unwritten selection, missing getter,
uncommitted records, duplicate receipt, mismatched attachment and no progress
from target evidence. The observer tests check full-handle reuse, a changing
lookup word and the independently recorded cannon and projectile definitions.
No new native gameplay was run in this lane. An ordinary unmodified-client
receipt linking the original carried allocation, charged shot or thrown
projectile, applied hit on the exact target and independent consumption is
still required. A grounded miss, type byte, contact child or F4 retirement
alone supplies only one part of that chain.

## 2026-12-02 — Original charge timer and retirement

The original dispenser charge `817ebbfa` owns an additional removal path.
Its graph `817ebc30` requires input 1 at least 1 and input 3 at most 0
before invoking kind 35 after an authored 0.2-second delay. The first input
joins to `817ec38b` via `817ec383` and `8165e3d2`. The native adapter
resolves getter `003f0450`, which divides remaining ticks by the authored
20-second duration and subtracts the result from one. Kind 35 reads the
same event component's owning entity and uses the enabled `+1e` flag to
call `0032e340` for that owner. The gameplay meaning of input 3 remains
unresolved. This independent timer route makes original allocation
retirement ambiguous until the throw and qualified damage have their own
matched evidence. Reproduce with the impact exporter's
`--dispenser-retirement` switch. The unchanged source matches the retained
export. Four in-memory controls reject a changed duration, retirement flag,
native owning-entity call, and resolved timer method.
[Timer, action and native consumer](roi-raid-aksis-impact-source-v3.json.gz)
