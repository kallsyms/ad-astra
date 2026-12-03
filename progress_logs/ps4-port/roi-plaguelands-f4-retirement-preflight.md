# 2026-12-02 UTC — Plaguelands destructible F4 lifetime

Both shield generators use the exact installed `817c2435` template and
`817c2440` damage definition previously qualified in Wretched Eye. The three
gun attachments use `817a9a0a`, which retains the same damage definition and
zero-vitality death request. Its extra template difference leaves gun
withdrawal pending native evidence.

| Current | Exact primary F4 | Config | Source object | Placement xyz |
| --- | --- | --- | --- | --- |
| 32 | `7aae6008:39` | `817a9884` | `817c2435` | `(371.483,198.561,17.415)` |
| 32 | `7aae6008:40` | `817a9885` | `817c2435` | `(363.121,241.481,8.457)` |
| 160 | `56182075:82` | `817a9a1b` | `817a9a0a` | `(492.100,261.000,14.807)` |
| 160 | `56182075:83` | `817a9a1c` | `817a9a0a` | `(491.114,162.247,14.821)` |
| 160 | `56182075:84` | `817a9a1d` | `817a9a0a` | `(415.973,108.605,14.746)` |

Each installed config has one typed placement via the descriptor at `0x418`
and candidate-array header at descriptor `+0x68`. Its fixed bytes from
`+0x60` through `+0xb3`, including `+0xa4=1`, match the captured Wretched
node-A config `817a4ffb`. The only placement initializer in all five selects
the shared `817c2447` component through `80802b15`. The initializer ordinal
is 21 on `817c2435` and 20 on `817a9a0a`. In both templates, damage occupies
ordinal 2 with `817c2440` and no placement initializer. The latter definition
has base vitality 100 and one `80802375` death request at zero crossing. Its
`kill_incident_dead_object_data` byte is zero. The gun template omits
`817c2445` (definition schema `808004c4`, runtime `80800377`) and differs in
top-level descriptor data. The lifetime role of that omitted component remains
unresolved. [Wretched installed contract](roi-wretched-node-source.json.gz)

## Producer and existing reducer

On the installed Orbis 56578 executable `8f0009a2…`, F4 class `8080092e`,
GUID `cf83f60b`, binds the common getter at RVA `0x123db0`. Its SHA-256 is
`630dddb2c222eab74632137fe52ed6c1e5cf5a2b94d237708401e8d130d1f567`.
The weak-handle failure and removed-object branches clear live and withdraw
requested argument results. The still-resolved object branch can supply its
bound value while reporting native damage death. The two outcomes differ.
The existing campaign reducer requires an earlier living observation and
explicit bound death. Its synthetic generic test correctly rejects ordinary
missing data. The Walker completion test starts with generator and gun stages
already marked earned as offline scaffolding. It supplies no native
destructible retirement evidence. [Retained withdrawal episode](roi-wretched-node-build.json)

## Isolated candidate

The candidate adds a separate withdrawal witness for the two exact generator
controllers during `destroy-shield-generators` on Current32. It reuses the
published F4 record and ownership checks used by Wretched Eye. An eligible
positive and later withdrawal require the same published enabled generation,
committed packet receipt, bound-entity request, owned living primary admission,
load, scene and observation lifetime. An earlier live record must actually
contain the requested bound value. The two generators earn separately, and
their completed stage uses the existing shield-barrier and trench objective
publication. The normal explicit bound-death path remains available for all
five objects.

The isolated source and patch are under the private
`roi-campaign/plaguelands-f4-retirement-preflight` directory. Tests pass the
captured Wretched live and removal shape through the actual Orbis outer
adapter, with the exact Plaguelands keys and generated authority generations.
This establishes candidate ingress and stage behavior. The campaign owner
retains native control and will qualify real Plaguelands allocations, attacks
and terminal reports through live play.

The final private binary `d1-plaguelands-f4-generators-r2` has SHA-256
`af2f33a0db578c103b608343cd91c61988b79ca33d4d2060520c72de55d29132`.
The adjacent candidate patch passed `git apply --check` against the original
campaign source copy. The focused campaign and Wretched regression selection
passed in BAP (3.272s) and game (0.290s). Cases covered ordered reports in one
native packet, separate fresh same-life reports, both generators and the actual
shield release, explicit bound death, and rejection of cold, stale, unbound,
replaced, unrelated and no-request reports.

## 2026-12-02 UTC · Native receipt and integration

The campaign owner destroyed both installed generators using ordinary rifle attacks on one admitted Hunter body on Current32. The live run served the isolated r2 patch `9cd3956b426303c3063027b0db67fa4132a86be2e59faa044e81524709efc775` and used bounded player-only max-vitality assistance and super refills. Each generator returned a requested bound-live report at allocation generation 1 and sequence 1, then a newer live-false report with no argument values at generation 1 and sequence 2. The generic `boundDead` field stayed false. The first retirement earned only the first generator. The second advanced the campaign from stage 7 to `reach-trenches` with eight earned stages, no pending commands and 37 kills / 13 deaths. The read-only meters on the first generator recorded 100 → 66.667 → 33.334. The second generator visibly exploded after its actual shots.

| Source | Native bound-live C06 | Native withdrawal C06 |
| --- | --- | --- |
| `7aae6008:4:39`, config `817a9884` | Frame 1563, record 6, sequence 1 | Frame 3735, record 0, sequence 2 |
| `7aae6008:4:40`, config `817a9885` | Frame 1564, record 3, sequence 1 | Frame 4180, record 0, sequence 2 |

The [native test fixture](../../v2/internal/bap/testdata/roi-plaguelands-generator-retirements.json) retains the four filtered records and original frames. The test re-encodes the four unchanged F4 payload shapes for its own selected-account admission and rebinds the test generation to current published authority. It exercises original Orbis framing and actual packet commitment. The private raw trace is `authenticated-state/roi-plaguelands-bunker-recovery-srv/connection-001.bap.jsonl` on epyc2. The two exact field dumps are under `roi-campaign/plaguelands-bunker-recovery`.

The shared port reuses the requested bound-F4 capture check and preserves the Wretched Eye receiver's existing behavior. Plaguelands checks exact original packet index and current whole-published generation, then rechecks the live admission, load, checkpoint life, stage and observation and interaction epochs across ordinary input. An eligible terminal withdraws all argument values. A new generator allocation may restart at native sequence 1. An older generation cannot poison its new sequence. The normal explicit bound-dead path remains available. The withdrawal bridge covers the two source-matched generator objects. The three guns and the private continuation setup are outside this integration.

The integrated copy on epyc2 passed the broad Plaguelands, campaign, ROI strike and Wretched cohort (BAP 4.256s, game 0.280s), the focused generator and Wretched race cohort (BAP 19.392s) and pinned staticcheck v0.8.1. `gofmt` and `git diff --check` pass. The serving bridge SHA-256 is `76948f4075ec0418c0dcd3fa22bbde387af5b63936afa4feffa7b38ae271c93c`, and the filtered native fixture SHA-256 is `b6d9c8fd7f29e1a38444f2337be387f71d1172ebf6d903dbd55a6a10a86c23dc`.

## 2026-12-02 UTC · Bunker exit shield authority

After both generators were destroyed, the Hunter stopped on the exit stairs at
`(372.063, 220.242, 16.884)`. The independently observed live interior shield
was at `(372.537, 224.949, 15.821)`. The original native Current 32 C06 frame
150 reported F4:1 generation 1, selected placement 0, live, and sequence 1.
F22:37 reported only channel 1 at 1 in that frame. No motion-channel value or
applied revision appeared in the filtered trace. The server's subsequent F4
disable preserved the entity's generation.

The installed group-2 Bunker registry `7aae6008` joins F22:37 config
`817a9827` and the sole F4:1 placement in `817a9867` by full placement ID
`9b05b630b31ccb48`. The placement uses template `817a9868` at the observed
shield position. F4:0 binds a separate placement. Motion component `817a9889`
selects `position_on` above 0.999 and `position_off` otherwise. Both the renderer
`817a9886` and collision component `817a9888` select `position_off` in group
`419c2c6e`. The open endpoint is 1 on F22 motion channel 0. The Tomb Forge
shield uses the opposite selector. The Tomb chamber blocker has no device
motion component. [Tomb source and passage](roi-tomb-chamber-source.md)

The Bunker projection keeps the F4 placement allocated and publishes its
closed or open endpoint through the existing F22 motion helper, scoped to
Current 32 and earned generator completion. The updated Orbis ingress test
checks that the shield stays closed after the first captured generator
withdrawal, opens after the second, and preserves both the F4 generation and
the open-motion revision on a repeated projection.

The test failed against the original projection at the missing F22 closed
revision. The shared campaign cohort passed on epyc2 in BAP 3.018s and game
0.307s, and pinned staticcheck v0.8.1 passed for both packages. The paired
private eight-stage continuation passed its focused admission and barrier
tests in BAP 1.529s and its focused race tests in 6.551s. The shared
generator cases also passed under the lock-order instrumentation in 1.668s.
The runnable paired server SHA-256 is
`2c16c9b3c2cc856cb468e882267c365837a91a2a00ac47a663115c31bd678430`.
Physical passage still requires current native F22 feedback and traversal.

### Native Trenches passage

The fresh earned continuation preserved all eight prior stages and 37 kills /
13 deaths. At Current 32 the real F22:37 C06 applied revision 1 at frame 296.
The motion position settled at 1 at frame 347. F4:1 remained bound at the same
authored point. Walking without a jump or position assist passed the previous
collision face and reached `(372.530, 221.786, 16.893)`. The same living Hunter
continued to `(412.980, 232.105, 16.400)`, triggered the authored Bunker exit,
and earned `reach-trenches`. Ordinary movement then produced Current 160 at
scene epoch 18 and the exterior trigger. `disable-guns` began with ten earned
stages and the same stats. The immutable Trenches SQLite backup SHA-256 is
`b6d09b8a53693824bf757b9e9f89f854ee60d29b75c3ec75abee576125286dc7`.
