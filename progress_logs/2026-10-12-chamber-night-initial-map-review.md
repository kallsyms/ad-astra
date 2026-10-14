# 2026-10-12 Chamber of Night Initial map correction review

The exact original cold48 F16 from frame610 was independently decoded through
the retained native808008a3 descriptor. It consumes341 bits and publishes
Initial0/index0/hashf2f9cf42/map2, while requested48's declared map is6.
The source constructor copied the playing phase's lifetime without replacing
its map; ordinary Startup normally replaced it, but the cold entry skipped
that path.

Moon's two-leaf correction sets Initial `MapBubble` from the declared scene and
adds actual InitializeScene/wholeS05/F16 checks for every14 scene constructors.
The focused suite passes31 test events. Replacing only production with the old
leaf compiles and produces13 wrong-map subcase failures, with Hellmouth16
remaining positive. The existing service and ordinary startup checks also
pass. Formatting, affected staticcheck0.8.1, server and same-source helper
builds pass remotely under capped parallelism.

The [independent review](../captures/rpcs3/analysis/20261012-chamber-night-initial-scene-lifetime-correction/independent-source-build-review.json)
verifies all13 payload/two reference pins, exact9283-entry manifest with only
the two declared deltas, inherited rows/modes, freshly read changed leaves and
both compiled binaries. Production differs from the parent by the three-line
Initial map correction. Normal source4e6eecfc/overlay707806c2/serverd416704e/
helperd8c9f080 are qualified for the exact19 private continuation.

The first private19 focus retained a stale fixture expectation: normal Resume
uses the saved empty scene as its restore target, rather than the previous
checkpoint's route-1. The owner is correcting that test only. Saved earned
cracks, empty outbox, original history and production scene policy remain
unchanged. Fresh scene48 entry will use the normal scene-ready path.

No corrected native entry or broad stall-cause claim is recorded here. The
separate recovered Wakening renderer reaches its matched CPU copy caller
return, but its following normal launch returns lime with coherent map6
publication and no Current/Ready. Those are distinct runtime boundaries.
Teleport-first travel remains in force for routine routes; original ownership
and physics refusals, mechanic inputs and uncertain-write limits remain.
