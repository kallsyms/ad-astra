# Source authority lifecycle evidence

This bounded audit separates source-map ownership, entity-mask claims and
membership Current. It does not assert whole-handler retail byte parity or a
new live gameplay pass.

| Evidence | Independent inputs | Result |
| --- | --- | --- |
| `mask-comparison.json` | June 16 Tower and July 30 Guardian | Five release sequences; six source unions equal the complete 1,536-byte retail S17 masks. Independently computed disjoint deltas preserve every bit. |
| `empty-admission.json` | June 16 16:19 and 17:22 Moon loads | Owned map 1 withdraws with an empty mask, both after and before first Current. The withdrawal is S05; no simultaneous membership withdrawal or entity purge. |
| `native-excerpts.json` | 1.24 EBOOT, read-only Ghidra | Independent producer callbacks, empty-mask support, set-bit claim traversal, current/next byte epoch and local/fallback claim processing. |

July frame 4935 claims 14 bits while 4940 purges 13. In the later two-source
exchange, frame 5398's purge intersects only source 12 and frame 5400's only
source 13. A matching purge establishes participation; requiring every claimed
bit would reject a real retail sequence. The second source's purge must not
acknowledge the first. July frames 4373 and 4376 are two abandonment fragments
about 20.75 ms apart; June's reverse trip has no abandonment at all. Neither a
first-abandonment terminator nor a next-client-request terminator is valid.

The server now emits incremental claims immediately. The existing real Tower
handler two-lap regression compares their accumulated masks with independent
retail replies and preserves source owner/membership/scene ordering. New shared
handler regressions exercise duplicates, zero masks, first abandonment, distinct
sources, partial/unrelated purge, late fragments, epoch wrap, slice changes,
source revisit and failed delivery. They check emitted records and retained
lifecycle behavior; no new full-payload golden test was introduced. The compact
mask report computes deltas independently; it is not itself a production-handler
execution report. Neither run was newly held out in this stage.

Ghidra used the existing project copy and task-owned ephemeral containers. All
20 project files remain byte identical to the prior manifest; owned containers
were removed and unrelated containers preserved. The ELF SHA and tracked patch
manifest are recorded in `native-excerpts.json`. Decompiler warnings and
provisional types are preserved. Full working output remains remote; no game
binary or project is included here.
