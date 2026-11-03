# Destination preference consumer review

The frozen source snapshot is
`c3faedefcc58f0a0f5ae0cef5f372ff08af4d67a7598bc02b76adf0d3bbd1659`.
`projection-consumers.json` retains the complete 76-match source search and
hashes of its seven matching files. The search includes symbol spellings,
stored JSON keys and request/API names across every Go, JS, TS, TSX, Python,
JSON and SQL source file in the full snapshot. It does not use a directory or
consumer shortlist. Test and historical/capture files are separate evidence.

The current code has no native visible consumer for the ten
`DestinationProjectionMode*` values or stored `last_destination` /
`orbit_background` preferences:

1. `debugapi/requests.go:130` validates the target character identity; the
   request's JSON field names only select the debug operation.
2. `debugapi/server.go:1979` builds the progression JSON patch. The handler at
   line1920 advertises an empty packet list and only calls
   `Store.UpdateCharacterProgression` at line1960.
3. `db/store.go:667` merges arbitrary patch entries into `progression_json`
   without dispatching client packets or running an activity adapter. Its
   `CharacterNativeValues` validation reads only the separately named
   `native_values` property (`investment/native_values.go:17`); JSON reflection
   does not interpret destination preferences as native values.
4. `CharacterDestinationProjectionMode` reads the three keys and returns a
   normalized label. Its only caller is `Session.destinationProjectionMode`
   (`bap/server.go:1559`), whose only caller is
   `noteMetricsAdmission` (`bap/metrics.go:16`). That label is used for metrics
   and can be replaced by the actually admitted activity's destination.
5. The controller flow's `set_destination` action merely sends this endpoint
   and records the response (`tools/rpcs3ctl.py:2243`); it does not convert the
   stored preference into a renderer command. The endpoint already explicitly
   reports `live_orbit_background:false` and `live_verified:false`.

This is a source-consumer conclusion, not an inference from a no-effect
screenshot. No storage names, accepted values or serving behavior have been
changed. Historical capture-backed backdrop/Director demonstrations remain
historical and do not qualify the current generated server.

Proposed precise corrections for coordinator review:

- Replace the comment before `SupportedDestinationProjectionModes` with:
  `These legacy values remain accepted for stored/debug compatibility and
  admission metrics labels. They do not select inventory, progression, an
  activity adapter or an orbit background. Native state comes from the owned
  database and validated Director selection.`
- The debug endpoint's `lastDestinationReason` currently says the destination
  selects an activity adapter. Replace that statement with:
  `This stores a destination preference. It does not change the orbit
  background, selected activity, inventory, quests or unlocks.`
- The endpoint's `lastDestinationProjection.applies_on` currently says
  `next owned inventory projection`. Describe it as
  `stored preference; no client projection`, keeping the response field names
  and accepted values for compatibility.
- Update `tools/README.md`'s Venus flow paragraph: its first debug call stores
  the preference; it does not expose Venus. The actual Director node must be
  available from the character's owned history/unlocks before the menu inputs.
- Mark the capture-backed `/debug/last_destination` paragraph in
  `notes/private-server.md:435` as a retired implementation, and link this
  current consumer finding. Preserve the captured historical observations.

These are proposals, not applied shared-source edits. The owner can apply the
wording after reviewing the exact-baseline evidence and any concurrent work.

## 2026-10-26 approved wording correction

The coordinator reviewed the complete consumer search and approved the three
comment/docs changes plus only the debug API's explanatory `reason`,
`applies_on` and `result` strings. These four-file changes are now applied in
the main workspace and preserved in `applied-projection-wording.patch`.
Preexisting tools/README edits were retained. Storage keys, accepted modes,
statuses, packet generation and all state behavior are unchanged.

`gofmt` and scoped `git diff --check` passed. Infrastructure applied the exact
wording delta to a separate frozen-baseline validation overlay: the existing
`TestDebugAPILastDestination*` tests passed (0.498s), and
`TestProjectCharacterInventoryUsesMoonFixtureForLastDestination` passed
(0.426s). The BAP target's first attempt lacked its original hardware capture;
infrastructure copied that exact fixture into only the overlay and reran the
same target successfully. No test was added merely to mirror the new strings,
and the native gameplay baseline binary was not changed. The infrastructure
receipt/log hashes are the final validation provenance.
