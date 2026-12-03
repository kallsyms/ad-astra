# Rocketyard scene appearance and startup audit

## 2026-12-02

The same normal Plaguelands private Rocketyard admission rendered a bright
lower road, corridor and part of the Grid courtyard before the world became
almost entirely black farther into the Grid. All frames below are from the
same accepted Orbis renderer `9a5b1f07…b7b79`, native Current 112, and the
second normal `mission_hound` entry. The central crop is 15–85% of the width
and 19–73% of the height, the existing interior audit's measurement window.
Times are screenshot file timestamps. Pose, viewed surfaces and combat
conditions vary between samples.

| Retained view | Unix time | Pixels exactly RGB zero | Median maximum RGB |
| --- | ---: | ---: | ---: |
| Plaguelands lower road | 1796223548 | 8.31% | 115 |
| Plaguelands corridor north | 1796223952 | 2.55% | 129 |
| Plaguelands Grid courtyard | 1796224040 | 9.00% | 122 |
| Plaguelands near the Grid | 1796224116 | 62.24% | 0 |
| Plaguelands Grid east | 1796224464 | 99.96% | 0 |
| Plaguelands corpse use | 1796224726 | 97.69% | 0 |
| Plaguelands northwest exit | 1796224827 | 98.51% | 0 |
| Walls Rocketyard first scan approach | 1796200768 | 22.23% | 101 |
| Walls Rocketyard later north route | 1796201398 | 93.88% | 0 |
| Iron Temple balcony | 1796206648 | 8.84% | 183 |

The bright Plaguelands images contain selectively black faces within visible
terrain and buildings. Ghost effects, the weapon and HUD remain visible in the
black Grid. Current and native ownership remain sufficient for movement and a
real F63 scan. The independent Walls blue-catwalk evidence includes unchanged
yaw/pitch and a same-body, same-Current move from 14.14% to 98.87% exact-black
pixels. The Wretched Eye upper deathcam restores visible geometry relative to
its live view, and the existing volume copy correction failed to recover the
interiors in native A/B. [Plaguelands scan receipt](roi-plaguelands-native-first-scan.json) · [Earlier interior comparisons](roi-interior-rendering.md)

### Actual startup and source

- The Orbis S01 decoder receives `391/mission_hound`, reference
  `112/811c9dc5`, private checksum `03ab28c1`, 25 bubbles and Unix-second
  `WorldServerTime=1796222963` at frame 5518. All ten S01 bodies in the retained
  interval share SHA-256 prefix `3e67bb0b7a59b93e`, including the unchanged
  refresh after darkness begins. S02 reports the normal 100 ms tick interval.
  Walls sends the same kind of clock and uses the same six activity variable
  keys, with its own installed mission identity and checksum.
- S0b already reported idle reset and load-goal phases at frame 5515. C15
  reports actual Current 112 at frame 5562, S05 sends the Map14 stream start
  at 5564, and native F12 reports Ready at 5568 and Started at 5613. The
  retained C15 requests Map7 at frame 5622 and changes that request to Map21
  at frame 7147, time 1796224207.971. Darkness starts before this request
  change and persists afterward at unchanged Current 112. The distinct
  pending neighbor request needs its own ownership and travel diagnosis.
- All 186 typed F5 sequence authorities in this Plaguelands admission have
  the native stopped marker 255. Walls Rocketyard's 324 F5 records also use
  marker 255. No F6 cinematic or F40 performance records are sent by either
  scene. The installed private Map14 catalogs contain neither family. The
  Plaguelands startup has no authored cinematic, and its active scan command
  concerns F63. F63 is an interaction binding, with its qualified terminal
  after the visual change at original frame 7842.
- All inspected Map14 entries identify Rocketyard bubble `fd225845` with
  installed map tag `817e1bee`. `mission_hound` uses private state `db086db5`,
  entry `8179e0b3` and resource list `817a990a`. Walls uses private state
  `f252d7fd` and entry `8179e0ce`. The public destination state `98917f82`
  has entry `8179e10f` and resource list `817aa49b`. The patrol activity's
  separately authored public Map14 state is `a49f5807`, entry `8179e056`,
  resource list `817a58a9`. The public comparison is installed source only.
  The server's normalized catalogs carry scene and sensor identities. The
  game resolves its map/rendering assets from the installed packages.
  [Patrol map associations](plaguelands-bubbles.json) · [Walls Map14 source](roi-walls-final-preflight.md)

This rules against a continuously held startup fade or omitted S01 world
time. The stock client has a `time of day` game-system label, and the earlier
PS3 Tower audit connects ordinary S01 time to a native phase setup path.
The actual Orbis Rocketyard phase-to-sky/probe/material chain remains open.
Spatially selective loss of lighting or rendering is the stronger candidate.
The exact local environment controller and GPU stage are unresolved. The
copy-coercion warning also occurs in other scenes, so it cannot by itself
identify this failure. [Prior time-of-day consumer audit](../../notes/tower-time-of-day-static-re.md)

### Discriminating observations

1. In one ordinary lifetime, bracket the bright-to-dark boundary by stepping
   both directions at the same yaw and pitch. Capture a fixed-position yaw
   pair toward the same lit and dark surfaces, exact body/eye pose, the
   Current/request/load state and S05 sequence changes. A repeatable spatial
   split with unchanged authority favors local probe, volume, visibility or
   rendering data. A change timed only to new authored authority would make
   that exact record the source target.
2. If an already authorized ordinary public Rocketyard visit becomes
   available, compare the same physical sightline and stock map asset against
   the private entry. Use the same renderer and settings and retain both
   qualified public/private scene identities. A private-only result narrows
   the missing source to the private scene or renderer permutation, without
   assigning a lighting function to the scope flag.
3. At a matched bright/dark view, inspect an existing renderer capture's
   geometry/depth and pre-tonemap lighting if those outputs are available.
   Surviving geometry with zero lighting localizes the failure differently
   from lit pre-tonemap pixels that disappear at composition. On the game
   side, join any changed environment volume or probe and the actual native
   time-of-day input before testing server publication changes.

The analysis used the stock BAP decoders and existing screenshot files.
There was no serving, emulator, provider or rendering-policy change.
