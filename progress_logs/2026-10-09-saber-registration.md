# 2026-10-09 — six installed Fallen S.A.B.E.R. registrations

The coordinating agent granted a narrow registry and coverage lease after
Earth released those files. Moon confirmed its four Chalice registrations were
frozen; this change preserves them. Earth separately approved the stale
registration comment in `fallen_saber.go` and two current-truth passages in
`notes/earth-strikes.md`. No mission behavior, wire schema, emulator state or
controller input changed in this lane.

`activity_definitions.go` now registers the existing factories for installed
nodes 72/42, 280/36, 285/36, 286/42, 287/40 and 319/41. Node286 selects the
separate Sleeper factory; the other five select the ordinary same-scenario
policy. The new `fallen_saber_registration_test.go` reads the independently
exported installed activity matrix and checks the actual registration map,
exact descriptor/category/level and completion identity, initial scene,
matchmaking and checkpoint admission. It checks exclusive Heroic319,
Nightfall72 and Sleeper286 policies, including the quest factory's exclusive
`saber.sleeper` command capability. Existing independently joined quest tests
continue to ground owned raw39031/objective2094613315; discovery39069 is
separate. No Weapon Frame grant, successor transition or Banshee turn-in was
added.

The four frozen leaves are recorded in
`captures/rpcs3/analysis/20261009-saber-registration/overlay-manifest.json`
(SHA256 `8662e5beeb2db7d0185ffc17fce12a354e81e291696157e88c46251683218338`).
The overlay uses the accepted Nightfall source manifest
`af43d84d052bc9914675c509372a12791611b3df8dcbb6b14cbf5f61cc23f1f4`
as its parent. Its isolated merged source manifest is
`a513850cf4f54a3133d03e6f7811bea6b1f0de272805e52afc63204ec894b8a2`
(5583 files), retained on a3950x at
`/home/nickgregory/d1-saber-registration-20261009/metadata/source-manifest.json`.
The source is the sibling `source/` directory; the complete manifest is also
retained in ignored local validation scratch. All parent files and the merged
source were hashed before and after checks. The 22 relevant current SABER
dependencies matched the accepted parent before the overlay.

Remote Go1.26.3 validation used `nice -n 15`, `ionice -c 3`, `GOMAXPROCS=2` and
`-p 2`, with the accepted isolated module/build caches. No local Go build ran.
The durable receipt is
`captures/rpcs3/analysis/20261009-saber-registration/validation.json`
(SHA256 `fe43aabb977b84e45183cc7edbc496726aa3fac3c59217855d86f607b00a33f2`):

- Full BAP SQLite tests passed, 1905 test/subtest pass events.
- Focused SABER game/carry, Sleeper investment/DB and Heroic/Nightfall policy
  tests passed, 17 pass events.
- Pinned staticcheck0.8.1 passed for BAP.
- Owned Go formatting and `git diff --check` passed.

`registration-coverage.json` preserves the exact independent 70-node test
report: 66 nodes are registered, with only Echo Chamber89/283/294/322 absent.
`installed-aliases.json` retains the six selected independent rows, source
fixture hashes, narrow reward/quest policy and explicit pending work. This is
source validation, without a new full CI or native gameplay claim. Ordinary285
still needs its complete native route, objectives, results and reward check;
the documented Weapon Frame/successor/Banshee gaps remain unresolved. The
registry lease was released after the freeze, and the independent reviewer
received the exact source and validation receipt.
