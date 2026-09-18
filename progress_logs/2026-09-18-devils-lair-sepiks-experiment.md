# Sepiks first-entry experiment (2026-09-18)

This is executable package-derived initialization plus an inferred, opt-in
encounter experiment. No complete native Sepiks admission/completion trace is
available. It is not a retail checkpoint/reinforcement implementation.

## Authored facts and evidence

Scenario `19971ce8`, scene `9c04bad4`, bubble `10fc42e7`, map21 has 35 local
network descriptors. Registry `fe8501fa` provides AI objectives1/2, boss squad3
and fixed actor4, guard squads16–19, holder33 and global filter38. Four additional
local descriptors belong to registry `3c3ec728`; these remain constructor-only.
The normalized catalog retains their scene/registry/name scope.

[Compact package evidence](mission-player-state-20260917-evidence/devils-lair-sepiks-authored-experiment.json)
records the five squad leaf hashes, sizes, member offsets and candidate entities.
Config component `808007bc` at `0x3e4`, field`+0x44` resolves:

| Sensor | Config | Definition | Authored member slots | Experimental demand |
|---|---|---|---|---|
| boss3 | 80cb93c7 | 80cb93b3 | 80cb9a2d | [1] after guards |
| guard16 | 80cb93d3 | 80cb93be | 80cd0142,80cd0142,80cd02c5 | [1,1,1] |
| guard17 | 80cb93d4 | 80cb93bf | 80cd0142,80cd0142,80cd02c5 | [1,1,1] |
| guard18 | 80cb93d5 | 80cb93c0 | 80cd0142,80cd0142 | [1,1] |
| guard19 | 80cb93d6 | 80cb93c1 | 80cd0142,80cd0142 | [1,1] |

Each slot has three variant candidates; all three resolve to the same listed
entity. One member per slot is inferred, not a package-stored desired count.
The known Dreg entity is `80cd0142`; do not derive other archetype names merely
from proximity to an existing tag.

Extraction used existing `tag_meta` on the read-only merged TTK PS3 package
closure on a7950x (no emulator/server interaction):

```sh
cd /dev/shm/d1-collection-pkg
./target/debug/examples/tag_meta /dev/shm/restoration-packages-20260917 \
  80cb93b3 80cb93be 80cb93bf 80cb93c0 80cb93c1 \
  -v d1_ttk -p ps3 --extract-dir /dev/shm/mission-runtime-sepiks-20260919
```

A second bounded extraction inspected `80cb9a29`, `80aabb15`, `80cb9a2a` and
`80cb9a2d`. Raw game files stay ignored. Holder config component `80800510`
field`+0x44` binds shield30–32 to entity`80cb9a29`, invulnerable33 to`80aabb15`,
performance34 to`80cb9a2a`. This proves different authored assets, not when they
must be attached or that the experiment reproduces the visual shield.

## APIs and input contract

`generatedDevilsLairSepiksInitial(retained)` returns 35 local records:
constructor reset, both inferred zero AI vectors, 17 named squad→AI bindings,
and enabled `pt_arenaentry01` (family29index37). Dropship squad7 binds AI2;
other squads bind AI1. These relationships are named annotations, not recovered
Sepiks authority. Unknown local states retain constructor defaults. Retained
local records win exactly; foreign retained keys fail. Do not call it to reset a
live scene on checkpoint retries.

`devilsLairSepiksGlobalInitial()` supplies only global `of_ultra_servitor`
`fe8501fa:33:38`; the caller merges it only if not already initialized/retained.
The caller supplies ownership, live sequence/clock, residency and peer identity.

`devilsLairSepiksEncounterEffect("guards")` returns six authoritative records,
all reset=false and with sensed state absent. It first attaches holder33 to
filter38, enables boss actor4 with generation1, then demands the four guard
vectors with squad field5=1. `"boss"` returns two records: detach holder33 via
invalid sensor reference, then demand boss squad3[1]/field5=1. It does not
re-emit the actor generation. Unknown stage names, including completion, fail.
Repeated calls are deterministic; dispatch/once-only state belongs to the
persisted game runtime, not this pure builder.

Suggested adapter/game gate: after **gameplay-ready** Sepiks arrival, issue
`guards` once in the new scene epoch. Accept only owned current-scene squad
`fe8501fa:1:16..19` field7 observations with monotonic sequence. Require each
squad to witness raw4 then newer raw2. Suspend cleanup advancement after player
death; a default2, stale report, foreign registry or old epoch cannot clear it.
Only then issue `boss`. Boss completion similarly needs fresh active4→clear2
on `fe8501fa:1:3`; no initial default2 shortcut. This contract does not add those
game guards or completion projection in the new BAP helper files.

## Holder encoding and policy limits

Schema8080065c root at ELF`0x11c8984`: mandatory bool, signed32 biased integer,
808004b1 sensor reference, optional dynamic type34 argument. The bounded codec
uses false/0 and no dynamic argument; it does not name the bool "enabled".
Native Guardian records1069/1125 prove the exact 92-bit attached/invalid-ref
encoding (tests compare full bytes). Their refs are filter `fc0e45a3:33:124`
and invalid `811c9dc5:-1:-1`. The Sepiks attachment target and choice of holder33
remain inferred from authored names. A field0 toggle is not invented.

Static source `.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`, provenance
[CA patch manifest](patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json).
This is separate from the root agent's current live SignOn ELF.

The original-D1 [April2015 Bungie forum account](https://www.bungie.net/en/Forums/Post/116447557?page=0&path=1&sort=0)
describes approximately ten initial enemies, followed by Sepiks losing immunity
and attacking. The [May2016 recorded transcript](https://www.ishtar-collective.net/transcripts/the-devils-lair)
also describes clearing the gathered Dregs before the shield drops. These support
the overall experiment, not its wire fields, exact counts, timing or native
script predicate. No D2 immunity cycles or later Scorch Cannon mechanics are used.

Unimplemented/uncaptured: hangar door lifecycle, cinematic/soul sequences,
visual shield holders30–32/performance34, boss combat AI routing/teleports,
health-triggered reinforcements, dropship paths, anti-cheese policy, pit kill
volume activation, checkpoints and completion/results authority. Therefore
this is a first-entry guards/boss activation probe, not proof of a complete
Sepiks fight. Even boss presence or immunity remains a live-validation question.

Validation: focused tests compare Guardian native codec bytes, complete local
roster, all named bindings, retained-state precedence, exact six/two effect
record scopes, desired vector arities, fixed actor generation and absent sensed
state. No live controls or default-mode changes.

Checks completed: `go test ./v2/internal/bap -count=1` passed (17.8s);
repository staticcheck binary reported no findings for `./v2/internal/bap`.
