# The Silent Fang217 — fresh second offline pass

The implementation is unchanged. This pass corrects a source-classification
overclaim: the two withheld drop-B templates contain typed AI components even
though their squad placements lack explicit AI identity overrides. That absence
does not establish that they are non-AI props. Their ordinary activation and
selected identities remain unresolved, so both remain withheld. The earlier
[combined report](../../2026-10-22-story-av-pass/the-silent-fang/README.md)
is preserved, including its stronger wording; this dated correction supersedes
only that classification. The narrow current-note addition is the sole file
change outside this report.

The fresh scoped checks pass **41 cases / 19 top-level tests**, with no failures
or skips, and a plain production server build exits0. The complete implementation
tree is byte-for-byte the immutable 3,820-file seed. No new gameplay, audio
identity, retail callback or native acceptance is claimed.

## Questions and content evidence

[questions.json](questions.json) predates implementation work and records four
falsifiable questions. All concern content; no generic lifecycle matrix was
added.

| Question | New discriminator and result | Decision |
|---|---|---|
| Bridge Tracer Shanks / omitted ordinary groups | Dense frames in both complete recordings visibly corroborate Tracer Shanks. The wiki's exact three-Shank/two-Kings-Vandal claim does not join a source category to the visible actors. Raw three-tier placements distinguish the withheld Wanted identity from the ordinary candidates, but do not name its observed actor. | Do not activate `wanted_main_squad`, fit three actors to one category, or broaden all private groups. Exact Tracer ownership/count remains a concrete content gap. |
| Final Fang deaths versus surviving support | Both endings were sampled densely. Neither provides a positive identifiable living ordinary-support witness at mission completion. The guide's two named Captains does not establish which installed template/placement supplies each one. | Preserve the current all-required-category gate. Retail actor count and whether support is independently necessary remain unproven. |
| Fang speech staging | Confirmed-normal final combat includes the Fang chatter/Variks caption around371–384; the independent film has the same final-defense context. Ships, named actors and wave admissions are too close/occluded to distinguish a more precise callback. | Retain earned wave2-clear → wave3 admission as the documented best-effort context. No fitted delay, named-actor death trigger or speech queue. |
| Approach/trap producers | Fresh raw F5 configs reproduce approach1→F58:42, traps2→F58:28, escape3→F58:30. Dense trap footage independently shows the mine corridor and speech before the exit, consistent with the previously rejected exit→traps binding. No new reportable producer was recovered. | Preserve escape3 at the existing Breach exit and leave1/2 unresolved. A scene HUD, local volume, mine destruction or elapsed time is not a new ingress event. |

The reused full recordings are [A, TrueGameWalkthroughs](https://www.youtube.com/watch?v=2rxCi4CQSXI)
(uploaded2016-02-24, Guardian level32, difficulty unshown) and
[B, Midgley](https://www.youtube.com/watch?v=6N5wc9e62ac)
(uploaded2026-08-05, Director frame0.5 explicitly Level18 NORMAL, Guardian
level21). Upload dates do not identify the installed build. A reaches Results;
B includes the ending/countdown/menu but no Results. A's difficulty was not
upgraded from its character level.

The new [viewing receipt](viewing-coverage.json) records **230 sampled frames on
13 contact pages**, all viewed: B bridge110–190 at1s intervals, A bridge130–200
at2s, B final360–500 at2s, A final385–475 at2s. Endpoints are exclusive; these
are recording sample bins, not exact audio onsets or native clocks. Tracer
labels are visible around B137/151 and A152/162; these views do not establish
three simultaneous actors or their source sensor. No continuous-watch claim is
made. Full films, prior PCM matching and prior dense approach/trap contexts are
reused in place; no full-mission redownload, extraction or fingerprint rerun.

The [Destinypedia page](https://www.destinypedia.com/The_Silent_Fang), rechecked
October23, supplies the three-Shank/two-Kings-Vandal and two-final-Fang claims.
They are secondary content hypotheses, not installed actor identities or
quantities. [Prima's 2015 guide](https://primagames.com/news/destiny-house-wolves-silent-fang)
independently describes optional early combat, traps that can be avoided or
destroyed, and exterior ship reinforcements. The
[Gamer Guides table](https://www.gamerguides.com/destiny/guide/dlc-house-of-wolves/missions-6/the-silent-fang)
still gives Level26 for its lowest variant, whereas installed ordinary217 and
B's selected difficulty are18. Counts and eligibility are not transferred from
that historical table. Alias218 is outside this ordinary217 pass.

## Raw source correction and retained population limits

[audit-source.py.txt](audit-source.py.txt) rehashes and parses retained raw
payloads with the unchanged existing `package_encounter_graph` tooling. Its
[receipt](source-recheck.json.gz) covers35 raw tags,15 three-tier placement
groups and five entity roots. It does not re-extract packages or alter tooling.

| Placement | Template / typed AI component | Fresh raw finding |
|---|---|---|
| Drop-B `_squad[3]`, F1:23 | `80cc0d88` / `80cc0d8a` | AI definition class80801308, interface80cc0d8e, compiled80cc2d8d; placement has named-choice80802b15 only. |
| Drop-B `_squad[4]`, F1:24 | `80cc2b84` / `80cc2b85` | AI definition class80801308, interface80cc2b87, compiled80cc2d8d; placement has named-choice80802b15 only. |
| Drop-C `_squad[2]`, F1:30 | `80cc0d89` / `80cc0d8c` | Also compiled80cc2d8d; placement additionally has80801333 identity overrides `c1ef8f4c/c1ef8f4c/3e5cdec3/811c9dc5/811c9dc5`. |

All three roots have52 components. The presence of typed AI in both withheld
roots directly defeats the blanket non-AI-prop classification. Shared compiled
AI does **not** establish shared selected identity, ordinary activation,
materialization, living allocation or death. Missing placement overrides also
do not prove that an entity has no base identity. No guess about the missing
identity or the guide's second Fang is substituted for those absent joins.

The Breach Wanted placement independently carries template80cc0cd6 and identity
overrides `1d2fa1ac/1d2fa1ac/2be71fa3/811c9dc5/811c9dc5`; this is distinct
source data, not proof of a visible Tracer Shank or ordinary positive demand.
Candidate alternatives and difficulty tiers remain alternatives, not counts.

The prior complete inventory is retained:467 scoped F1/F2 registrations,13
required groups, nine selected optional Breach groups,12 transport groups,
eight unresolved intro/landing/bounce groups, the withheld Wanted group and
the two drop-B placements whose classification is narrowed here. The full
controller census remains1,947 unique controllers and no F6/F11/F40. The four
earlier bridge additions and all22 scene rosters are unchanged. Finite counts,
selected groups and wave ordering remain reconstruction.

[prior-native-context.json](prior-native-context.json) separately pins the
October13 custom-server correlation: final Fang F1:30 consumes at frame12681,
before support F1:28 at12802 and F1:29 at12830. That confirms the historical
policy execution, not retail necessity of support quotas. The declared positive
BODY preconditioning and subsequent real attack remain disclosed. It is not a
new run or a retail capture, and it cannot turn an occluded film ending into a
survivor witness.

## Presentation and checks

Fang5 config80cc0dc2 retains mode1 and F55:44; final dialogue6 shares that
prerequisite. Thus the prerequisite alone cannot order those two cues. Approach1
and traps2 retain native mode2 and their distinct local-volume predicates; an
early activation can retain age while waiting, so it is not a safe substitute
for crossing context. No new nearby event was invented.

Fixed Highway music8, its zero arguments, native ending/45s Stop, and the
existing earned Highway trigger are unchanged. Intro7, empty outro9 event
semantics, the shared State producer and precise audible activation remain
qualified gaps. A source controller or successful writer is not audible proof.

The granted build lane used `GOMAXPROCS=2`, shared warm Go cache and the owned
`go-tmp`, then was released. Commands and exits are in
[checks-status.json](checks-status.json):

```text
go test -json ./v2/internal/game ./v2/internal/bap -run SilentFang -count=1
go build -o <owned>/d1-v2-server ./v2/cmd/d1-v2-server
D1_FANG_AV_EXPORT_DIR=<NAS>/final-runtime go test -json ./v2/internal/bap -run '^TestSilentFangAVExportWithoutPresentationAssertions$' -count=1
```

The last export separately passes. Existing checks exercise actual registered
script/adapters/selected writers, source identities, distinct travel triggers,
partial/frozen delivery, finite quotas, prior optional groups, preserved
allocations, earned speech/music, completion, one award and Results. Constructed
C06/C12 inputs are not recorded retail attacks. No tests or fixtures changed.

[fixed-oracle-comparison.json](fixed-oracle-comparison.json) confirms complete
runtime and command JSON equality with the accepted prior `final-after` export.
The fixed audio ledger and coverage reproduce10 compatible outputs,3 missing,
11 possible bindings with unresolved action roles and218 unscored identities.
No PCM result or oracle was rewritten. There is no claimed behavior improvement
requiring a new mutation control; the prior wrong-escape control's aggregate
score limitation remains applicable. The raw typed-AI counterexample is the
discriminator for this documentation correction.

## Exact handoff

Only [notes/the-silent-fang-mission.md](../../../notes/the-silent-fang-mission.md)
changes, under the root's exact lease. [notes-qualification.patch](notes-qualification.patch)
is against the prior local note; [local-owned-pin.json](local-owned-pin.json)
records before/after hashes. Production, tests, fixtures and shared maps are
byte-for-byte unchanged.

The exclusive source remains
`a3950x:/tmp/d1-mission-second-pass-20261023/the-silent-fang/source`; NAS assets
and media are the corresponding namespaces under
`/mnt/nas/srv/tmp/d1-mission-second-pass-20261023/`. The
[bundle proof](bundle-overlay-proof.json) confirms all3,820 tested files equal
the immutable seed and a read-back-verified one-file note bundle:

```text
tested-delta.tar.gz SHA256
0e9b3fc6472b5b9ccbf2d543791f4ab94cfde28ce77e9ffe400b95666390dfcd
```

No full repository snapshot was made. Scratch/temp/binary remain pending root
acceptance; media and evidence are preserved. No RPCS3, commit or push occurred.
The missing actor/source joins and speech ingress producers are the next useful
discriminators; more generic recovery cases would not answer these questions.
