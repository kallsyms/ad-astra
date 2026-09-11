# Restoration launch profile — September 10, 2026

## Research preservation

The arbitrary-zone research is already committed in `6112513` (`snap`), with
`61ff99a`, `b392438`, and `70f2c6d` in its ancestry. Created local branch
`research/arbitrary-activity-load-20260910-preserved` at `6112513`. Work continues
on `main`; no old research commits or explicit override flags were removed.
Prior dirty bubble/quest/tooling work was preserved.

## Source correction

The Director subtype-4 handler classified almost any non-Tower/non-Moon/non-Mars
selection as the Venus mission. Restoration's exact selector is
`08c395f3cf0b10f4b3a6a406`. It now has its own profile; Venus is selected by its
exact selector, including the existing explicit Venus-carrier experiment.

Source: `captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`.
New `v2/internal/bap/restoration.go` supplies Director frame 1886; main post-Director
resources 1899/1900; activity join 1913; initial heartbeats 1927/1930;
main prep 1942/1943/1945/1947; and early authority/keepalive bursts. Setup-derived
identity/token rewrites and live resource versions are retained. The second
heartbeat interleaves activity/main messages in capture order. Unsupported
story inputs do not fall through to Tower's sensor/late-authority replies.
This covers initial activity bootstrap, not the secondary-activity
handoff or a story scripting engine.

## Headless live test E

Same custom GPU RPCS3 container `d1-bubble-20260910b` on `a7950x`, Xvfb :99.
RPCS3 SHA-256: `4e8bd1020965cb16fbced0326bc745af007c7ed02e6309d8744b7ed965cca6cd`.
EBOOT provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
RPCS3 PID 89047 and server PID 78653 were stopped after the run.
Local scratch: `.d1/runlogs/restoration-20260910-e/`.

Used deterministic Titan menus to orbit, then the explicit debug Amanda/Zavala
quest bundles from the story survey (no generated completion). This isolates
activity loading; it does not verify normal vendor progression or persistence.

The correct 342-byte Restoration global state and 5,916-byte sensor snapshot
were sent. Client progressed beyond the old ~6.5-second `urchin` failure,
through Earth loading, but left at 17:16:30 with **baboon**. Its extra 10-byte
initial authority report displaced the 13-byte report to ordinal 3, whereas
hardware uses ordinal 2. Changed early authority selection to shape + once-only
consumption and added a regression test for the additional report. Heartbeats
also use the existing structural matcher. Responses remain capture-backed;
unknown reports do not invent progression.

A connection-bound Restoration profile prevents an outgoing Tower connection
from adopting the newly selected mission's bootstrap responses.

## Headless live test F and remaining boundary

Scratch: `.d1/runlogs/restoration-20260910-f/`. Same game/build/container,
new server database/trace. Used the same deterministic menus and diagnostic
quest bundles. RPCS3 PID 90109 and server PID 78909 were stopped afterward;
PINE status confirmed no emulator process remained.

With shape-based matching, the 13- and 22-byte authority reports receive the
correct Restoration membership/global bursts. The client then sends exact
`a180` and `a1a0` authority schemas. The reference answers those with membership
and global-state frames 2008/2021 and 2028, then opens connection 3 (join 2047).
Those later responses and the secondary connection are not implemented by this
bootstrap change. The client timed out with **baboon** after 34.7 seconds
(selection to activity socket close; E was 34.2 seconds). It did not enter the
playable world. No enemies or mission objective coordinates were observed.

Reference connection 3's first global row (2061) is 195 bytes but still describes
activity 163, `act_cosmo_m0_5_hangar`; its initial scene at 2072 is 30,863 bytes.
Connection 4's first global row (2583) also describes Restoration. Thus a second
socket is not evidence of a different patrol mission; its precise world/peer
role needs integration with membership and live authority state. Do not solve
this by replaying the primary join on every socket.

Durable compact comparison and final screenshot:
- `captures/rpcs3/analysis/20260910-story/restoration-corrected-launch.json`
- `captures/rpcs3/analysis/20260910-story/restoration-corrected-baboon.png`

After the live runs, added guards for connection-bound profiles, prerequisite
ordering, and rejection of unsupported secondary bootstrap instead of reusing
primary fixtures. These guards are unit-tested; F tested the same bootstrap
packet selection/rewrite/interleave before these additional guards.

Validation: `go test ./...` passes, including exact captured profile fields,
Director selection/reset, token rewriting, extra-report tolerance, duplicate
suppression, live resource sequences, cross-socket interleave, profile binding,
and unsupported-secondary handling. `git diff --check` passes. No new game
patch, mission-completion replay, or story coordinate route was introduced.

## September 10 continuation: playable world, first objective and Ghost report

Runs G/H continued past the earlier F baboon boundary using headless GPU RPCS3
on `a7950x`, container `d1-bubble-20260910b`, custom binary SHA256
`4e8bd1020965cb16fbced0326bc745af007c7ed02e6309d8744b7ed965cca6cd`.
Game UUID `PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a`, patch manifest
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
This preserves the network/content patches; there were no new game force patches.
The eager-descriptor RPCS3 experiment remained enabled for these NVIDIA runs.
Local per-run raw evidence is ignored under `.d1/runlogs/restoration-20260910-{g,h,i,j}`;
shared evidence is under `captures/rpcs3/analysis/20260910-story/`.

Quest prerequisite caveat persists: deterministic menus selected Titan and orbit;
explicit debug bundles `initial_975b_to_98b4` and `zavala_restoration`, with
`generated_completion=false`, exposed Restoration. Normal Zavala completion and
persistent quests are not validated. Director selector was exactly
`08c395f3cf0b10f4b3a6a406`; the arbitrary-zone research was already preserved in
commit `6112513`, branch `research/arbitrary-activity-load-20260910-preserved`.

Implemented the secondary join/scene/membership handoff and ongoing client-0f
sensor keepalives. Run H stayed connected while loading, but initially remained
black/ship-camera mode 5. The primary 43-byte C06 at live frame 353 was player
readiness, distinct from its initial stream-start message. Both use typed key
`4786c0e0:12:5`; treating them as the same once-only fixture lost the response.

Controlled H interventions (all logged locally with exact source frame):

1. Reference 2166's single S05 did not release world loading.
2. Reference 2221's three primary S05 bodies (732/68/58) and 2222's secondary
   S05 (47) released the player to first-person camera mode 4, rifle ammo 22/189.
3. After reference-48 admission replies (2231/2238/2237/2245/2244), reference
   2286's three primary S05 bodies (22/363/750) activated **RECON THE CRASH SITE**
   and its white diamond. This is direct evidence of missing authoritative
   objective state. References 56/48 are kind-1 insertion/world references,
   not yet physical-bubble IDs.

These startup replies were integrated behind typed sensed-state, authority and
membership requests. Context and no-map sensor sequence values are rebased
above live keepalives so slow loading does not rewind captured counters.

Luna used `gpt-5.6-luna`, fast service tier, low reasoning, and continued the same
thread `01a08df4-c7a3-7ce2-94bc-4e82f4c10361` across survey segments 2/3/4.
Only in-world movement was visual. Segment 4 reached the ship in 24 turns and
747.64 seconds; 20–30-second inference latency became common as the conversation
grew (one compaction was slower). No enemies, attacks or damage were observed;
there were occasional red radar sectors. Those sectors are not visual evidence
of enemy actors. Segment 4 stopped at the Deploy Ghost prompt without interacting.

Memory work: first-person actors need the same head-minus-1.65 relationship as
Tower, but the allocation moved to entity slot 5 (`0x602ae750`). Added unique
entity-table discovery and camera mode 4 validation. Physics ownership must
come from entity slot+0x0c (`65fb8005` in H), not the accessory table's same
index. The latter only happened to work for Tower slot 0. Two measured hops
(facility road, cave junction), each followed by ordinary stick input and dwell,
passed in 18.56 seconds. The measured ship pose is
`[-79.35233306884766,-653.9296264648438,6.629633903503418]`, yaw/pitch
`[2.282482862472534,1.9270316897745943e-7]`. All three are now in
`tools/input_examples/routes/restoration_opening_revisit.json`.

At the ship, the first two-second Square hold did not complete deployment. A
five-second hold did: Ghost visibly scanned the ship. Live secondary frames
6896/6897 contained C12 incidents (17/62 schema bytes), and 6898 contained a
78-byte C06 starting `d7f68da0:4:52`. The entire 78-byte sensed body exactly
matches hardware connection 3 frame 2637. The reference then clears the crash
marker at primary 2642 and sends further authoritative updates at primary 2646
and secondary 2644. Live H ignored those inputs, kept Ghost scanning and retained
the same objective. No objective completion is claimed.

The reference authority handoff 2522–2613/third activity connection 2567 occurs
before the matched Ghost report; its trigger/hosting role is not proven. It
must not be described as a connection directly opened by Ghost. This, shared
instance ownership, sensed/incident decoding and the first authoritative mission
transition are the next implementation boundaries.

RE/tooling results:

- Read-only runtime catalog: 351 sensors, 17 sense/auth schema families;
  178 other registry resources did not resolve as matching sensors. It records
  key/variant/index, schema handles and activity association, not invented names.
- Family 32 (`80802a1b`) field-8 array contains ten waypoint entries with vector3
  positions. Strict decoder extracted four marker changes (2286/2642/2840/3265),
  leaving 30 other deltas unsupported. First marker XYZ is
  `[-83.9132538,-651.8060913,8.7756624]`; second is
  `[-15.6836271,-706.1744995,0.8683478]`. These are marker targets, not safe hops.
- Family 12 sense/auth schemas decode their fixed state using an opaque 64-bit
  field; no entity-ID semantics are claimed for that field.
- Family 15's common 41-bit delta updates a nested counter. Meaning remains open.
- Family 4's Ghost report decodes through fixed state to an unsupported type-34
  array codec. This is a concrete next decoder target, not a reason to guess
  offsets or globally replay every recorded packet.
- `analyze_story_sensors.py` now extracts the first C06 identifier without
  conflating its body with the S05 framing.

Durable artifacts: `restoration-in-world.png`, `restoration-first-objective.png`,
`restoration-ship-prompt.png`, `restoration-ghost-later.png`,
`restoration-ghost-objective-stalled.png`, `restoration-waypoints.json`,
`restoration-reference-waypoints.json`, `restoration-sensor-catalog.json`, and
`restoration-ghost-interaction.json` in the shared evidence directory above.

Cold run I exposed variable initial C06 packetization: H had 368/285-byte
fragments, I one 526-byte packet. Counting a second fragment incorrectly blocked
secondary readiness. Replaced that count with the stable 19-byte
`d7f68da0:1:30` local-state report (reference 2132), gated on initialized secondary
state. Added captured positive and unrelated/truncated negative tests. Run J
is the fresh validation of that correction; its result is recorded below.

### Fresh run J validation

The corrected readiness gate passed. All primary/secondary startup,
player-ready, reference admission and opening-objective fixture branches fired.
The fresh game entered first-person Restoration and displayed Recon the Crash
Site without raw activity-packet debug injections. The orbit quest-bundle bypass
remained explicit. Automatic startup evidence and screenshot are saved as
`restoration-automatic-startup.json` / `restoration-automatic-objective.png`.

The actor allocation moved again to `0x602aea50`; automatic entity/physics
lookup worked. The initial three-hop replay physically reached Deploy Ghost in
25.26 seconds, but full-frame OCR failed on scenery. A narrow HUD text crop
fixed verification. Replaying all three hops then passed in **25.77 seconds**,
including the Deploy Ghost OCR gate. Evidence: `restoration-revisit-result.json`
and `restoration-revisit-prompt.png`. No objective completion is asserted.

Validation: `go test ./...` passed; Python unittest discovery passed 15 tests
with one platform-specific skip. Python compilation and `git diff --check`
passed. Captured schema tests cover the first waypoint position, exact Ghost
sensor identifier, truncated data and unrelated readiness keys.

Fresh J replay also reproduced the Ghost interaction: frames 854/855 were the
17/62-byte incidents; frame 856 again exactly matched the reference 78-byte
`d7f68da0:4:52` sensed body. After 57.7 seconds the objective still had not
advanced, and the connection remained alive. Evidence: `restoration-fresh-ghost.json`
and `restoration-fresh-ghost-stalled.png`. Owned RPCS3 PID 99616 and server
PID 84881 were stopped; remote status reported no emulator processes.
