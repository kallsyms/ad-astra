# Event-driven music reconstruction — October 22

This pass uses the events visible in qualified recordings to select practical
music triggers in all 14 ordinary Director strikes. The goal is a defensible
implementation without waiting for recovery of every original callback. It is
not a claim of complete retail timing or audible parity.

Each policy combines three independent kinds of evidence:

1. Installed configuration and native code establish the controller, valid
   choices, playback ownership and transition behavior.
2. Recorded gameplay and matched audio constrain the encounter phase and
   plausible initiating event. A second recording helps distinguish progress
   from a fixed delay; it does not automatically identify the exact trigger.
3. The registered mission runtime, projector and selected-account writer test
   that the inferred policy actually executes, survives recovery and preserves
   gameplay. Synthetic runtime time is never treated as video time.

## Policies

The rows below describe the selected policies. Exact evidence, alternatives,
source versions, tests and unused choices are in each linked report. Numeric
arguments are authored allowed-choice masks, not ordinal wave numbers.

| Strike | Selected event anchors | Important evidence or limit |
| --- | --- | --- |
| [Devil's Lair](devils-lair/README.md) | Preserve captured Refinery progression; live earned Walker; qualified Sepiks; terminal cleanup | Walker controller changes shared State and has no waveform of its own. Sepiks's native intro and loops explain repeated passages without repeated starts. |
| [Nexus](nexus/README.md) | Entry defenders cleared and Sekrion allocated; existing late reinforcement transition; boss terminal | Masks 2→4 preserve sequence age. Cancellation and same-epoch respawn must restore a previously stopped controller. |
| [Undying Mind](undying-mind/README.md) | Earned upper ascent; cleared entry plus boss trigger; boss terminal | Native secondary event selects ending music. No invented ending mask or server fade timer. |
| [Cerberus Vae III](cerberus-vae-iii/README.md) | Earned Valus encounter; boss terminal | Allowed mask 12 admits two authored choices; no unsupported health-based switch between them. Earlier travel/tank music remains unresolved. |
| [Dust Palace](dust-palace/README.md) | Fresh arrival; earned Palace/Overwatch; Cortex preparation; qualified Flayers console | Native choices and real writer ordering distinguish retained updates from a committed retry. Taken variant unchanged. |
| [Winter's Run](winters-run/README.md) | Fresh arrival; Ghost defense; earned Aksor release; terminal | A native 25-second introduction explains the later matched passage; it is not a new server timer. |
| [Summoning Pits](summoning-pits/README.md) | Ghost deployment; gate-wave completion; qualified Phogoth release; terminal | Authored spatial predicates associate Gatehouse and boss controllers. Waveform identity is weaker and remains ungraded. |
| [Will of Crota](will-of-crota/README.md) | Indoor encounter; outdoor encounter; earned Omnigul; terminal | Controllers have different secondary State and delayed-stop behavior. No guessed health escalation. |
| [Shadow Thief](shadow-thief/README.md) | Fresh intro; Warrens; first Taniks; Ketch/Walker/chase; final gate | Source volume predicates support mask changes. Only one qualified recording, so cross-recording confirmation is unavailable. |
| [Blighted Chalice](blighted-chalice/README.md) | Opening Pits encounter; third Husk cleanup; earned Malok; existing final-quarter attack phase; terminal | F11 masks 2/8/16/32. Late source trims distinguish an otherwise shared arrangement; the exact escalation trigger remains inferred. |
| [Shield Brothers](shield-brothers/FINAL.md) | Fresh intro; Hold; tank reveal and death; Narthex defenders; scan; second brother; joint phase; terminal | F11 branches include source-named tank/tank-defeated choices. No unsupported preparation branch added simply to fill travel. |
| [Echo Chamber](echo-chamber/README.md) | Fresh intro; earned northern deposit/door; accepted initial arena deposit; boss terminal | F11 separates lower and layered music. Other escalation branches are deliberately unassigned. |
| [FALLEN SABER](fallen-saber/f11/README.md) | Fresh approach; earned Warsat; bunker combat; earned boss; existing final weapon mode; terminal | F11 native transitions support a same-handle late branch. Final-mode timing is an inference, not a recovered health predicate. |
| [Sunless Cell](sunless-cell/f11/README.md) | Arrival; earned Taken defense and final cohort; Crypts combat; boss descent; terminal | F11 boss playlist owns its internal progression. The final defense escalation has lower-confidence timing. |

## Controller discovery changed the implementation

The original audio bundles concentrated on Family 5 sequences. A complete
family inventory found another music implementation in five newer strikes:
SABER, Sunless Cell, Shield Brothers, Echo Chamber and Blighted Chalice. A
music-name filter also missed `ms_pandora` and `ms_overlord`. Enumerating source
families and checking activity ownership was necessary; catalogue membership
alone would also include unrelated Court of Oryx music.

The [native contract](shared-f11-native/README.md) establishes Family 11's
complete vector of allowed-choice masks. It has neither a sequence marker nor
a playback clock. The selector reads every configured argument even when an
incoming vector is shorter, so an explicit `[0]` releases a one-parameter
controller; an empty vector is unsafe. Updates sharing an audio descriptor
retain its native playing handle while changing Switch values. A different
descriptor can restart playback even when the bank or waveform is identical.

The [typed implementation](shared-f11-codec/README.md) validates configured
arity, declared bits, exact controller identity and primary authority. The
five newer strikes use this path without also enabling the provisional legacy
Family 5 music. Distinct source-authored victory branches are selected where
available. Generic release is not assumed to play an ending. F11 state loss
also uses a different native reset value from inspected F5 secondary events.

## What the checks caught

- Nexus and Undying Mind could stop on an accepted interruption and fail to
  restore music after a same-encounter cancellation or respawn. Actual writer
  checks distinguish restoration from retaining an already-playing sequence.
- Shield Brothers could restart its finite intro after leaving and returning
  to the starting region. A legacy already-arrived snapshot could do the same.
  Fresh-admission ownership and real writer negatives now cover those cases.
- SABER's intro ownership could survive the first defense and a wipe, causing
  the intro to replay when retrying the Ghost interaction. Intro retirement is
  now separate from restoring ongoing encounter music. Chalice's observation
  restoration could also invent a finite ending for an older completed state;
  current terminal ownership now distinguishes that case from an earned ending.
- An empty F11 vector is not a reliable stop, despite being representable by
  the schema. Native configured-slot reads exposed the stale-mask risk.
- Older F5-only analysis missed the actual controller and stronger music
  matches in five strikes. The evaluator now keeps unsupported F11 feedback
  separate instead of applying F5 marker/argument rules to it.

Mission checks include withheld and stale prerequisites, duplicate inputs,
committed departure, interruption/cancellation, supported respawn and primary
replacement, checkpoint retry, completion and existing rewards. Music-removal
controls fail the music checks while the same gameplay path still completes;
successful gameplay alone is not accepted as evidence of music publication.

The broad integration run also exposed older test assumptions: not every
`encounter.activate` command spawns enemies, and arrival speech need not be the
last command when music refresh follows it. The
[shared-test reconciliation](shared-test-reconciliation/README.md) now checks
the exact allowed presentation additions, preserves the entire prior command
queue, and compares every other encounter-state field. It does not suppress
arbitrary music-prefixed effects or relax checkpoint/population requirements.
Two travel-recovery expectations also require the explicit music cleanup before
the existing route reconstruction. These were test-assumption corrections,
separate from the reachable presentation bugs listed above.

## Remaining limits

These are best-effort event policies. A strong waveform match identifies a
passage, not the original server callback. A reference's back-projected sample
zero is not necessarily audible onset. Shared media, intros, loops, stingers,
State-only controllers and masking all complicate attribution. An unmatched
window does not establish silence.

Some source choices remain unused because neither recordings nor static
context support a trigger. F11 observations remain explicitly ungraded in the
older acoustic compatibility scorer, even though typed publication and source
choices are tested separately. No audible playback, beat alignment, native
transition ordering or complete soundtrack coverage is claimed from the
offline checks. There was no RPCS3 run, commit or push in this pass.

Final combined validation and source receipts are recorded in the
[pass README](README.md). The [independent review](independent-f11-review.md)
separately records the five modern policies, native contract and corrections.
