# September 10, 2026: collection quest survey

Work continues from `e36f28c`. The user requested a collection quest with
multiple pickups, Luna exploration, measured coordinates, and a first test of
sensor semantics without a matching hardware recording. **The collection-count
test is not yet complete.** This log records evidence as the experiment proceeds.

## Candidate and actual client definition

Web candidates considered:

- [A Broken Will](https://www.destinygamewiki.com/wiki/A_Broken_Will), Withstand
  the Elements: ordinary planetary materials; the live client displays only
  an Incomplete checkbox. Rejected as the primary count experiment.
- [A Sword Reforged](https://www.destinypedia.com/A_Sword_Reforged), Essential
  Elements: 10 rare planetary resources plus elemental ability kills. Selected
  the Arc variant, Zeptocyte Cores from Cosmodrome Spinmetal. Rare drops add an
  unresolved loot-selection dependency; a successful ordinary harvest need not
  increment the quest.
- Shattered Past's Calcified Fragments would offer fixed distinct pickups, but
  current Dreadnaught admission is not a working baseline. See current
  `notes/private-server.md`; old Dreadnaught RE logs contain corrected false
  identifications and must not be used as authoritative bypass instructions.

The installed client verifies:

| Raw kind | Public hash | Displayed step | Counter |
|---|---|---|---|
| `9731` | `2229c2f9` | Withstand the Elements | Incomplete checkbox |
| `9738` | `638f8101` | Essential Elements, Arc | Materials Gathered 0/10; Arc Ability Kills 0% |

Durable screenshots and poses are under
`captures/rpcs3/analysis/20260910-collection/`. These are explicit debug-seeded
steps, not earned prerequisites. The fixture
`tools/input_examples/quests/essential_elements_arc.json` targets Titan slot
282 and replaces any debug-recorded quest in that slot. The endpoint does not
generate objective/counter rows; the zero UI is not proof that progression works.

An attempted `next_step` request with an explicit different kind unexpectedly
used old-kind+1 (`9732`) and public hash zero. That is the endpoint's current
implementation, not a client inference. It was immediately replaced using
`action:add`, and the returned kind/hash were asserted before UI verification.
Final Essential Elements runtime key for this run: `60000019d457b19a`.

## Run and first survey

Local ignored evidence: `.d1/runlogs/collection-spinmetal-a/`. Server binary
`.d1/bin/d1-v2-script-final`, fresh SQLite, seed `tower-solo-gold`, LAN listeners
at `192.168.1.196`. Deterministic setup runs to orbit, explicitly dispatches the
existing Amanda/Zavala debug bundles, then launches Restoration. It does not
use a capture of this collection quest.

Remote custom RPCS3 runs headless on `a7950x`, Docker
`d1-bubble-20260910b`, Xvfb `:99`. Game UUID
`PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a`. Patch provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
The baseline executable and emulator are unchanged. No coordinate writes were
used during first exploration.

Luna uses `gpt-5.6-luna`, fast tier, low reasoning, one resumed conversation
`01a08e60-1121-71b0-b295-0742f2d5bb2d`, through
`tools/rpcs3_visual_drive.py`. Directories `luna`, `luna-interiors`, and
`luna-pickups` continue that conversation across supervisor quest-menu pauses.
The model can only return bounded controller actions. Parent code records
screenshots, actor/camera poses and input start/end times.

Initial short ground survey found no prompt. Expanded exploration reached the
industrial yard and an open metal shed with stairs, consoles and cabinets.
The yard screenshot clearly contains humanoid enemies. This qualifies the
earlier opening survey's negative enemy observation: absence in that earlier
view did not establish absence throughout the Steppes.

At `luna-interiors/022`, the client displays **Revive Dead Ghost**. Luna
mistakenly classified this as a mission interaction and initially skipped it.
The supervisor corrected that: Dead Ghost is a separate collectible control,
distinct from the crashed ship's Deploy Ghost. A resumed visual trial is
returning to collect it. Its measured prompt pose is approximately
`(-28.085468, -633.118164, 10.733101)`, yaw `4.114332`, pitch nearly zero.
It must not be counted as a sword material pickup.

The read-only live registry still resolves 351 sensors and 178 nonmatching
resources. Movement reports include families 1, 3 and 28; their changing
first identifiers are not evidence of harvesting. Prior to any Square pickup,
the incident envelope decoder sees event groups `469,2841,1623` and `2665`.
Their event-specific semantics are not established.

## Supporting analysis

`tools/analyze_collection_trial.py` joins visual observations and poses with
input timestamps and selected-account/main BAP traffic. It extracts strict C12
envelopes, first C06 identifiers, and length-delimited S05 records. It does not
infer item awards, quest progression, or causality from temporal overlap.
Its envelope parser is checked against the preexisting hardware Ghost incident
and rejects truncation, extra/nonzero padding, and excessive counts. That
hardware vector tests framing only, not collectible semantics.

Local package work used tiger-pkg on Linux with existing local Oodle support;
no DLLs, package extracts or game binaries are tracked. Build source and output
are under `/dev/shm/d1-collection-pkg` on `a7950x`, using temporary `--rm` Rust
containers. `pkg4` is an analysis-only symlink view excluding patch 5, matching
the old kind table. The default max-patch view changes tags, so blindly resolving
old row tags against installed patch 5 fails. Known live raw kinds were verified
by their actual UI, independently of that extraction view.

The kind table maps `9738 -> 80a62e20`, with two objective references at `0179`
and `017a`; the meaning/encoding of their runtime progress is not yet established.
Localized string hashes are bank-scoped: flattening all banks into a single
hash map collides (for example Cosmodrome Reconnaissance versus another bounty
title). Use bank+hash, then verify the client display. Old display-row notes
also differ by a four-byte extraction prefix; inspect row size/layout first.

## First collectible interaction and reload trial

The first measured Ghost prompt was revisited with
`uv run tools/rpcs3_mission_route.py replay tools/input_examples/routes/steppes_shed_dead_ghost.json --container d1-bubble-20260910b --trace .d1/runlogs/collection-spinmetal-a/traces/decrypted_bap.jsonl --output-dir .d1/runlogs/collection-spinmetal-a/ghost-revisit-uv`.
The guarded jump passed in 8.96 seconds. An earlier plain-Python invocation
failed before memory writes because Pillow was missing; use `uv run`.

Luna's same resumed fast/low conversation then used the dedicated
`steppes_dead_ghost_pickup.md` instructions: pre-input checkpoint, Square for
two seconds, three-second observation, then ten-second dwell. The prompt
vanished with blue particles. No award notification appeared; the sword quest
still showed 0/10 when inspected afterwards. This is a collectible control,
not a sword-material pickup. Durable visual/input/packet evidence is
`captures/rpcs3/analysis/20260910-collection/dead-ghost-control.json`.

The secondary activity connection sent C12 at frame 4565 during that hold.
The existing strict decoder reads event IDs [1504,1777], no arguments and a
74-byte opaque payload. Neither a new C06 nor a nonempty S05 appeared in the
interaction window; no generated main request or main resource-list update
appeared either. The current mission adapter drops multi-ID incidents and the
DB remained at revision 2 / crash_site. The new Go fixture validates this
previously unseen input without changing the decoder.

Continued cave exploration stopped when the visual driver's traffic guard
reported no fresh activity traffic. PINE still reported running and RPCS3 used
CPU, but the screenshot stopped changing. Recent emulator output contained
fragment-program rejection errors. This is correlation, not a demonstrated
cause. No disconnect screen was observed. Preserved local diagnostics:
`collection-spinmetal-a/emulator-stall-tail.log` and
`after-driver-traffic-stop.png`. Stopped owned emulator PID 104985 and server
PID 87352.

Created `collection-revisit-b` with a SQLite backup of run A's post-pickup DB,
then restarted the same headless custom emulator/baseline game binary. Seeded
Essential Elements again because the fixture login does not reconstruct all
persisted quest items. Deterministic menu setup reached orbit. The first timed
Restoration selection missed the node by about 48 pixels; the automatic cursor
detector then matched the map background rather than the real cursor. Stopped
that owned helper, released the controller and recovered with bounded pad
inputs and screenshot checks. The recovered card explicitly showed
Restoration before launch. No Luna menu driving was used.


The first reload jump returned `unverified`: it wrote the requested pose, but
its post-write physics ownership check failed (`physics component belongs to
another entity`). It was not a pre-write rejection. After inspecting the
stable in-world screenshot, the repeated guarded route passed in 8.79 seconds.
The screenshot already showed **Revive Dead Ghost** again. This demonstrates
missing collection persistence in the current end-to-end flow with preserved
DB, rather than a persistence claim inferred only from code.

Luna repeated the pickup in the same conversation, held Square two seconds,
and observed the prompt absent through another 13 seconds of dwell. Repeat
frame 747 carries the same C12 IDs [1504,1777] and 74-byte payload length.
Payload bytes 0–3 and 45–53 differ; their semantics remain unresolved. A C06
`d7f68da0:1:34` followed at frame 756. That identifier appeared 63 times in the
first run, including before pickup, so it cannot be called a collectible-only
sensor from timing alone. The live registry associates it with sensed schema
80800357 and authoritative schema 8080071e. There was no nonempty S05 or main
inventory projection in either input window. Durable reload evidence:
`captures/rpcs3/analysis/20260910-collection/dead-ghost-reload.json`.

Revisited the previously measured cave-junction waypoint from the earlier
Restoration visual survey; the guarded route passed in 9.38 seconds. Resumed
Luna at that landmark to visually enter new caves, rather than spending more
of the session returning across already mapped ground. No unmeasured node
coordinates were invented.


The resumed cave trial entered the shallow rock cave under the large outcrop
and walked to its low-ceiling end, with no harvest/chest prompt. The measured
interior pose is `[18.332048, -673.349243, 5.686054]`, yaw `1.952583`.
Evidence: `captures/rpcs3/analysis/20260910-collection/empty-rock-cave.png`
and `resource-search-landmarks.json`. Luna next called a narrow outdoor metal
alcove a second interior. Supervisor screenshot review rejected that claim;
the model's textual checkpoint is retained alongside that correction. A route
correction arrived after its last request had already started, so the driver
was resumed in the same conversation for a final bounded entrance search.
Do not count that alcove as a cave or room, or report a two-interior negative
result from that trial.

The repeated memory return to the earlier cave-junction landmark passed in
9.58 seconds. The next Luna description explicitly excludes the old cave,
industrial shed and wall alcove, and searches across the road. Directional
instructions remain approximate; actual poses/screenshots are the evidence.


## Final outcome and cleanup

The final bounded Luna search inspected the opposite terraces, a blocked rock
gap and a sandy ridge. It found no second accessible interior or resource
prompt. The supervisor then used deterministic controller inputs to inspect
Essential Elements: **Materials Gathered 0/10; Arc Ability Kills 0%**. This is
an incomplete material-count experiment, not a successful quest test. No
Spinmetal or chest was collected. The absence of a prompt in these surveyed
places does not prove global absence or identify a resource-spawn defect.

The useful new control is the visually discovered Dead Ghost: two real
interactions across reload, matching incident IDs, local disappearance,
missing persistence, and no inventory/quest projection. Its guarded coordinate
revisit is reproducible in about nine seconds. The general incident envelope
decoder works on this previously uncaptured interaction; the 74-byte specific
body and generic quest/collection reward path remain unimplemented/unresolved.

Run B's correlation report covers 21 observations and one Square attempt;
there are zero envelope errors. The single Square is the repeat Ghost, not a
resource-node pickup. Final compact evidence is
`captures/rpcs3/analysis/20260910-collection/final-result.json` and
`essential-elements-final.png`. All larger traces/screenshots remain ignored
under the two per-run directories. Collection and quest state need correct
account/character scope, persistence and duplicate handling; activity lifetime
alone is insufficient.

Validation: `go test ./...` passed; five focused Python analyzer tests passed,
including the new multi-ID live vector, every truncation and partial JSONL
handling. The recorded Ghost route passed validation and live prompt checks
in both runs. `git diff --check` passed. No production decoder or award logic
was changed to force a success.

Released controller input and stopped owned remote RPCS3 PID 110162 through
`tools/rpcs3ctl.py`; status confirmed no RPCS3 process. Stopped owned local
server PID 91525. No other remote services or containers were stopped. Baseline
emulator/game binaries were unchanged throughout.
