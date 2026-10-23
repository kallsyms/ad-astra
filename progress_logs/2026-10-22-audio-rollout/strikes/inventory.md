# Strike audio rollout intake — October 22, 2026

All **14 ordinary Director strikes** have a staged primary recording, installed presentation identities and a disjoint implementation file list in [inventory.json](inventory.json). Implementation remains held for the coordinator’s completed canary review. This intake made no production changes or native launches.

**29 complete audio/video filesets** occupy **3,046,598,646 bytes** on `a3950x:/tmp/d1-strike-audio-sources-20261022`. Each retains audio140, an untrimmed video stream at 360p or below, metadata, SHA256s, probed durations and six deterministic overview frames. All 14 primary contact sheets were reviewed for route and ordinary boss context; that sampling does not establish continuous coverage or exact cue timing. Thirteen strikes have a staged independent secondary; the Shadow Thief preview could not be acquired and remains a labeled URL candidate.

| Strike | Ordinary node | Primary recording | Context/version qualification | Staged secondaries |
| --- | ---: | --- | --- | ---: |
| blighted-chalice | 335 | [wxIokoKtOTI](https://www.youtube.com/watch?v=wxIokoKtOTI) (776s) | Original TTK-era; exact patch/card unverified | 1 |
| cerberus-vae-iii | 302 | [DsjkZGQxn0g](https://www.youtube.com/watch?v=DsjkZGQxn0g) (1584s) | Explicit PS3; TTK weapon; edited intro/outro | 2 |
| devils-lair | 299 | [37Fs0kUmcK0](https://www.youtube.com/watch?v=37Fs0kUmcK0) (577s) | PS3 uploader; recording patch/voice unverified | 1 |
| dust-palace | 301 | [5QarYOwCsmE](https://www.youtube.com/watch?v=5QarYOwCsmE) (821s) | PS3 uploader; recording patch/voice unverified | 1 |
| echo-chamber | 294 | [hW721RU7giI](https://www.youtube.com/watch?v=hW721RU7giI) (1452s) | Original TTK-era; exact patch/card unverified | 1 |
| fallen-saber | 285 | [M9zwPTjPjtg](https://www.youtube.com/watch?v=M9zwPTjPjtg) (1236s) | Original TTK-era; exact patch/card unverified | 1 |
| nexus | 306 | [ZkvKLTZVClw](https://www.youtube.com/watch?v=ZkvKLTZVClw) (660s) | PS3 uploader; recording patch/voice unverified | 1 |
| shadow-thief | 305 | [4ts2kKx5A60](https://www.youtube.com/watch?v=4ts2kKx5A60) (644s) | PS3 uploader; recording patch/voice unverified | 0 |
| shield-brothers | 291 | [33TU-Fjgnsc](https://www.youtube.com/watch?v=33TU-Fjgnsc) (1384s) | Original TTK-era; exact patch/card unverified | 1 |
| summoning-pits | 304 | [bsiQOcja7-o](https://www.youtube.com/watch?v=bsiQOcja7-o) (610s) | PS3 uploader; recording patch/voice unverified | 1 |
| sunless-cell | 288 | [ETfPdyxnD34](https://www.youtube.com/watch?v=ETfPdyxnD34) (906s) | Original TTK-era; exact patch/card unverified | 1 |
| undying-mind | 303 | [CRiQ0OotXsA](https://www.youtube.com/watch?v=CRiQ0OotXsA) (1050s) | PS3 uploader; recording patch/voice unverified | 1 |
| will-of-crota | 300 | [9i3btfPN3WI](https://www.youtube.com/watch?v=9i3btfPN3WI) (899s) | PS3 uploader; recording patch/voice unverified | 1 |
| winters-run | 307 | [FJrs0Cdxd1M](https://www.youtube.com/watch?v=FJrs0Cdxd1M) (887s) | PS3 uploader; recording patch/voice unverified | 2 |

July 2016 upload dates do not prove recording dates. Positive installed-media matches can qualify particular audio; absent matches cannot establish missing VO. Pre-TTK secondaries retain older Ghost performance and possible wave/choreography differences. The Chalice secondary explicitly labels a quest. SIVA, Dawning, Destiny 2, Taken and special-difficulty variants remain outside ordinary policy unless separately labeled. The primary Lair PS3 recording begins in Refinery; loading/Rocketyard context must use the original hardware evidence and separate longer secondary. Shield Brothers includes creator introductions and a later orbit segment.

The October 17 pass supplies **53 narrative controller intents**, joined in the existing [source fixture](../../../v2/internal/bap/testdata/strike-presentation-source.json) to configuration hashes, sequence resources, audio descriptors and English string banks. The JSON also inventories each full primary registry and authored parameter choices, beyond that cue subset. Empty/null objective bindings do not establish missing speech. Actual soundbank/media joins come from the asset owner’s focused bundles; string banks and audio soundbanks are distinct identities.

**Original retail presentation authority is established for Devils’ Lair only in this intake.** The [capture review](../../2026-10-18-presentation-capture-regressions/devils-lair-review.md) preserves the two hardware pcaps, exact startup/trash boundaries and unresolved wave music/stops. Other strikes retain their source-supported implementation and accepted core gameplay evidence, with no claim that private-server traces are a retail audio oracle. Nexus has one separately accepted audible arrival corroboration; subtitles/fade timing and whole-strike audio remain unaccepted.

The asset owner reports all 14 first-primary scans and installed bank/media/controller joins complete, with compact artifacts under `progress_logs/2026-10-22-audio-rollout/assets/strikes/<kind>/`. Bulk files remain under `a3950x:/tmp/d1-audio-rollout-20261022/strikes/<kind>/`: `mission-bundle.json.gz`, `mission-matches.json` and `scan-receipt.json`. Decoded references share `/tmp/d1-audio-rollout-20261022/strikes-all/wav`. These are candidates, including shared stems and alternative controllers, rather than detection passes or recovered triggers. Each worker must inspect positive matches with nearby frames, compare the second recording where available, then use actual registered-runtime feedback before refining policy.

On-demand frame access preserves source-media seconds and writes a separate hash-keyed window, leaving the overview immutable:

```sh
ssh a3950x 'python3 /tmp/d1-strike-audio-sources-20261022/source_context.py --source ZkvKLTZVClw --times 120 121 122'
```

The JSON response identifies `contact.jpg`, individual frame hashes and requested source times. Audio/video are untrimmed with media origin zero; codec priming and frame quantization remain qualified. Echo secondary `v6CfRhPcgeE` has a 0.85-second audio/video total-duration difference, with both streams starting at zero; use their common paired interval without inventing an internal offset. A fingerprint offset is neither audible onset nor an engine activation timestamp.

Each worker exclusively owns its per-activity JavaScript, definition, Go activity/effect/population files, tests and new per-kind fixture/report paths listed in the JSON. Existing ownership hashes were checked, with **zero collisions**. Devils’ Lair additionally owns its effect/entry command files and retail presentation test. Shared presentation tables, common scripts, installed registries, central fixtures, runtime and writer helpers remain coordinator-owned. Workers return proposed shared entries in their own `shared-presentation-patch.json`; the coordinator integrates them serially.

Intake verification passed JSON/reference checks, all 14 ordinary nodes, the 53-cue total, exclusive file existence/hashes, source duration agreement within 0.5 seconds for 28 filesets and one explicitly retained 0.85-second tail exception, 174 sample records and SHA256 completeness. No implementation correctness, whole-recording listening, native audio parity, commit or push is claimed.
