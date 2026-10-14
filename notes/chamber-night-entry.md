# Chamber of Night initial scene entry

The normal Initial lifetime now uses the declared scene's `MapBubble`.
`chamberNightInitial` previously copied `chamberNightLifetime(0)`, whose map2
belongs to the mission's playing phase. Ordinary startup replaced that field,
but a cold scene constructor could publish map2 for another resident map.

The original cold48 loading prefix contains one complete341-bit F16 authority
record: Initial phase0, phase index0, hash `f2f9cf42`, map2 and default spawn.
The requested48 scene declares map6. An independent native808008a3 decode
confirms this mismatch; see the
[original discriminator](../captures/rpcs3/analysis/20261012-chamber-night-cold48-loading-prefix/initial-lifetime-map-discriminator.json)
and [source/build review](../captures/rpcs3/analysis/20261012-chamber-night-initial-scene-lifetime-correction/independent-source-build-review.json).

The correction changes only the Initial constructor and its regression.
Actual `InitializeScene`, whole S05 publication and F16 decoding are checked
for all14 declared scenes. The old production leaf fails13 map cases while
preserving its already-correct Hellmouth16 case. Phase, hash, default spawn,
Ready and Started policies remain unchanged. Focused checks, affected
staticcheck0.8.1 and same-source server/helper builds pass on normal source
`4e6eecfc`, derived from accepted `1c7c8437`.

This establishes a constructor defect, without establishing a common cause
for native traffic silence. The exact19 continuation subsequently earned actual
Current48, Ready-only and Started with Initial Map6, then Temple24 and the
gate movie. Its [native admission review](../captures/rpcs3/analysis/20261012-chamber-night-native-anchor-temple-movie/independent-root-review.json)
keeps the isolated Atomic-to-Fast fetch/timing outcome separate from a claim
that Fast repairs the unchanged-word FIFO watch.

Normal177 is now independently complete: the actual Grave ritual admitted
three distinct Witches, followed by all three reconstructed defense cohorts,
the owned Telthor terminal and real final Shard Ghost interaction. Once2000XP
and the separately owned39109/selector888 objective were delivered; Results
showed21 kills,0 deaths and4 precision kills. Held Triangle4s produced normal
leave messages and Orbit before inactivity contraction. Health baseline was
restored before the Ghost, and original same-instance idle900000 readbacks
passed after departure. See the [final review](../captures/rpcs3/analysis/20261012-chamber-night-native-completion/independent-final-review.json)
and [native owned-objective delivery](../captures/rpcs3/analysis/20261012-chamber-night-native-completion/native-owned888-delivery-addendum.json).

The [known Temple-to-Grave route](../tools/input_examples/routes/chamber_night_temple_grave_known.json)
uses a measured Current24 floor at295.426/-92.478/-53.850, then one ordinary
westward corridor crossing. Source connection vectors and spawn facing are
direction hints; they are not ordered paths or collider bounds. The original
Grave row512 write remains UNVERIFIED, separate from later stationary support
and the actual ritual event. Personal kills remain separate from nonowned
combat reports and native quota exhaustion.

Routine travel follows the user's teleport-first direction: reuse measured or
qualified floors with the original current/residency/owner/physics guards,
then use ordinary movement for boundaries, triggers, interactions and combat.
Do not repeat an uncertain memory write or adopt an earlier native lifetime.
