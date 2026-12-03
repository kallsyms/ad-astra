# 2026-12-02 — Foundry SIVA carry and boss attribution

The original build 56578 episode 021 captures ordinary Square and R2 in the
isolated no-AI asset trial. The forced spinner endpoint supplied the charge
spawn and the throw ended in a ground explosion. The normal-AI quarter trial
earned one deposit and reached physical `0.25`. Neither trial supplies an
attributed Vosik hit. [Charge observation](roi-raid-native-charge-observation.json.gz) · [Normal quarter](roi-raid-native-normal-quarter037-observation.json.gz)

## Full episode 021 wire review

The offline audit decoded the original BAP envelopes from the two complete
TCP streams. Their SHA-256 digests were
`9220de94df6dbf6efba5da5bb4e8ad5414e2ca70681dbf6a2893daf6ec3965d8`
for activity connection 001 and
`da1fce3c259072eb2d8c3295d8ac0b5c802fd6e0f056308a19e98c07eeb4c866`
for main connection 000. There were 1,384 C06 envelopes across the activity
stream, with zero C06 in each of the following receipt windows.

| UTC Unix seconds, start inclusive | Original client activity evidence |
| --- | --- |
| `[1796194603,1796194609)` | C12 native 717, frame 673 |
| `[1796195544,1796195549)` | C12 native 717, frame 3003 |
| `[1796195549,1796195556)` | C12 native 1920 and 843, frames 3012–3013, plus periodic C25 and C0f |

The four C12s decode in the maintained codec. The first three have player
payloads, and the last has the incident header. None carries a supported combat
payload. The one C25 in the release window is a 1,320-byte heartbeat on the same
30-second cadence as frames 2947 and 3052. The only C13 entity-index allocation
request appeared at initial admission, frame 137. No C14 or pickup/release-time
C15 appeared. In these windows the main socket carried keepalives and one
generated request/response pair. No packet-level world UDP capture was retained.
The server's current UDP receiver handles the initial peer/control channels and
supplies no raid reducer input for attached-world physics. [Curated receipt fixture](roi-raid-native-charge-wire.json.gz) · [Peer receiver](../../v2/internal/stun/peer_pump.go)

Echo Chamber's managed F4 charge has native `80800478` direct parent reports for
pickup, drop and repickup. The Siege adapter uses the same kind of report only
after publication of an exact F4 configuration, with current authority, positive
generation and response checks. Foundry's device event creates an autonomous
entity. No matching F4 allocation was published for it, and one forced F4
creation would create a different entity. The existing raid reducer selects
`held(event,"charge")` at impact. A future native throw bridge needs separate
in-flight state across the gap between carrier clearance and collision, since
the generic release path clears the held item. [Echo trace](../../v2/internal/bap/testdata/echo_charge_parent_cycle.json) · [Siege bridge](../../v2/internal/bap/roi_raid_siege_carry.go) · [Raid reducer](../../v2/internal/game/scripts/roi_raid.js)

## Read-only acquisition in ordinary play

The installed setter keeps the current carry descriptor at runtime `+490`.
Callback `660780` uses descriptor `+18`, `+20` and `+28` in its carrier lookup
through `325cb0` and `325d00`. The resolver can return the direct object
reference through `336440` or the entity owning the terminal linked accessor. The
observer verifies those native functions and the separate reset routine, checks
full current handles, and reports a carrier only after a stable component and
descriptor read. It also records the two held-child effects when owned by that
same Guardian. The shared charge contact source can create entity `817ec392`.
The observer records its source-identified event component `817ec3a1` if sampled.
That component supplies a contact lead without identifying the original charge
or the entity hit. [Ownership source](roi-raid-charge-lifecycle-source-v4.json.gz) · [Contact source](roi-raid-aksis-carry-source-v3.json.gz) · [Contact entity source](roi-raid-aksis-impact-source.json.gz)

1. Start the observer after ordinary admission to native Current 168, before
   pressing Square. Preserve the original BAP stream and action journal. Require
   a coherent sample with one exact charge component/entity resolving to the
   current Guardian. Where available, retain the held effects as a separate
   sample. Use full handles to distinguish reuse from the previous life.
2. Record the ordinary R2 action and the visible release. Sample the same exact
   charge if still present and retain any contact entity with its full handle.
   Mere absence can reflect enumeration or timing. An explicitly clear carrier
   shows detachment, which also occurs during generic cleanup.
3. Retain the live Foundry Vosik F2 `9248431d:2:50` generation and C06
   body/shield observations before and after the attempted hit, plus all
   incident traffic and the impact view.
   Avoid other damage in that interval. A shield change on the correct F2 can
   corroborate the target, while source attribution requires a native report
   that links it to this charge's release. Preserve a grounded miss as a control
   if one occurs during ordinary play.

Both offline BAP audits passed. Five signatures were checked against the
installed ELF. Four observer tests cover both native reference branches,
replaced object or accessor lives, a relative-link cycle and distinct empty and
static descriptors. Live reads during an ordinary charged throw are pending.
No serving logic, account or activity state was changed. [Observer](../../tools/ps4/roi_siva_carry_observe.py) · [Tests](../../tools/ps4/test_roi_siva_carry_observe.py)

### Generator trial 068–071, 2026-12-02

The observer used during the successful left-generator deposits read two
adjacent words starting at component offset 0x24. The first is the component
handle. The owning object handle is at 0x2c, four bytes beyond the old read.
The resulting empty effect lists cannot establish what the Guardian held.
The correction matches the independent live player/component resolver and
checks the exact full owner handle. A regression fixture puts an unrelated
word at 0x28 and rotates the owner's generation while retaining its slot.
After the left generator reached 100%, the corrected observer returned two
coherent, empty samples on the living Titan. Those samples were after use.
The native accepted-use receipts and physical generator readings are
independent of this observer.

On the same Titan life in right-generator trial 073, two coherent samples
observed source `8179f1e3` at component `69facb22`, owner `7cfb8345`.
Ordinary Square produced incident 107 at 1796236158029 ms. The personal
query and restoration attributed the deposit 469 ms later, bringing the
right generator to two quarters. The next coherent sample found no charged
effect. This establishes a usable Max Voltage cue for approaching a station.
