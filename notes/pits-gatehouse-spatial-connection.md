# Pits Gatehouse to Lower Citadel

The correct Moon destination is `80d6e002`. Its Gatehouse map12/Current96
selects world `80d76236`, which links at `+0x6c` to spatial `80d76279`.
Related row0 contains signed name indices12/11 in `80d6e003`: row12 names
spawn `2e68009f`, and row11 names Lower Citadel `110efbdc`, map5/Current40.
The [source contract](../captures/ps3/analysis/20261009-pits-entry/gatehouse-lower-citadel-spatial-join.json)
retains exact bytes and manifest-selected compressed-block hashes. The owner's
single selected-world read stopped at its original pointer bound; this is
selection metadata plus offline package proof, not a native definition-body
read.

Spatial `+0x20` selects `80d6ef6a`. Its row labelled12 has authored points
`(-58.566,-91.846,-37.2)`, `(-71.1,-132.751,-37.413)` and
`(-11.95,-133.783,-42.541)`. Associated source records concentrate in the
western, lower corridor. This supports inspecting the western descent from
the previously qualified Gatehouse floor near `(-24.53,-93,-40)`. Point order,
geometric roles, floor support and the native acceptance predicate remain
unproved. These are route-search clues, not new teleport destinations.

The earned upper gate and the loaded96 floor have independent native evidence
in [trial7's receipt](../captures/rpcs3/analysis/20261009-pits-replay/trial7-earned-gate-and-lower-exit.json).
The earlier northward movement from that floor did not admit40. No connection
to the second wrapper's `dg_portal2_door_rune` has been established, so this
join supports no door toggle. Target40 must become native Current through
ordinary passage before any target-map relocation. The old ignored
`moon-map-spawns.json`, which actually described destination `80d24002`, is
excluded.

Lower Citadel map5/Current40 selects world `80d6e029`, whose `+0x6c`
links to spatial `80d6e02f`. Related row3 contains name indices14/48:
spawn `a842d7ab` and Summoning Pits `f25cea8d`, map14/Current112, root
`80d77134`. The [second source contract](../captures/ps3/analysis/20261009-pits-entry/lower-citadel-summoning-pits-spatial-join.json)
preserves the exact joins, 26 associated source records and compressed-block
provenance.

Spatial `+0x20` selects `80d6ef4e`. Its row labelled14 contains
`(-48,47.5,-52.8)`, `(-36.75,56,-52.3)` and `(-22,69,-47.05)`.
The associated records cluster east/northeast, mostly above the source floor
near `(-43.5,45.5,-56)`. This supports searching for an ordinary rising or side
passage toward `x=-38..-22, y=56..69`. It does not qualify a landing, ordered
route, portal plane, door action or Current112 admission. The owner's selected
metadata read rejected its original static pointer bound without dereferencing
the resource body.
