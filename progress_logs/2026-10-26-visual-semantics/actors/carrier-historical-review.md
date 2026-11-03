# Guardian carrier passenger evidence review

The September 27 Guardian trial supplies a historical joint passenger-allocation
witness. It does not isolate the passenger squad list, cohort generation, route
reference or operation. The current review is in
`carrier-historical-review.json`; original wire joins and selected original native
samples are in the adjacent `carrier-historical-*-join*.json` files.

Original S05 frame 9295 publishes the first carrier route, referencing family 56,
index 76. Frame 9296 publishes passenger squad family 1, index 14 and cohort
generation 1 together with that squad's demand `[3, 1]`. Independent decoding from
native schema `80800868` consumes exactly 308 and 104 bits. The preserved observer
then resolves the referenced squad in the carrier, observes phase 3, and records
four members after 0.724 seconds. The original first-drop image shows attacking
ground passengers. The before/after Dreg images and original incident records also
document a real controller-fired kill; this does not make every count reduction a
kill witness.

Frame 9872 publishes the second route, family 56, index 82, with passenger squads
16 and 15 and cohort generation 1. Its actor body consumes exactly 453 bits.
Separate preserved native identities resolve those squads to three and two
members; the second-drop image shows ground attackers. These images do not show
the complete carrier flight path or every release animation.

All three original S05 frames match the closed trace's payload hashes. Re-parsing
their actual selected-response bodies reproduces the indexed record bodies.
The checked historical source manifest matches the recorded trial manifest.
The current authority writer is equal after accounting for its later pointer and
error-return wrapper refactor. Five bounded native consumer windows match between
the analysis ELF and the current signed-manifest ELF. The archived 1,210-sample
observer file matches its recorded SHA-256; its full original is copied only to
the owned NAS evidence bundle.

The trial changed route, passenger state and demand as an authored sequence. It
does not establish an isolated generation restart, equal-generation suppression,
clearing behavior, operation enum, route motion or named argument effect. The
historical run used disclosed guarded travel, camera assistance and 100x player
vitality assistance, restored on teardown. Full Guardian completion remains
outside this witness.
