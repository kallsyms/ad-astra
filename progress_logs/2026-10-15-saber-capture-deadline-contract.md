# 2026-10-15 SABER capture and deadline separation

Read-only support for the mission HUD owner after a native probe exposed the
wrong objective title and an intrinsic capture ring ahead of the reconstructed
mission clock. No production edit, emulator control, native memory access, new
trial, build, commit or push. The coordinator granted the Ghidra lease; existing
read-only native receipts plus fresh bounded Capstone decoding were sufficient,
so no new Ghidra query was made. The lease was released after retention.

## Retail boundary

The same September2015 retail recording used by the HUD audit shows center
**Transmatting WARSAT100** while **DEFEND THE WARSAT0:53** is still visible.
The following retained frame shows **OPEN THE BUNKER**. This establishes that
capture success can precede countdown zero. Source positions are approximate
HLS seeks; simultaneously visible fields establish the separation without
depending on exact video timing. The Warsat worker retained the frames and
provenance in
`captures/rpcs3/analysis/20261015-saber-hud-fix/retail-independent-deadline.json`.
This worker independently viewed and hashed the100/0:53 frame.

The earlier expanded objective hides digits while capture is already active.
The first readable3:25 is therefore observed remaining time, not a recovered
initial duration. Neither these multiplayer frames nor their elapsed positions
establish the countdown's behavior when every player leaves the ring.

The contemporary [Prima walkthrough](https://primagames.com/news/destiny-taken-king-fallen-saber-strike-defend-warsat-destroy-saber-2)
directs players to remain nearby until progress reaches100 and then continue
to the mine. It does not resolve the exact deadline or empty-ring policy.
[Destinypedia's transcript](https://www.destinypedia.com/The_Fallen_Saber)
describes an explosion if the codes are not extracted in time, and retreat on
success. That is secondary narrative support for a timeout, not recovery of its
server consumer or default. The primary footage and native paths are stronger
evidence for the independent-clock finding.

## Exact SABER source and native producer

Installed registry80cc2447 binds the real spawner `3e36929d:4:121` to
template80cc25d6, SHA256
`7794889718f8d6baf754f660e76f3fa3e6bd846372eec4a8d75f51aaa93d06c0`.
Its placement has no arguments. The template independently exports progress
GUIDd868ec81 through receiver808026f4/component80aa856a, metadata80aaaa6d,
view offset888. This matches the existing qualified patrol receiver contract.

The private objective is `3e36929d:32:87`,
`pf_private_countdown_hive_shore.pf_preset.po_event_countdown`, configuration
80cc24fa. Its authored row at1264 is
`811c9dc5748ffb92c04ab88e811c9dc500030600`, category3/mode6. The mission HUD
owner handles this separately proven title correction.

The receiver's table0136ed50 has24 methods:

| Method | Record | OPD | Code | Contract |
| --- | --- | --- | --- | --- |
|11|0136ee00|018568e0|00397fa4|Apply typed808029fe capture argument|
|12|0136ee10|018568e8|003981c8|Append typed8080244d sensed response|
|13|0136ee20|018568f0|003983d0|Receive native ownership callback|
|19|0136ee80|01856908|00399120|Produce intrinsic HUD fraction and participant count|

Method12 has an exact request gate.0039822c resolves the808029fe type through
PTR018f1fe8.00398234–00398244 compares each current F4 dynamic argument's
schema with that handle; nonmatches advance64 bytes and eventually return
without a capture response. A match fills owner/reset/fraction values and
appends8080244d only while the three-value response list has capacity.

The exact type joins are PTR018f1fe8→BSS01bd5268→GUID088cf37f at static
pair01379f10 and schema root01159628/808029fe; PTR018f1fec→BSS01bd5278→
GUID0f6aa7b4 at pair0137a3e0 and root0115b700/8080244d.00398248–00398268
reads receiver+20 OwnerTeam,+31 HoldReset,+38 ResetRevision and+34
OwnerResetRevision.0039826c–003982d0 computes the clamped capture fraction.

The current SABER probe published no Capture argument and received only
interaction80802021. Absence of808029fe therefore explains the absent capture
report despite the independently active intrinsic ring. The existing shared
ObjectCaptureArgument supplies the legitimate request/reset mechanism; no new
wire field or invented integer producer is needed. The mission owner owns
implementation and a separately qualified real terminal trial.

## Separate terminals and unresolved policy

Component80aa856a has duration180 seconds at576 and flags0 at572. Native
00396668 can replace that duration with global key01aa9500/type8080000f;
the live SABER override value was not sampled. Occupancy selects native rates,
independently of the F32 clock.00397bf8 tests capture timer zero; flags0 selects
00397d64's ownership callback with the capturing team.003983d0 resets remaining
time, clears capturing team and stores OwnerTeam. Consequently a terminal
capture report can have a reset fraction: percentage100 or quantized code15
must not be required as the success witness. Current-generation ownership,
publication owner, reset revision and deadline qualification remain separate.

F32's80800ab3 core supplies the objective digits through003a72a4–003a7dac.
Expiry can continue presenting0; the reviewed presentation path does not itself
hide or advance the objective. The source also has distinct update_time,
update_progress, ending_time, ending_progress and complete_failure sequences.
These are presentation resources; they do not reveal the authoritative server
deadline or its failure action.

No exact SABER initial deadline, empty-ring pause/resume policy or authored
server timeout script was recovered. Existing205000 occupied-time completion
is reconstruction, not proof of an authored deadline. The180-second receiver
default also cannot replace that policy by itself. Ring94% with a still-positive
countdown therefore does not establish a defect; deriving success only from
the countdown is inconsistent with the retail endpoint.

Compact source hashes, exact original PPC, OPDs and referenced prior receipts:
`captures/ps3/analysis/20261015-saber-capture-contract/native-source-contract.json`
and `capture-sense-native.txt`. Source ELF SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`
uses the TLS-only manifest
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
No native SABER capture-sense pass is claimed by this read-only follow-up.
