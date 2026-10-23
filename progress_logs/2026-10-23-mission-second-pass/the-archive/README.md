# The Archive 186 — fresh content review and native repair regression

This pass adds a compact independent fixture and regression for both original
Archive repair-input pairs. It leaves production behavior unchanged. The fresh
source and recording checks do not identify a safe missing speech producer or
justify changing the existing repair attackers, four defense cohorts or music.

The [four questions](questions.json) were written before implementation. The
[hypothesis ledger](hypotheses.json) separates corroboration, rejected anchor
proposals and remaining evidence gaps. Ordinary186 remains separate from
heroic187; the accepted native completion history is unchanged.

## New content discriminators

**Access follow-up6:** denser review of both complete recordings separates
Access, door movement, the short follow-up and threshold travel. B287–288 has the
follow-up while the door has already been moving; A363–383 covers deployment and
door movement. Door geometry alone does not identify a full-open callback.
Re-reading config `80fe1595` finds a Hall `F55:41` prerequisite, not a speech5
predecessor. Its independent action has zero outer delay. There is still no
source-qualified endpoint input or combined5→6 owner, so neither held Access
nor later Vault Current is a demonstrated replacement activation.

**Core/warnings:** fresh 1-second B318–358 and A426–454 contexts distinguish
greeting, pre-core speech10, actual deployment, the combined three-part11,
warning12 and later response13. Configs8/10/11/12/17 all reference broad
`a7fdba00:F55:43` Vault ownership. They do not encode an F5 predecessor chain.
Controller13 has no prerequisite rows. Existing11 keeps its three native
actions, durations and 0.15-second inter-action delay fields. Independently
co-starting12/13 at deployment would add an unproved speech-order assumption.
A447–449 opens the equipment overlay; that visual gap remains explicit while
the immutable audio match supports warning12 at443.36–446.73.

A related source distinction is worth retaining: controller1's actual config
prerequisite is broad Academy `F55:39`. The separately named narrow
`F58:48/tv_vn05_010_s020` exists, but its name does not make it the config's
native prerequisite. Neither a broad eligibility predicate nor that unwrapped
volume recovers its activation. Both complete recordings still lack a reviewed
supported identity for1. This corrects the precision of the earlier gap
assessment without adding an unqualified Academy producer.

**Final music:** additional 2-second A680–750 contexts show continued combat
through the bank-qualified high-only support interval690.98–745.06, including a
live named boss by716–720 and surviving Reaver Vandal combat730–734. A death-only
music anchor cannot explain the earlier supported passage. First visibility
does not establish boss allocation time, so a more specific spawn/health gate
is still unproved. The existing earned final-cohort mask4 remains a disclosed
inference, with the same native occurrence age and own-bank ending. The
rechecked [Gamepressure walkthrough](https://www.gamepressure.com/destiny/the-archive/z268bb)
and [historical walkthrough](https://www.cheatcc.com/guides/destiny-guide-walkthrough/area-03-venus-26/story-14-the-archive/)
independently corroborate repairs before the late Captain-led cleanup; they do
not decode numeric demand or the music callback.

[Prerequisite review](prerequisite-review.json) retains thirteen re-read config
hashes, exact spans and relative-array references; every hash matches the prior
qualified export. [Action review](sequence-action-review.json) retains the
relevant native action delay/duration fields. These use the previously verified
manifest-selected resources and current native prerequisite semantics. No new
Ghidra session or whole-package extraction was needed.

[Viewing coverage](viewing-coverage.json) records154 new reviewed frames from
five bounded contexts in the existing complete IGN2014 and Visual Walkthrough
2016 recordings. Full media and new contacts stay on NAS; the
[prior recording inventory](../../2026-10-22-story-av-pass/the-archive/recordings.json)
continues to pin original video/audio/PCM, platform/version limits and full
earlier coverage. Sampling bins are not exact native onset times. No full video,
bank, decode or fingerprint scan was repeated.

The complete prior census remains qualified:353 F1 and50 F2 catalogue owners;
45 scoped Hall/Vault squads with39 used and six unresolved follow groups; four
independent fixed actors;327 distinct catalogue F5 controllers, no F6/F11/F40;
all30 narrative roots plus19 local wrappers,33 banks and43 decoded streams.
Possible groups and alternatives are not positive ordinary demand. Transport,
shared/public ownership, exact counts and the final fixed-Servitor census remain
separate limits; no blanket activation or enemy deletion follows from this pass.

## Exact original repair inputs

The new `testdata/the-archive-native-repairs.json` selects four unchanged C12
bodies from two tracked native captures:

| Repair | Complete original frames | Original interaction body SHA256 |
| --- | --- | --- |
| 1 |2434/2435 from `20261011-archive-repair1-controlled-vault-retry-native` | `356cb0a4153720591f47cc0545a5b8ccba14efea4e9e93db94d06e72f01374d0` |
| 2 |6408/6409 from `20261011-archive-wave2-repair2-native` | `963350ccc2923027c8b39e73acb346da876d410ec1472a2b099d4fd3aef3b9e4` |

The fixture records original capture paths, compressed/uncompressed hashes,
frame times and complete body hashes. Its native owner is
`2000000011f35ec8`; actual targets are `2a17e6ce` and `2a17e6cd`. These are client
inputs captured with the earlier custom server, not original retail server
output. Both source capture pins and all four exact body hashes were rechecked.

The new test earns deployment and repair admission through the registered
script and successful selected writer, then supplies these exact bodies to
`activity.input`. Original within-pair spacing is retained; successive pair
trials are10ms apart and are not registered to a recording clock. The other
repair's original pair cannot advance the current repair or consume its valid
callback; the correct pair advances exactly once. Duplicate delivery stays
silent. Five F1 owners survive repair1; six F1 and two F2 owners survive repair2
with unchanged generations, seeds and demand. Enabled fixed Vandal lives remain
independent of their zero-dynamic-demand parent category. These are published
allocation premises, not proof of rendered visibility or actual native combat
in this new trial.

Responses15/17 each reach the writer once. Vault music retains low mask2 and
tick10008; the repair does not select the later final branch or fabricate
warnings12/13 or banter19. No gameplay terminal, completion or reward is
manufactured by this fixture.

The first test setup incorrectly supplied a fresh empty authority core while
retaining an already-active script musicMode. It therefore lacked a published
music occurrence. The corrected setup earns its own deployment/music before
repair admission. No production recovery policy or independent input oracle was
changed to accommodate that fixture error.

## Validation and handoff

The only source delta is the new test and its compact fixture. Production
Archive files equal the immutable strike integration baseline.
[Source pins](source-pins.json), [exact patch](candidate.patch) and
[overlay proof](overlay-proof.json) identify the tested overlay. The NAS holds a
small `tested-delta.tar.gz`; no complete source snapshot was archived.

With a root-granted build lane, `GOMAXPROCS=2`, the owned Go temp directory and
the existing warm cache:

```
go test ./v2/internal/game ./v2/internal/bap \
  -run 'TestTheArchive|TestVenusMarsPresentationUsesInstalledControllersThroughActivityEffects' \
  -count=1 -json
go build -o /tmp/d1-mission-second-pass-20261023/the-archive/d1-v2-server \
  ./v2/cmd/d1-v2-server
```

The [focused log](final-tests.jsonl.gz) has223 passing cases and zero failures;
plain production build exits0. A subsequent logging-only expansion preserves
complete F1/F2 writer records alongside F5. Root authorized a final narrow rerun
for that exact archival change; its [final log](final-writer-tests.jsonl.gz)
passes three named cases, with zero failures. The complete
[writer output](writer.json.gz) retains108/138 population records and78/80
sequence records for repairs1/2. [Validation](validation.json) pins both test
versions and the logging-only boundary. Formatting and scoped diff checks pass.
Build leases are released.

The immutable qualified audio ledger again yields12 compatible supported voice
observations, five missing outputs, three unresolved music bindings and410
unscored identities in the [audio evaluation](audio-evaluation.json.gz). The
[runtime](runtime.json) is exactly equal to the prior accepted normal-flow
output, including population demands, presentation identities/order and Results.
This is corroboration; there is no production improvement to score against a
new deletion or old-policy control. The native other-token and duplicate
negatives are the new discriminating controls.

The missing activation boundaries for speech6/10/12/13/19, possible optional1,
environmental/device ownership and exact native music transitions remain open.
No FIFO, fitted timer, arbitrary music bit, new phase, quantity, task
acknowledgement or native gameplay acceptance was added. No RPCS3, account
change, commit or push was performed.
