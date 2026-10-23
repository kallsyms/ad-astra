# A Guardian Rises — second combined reconstruction pass

Ordinary initial-character mission, Director node161. Two missing content
producers are implemented: first-Vandal quota exhaustion selects captured music
mask31 and voice21, and Dock13's initial squad5 quota exhaustion requests the
missing gating squad7. These are finite quota boundaries, not personal kill
credit or a claim that every visible enemy is dead. No RPCS3, commit or push.

The [hypothesis ledger](hypotheses.json) records four questions written before
implementation. The immutable intake is the accepted strike final source at
`a3950x:/tmp/d1-strike-second-pass-20261022/integration-final/source`. Work and
checks used only `/tmp/d1-mission-second-pass-20261023/guardian-intro/source` and
its sibling `go-tmp`. The root granted the sole shared edit: the two added
Guardian capability names in `v2/internal/game/builtin_definitions.go`.

## New evidence and repairs

The previous report exported `NativeFields`, which contains scalar values but
omits the nested `SchemaFields[10]` consumption array. Re-decoding the complete
original messages with the existing `SquadState()` accessor recovered the
discriminators. The [bounded source export](capture-context.json.gz) retains
complete packet bytes, compound-frame indexes/offsets, timestamps and typed
observations. [Selected evidence](quota-discriminators.json) adds packet hashes.

| Content | Independent original evidence | Implemented boundary |
| --- | --- | --- |
| First-combat music and voice | `fc0e45a3:1:21`, frame1623 sequence77, consumed`[1]`; original1627 selects music31, original1631 starts `3c2f5ed5:5:21 seq_d_o3_10` | Current owned Breach24, admitted Started player, successfully published positive allocation, received matching generation and complete finite quota. |
| Dock intermediate enemies | `062dd95d:1:5`:2951 consumed`[1,0]`,2962 consumed`[1,1]`; original2966 requests squad7`[1,1,1]`, routing3/attachment2 | Current owned Dock104 and that individual initial squad's qualified quota. Initial_b6 is independent and need not finish. |

Original1623 also contains an independently decoded owned35XP kill: subject and
attacker both character`200000000ef35ec8`, victim combatant`f0b819f4`, bubble3.
Original2962 contains an owned20XP kill by that same character, victim`54cfab9c`,
bubble13. These corroborate the observed combat context. Exhaustion can also
include unsuccessful placements or retirement; the producers do not synthesize
those kills, XP, statistics, completion or rewards.

The Go ingress reuses `committedStrikeSquadSenses`,
`publishedStrikeCaptureAuthority` and `squadPopulationData`; the registered
Guardian script reuses `MissionCommon.observeQuotaClear`. No alternate quota or
recovery framework was added. Source generation/sequence admission remains
unchanged. The existing interrupted/respawn policy holds death-cleanup quota;
fresh eligible feedback can earn the content after respawn. Durable script
intent and the existing Guardian delivery plan own failed-write retry.

Music31 changes the existing allowed-choice vector and retains its activation
age. Voice21 initializes stopped and starts once; its actual serialized age
follows the original header-minus-one convention. The independently extracted
configurations for voice20/21 have zero prerequisite references; their exact
hashes match prior source extraction. [Config provenance](config-prerequisites.json)
and [block verification](config-integrity.json) retain the two small new extracts.
No speech FIFO, artificial delay, arbitrary music bit or actor group was added.

## Dense visual review and source closure

Reused both previously downloaded recordings and the complete source/audio
inventories in [the prior Guardian report](../../2026-10-22-story-av-pass/guardian-intro/README.md).
No whole-mission download, extraction or fingerprint pass was repeated.

New review covers123 samples: A first combat456–504s/2s, garage540–596s/2s,
Dock699–735s/1s; B first combat421–436.5s/0.5s. The
[viewing receipt](viewing-coverage.json) pins source files, sample grids and
individual frames. A is reused1fps material, so the2s grids have roughly±1s
sampling uncertainty; B uses the original progressive video. Bulk contact
sheets/frames remain on NAS at
`a3950x:/mnt/nas/srv/tmp/d1-mission-second-pass-20261023/media/guardian-intro/`.

A's subtitle appears on the sampled494/496s grids while leaving the first
combat room. B independently shows the same line around428.5–432.5s, but cuts
through the preceding transition around427.5s. That edit cannot establish wave
cadence. A's garage/Dock contexts show overlapping combat; visible bodies alone
were not classified as living/dead quota witnesses. Recording A is
[ZPjk3nulFu8](https://www.youtube.com/watch?v=ZPjk3nulFu8), uploaded2017-02-19;
B is [08xSOH_tZX4](https://www.youtube.com/watch?v=08xSOH_tZX4), an edited transcript
update uploaded2020-02-17. Platform and difficulty are not independently pinned
by these clips. Installed PS3 1.24 source and original hardware messages own
numeric identities and policy comparisons.

Fresh web review of the
[Destinypedia mission page](https://www.destinypedia.com/A_Guardian_Rises),
[Gamepressure walkthrough](https://www.gamepressure.com/destiny/a-guardian-rises/z368ad)
and [Gamer Guides walkthrough](https://www.gamerguides.com/destiny/guide/walkthrough)
corroborates route/dialogue context, without supplying wire identities or exact
wave prerequisites. Destiny2 New Light results were excluded.

The prior complete census remains scoped:65 F1,52 F2,67 F5,5 F6,17 F40 and no
F11. All candidate tiers, AI/placement/source joins and context groups remain
available in the prior inventories. This pass adds one positive F1 demand
definition and one F5 producer without changing any fixed actor, film,
performance, alternate speech, authored action delay or source population count.
The existing first-weapon19/23 grant/retry and film-owned soundtrack remain.

## Rejected changes and remaining gaps

- Immediate garage volume107 activation is still unsupported: it precedes
  squad76 demand by11.08s. A full previous-fixed-actor-clear rule is now also
  contradicted: actor75 remains explicitly nonretired at2058, before positive
  demand2059, while actor73/69 retire at2037/2053. A narrower subset or another
  eligibility producer remains possible. No wave was invented.
- Unconditional Dock gating at scene entry is rejected. Initial quota reports
  still carry gating7`[0,0,0]` at2926; only initial5's later exhaustion precedes
  positive demand. Initial6 exhaustion is a successful negative control.
- Environmental F5:36/38 are distinct positional effects with F44 source
  references. Their missing activation predicates remain unresolved; they are
  not additional Ghost speech or automatic replacements for F40 performances.
- Initial cue2mask3 and other previously declared local/context variants remain
  unresolved. No new live visibility, floor/camera alignment, audible playback,
  multiplayer, cold-server recovery or unobserved difficulty acceptance is claimed.

The original packet gap, video time and synthetic input time remain separate.
Minimally spaced native-shaped tests exercise transport/order safety, including
cleanup and failed delivery; they do not establish an instantaneous native
combat bound. The observed original preceding voice20 is much earlier than the
new voice21; this pass does not infer a general speech arbitration policy.

## Checks and handoff

Actual registered script, ingress, projector and successful selected writers:

- Original complete C06 seed-to-terminal inputs reproduce both missing outputs.
  Independent original S05 records supply voice identity/arguments and squad
  counts/routing. Writer publications retain music age and use a fresh runtime
  generation/seed for gating7.
- Controls cover pre-seed sparse quota, wrong generation, partial quota,
  alert/reference-only zero, duplicate sequence, unrelated initial6, unowned or
  uninitialized source, missing player and foreign scene. The foreign-scene
  fixture correctly receives the existing native scope rejection.
- Death cleanup remains held. Actual failed writes stay unacknowledged; a later
  duplicate input drains the frozen retry. Refresh/constructor retain the
  gating allocation, and distinct admitted primary replacement retains voice age.
- An exact old-routing mutation removes only the new ingress call. The same
  two fixed-oracle positive cases fail: voice21 stays stopped and gating7 has
  no demand. See [control output](quota-old-routing-tests.jsonl).

`GOCACHE=/home/nickgregory/.cache/go-build`, private `GOTMPDIR`, `GOMAXPROCS=2`:

```sh
go test -json ./v2/internal/game ./v2/internal/bap -run TestGuardian -count=1
go build -o /tmp/d1-mission-second-pass-20261023/guardian-intro/d1-v2-server ./v2/cmd/d1-v2-server
go test -json ./v2/internal/bap -run '^TestGuardian(Quota|AVExportVolumeRuntime)' -count=1
```

The complete focused cohort passes74 tests/subtests (44 top-level); the final
writer/export cohort passes10 (four top-level). The latter adds complete writer
logging to the same tested production source. The plain production build passes.
Formatting emits no paths; no-index whitespace review emits no diagnostics
(exit1 denotes the expected tree difference). No broad suite or staticcheck is
claimed by this worker; root owns coherent integration validation.

[Complete writer output](actual-writer-output.json.gz) and the
[final focused receipt](final-complete-tests.jsonl) retain actual results.
[Frozen audio feedback](frozen-audio-feedback.json.gz) still reports four
compatible reviewed A/B observations and955 unscored identities, exactly matching
[the prior-runtime comparison](before-frozen-audio-feedback.json.gz). The ledger,
coverage and evaluator are unchanged. Cue21/music31 improvements are established
by the original capture cases, not a larger aggregate audio score.

[Source pins](source-pins.json) identify exactly seven changed files over the
immutable baseline. [Exact patch](source.patch) and
[changed-file bundle](changed-files.tar.gz) are lightweight; overlay hashes match
the tested exclusive tree across all3,822 files. No whole-repository archive was
created. Temporary exporter Go files were removed from the final source; their
report-only source is retained as `.go.txt` or referenced from the prior report.
Owned scratch, media and evidence remain for root review; nothing historical
was removed.

Reusable lesson: a scalar-only sensor export can silently omit the actual
population discriminator. Inspect nested schema fields before calling a report
an alert-only transition, and qualify each finite squad independently rather
than replacing a missing wave with a room-wide all-clear rule.
