# A Hero's Return203 — bounded fresh second pass

No production, test, fixture, shared-code or notes change is warranted. Both
retained retail recordings corroborate the installed Tower/Speaker/Stranger
ending and its internal staged actors. Complete source coverage supplies one
placed F6 and no separate population or speech/music producer. The existing
owned-retirement handoff remains intact; no soundtrack cue, duration timer,
inventory grant or forced destination was added.

All30 focused cases /21 top-level tests and the plain server build pass. All
3,820 tested files exactly equal the immutable seed. This report supplements
the preserved [prior audit](../../2026-10-22-story-av-pass/heroes-return/README.md).

## Content questions and source

[questions.json](questions.json) records four questions before implementation
work: exact ending identity, film soundtrack ownership, natural handoff, and
current admission/writers. The first three concern actual content.

The installed successor is203, `cine_end`, hash `55173a82`, type `4d78882e`,
selector `0882f5dca80510ae90e2eb04`. Scenario80c3e004 (`cinematic_trv`)
retains checksums `a3198561/d56dca6e`, literal phase0/hash `721afe96`, and
the single applicable `5c6751f4:6:0` in map2/state1/slice17. Its name is
`cine_123a_end_phase.cine_123a_end._cinematic`; placed object80c3e018 joins
wrapper80c3e019/config80c3e01b. It is distinct from the earlier Black Garden
heart film and ordinary Tower gameplay.

[review-source-video.py.txt](review-source-video.py.txt) rehashes all57 complete
raw fixture spans and reparses the placed and unplaced same-name movie objects,
80c3e018/80c3e728. The [source receipt](source-recheck.json.gz) preserves the
unchanged independent fixture SHA256
`6110e16b92791dc92efe6833bd7a98afab3a3fe126f827583fedba0d180475ec`.
All five scene identity sets agree:0/8/16/24 have21 common sensors;17 adds one
F6. No F1/F2/F5/F11/F40 is applicable. Nested F59/F60 and the unplaced duplicate
name do not grant another film or music owner. Crowd, Stranger, rifle exchange
and ship choreography inside the film are not extra squad or pickup demands.

The first read-only audit script incorrectly selected a config by name-string
presence; the strict object parser refused it before writing a receipt. The
[refusal record](source-review-first-refusal.txt) preserves that result. The
corrected script uses qualified object tags, with no weakened parser guard or
production/fixture edit.

## Two retained ending recordings

[recording-provenance.json](recording-provenance.json) reuses both complete
Black Garden films and their existing acquisition hashes:

| Recording | Qualification | Fresh viewed ending window |
|---|---|---|
| [GamersPrey, B0yx2-zq4qQ](https://www.youtube.com/watch?v=B0yx2-zq4qQ) | Uploaded2014-09-16; older voice/build; two-player Results visible. |1545–1716 every3s:57 frames /3 pages. |
| [Ninja Pups, _aJQ8uTCbjc](https://www.youtube.com/watch?v=_aJQ8uTCbjc) | Uploaded2015-09-14; uploader explicitly describes Taken King/Nolan update; exact hardware/build unverified. |900–1049 every2s:75 frames /4 pages. |

All132 frames on seven contact pages were viewed; their hashes and exact
commands are in [viewing-coverage.json](viewing-coverage.json). Endpoints are
exclusive, and timestamps are sample bins, not native activation or retirement
ticks. No continuous audiovisual viewing, new full download, audio extraction
or waveform identity is claimed.

The older recording shows Results/Continue1545–1563, loading1566–1599, film
fade1602, the Tower/Speaker1605–1629, Stranger exchange1635–1686, ship departure
1698–1707, Earth1710 and black1713 before cutoff. The updated recording shows
MissionEnd900–932, film fade934, Tower/Speaker936–960, Stranger962–1018, ship
1030–1038, Earth/cloud1040–1044 and black1046–1048 before cutoff. Both visibly
present the same ending structure despite different Guardians and ships.

The [Destinypedia transcript](https://www.destinypedia.com/The_Black_Garden),
rechecked October23, independently describes the Tower speech, hangar meeting,
rifle exchange and cinematic departure. This corroborates content identity,
not a client callback, replicated actor count, actual item reward or exact
installed soundtrack.

Neither retained video shows responsive Orbit/Director UI after the fade.
Earlier Black Garden event labels saying ending film and orbit are qualified
here to the visible film/ship/Earth shots; they are not a responsive-UI witness.
No natural-duration timer or playable successor can be inferred from those
cutoffs. The prior custom-server Orbit evidence below remains separate.

## Retained native boundary and current tests

[retained-evidence-verification.json](retained-evidence-verification.json) is a
fresh read-only run of the prior verifier: all29 receipt/reference entries,
157 safe records,904 S05 record boundaries and the two C12 envelopes reverify.
Full typed field interpretation remains credited to the pinned
[October14 native review](../../../captures/ps3/analysis/20261014-black-garden-native-completion/ending203/independent-ending-native-review.json),
not a new full schema decode or retail capture.

That separate trial accepted actual Current17, player content2 Ready/Started,
movie Playing658, owned Started659 and newer Retired811, retired authority812,
terminal lifetime813 and natural departure818/823/827 to responsive Orbit.
The120.85s Started→Retired interval is an observation, not a server timer.
The ending adds no gameplay completion/award and preserves the prior earned201
completion9053 and its independently reviewed assisted-combat/reward limits.
The retained boot names the patched EBOOT whose bootstrap provenance is
[this manifest](../../patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json);
this pass does not establish an ELF hash from that boot receipt.

The granted build lane used `GOMAXPROCS=2`, shared warm cache and owned temp:

```text
go test -json ./v2/internal/bap ./v2/internal/game -run 'TestHeroReturn|TestMissionCinematic|TestNativeCinematicResult|TestScriptedDestinationCaptured' -count=1 -v -timeout=120s
go build -o <owned>/d1-v2-server ./v2/cmd/d1-v2-server
```

[checks-status.json](checks-status.json) records30 passes /21 top-level tests,
zero failures/skips and build exit0; the lane was released.
[test-scope.json](test-scope.json) separates six Hero-specific cases from24
shared cases. Hero checks source identity/full membership, five cold states,
real normal admission, exact owned retirement, foreign/stale/duplicate negatives
and frozen failed-retirement publication until ordinary retry. No201 completion,
quest claim or forced next destination belongs to this noncompleting adapter.

Shared repeated-C03 readmission tests select Hangar/Awoken. Their readiness,
failed/pending acknowledgements and ownership controls are not Hero-specific
native playback-continuity proof. Shared result and original-startup checks
also retain their own activity scope. This fresh seed tests the released shared
dependencies directly; no old private Hero overlay or new lifecycle framework
was introduced. No behavior improvement is claimed and no new mutation test or
raw whole-wire export was added; full unchanged test output is retained.

## Exact handoff

There are no non-report edits. [local-source-pins.json](local-source-pins.json)
compares the local Hero/source/shared dependencies to the tested seed.
[bundle-overlay-proof.json](bundle-overlay-proof.json) confirms all3,820 files
equal the immutable seed and verifies the empty changed-file bundle, SHA256
`10ac3ca430391f5a968f28818170b78234aaa7670de550802bdedbfeb9a9d129`.
The seed alone reconstructs this tested implementation.

Own scratch is `a3950x:/tmp/d1-mission-second-pass-20261023/heroes-return/`;
assets/media occupy the matching NAS namespaces. Scratch/temp/binary remain
pending root acceptance, with all earlier/new evidence and media preserved.
No RPCS3, commit or push occurred.
