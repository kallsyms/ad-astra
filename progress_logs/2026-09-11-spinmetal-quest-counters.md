# Spinmetal harvest and Essential Elements counters — September 11, 2026

User requested returning to Spinmetal collection and observing quest progress.
Run: `.d1/runlogs/spinmetal-quest-a/`, headless GPU RPCS3 on `a7950x`, Docker
`d1-bubble-20260910b`. No new client patches. Booted
`EBOOT.1.24.signon8443.signedmanifest.elf`, UUID
`PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a`; provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

SQLite was backed up from visibility H. The live run used the existing
`.d1/bin/d1-v2-spinmetal-probe-g`; deterministic character/orbit/Patrol inputs
and the existing guarded memory route were used. The new counter probe endpoint
was added afterward; its exact minimal body was tested independently via the
existing raw debug event during the live session.

## Quest setup and baseline

The manifest confirms Essential Elements Arc, kind 9738/hash638f8101:
Materials Gathered hash2634200877, target10; Arc Ability Kills hash2392690548,
target500. Ordinary Spinmetal is not a guaranteed Zeptocyte Core award.
The active kind table independently resolves Zeptocyte Cores to kind9142,
hash3134344707, definition80a62792. No retail rare-drop policy was inferred.

The DB quest appeared in the first selected-reference projection but was absent
from the final quest menu: later captured main state replaced its reference.
Re-adding through `/debug/quests` after launch restored the visible quest at
runtime key60000019d457b1a9, slot282. A first raw probe to the old, invisible
quest was discarded as evidence of UI behavior.

## Actual harvest

The Mothyards route passed in54.798s. The only resource activation was the
same bounded bdf9e3c6:4:3 counter1/true record used in clean visibility H.
Read-only interactable inspection found definition80ccbef3 at
[-352.086304,-575.064575,11.206281]. Safe player landing was x+1.5m,
yaw pi/pitch0.4. Three-second dwell and six-second Square hold passed in
16.310s. An initial route requesting a12s action failed validation before
inputs; it was corrected to the runner's supported six-second hold.

Client C12 frame2038, time1789193537.456169, contains events[1504,2677]
and a74-byte payload. The quest remained0/10 and0%. No main0x7b appeared
for270.399s afterward, ending at the explicit ordinary-inventory probe.
The registered interactable remained in the catalog after the interaction;
registration is not equivalent to visible/unconsumed state.

The inventory control constructed selected-reference slot9 as kind863a,
runtime key0, quantity1 (slot was empty in the initial snapshot). This made
**Spinmetal** visibly appear on the Materials page while the quest stayed0/10.
It was a non-persistent diagnostic projection, not an automatic harvest award.

## Counter isolation and an important correction

The quest item's schema80801732 has root.5 (eight biased signed16 values)
and root.6 (eight biased signed32 values). Its package definition contains
808019c3 indices447/448 and earlier objective references0179/017a.

Initial paired-array probes with root.5=[447,448] succeeded:

- root.6=[1,0] -> Materials1/10, Arc0%.
- root.6=[2,50] -> Materials2/10, Arc10%.
- [0,0] reset both before harvesting.

The initial interpretation that root.5 keyed the UI counters was **refuted**:
swapping pairs to root.5=[448,447], root.6=[50,2] displayed Materials10/10
(clamped) and Arc0%, not the previous2/10+10%. Setting root.5 entirely to-1
still allowed root.6=[1,0] to display1/10. Finally, a **root.6-only** delta
displayed2/10+10% with every root.5 entry still-1. UI association is positional;
the broader root.5 meaning is unresolved.

Minimal wire form: six absent field bits, root.6 presence, eight biased32-bit
values, one zero padding bit. Total263bits/33bytes. Live2/50 body:

```
030000000500000065000000010000000100000001000000010000000100000000
```

The final codec emits this numeric-only form. It deliberately leaves root.5,
item identity, kind and all progression/perk fields untouched. The debug event
requires the selected character's9738 quest, a main session, explicit materials
0..10 and Arc kills0..500. It allocates live BAP sequences and does not persist
anything or assign a loot outcome. The file-driven Python helper records its
request/result. No automatic harvest response was added.

## Evidence and remaining work

Durable packet/visual record:
`captures/rpcs3/analysis/20260911-collection/spinmetal-quest-counter-trial.json`.
This includes the ordering/unset-selector controls. Adjacent quest screenshots
and `spinmetal-projected-inventory.png` preserve actual UI observations.
Successful observed landing:
`tools/input_examples/routes/cosmodrome_spinmetal_quest_observed_a.json`.
Its node position must be checked on a new activation.

Missing gameplay remains: authoritative harvest identity/eligibility,
deduplication, ordinary material credit, eligible rare loot, atomic durable
inventory/objective state, and replay-free projection on reload. A capture
of a real Zeptocyte Core award would settle the retail companion-item/reward
messages and eligibility evidence; ordinary Spinmetal alone does not do so.

Before exit the UI counters were reset to zero, pad state cleared, owned
RPCS3 PID267447 stopped, and owned server PID60137 stopped. The probe file
was renamed `probe.disabled.json`. Physical PS3 capture processes were untouched.
An initial SQLite test hit disk-I/O failure on the nearly-full local disk;
removing only our obsolete27MB probe-f binary allowed the test to pass.

Final verification: `go test -p 1 ./v2/...` passed after reducing the codec to
the live-proven33-byte form. Tests cover exact independent wire bytes,
truncation/padding/unsupported fields, range validation, main-session scoping,
missing item rejection, increasing resource/app sequences, and unchanged DB
items across repeated probes. The Python helper's dry run and the checked-in
route validation passed. `git diff --check` passed. No files were committed
or staged, and unrelated existing changes were preserved.
