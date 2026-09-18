# Warmind opt-in objects initialization — September 18, 2026

Added `-warmind-local-initialization objects`, layered on the existing `members`
experiment. The default remains captured initialization. This mode replaces the
same53 package-local records at fresh Terrestrial entry and preserves the
ownership header, order and71 global/resident records.

Three additional named local objects receive explicit fresh authority from the
audited native58400 definitions:

- `obj_placement_m2_o3a._object` (terminal47): generation1/enabled, null source;
  80802140 field0=1, named global `obj_placement_m2_o3a._object_filter` reference,
  field2=0/field3=false; 8080279a with field2=1 and other fields0.
- `o_basement_door01` (door0): generation1/enabled, null source; 8080279a with
  field2=1 and other fields0.
- `obj_placement_m2_o4b._object` (array48): generation1/enabled, null source;
  8080279a field2=1/field6=1 and other fields0; 808014e4 fields0/1=0/1.

The initializer resolves object and filter identities by package name within
Warmind scene bec55037, registry85639451. It requires the filter to be global.
It does not replay sensed suffixes, session clocks, ownership epochs or squad
seeds. The generated record sets its sensed-presence bit false; existing
nonlocal/global state remains untouched.

This adds a meaningful terminal-interaction checkpoint after first-room actor
and door checks. It still omits later guard vector arities and initial-only wave
routing, so success here is not proof of a fully generated mission. See the
separate dependency audit `2026-09-18-generated-object-dependencies.md` for the
later full door/array authority repairs and unresolved preparation effects.

Tests compare all three complete authority prefixes against native58400, prove
that precisely these three records differ from `members`, preserve all71 other
records and the42-bit header, and retain all53 local replacements and124 total
records. Same-mode re-encoding is byte-identical. Application validation accepts
`objects` while malformed modes remain rejected. Focused BAP/app initialization
tests passed. No live process or mission script changed; live A/B remains pending.
