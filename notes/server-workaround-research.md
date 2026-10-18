# Server workaround research, October 3

Scope: sections 2 and 3 of `progress_logs/code-review-2026-10-03.md`, against
commit `826f797`. This is research, not a change to serving behavior. Reproduction
and compact evidence are in
`captures/ps3/analysis/20261003-workaround-research/`; the chronological account is
`progress_logs/2026-10-03-workaround-research.md`.

## Activity liveness belongs to the transport

Native `00272570..00272628` compares the current clock with the activity client's
last successful send at `+de8`, using interval `+6bac`. If the interval has not
elapsed and flag `+0d` is clear, it skips idle request C0f. Successful C06 sends
at `00272bc4..00272c0c` update that same `+de8` timestamp. This directly explains
why sustained sensed traffic suppresses idle keepalive requests; it is not
specific to Guardian or its light-show script.

Guardian's paced status during C06 is therefore addressing a general transport
condition. A shared admitted-activity liveness policy should account for the
last successful outbound publication, rather than attaching an independent
timer to each mission. This pass does **not** recover the receive-timeout branch,
prove the historical 20-second threshold, or establish that empty S05 is the only
valid response. Preserve the current behavior until that replacement is tested.

## Incident layouts and interaction identity

Four hardware captures (June 16, July 28, July 30, July 31) were decoded using
the executable's descriptors, requiring complete consumption and zero padding:

| Event family | Reports | Compatible schema | Wire bits |
| --- | ---: | --- | ---: |
| 469, initial/join and respawn | 36 | `80802ddb` | 606 |
| 2934, short interaction report | 19 | `80800c87`, header only | 99 |
| 2805, target-bearing interaction | 22 | `80802f35` | 463 |

`80802ddb` contains the common incident header, a biased three-bit enum at
native `+18`, two player records at `+20/+48`, and a three-float array at `+70`.
All four observed respawns have decoded `+18=2` and tags 469/2952/174. The other
32 reports have `+18=0` or 1 and tags 469/2841/1623. This supports a structural
spawn/respawn decoder; meanings distinguishing values 0 and 1 remain unknown.
Registration/producer binding is still needed before treating descriptor-fit
alone as an exhaustive event contract.

`80802f35` contains the header, player at `+18`, a u32 at `+40`, vector at `+50`,
and u32 at `+60`. The June 16 `+40` values independently match the authored
placement/mission-target tokens already recovered in
[player interaction state](mission-player-interaction-state.md):

| Frame | Token | Target |
| ---: | --- | --- |
| 2637 | `6607d3fa` | Restoration ship |
| 3262 | `de0933db` | Restoration network |
| 55811 | `eaa339a4` | Warmind Sparrow |
| 57287 | `9742d95d` | Warmind ship amplifier |
| 57907 | `c9a2ca78` | Warmind coast amplifier |
| 59162 | `9df3a02e` | Warmind terminal |

Thus `+40` provides a useful target identity. The vector decodes to plausible
world positions, but whether it is the player's, target's or interaction's
precise position is unresolved. `+60` remains unknown. Another descriptor,
`80800d14`, consumes the same bytes as five u32s; consumption alone cannot
distinguish it. The vector and independent target matches favor `80802f35`.

The 13-byte form has no target field. Neither report should authorize a mission
interaction just from tag/length. Validate subject/player ownership, admitted
scene, expected target token and the corresponding sensed object.
`DecodeGhostInteractionReport` decodes both forms (2934 header-only, 2805
`InteractionIncident`) with padding checks. Warmind, Restoration and Dark
Within's legacy same-character path require the owning character and do not
explicitly check target tokens. Dark Within additionally accepts the captured
mixed-player form only after binding its exact authored token, authenticated
reporter, live admitted initiator and private controller's simulator ownership.
This does not relax generic incident ownership or establish the same contract
for public/world-owned objects. Dark Within keys each report by its producer
serial so an early report cannot consume the in-phase identity. See the
[paired diagnosis](../progress_logs/2026-10-17-darkness-implementation/shared-runtime/native-diagnostics/pair-candidate6-ghost-door-diagnosis.json).

The follow-up corrected the initial combat search: indirectly derived compact
schemas `80803021/80803023` consume all 689 event606 reports across the 22
standard capture files, with one ambiguous tail. Actor-key direction independently
matches 645 owned-kill and eight death reports. Type25 in the initially examined
`80800e70` was the wrong lead. Full event/schema binding, precision, victim-class
and XP semantics remain unresolved; type35's width is not established universally.
See [combat and checkpoint findings](combat-checkpoint-protocol.md) for the
layouts, ambiguity, native phase machines and reproducible audit.

## Resource ordering

In June 16, July 28 and July 30 main streams the first three outer C0c bodies
contain selectors 4, 0, 2 with the same account key. Later C0c requests repeat
selectors 0/2 for other account keys. These are nine-byte, identity-bearing
requests; treating any two as the same acknowledgement discards relevant data.
Selectors line up with the resource parent-page domains, but the native
subscription/readiness semantics remain unproved. The next replacement should
track decoded selector/key pairs and duplicates, not only a counter.

The Director announcement/configuration deferral still lacks a recovered native
precondition. A single TCP write cannot establish client-side atomic receipt of
a logical batch. Preserve ordered publication and test deliberate segmentation
when replacing this assumption; coalescing alone is not a protocol guarantee.

## Which seed values matter

Exact captured account/character suffixes are not a general client requirement:
the retail captures use different account keys, and current projection tests
pass with independently allocated accounts, characters and item keys. Default
DB opening creates no demo profile. Explicit local bootstrap paths still use
the local identity; this is separate from authenticated RPCN account allocation.
Runtime-key domains, referential integrity, uniqueness and durable watermarks
are real constraints. No arbitrary change to type bits or allocator stride was
validated by this research.

Legacy `titan-light8` provenance, `inventory_state_version`,
`showcase_seed_version`, and `fixture_runtime_key_aliases` still protect one-time
migration and collision handling. They may be relocated or renamed through a
migration, but deleting them is not cosmetic cleanup. The production declaration
`selectedCharacterResourceKey` is referenced only by tests; serving projection
does not need that constant. The obsolete captured-request log classifiers in `generated.go` were removed
in the October 4 cleanup.

The Guardian captured-key exception was repaired on October 4. Showcase assigns
`60000019d4579372` to Fatebringer; that key is no longer a weapon identity in the
Guardian adapter. The grant reuses only an owned matching Khvostov kind/hash,
otherwise uses the account/character-derived grant key. The durable receipt
prevents duplicate grants or re-equipping on retry. Inventory references use
the normal allocator instead of assuming slot93 is free. Pending publication
survives until investment and the acquired effect are delivered; ordinary
admitted traffic retries it. Behavior tests cover the Fatebringer collision,
publication failure and successful retry without another pickup cue.

## Other boundaries

- Guardian cue delays and Warmind wave-overlap predicates remain reconstructed
  mission policy. The new liveness finding does not explain those timings.
- Extra/Goal's client phase machines and independent start ticks are now
  recovered; Goal reference byte2 appears on a retail second reset. The October 4
  checkpoint repair retains that byte and removes cross-machine tick equality. Multiplayer wipe initiation and the timer bounds remain
  unresolved. The ELF contains a float pair ±63,072,000, numerically
  consistent with ±630,720,000 at 10 Hz, but no consumer link was recovered.
  Do not name these fields or change them based on that numerical match.
- Sepiks zero additional squad demand has a better basis than only trial AA:
  an independently enabled fixed actor is already present, and Walker's native
  pattern supplies a comparison. The general squad/fixed-actor allocation rule
  still needs recovery. Door argument triplets show repeated-command counters
  ranging up to71, rather than a small open/closed enum, but their concrete
  consumer still needs recovery. Completed generated Lair trials do not
  independently isolate each door write.
- History 673 already resolves to public flag `2c39ab77` / runtime `0b18`.
  Warmind history 617 already joins global `42cf25b4`; these were known before
  this spike. Their retail write predicates and history 708's meaning were not
  newly recovered. See [investment policy](investment-policy.md).
