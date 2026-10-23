# Fist of Crota204 — October23 second offline pass

No production or test changes. The fresh exclusive source still matches all3,820
immutable seed files. This pass improves the source qualification and documents a
remaining retail ending-timing discrepancy; it does not claim complete retail
reconstruction. The leased current note is `notes/fist-of-crota-mission.md`.

## Scope and intake

Read AGENTS, the mission skill/worker prompt, mandatory second-pass contract,
current reconstruction/presentation/native semantics notes, rollout retrospective,
both October22 review lessons and the prior Fist report. Four falsifiable content
questions were written in `hypotheses.json` before implementation. Their outcomes
are in `outcomes.json`.

Only ordinary204, scenario `80cb8036`, activity `cf0e39ac` / Story `648999f4` is
reviewed. Heroic205 is separate. The installed card is level10; original2014
level24 footage and guides qualify order, not exact installed-version counts or
callbacks. Blast16/map2 → Refinery152/map19 → Grottos120/map15 remains the route;
Forgotten Shore88/map11 is not Refinery.

The complete selected inventory remains62F1/46F2 and15F5, with no selected
F6/F11/F40. The wider493-row population inventory remains20 used,89 ambient,
64 variant-only and320 unresolved. `scope-inventory.json` reconciles those
inventories with the fresh15-controller audit. Declarations, positive demand,
allocation, actor visibility, death and consumed quota remain separate. This pass
uses no scalar-only capture absence claim and does not interpret F1 field10
consumption as kills or replenishment policy.

## Discriminating findings

**FC2-Q1 — exact prerequisites and local presentation.**
`audit-source.py` re-reads all15 scoped F5 configurations at initializer count
+0x4c, pointer+0x50, mode byte+0x54. Relative prerequisite records begin at
initializer+0x60+pointer. `sequence-source-audit.json` retains raw bytes/hashes.
Refinery warning `da7309d3:5:1` has count1/mode2 and reference `:58:7`;
Grottos warning `:5:2` and Bonzo `:5:5` both name `:58:9`. Global config
`80cc05f0` independently resolves that volume as `tv_grotto_start`, map-1, with
raw geometry in `prerequisite-volumes.json`. Similarly named transition volume
`:58:8` is a different source identity. The direct controller source does not
recover the exact server activation callback or justify moving the earned cue.
Two objective sequence wrappers still have null resources. Six Blast/nested SFX
controllers supply no newly qualified ordinary demand, and native FX can own
sequencing. No omitted cue was safely identified for a new server dispatch.

**FC2-Q2 — Bonzo conditional eligibility.** Exact `da7309d3:55:10` is
`hive_shore`, component `80800859`, config `80cc034e`, initializer328,
reference364 and explicit map15 at372. `conditional-predicate-source.json`
retains the full bytes and SHA256. It is used by Bonzo choices2/4 and ending
speech. This resolves typed identity; native truth evaluation and its transition
time remain unresolved. Current approach mask1/boss mask3 remain unchanged.
Choice4 still has no verified tree path, and Wwise State `556e3739` lacks a joined
producer. The earlier cross-bank Switch join rejection remains valid: common
Switch/value alone does not join Intro to Bonzo's bank.

**FC2-Q3 — ritual and passage.** New dense solo context confirms a living
Acolyte at328–330s after Blade appears324–326s, corroborating the existing local
ritual-approach alternative to quota exhaustion. A guide's all-Acolytes-dead
description cannot replace this direct observation. Sword use and visible
groups progress along the passage, but unseen rooms and native AI movement leave
early allocation versus later demand ambiguous. No new passage gate, arbitrary
delay or quota was introduced. Existing source placements, sword entity
`80cc0557`, fixed-life terminal guards and finite cohort generation policy remain.

**FC2-Q4 — Sardon adds.** Dense solo first-add and full boss context show damage
and living reinforcements but cannot map health-bar pixels to native quantized
vitality or prove allocation timing. [Prima's official strategy guide](https://primagames.com/eguides/destiny-signature-series-strategy-guide/expansion-i-dark-below/missions/fist-of-crota)
describes Thrall before a mostly Acolyte wave as more damage is dealt, and later
Acolyte appearances; it gives no exact10/5 wire thresholds.
[Gamer Guides](https://www.gamerguides.com/destiny/guide/dlc-the-dark-below/missions/fist-of-crota)
supports sword passage and orb approach ordering.
[CheatCC](https://www.cheatcc.com/guides/destiny-guide-walkthrough/expansion-i-the-dark-below-26/story-01-fist-of-crota/)
gives an approximate combined one-third-health reinforcement description. These
do not select a safe replacement for the documented finite10/5 reconstruction,
prove exact installed counts, or establish repeated demand. See
`guide-recheck.json`; the old native assisted trial crossed both stages together
and still does not prove their separate timing.

**New ending-timing limit and explicit chronological correction.** The prior
report's coarse608–613/~374 terminal windows described later end-of-fight
context. Denser review shows Sardon present602.5s and absent603s in solo IGN,
and present366s/absent366.5s in the harder three-player recording. Unchanged
qualified ending VO starts611.683s/374.770s, approximately8.3–9.2s later.
`ending-timing-discriminator.json` retains those bounds, the installed one-second
sequence trigger delay, raw direct Play action `369ae0d7`/bank `80cbe29b`
with zero ordinary/ranged properties, and decoded PCM onset above absolute300 at
0.04528125s. Neither this direct action nor leading waveform silence explains
the remaining gap. That does not prove absence of another native sequence,
queue, owner or gate. Acolytes remain alive and attack after Sardon in the
independent harder recording, rejecting a generic add-clear gate. The existing
terminal-earned ending cue remains best effort; no fitted7–8s timer was added.
No accepted historical artifact or audio match was rewritten.

## Viewing and reusable evidence

Reuse complete original files, PCM and audio matches from
`/mnt/nas/srv/tmp/d1-story-av-20261022/{media,assets}/fist-of-crota/`.
No whole-mission redownload, extraction or fingerprint run. Solo IGN
`MpdMuswhCN4` is original2014 level24 with no selection menu; independent
SelectButton `zEhQK8G1PeE` is a harder three-player run and qualifies ordering
only. Prior complete-playthrough review remains in the October22 report.

New windows are323 reviewed stills/294 distinct sampled positions in19 contact
sheets: IGN ritual318–334 at0.5s, passage350–422 at1s, boss470–614 at2s,
terminal600–614 at0.5s, first-adds488–508 at0.5s; secondary boss325–380 at1s,
terminal364–376 at0.5s. `viewing-frames.json` retains commands and every frame
hash; `viewing-review.json` records findings/qualification. Endpoint sampling
does not imply an exact retail event timestamp. Full stills/contact sheets remain
on NAS under this pass's `media/fist-of-crota`, not in tracked source.

## Checks, controls and handoff

Root granted one bounded build lane. Actual environment:
`GOMAXPROCS=2`, warm `/home/nickgregory/.cache/go-build`, own
`/tmp/d1-mission-second-pass-20261023/fist-of-crota/go-tmp`.
Commands run from exclusive `source`:

```sh
go test ./v2/internal/game ./v2/internal/bap -run TestFistOfCrota -count=1 -v
go build -o /tmp/d1-mission-second-pass-20261023/fist-of-crota/d1-v2-server ./v2/cmd/d1-v2-server
python3 /mnt/nas/srv/tmp/d1-mission-second-pass-20261023/assets/fist-of-crota/audit-source.py
```

Focused tests pass24 top-level/69 total cases,42.6s; plain build passes13.5s.
The lane was released before prolonged media analysis. `check-receipt.json`,
`focused.log.gz` and `build.log` retain results. The unchanged registered runtime
uses actual adapters, projection and successful selected writers, reaching one
completion and one Results command. Its10 presentation emissions are exactly
equal to frozen October22 `runtime-final-recovery.json`; no assertion/oracle was
rewritten. `runtime-second-pass.json` and `comparison.json` retain this proof.
Combat terminals in this driver remain declared decoder-boundary contracts,
not a new native trial or original retail capture.

Frozen200-observation audio evaluation is exactly equal excluding provenance:
eight qualified compatible VO emissions, one possible music binding with
unresolved action role,191 unresolved identities. Music eligibility/audible
playback is not newly graded. Prior actual writer music-removal/early-warning
controls remain historical controls, not newly rerun passes. Since there is no
new implementation, no mutation build was necessary. Fresh raw-source negative
controls reject lookalike F58:8, a name-based map11 inference and the old count
offset; see `source-identity-controls.json`. These qualify identity, not native
truth or playback.

`source-before.json.gz` and `source-final.json.gz` pin all3,820 unchanged files
against the immutable strike-final seed. `mission.patch` is empty and the NAS
changed-file bundle is empty. The leased current note is the sole existing-file
edit. `handoff.json` pins every compact report artifact and the note, with NAS
copies under `assets/fist-of-crota/durable-report`. No full repository archive,
RPCS3, native write, commit or push was performed. Root review is required before
the next assignment; build scratch is retained until authorized cleanup.
