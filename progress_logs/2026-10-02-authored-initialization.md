# Authored primary globals and ambient music — October 2, 2026

Bounded offline follow-up to the public-handoff residency audit. No RPCS3,
client changes, runtime replay, commit or push. The existing dirty tree remains
intact. Durable decoded findings and provenance are in
`captures/ps3/analysis/authored-initialization-20261002/evidence.json`.

## Primary registration and initial values

Read-only native RE establishes scenario state+0x0c as the public-area flag:
00337364 follows scenario+0x34's8080060c/808006a8 arrays (12/60-byte elements),
003374c8 tests its byte, and002fd014 exports `in-public-bubble`.0033c9ac sends
ordinal/flag to001da8d4, which stores them at controller+0x5708/+0x570c.
0048ff28 uses that distinction for private/public membership capacity. This is
client ownership metadata, not a recovered server registration algorithm.
ELF SHA256c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8;
provenance: `progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.

For each verified Restoration/Dark/Warmind authored root, the four missing
primary globals are exactly the group1-only globals from private states
(maps2,15,19). Hundreds of other group1 globals belong to public states. The
collector therefore supplements only these three admitted story catalogs,
requires extracted `public` metadata for every scene, and retains source
`resource_groups`. Guardian, Lair, Tower and other catalog policies are unchanged.
The extractor supports metadata export generally; only the three roots whose
existing scenario SHA256s were verified were refreshed in this change.

June16 first primary1932/44769/54890 independently establishes registration
before any Current. Two timers explicitly receive the typed inactive authority
(min/max bounds and rate1); an empty/reset-only generic constructor is not that
state. The named Blast-transition respawn timer starts a300-tick interval at the
current mission sample. This is a documented reconstructed initial script policy;
its component descriptor is identical to the inactive timers except identity and
name. No recurring rearm scheduler is inferred or added.

The object-filter token4dc4ee04 is extracted from family4 component8080092e at
80cca3e3 descriptor0x334+0x34, named `obj_placement_ch4_m03._object`. Its matching
filter uses the typed80800952 predicate with the existing unknown enum0. Serving
looks up that authored token instead of duplicating a registry/token literal.
All four controllers have nil sensed schemas, so no C06 producer is authorized.
Shared ownership validation covers publication and delivery recovery; globals
already registered before local visits remain available to replacement baselines.
The Lair and story supplements now share one scene/global merge implementation.

The prior scenario+0x30 lead was checked and rejected for this purpose:
80cb8042/8062/8081 contain two named script resources each, but their referenced
configurations do not identify these registries. Enclosing timer placements are
AI/physics resources, including Havok data, not a recovered initialization script.
No interpreter or guessed native flag was introduced.

## Ishtar music

July28 target stream4/frame14213 and independent stream5/frame18890 initialize
`seq_ambient_music` for Venus map28 with Start0/Marker0 before owning Current224.
July30 stream17/frame32207 independently repeats this, preserving it at32343
and32585. Venus map4's identically named sequence remains stopped at29840,
30416 and32330; Mars placements also remain stopped. Shared class808026b9 and
script asset80aabc31 do not imply autoplay.

The new reconstructed policy is therefore limited to `venus_world`, map28,
state0 and the authored name `seq_ambient_music`, at first world registration
(including preload). Start0 denotes the world clock origin, not a packet sample:
native00c8d988 computes playback age from StartTick in owning-activity ticks.
00c8dd40→00c8e478 still establishes the stopped component default, and00c8e164
consumes a received marker change. The original producer script remains unknown.
Retained world authority wins on later preload, Current, refresh and re-entry,
including stop markers, nonzero start time, and source reference.

## Extraction and checks

Raw package sources remain ignored. Re-extraction used a7950x:

```
cd /dev/shm/d1-collection-pkg
./target/debug/examples/tag_meta /dev/shm/restoration-packages-20260917 \
  80cb8042 80cb8062 80cb8081 -v d1_ttk -p ps3 \
  --extract-dir /dev/shm/authored-init-20261002/tags
```

Additional referenced tags were extracted with that same command. The local
working directory is `.d1/runlogs/generated-acceptance-20260926/authored-init-tags/`;
existing verified raw scenarios/configurations are in `.d1/story-generation-tags`.
Read-only headless logs on a7950x under
`/dev/shm/d1-peer-parity-20260929/authored-public-*.log` cover the addresses above.
Those local paths are reproducibility aids; the durable JSON records all decisive
source hashes, decoded ownership and independently observed initial values.

Behavior tests exercise actual C0f dispatch/write for all three missions, typed
active/inactive state, C15 transition/refresh retention, actual companion
publication omission, missing/conflicting metadata and unrelated activity scope.
The existing failed-effect/replacement test now includes the private timer and
checks reset-before-replay and retained final stop. Existing C15 auxiliary
handoff tests now check active Ishtar preload music and retained stop/source/tick
through commit and re-entry; another-area publication confirms stopped default.
Python extractor tests passed14. Focused Go checks passed0.800s before final
full/race verification; exact final manifest/checks follow below.

Final source:1285 files, manifest
`.d1/runlogs/generated-acceptance-20260926/source-authored-initialization-verified-20261002-manifest.json`,
SHA256 `0ba25542980264bcb2f53db1cc039e9dcf971819347c5f4928ae7bc2c8d883c1`.
Every source entry was checked against local bytes; root independently verified
all entries. On the exact a3950x `check-peer-parity` snapshot:

- Full BAP: passed22.017s (`authored-initialization-bap.log`).
- Focused race (new initialization, replacement, Lair merge, public handoff):
  passed11.856s (`authored-initialization-race.log`).
- Focused behavior checks: passed0.800s (`authored-initialization-focused.log`).
- Supported offline auxiliary/residency audits and one-off independent decoding
  of all three initial filter predicates: passed1.614s
  (`authored-initialization-offline-supported.log`). The one-off test was removed.
- Python extractor tests14 passed; `git diff --check` clean.

Logs are preserved under `.d1/runlogs/generated-acceptance-20260926/`; durable
verification metadata accompanies `evidence.json`. The initial remote residency
attempt lacked ignored July strike fixtures; copying the verified local files
resolved that environmental failure without source changes.

The optional `TestOfflineScriptedStartupFromPriorState` still fails its strict
Dark packet comparison at `offline_startup_feedback_test.go:226` and231:
generated4 rows versus captured3, plus differences in the first three rows.
This is the previously classified clock/grouping diagnostic; it is not a new
behavioral regression. DarkJ's full mission through Orbit already passed before
this slice. Current semantic checks include
`TestStoryStartupRetriesObservedDemandOnOrdinaryTraffic`, the actual
entry-gate tests (plus the narrower optional prior-playing stage audit), and this slice's C0f global
initialization/retention tests. Future audit cleanup should separate optional
strict transport comparison from behavioral acceptance under the user's revised
criteria; no serving workaround was added to satisfy its row counts.

Native follow-up remains owned by the parent: historical Restoration/Warmind/Lair
and shared destination/checkpoint matrix. These changes add no native pass claim.
The unresolved producer scripts and retail periodic timer rearm remain bounded
limits, not reasons to add capture replay or a guessed scheduler.
