# October 2: startup state versus capture scheduling

This is a bounded offline audit and read-only RE followup. No serving behavior,
client binary, emulator configuration or persistent game state changed. The user
permits different counters and scheduling when behavior is verified in-game;
an extra/missing captured intermediate state is therefore a question to resolve,
not by itself a reason to insert a delay.

## Prior-state correction

`readStartupAuditPrior` previously restored sequence, cinematic, player and
scoreboard authority but discarded family17 timers and family32 objectives.
It now restores timers with the existing typed decoder and merges all optional
fields of earlier objective records. Reset records use the known constructor
defaults. The decoder checks the complete record extent and padding; comparison
target rows are still read only after the actual handler/writer has run.

This is opt-in `offlineaudit` code only. No fixture payloads enter serving code,
and no large golden payload tests were added.

## Corrected findings

The complete source chronology and content bindings are in
[`startup-controller-semantics.json`](../captures/ps3/analysis/peer-parity-20261002/startup-controller-semantics.json).

- Dark opening objective `ff4a0c1a:32:0` is logical Phase0 initially, **Phase1**
  at45031, then Phase3 with the authored map8 waypoint at45091. Earlier notes
  called45031 Phase2; that is its raw three-bit value before subtracting bias1.
- Venus `6d4a34f4:32:7` is Phase0 initially, logical Phase2 at14081, then
  Phase3 with its map21 waypoint at14121. Restoration hangar objective
  `1200a031:32:10` independently goes Phase2 at3317 to Phase3 at3325.
  These observations do not establish a universal Phase2 requirement.
- Dark's timer `bdf3e29c:17:30`, authored
  `wave_encounter_fallen_blast_transition._respawn_timer`, begins with sample10,
  duration300. Its samples advance310,610,910 through2710 in the inspected
  window, preserving Running=true and duration300. Rearming continues after
  the opening objective is retired.
- Restoration carries the same timer and samples10 through4810 in300-tick
  increments, before and after its hangar objective. The timer row coinciding
  with Dark's startup is an independent ambient deadline, not demonstrated
  output of `activity.ready`. Nothing here authorizes repeating every timer.

Restoring missing prior state does not remove the existing strict Dark window
mismatch: generated four rows versus captured three. Its lifetime/16-player
handshake and six-sequencer stage are correct; generated opening presentation
appears earlier, while no ambient rearm producer is invoked by the isolated
Started input. The audit declares immediate dispatch at preceding tick293;
retail's timer deadline310 has not elapsed under that declared clock. A timer
comparison would additionally need an explicit elapsed-time input and supported
ambient controller policy. Comparing just these row counts conflates those
obligations.

Venus Ready still matches both records. Started matches18/19 records and
ordered keys; the remaining difference is the early Phase3/waypoint authority
instead of Phase2. This remains an intentional current-policy difference to
validate, not a newly proved gameplay defect. Both current production paths
select the intended opening objective at readiness; neither observation proves
that gameplay progression should wait for a captured timestamp or preload.

## Bounded reverse engineering

The authored Venus binding is config80fec238 descriptor+464, component80802590,
registry/family/index `6d4a34f4:32:7`, auth schema80802a1b. The ambient timer is
config80cd0356 descriptor+16c, component80800497, auth schema80800725. Exact
source hashes are in the evidence JSON.

Read-only Ghidra used the existing a7950x project and CA-only ELF SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`, with
provenance
[`EBOOT.1.24.ca.elf.patches.json`](patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json).
Descriptor011b88bc, component/schema-handle materialization scans and resource
accessor followup did not recover the objective phase producer. Getter0020f368
loads resource+104 and caller0027a1f8 resolves that sensor handle; neither proves
Phase1/2/3 semantics. The previously identified debug update pool remains
unlinked to replicated objective authority. No gate or field name was invented
from those negative results, and no client patch was saved.

## Validation and remaining decision

Source snapshot `source-startup-semantics-20261002-manifest.json` contains1280
files, SHA256
`bf2f4d7d760f7f0eaf5acca020b2b3d3426dc8b370d26d48dd8d72dbc1a12273`.
The exact source overlay was checked on a3950x in the existing isolated check
tree. Log hashes are in the evidence JSON.

- Opt-in prior-Playing controller comparison plus all three typed controller
  chronology cases pass (`startup-semantics-verified-20261002.log`,1.068s).
- Focused ordinary startup behavior tests pass
  (`startup-semantics-behavior-20261002.log`,0.653s).
- The old strict whole-window Dark audit still reports its known mismatch;
  its assertions were preserved and are not represented as a passing check.
- Formatting and diff checks pass for the audit edits. Unchanged production
  behavior does not require another broad race/full-suite run in this slice.

The next native check should inspect Dark's **first** objective text/waypoint,
then actual Skywatch trigger replacement and later interaction progression.
For Venus, inspect the opening objective/waypoint while primary Current80 is
authoritative; Requested224 must remain preload. Correct initial presentation
and actual subsequent progression can accept omitted intermediate phases;
final results alone cannot establish that. Ambient timer respawn behavior is a
separate authored-controller/native encounter question. No native run was
started in this task.
