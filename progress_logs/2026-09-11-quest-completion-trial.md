# Essential Elements completion trial — 2026-09-11

User request: prepare full Arc kills and 9/10 materials, collect the final
Spinmetal, and distinguish client completion behavior from server quest
removal, history and rewards. Find a hardware completion comparison.

## Run and controls

Used custom RPCS3 on `ssh a7950x`, Docker `d1-bubble-20260910b`, headless Xvfb
DISPLAY `:99`, `/run/bin/rpcs3`. Booted local
`EBOOT.1.24.signon8443.signedmanifest.elf`; patch provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
PINE game UUID `PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a`.

Temporary run `.d1/runlogs/spinmetal-quest-finish-a/`, SQLite backup of prior
`spinmetal-quest-a` DB, current source compiled as
`.d1/bin/d1-v2-quest-finish`. Server PID 61339; RPCS3 PID 269832. The server's
serve script used `tower-solo-gold`, LAN address 192.168.1.196 and existing
SignOn certificates. Neither physical PS3 capture nor MITM was stopped.

Deterministic `rpcs3_tower_setup.py --stop-at-orbit` and the known menu launch
script reached Cosmodrome Patrol. Dismissed heavy-weapon tutorial. Reseeded
Essential Elements through `/debug/quests` after launch because main replay
updates can overwrite the pre-login quest projection. Titan `titan-light8`,
selected slot 282, runtime key `60000019d457b1aa`, kind `9738`.

The new `quest_objective_probe` endpoint from the preceding turn sent [9,500]
at Unix 1789194822.834414. Replayed the guarded Steppes→Mothyards ground route,
then inspected the live interactable registry. Only Spinmetal definition
`80ccbef3` was active, at `[-375.001465,-619.054138,10.747931]`. Landed at
`[-373.501465,-619.054138,10.747931]`, yaw pi, pitch 0.4; the explicit native
Collect Spinmetal Leaves prompt and node were visible. This placement is
activation-dependent and is not a universal spawn coordinate.

The Mothyards probe enabled only `bdf9e3c6:4:3` counter1 on bubble 48. It
controlled resource visibility, not quest credit or inventory. No rare-drop
handler was introduced.

## Observed harvest and completion

Verified menu 9/10 and 100% before collecting. Six-second Square hold started
at 1789195115.86604. Frame 2163 at 1789195118.638337 emitted C12
`[1504,2677]`; node and prompt disappeared. At the next menu check the quest
was still 9/10 and 100%. No main 7b followed in the 149.88 seconds before the
controlled final probe. Only periodic generated `02bd/02be` requests occurred.

Sent [10,500] at 1789195268.520206, debug event 64, main 7b frame 2539 at
1789195268.531283. Within three seconds the tooltip showed Completed and a
gold checkmark. Track disappeared, Details and Abandon remained. No claim
button. Details displayed both finished objectives. Returning to the world
did not cause advancement or rewards. Through observation end
1789195359.946061 (91.43 seconds), only three each `02bd/02be` requests and
the explicit probe's single main 7b occurred. No 0192/0196/0388 request.

This is a controlled final-counter experiment after an actual harvest, not
proof that the harvest awarded a Zeptocyte Core. Probes are non-persistent.
Essential Elements is an intermediate sword quest step, not questline end.

## Hardware comparison and decoder correction

Located the relevant “complete bounty, quest step progress bounty hunter”
entry in `captures/ps3/traffic/20260730-222358/LOG`. The corresponding BAP
connection is 8. Frames 10956/10958/10962 demonstrate a completed Eliksni
Hunting bounty's 0192 claim, reward/progression updates, deletion of the
bounty and Complete a Bounty quest item, and creation of Talk to Xander.
Frames 11287/11289/11293 demonstrate final Talk to Xander 0388 turn-in,
tombstone plus selected slot 282 clear, no next quest, and +500 progression.
Frames 25836/25838/25843 provide another completed-bounty claim, Invincible!.

While decoding those selected bodies, found that `80804c21` was incorrectly
treated as one optional scalar. Static descriptor establishes 2048 one-byte
elements, each presence-gated 2-bit scalar, bias1. Added a narrow descriptor
match in `decode_bap_schema_bits.py`. Full response bodies now end at
37654/37248/37314 consumed bits with 2/0/6 zero padding bits. Each response
sets one state-array entry to raw3, at 1480/18/1491 respectively. Completion
history/claim state is a candidate interpretation; index/enum semantics are
not yet proven. This fixes alignment without asserting an enum definition.

The current generic 0192 handler grants fixed Yellow Chroma (`954b`) regardless
of requested item. The retail bounty claim disproves treating every 0192 as
Sterling use. No 0192 arose during this test, so no false reward was induced.
This handler remains unchanged and needs item-aware routing before implementing
manual bounty claims. Likewise, existing 0388 handling recognizes only specific
story markers, not a general vendor turn-in transaction.

## Durable output and validation

Current understanding: `notes/quest-completion.md`, linked from collection,
private-server and schema notes. Durable minimized frame/child/slot/counter
analysis and live incident/windows:
`captures/rpcs3/analysis/20260911-collection/quest-completion-trial.json`.
Five `quest-finish-*.png` images there preserve the node before/after, 9/10
post-harvest tooltip, Completed tooltip, and final Details page.

Added `essential_elements_arc_almost_complete.json` / `_complete.json` under
`tools/input_examples/quests/`; documented usage in `tools/README.md`.
Existing probe CLI accepts both; dry-runs verified without sending.

Validation:

- `python3 -m unittest tools.tests.test_quest_completion_schema tools.tests.test_roster_schema_arrays tools.tests.test_sensor_schema_arrays`: 5 tests passed, including full hardware-body alignment and a synthetic sparse array with a trailing sentinel.
- `go test -p 1 ./v2/...`: passed.
- `git diff --check`: passed.

Stopped only RPCS3 269832 and server 61339. PINE reports no RPCS3 process.
Renamed this run's probe to `probe.disabled.json`. Retained unrelated workspace
changes and captures. No commits/staging performed. No production quest grant,
rare-drop policy, completion history or finalization implementation was added;
this pass establishes the client/server boundary and the required transactions.
