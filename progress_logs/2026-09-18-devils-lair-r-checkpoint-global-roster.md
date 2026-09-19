# R checkpoint: omitted shared initialization roster

Read-only audit of trial R server `151ff40`; client provenance is
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No client controls, memory writes, or gameplay changes were performed.
Compact record identities and hashes are in
`devils-lair-20260918-evidence/checkpoint-r-global-roster.json`.

R delivered both full 520-bit player reset snapshots at frames1609/1630. The
latest owned player C06 remained the pre-reset death frame1586, sequence5,
core `80000013811c9dc5e9`. The client sent a new C11 ordinal19 at1627,
Extra3 at1635 and Extra4 at1640. The server buffered Extra4 without an error,
remaining at Load2 while waiting for a fresh player report. Thus this run does
not justify accepting the stale death core or weakening the admission gate.

Both live resets contained89 records. The native Refinery entry2396 contains179.
The exact missing set is43 scenario records (`3c3ec728`),38 shared sequence/
trigger records (`c65adeef`), and9 shared Lair records (`fe8501fa`: sequence22..29
and filter33:38). Six of the scenario records are map-local triggers42..47;
the other37 are global authored objective/sequence records.

This is not inferred merely from resources being loaded. Native July27 primary
connection1 reset frames9799 and9839 contain identical131-record snapshots:
39 scenario (37global plus Blastdoor22/trigger48),21common,23Blast-local,
38shared sequence/trigger,9Lair globals and oneRefinery globalfilter. The native
primary therefore explicitly initializes globals declared in other authored
scene descriptors. Filtering only the current registry loses those records.

Comparing shared scenario/sequence records against native Refinery entry2396,
only objective3 and music_intro01 (`c65adeef:5:32`) differ. Entry2396 has the
active entry objective and a fresh music start (field0=403, field1=0); native
checkpoint resets use the retired objective and stopped music. A checkpoint
fix should use neutral reset values rather than replay that stale start.
Captured player, progression and timer records must still be rejected and
replaced with owned generated records.

The pending timer is a distinct unresolved observation. Live1609/1630 timer
`4786c0e0:17:2` is228 bits, already reset=true, and byte-identical to native
2396/9799/9839. Changing its reset bit is not supported. Missing shared initial
resources are a concrete defect; a complete roster still needs a live test to
establish whether it is sufficient for fresh player C06/admission.

## Complete-roster implementation

`devilsCheckpointCompleteScene` now provides the checkpoint-only generator.
The shared union is scoped to the three authored strike states, not the other
Cosmodrome activities also present in the catalog. It loads88 neutral native
global records from `captures/ps3/analysis/20260918-devils-lair/checkpoint-globals.json`,
adds only the current scene's authored locals, preserves owned controller/wipe
and populated filters, and leaves18 player/stat/timer records to the existing
owned generator. Complete wire counts are179 Refinery,131 Blast and141 Lair.
The latter remains a reconstructed guard-entry checkpoint, not a captured run.

The Lair phase controller is a complete341-bit update with reset=false. The
checkpoint helper validates that layout and sets reset=true for initialization;
ordinary late-phase updates are unchanged. Sparse objective retirements are
replaced by the complete neutral objective initialization. Fresh player C06,
operation counters, scene epochs and solo ownership guards are unchanged.

Focused tests passed for all three complete rosters, exact neutral global bytes,
owned supplements, generated Lair filter retention, missing/foreign local and
player-source rejection, cache isolation, and the existing native session and
player generation regressions. Root will run full BAP/build and the live test.
The small integration patch in
`devils-lair-20260918-evidence/checkpoint-r-roster-hook.patch` changes only the
checkpoint hook's scene callback; ordinary admission/travel is untouched.
