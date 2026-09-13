# 2026-09-12 — Bounty reports, completion and UI redemption

## Scope and reference

User requested a nearly complete DB bounty, native last-event credit, then
normal menu redemption with persistent removal/rewards. Current protocol model:
`notes/bounty-reconciliation.md`. Hardware source is the July 30 recording,
`captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl`, especially
main connection 8. The new analyzer preserves 30 distinct Invincible kill
reports/counter pushes and its later claim in
`captures/ps3/analysis/20260912-bounties/invincible.json`.

30/30 incremental counter updates matched distinct client C12 kill reports;
45–216 ms response latency. Final update frame 25608; claim frame 25836,
27.271886 seconds later during Patrol. Eliksni Hunting claim frame 10956 also
advances the Bounty Hunter quest, which this implementation does not reproduce.

Resolved request 0192 as bit-packed item key/kind/quantity. Fixed previous
byte-aligned key parsing and unrestricted Chroma fallback. Added atomic
receipts/removal/reward storage and projection. Objective counters reuse the
existing generic quest persistence. Only two reward/history mappings are
validated; the live combat adapter is restricted to the observed Patrol
Invincible kill/death families and admitted character identity.

## Headless runs and failed initialization trials

Used custom RPCS3 on `ssh a7950x`, Docker `d1-bubble-20260910b`, DISPLAY :99,
`/run/tools/rpcs3ctl.py`, `/run/bin/rpcs3`. Local EBOOT name:
`EBOOT.1.24.signon8443.signedmanifest.elf`; patch provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No new client patches were applied. Local ignored run directories were
`.d1/runlogs/bounty-ui-a` through `bounty-ui-h`.

A–E explored insertion with arbitrary runtime identity `60000019d457b1ac`.
RPCS3 repeatedly failed in the bounty completion callback near 0x00853750.
Corrections included active progression count 37 (127 is capacity), a neutral
155-byte bounty row matching hardware frame 11323 rather than armor talent
data, and ordering metadata allocated from existing selected references.
Disabling reward initialization did not fix the fresh-identity failure.
Read-only headless Ghidra examination of 0x0085372c / caller 0x0048024c found
the completion callback accessing a missing bounty instance; it did not prove
which remaining capture/cache reference caused that mismatch. Do not treat
these intermediate corrections as proven crash causes.

F used the original captured Invincible identity `60000019d7d7bb09`, slot256,
selected count21, metadata [1,20,...]. Initialization and the tooltip worked:
`captures/rpcs3/analysis/20260912-bounties/initialized-29.png` shows 29/30.
This limits the demonstrated flow to an imported existing bounty identity.

Luna low reasoning, fast service tier, ran the bounded visual combat route
through the existing contiguous-chat harness. Its six decisions ended on a
player death, not a kill. Manual trials confirmed R1 primary is a three-shot
pulse burst requiring release between bursts; long Triangle equips empty
heavy, while a short tap selects the sniper. Native Dreg death reset the DB
streak to zero. A shorter misadventure report required widening the accepted
death envelope to 176 bytes. Memory-jump attempts after respawn had ambiguous
actor/physics state and further deaths; guessed enemy coordinates were not
promoted to reusable landmarks.

A reward interpretation was corrected before G: kind82c6/runtime
60000019d42416a9 is Striker, not character XP. Slot5 mirrors this subclass.
Character XP is slot3; Vanguard reputation slot17. The manifest and UI show
2500/50 rewards for Invincible and 3000/65 for Eliksni Hunting. The three
progression fields are separate accumulation windows, not three rewards.
The explicit G pre-claim XP baseline [351,4351,12970] is an isolated test
baseline derived from a known reward/result; it is not the latest transmitted
hardware pre-claim snapshot, which predates another 311 ordinary XP.

## Successful G last kill and claim

G was a fresh copy of the quest-persistence test DB, seeded with
`tools/input_examples/bounty_invincible_trial.json`: 29/30, character XP slot3
[351,4351,12970], Vanguard slot17 [65,65,65], active progression count37.
Deterministic menus entered Cosmodrome Patrol. No memory writes were used in
this successful attempt. From the Steppes spawn facing the rocket:

1. Circle .15 s dismissed the Super Charged tutorial.
2. Right stick (-1,0) .3 s turned left.
3. Left stick (0,-1) 7 s, then 12 s, approached visible Fallen below the rocks.
4. Left stick (-.65,-1) 2 s moved closer; L2+R2 .3 s activated Fist of Havoc.
5. Left stick (0,-1) 1.5 s, R2 .2 s, R1 .2 s continued close combat.

At 01:30:27 PDT the server processed native kill serial `06282f76` and saved
progress30. The death animation was partly obscured by existing rendering
artifacts; the native report, persisted counter and gold Completed bounty
establish the outcome. Opened Start, then L1 to Quests. Cursor movement needed
an extra right adjustment beyond F's calibration. Screenshot `completed.png`
shows Invincible Completed with X Complete and both listed rewards.

At 01:31:28 PDT, Cross .15 s emitted native request
`0192b000000cebebdd84cb7f4000000080`, context117. The server committed one
receipt, deleted bounty/ref/objective state and sent the resource delta plus
`00c801921800000000`. `redeemed.png` shows 5/16 bounties, with Invincible gone,
and a +50 Vanguard notification. XP became [2851,6851,15470]; reputation
[115,115,115]. See durable `claimed-db.json` and five-record
`live-kill-and-claim.jsonl` in `captures/rpcs3/analysis/20260912-bounties/`.
The initialized-29 screenshot is from F; completion/claim evidence is from G.

## Restart verification and projection correction

The first fresh login with G's claimed DB returned to title after the initial
investment snapshot, twice. The projection was emitting deletion tombstones
for already-claimed items that had never been created in the fresh client.
Changed it to suppress stale creation rows during replay/login and emit the
actual tombstone explicitly in the live claim response. Membership clear and
reward/history overlay remain separate. Added regression coverage for login
suppression and native claim tombstones; H tests the same claimed DB after
this correction.

## Verification

Before the final login projection correction, `go test ./...`,
`go test -p 1 ./v2/...`, and focused DB/BAP race tests passed. The suite covers
30 hardware reports, negative damage families, captured request/row byte
alignment, transaction rollback when a reward baseline is missing, ownership,
incomplete claim rejection, concurrent claims, restart/retry deduplication,
and selected-slot reuse. Additional tests use the actual G kill/claim excerpt
and sparse selected root4/root8 prefixes. Final results are appended below.

### Final login correction and result

H passed the first inventory snapshot but failed with pony during catch-up:
one historical zero-length bounty row still survived filtering. The final
projection suppresses **both** stale creations and stale deletions. Only the
validated live claim marks its outbound message to insert a tombstone after
projection; duplicate claims return current balances/history without deleting
an absent row again. The native-request integration test covers that split.

I restarted the emulator/server with a SQLite backup of the same claimed DB.
It passed character selection, orbit and the complete catch-up burst. The
Quests menu shows five bounties and no Invincible: durable `restarted.png`.
The outgoing trace has no creation or deletion for the claimed key; selected
XP/rep are exactly [2851,6851,15470] / [115,115,115].
`restarted-projection.json` preserves that decoded result. The read-only DB
response was identical to the original claim receipt/rewards, with zero item,
reference or objective rows and one retained claim. No reward was duplicated.

Final `go test ./...` and focused DB/BAP `-race` tests passed, including the
last claim/retry projection changes. A further DB race regression confirmed
retired runtime identities cannot be granted again and remain reserved by the
allocator after deletion. `git diff --check` passed. The analyzer reproduced
the durable 30-report artifact exactly. The successful I live binary preceded
only the final no-tombstone-on-duplicate-claim guard, verified by the native
request integration test; that guard does not change login projection.

Cleanup: stopped the tracked headless RPCS3 process and the trial server;
RPCS3 status reports no running process. Rebuilt the local test binary from
final source. Preserved unrelated workspace changes; no files were staged or
committed.
