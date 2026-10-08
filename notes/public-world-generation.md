# Generated public worlds

Zone initialization does not require a capture for each zone. The normalized
package catalogs describe sensor identity, schema, resource group and placement
for each authored map/state slice. `destinationPackageScene` selects that slice;
`encodeSensorInitial` requests the client's native constructor and applies only
explicit typed authority, leaving host observations absent. This also works for
sensor families whose complete constructor values have not been recovered.
It does not infer gameplay activation from a sensor's presence. Retained world
and mission state supplies populations, interactions, timers and script policy.
Refresh/re-entry preserves that state rather than restarting encounters.

October 4 Patrol arrival acceptance covers Earth, Moon, Venus and Mars on the
generated catalogs. A subsequent static sweep generated and decoded initialization
and refreshes for all 91 authored Patrol slices. Live travel additionally covers
Steppes -> Mothyards -> Forgotten Shore, Archer's Line -> Anchor of Light and
back, Shattered Coast -> Ishtar Academy, and Barrens -> The Hollows. These are
bounded routes, not all-zone or full encounter-policy acceptance. See
[travel evidence](../progress_logs/2026-10-04-patrol-zone-transitions.md) and
[Patrol admission](package-sensor-state.md#patrol-admission).

October 3 native acceptance on generated source `e3c217a0` covers Moon and Mars
natural cinematic retirement, playable location/weapon HUD, ordinary movement
and normal departure to populated Orbit. Their NavMode still shows No Tracked
Items; this does not establish campaign objectives or completion. The prior
September 26 Mars departure stall remains unclassified; current success does
not establish a causal fix.

Ishtar displays FIND THE RESEARCH SITE and its waypoint at Current80 and returns
normally to Orbit. Its actual Requested224 preload publishes map28's
`726e51de:5:19` sequence with StartTick0/Marker0/reset/null source. The loaded
Current80 native catalog has no map28 sequence component, so running script and
audible music are not claimed. No Current224 traversal was required. The
[bounded native proof](../captures/rpcs3/analysis/20261003-native-destinations/proof.json)
binds first HUDs, movement, departures, typed preload and restored runtime.

Patrol uses the same typed admission, membership, global state, authority masks
and scene serializers as generated story/destination streams. Public Cosmodrome
and Venus scenes use authored resource groups0+1; mission primaries retain0+2
plus their authored private dependencies.
Missing provenance and missing admitted world lifetime fail explicitly. Moon/Mars
auxiliary scenes use authored catalogs and the shared bounded population policy;
retail scheduling and combat acceptance remain separate from arrival/travel.

Venus map28/state0's authored `seq_ambient_music` starts at world-clock origin
on first registration, including target preload. This is reconstructed named
area policy, supported by independent July28/July30 captures; the original
producer script is unresolved. Other Venus and Mars ambient-music placements
remain stopped. Later marker, source and start-time commands survive refresh,
commit and re-entry. See [initialization evidence](../progress_logs/2026-10-02-authored-initialization.md).

`publicWorldState` normally owns one world per investment selection and character.
Admitted Strike guests reuse their host's lifetime and never claim another ambient
population controller; shared cooperative completion remains unverified.
It retains scene authority, initial AI annotations, seed, desired populations and
cleared encounters. Refresh/reentry do not reinitialize it. Closed-socket
replacement claims an existing scene; another live sibling cannot claim that
scene or clear its population. A new selection creates a fresh world. A source
host advertising Requested retains Current ownership; a target host without
Current admits Requested. Service leases validate every generated request.

The local policy uses an explicit per-scene actor budget (default16; server
configuration maximum256), seed-stable authored encounter ordering, and one actor
per member category with valid entity candidates until the budget is exhausted.
Candidate-array lengths are alternatives, **not demand or placement counts**.
Squads attach to the first AI-objective policy row. Its startup byte and
trigger revision reset cached state; native00198fbc does not interpret them as
Boolean enable flags. See [the consumer audit](crotas-end.md#ai-objective-reset-revisions). Retail encounter
eligibility, scheduling, per-category demand and transport delivery are not yet
recovered. Enabled ambient/simple templates exclude mission, event, ambush and
transport-only squads; no historical population, clock or PRNG seed is selected
by mission label. Real positive population followed by explicit zero clears
owned demand; absent/superseded observations do not clear it.

Entry initialization installs authored interaction object/filter pairs in
Steppes, Mothyards and Shore, candy/beacon controllers, the Venus trigger filter,
public-event approach volumes and stopped sequences. It runs only when creating
that retained scene. Changed sequence clocks and disabled objects survive
refresh and socket replacement. Public-event volume observation is not an
implemented event scheduler; resource harvesting/respawn remains incomplete.

Warmind Shore event2665 is transported by its auxiliary but addresses primary
sensor79d97fdd/29/20. Forwarding requires the owned source role, matching64-bit
subject/nested player, same generation, same admitted map and a primary authored
binding. The registry is never inserted into ambient snapshots. Native generic
event routing remains incompletely recovered; this scoped forwarding follows
the direct hardware transport/authority evidence.

C15 carries `worldwire.JoinDescriptor` (PeerRecord60 plus current Unknown3C[18]).
Transport publication extracts its typed PeerRecord, while membership retains
the full78 bytes and live auxiliary service owner. Owner tokens must name an
admitted current-generation auxiliary of the same character. `publicPeerSelection` retains descriptors by complete world reference. Only the
admitted primary chooses Current/Requested transport; target reports arriving
before primary preload are retained until selected. A late source Current cannot
overwrite a staged target. Both target-C03/preload orders are supported. Closing
the selected auxiliary cancels queued transport admission while preserving the
reservation owner; closing the source leaves the target intact.
The historical membership `Name`/`Tail` field names remain pending stronger
native consumer naming evidence.

All raw Patrol probe paths are retired (`patrolBootstrapChoiceProbe`,
`sendPatrolSensorProbe`, `patrolSceneProbe`, their producer and CLI flag).
Cross-catalog Dreadnaught/Plains/Oasis/Venus-portable authority overrides and the
Patrol-through-Venus carrier are rejected, as are nonzero `-activity-key`
membership overrides; direct generated Mars/Patrol launch
selectors remain. Peer reservation/remote-host switches still operate on live
owned transport credentials.

The shared Strike/Lair integration attaches guests to the host's ambient world;
constructing a separate `publicWorldState` for each guest would duplicate
population and authority. The earlier legacy Lair/Restoration/Lunar capture
adapters are retired. October3 Lair AC passed solo completion and AD separately
passed checkpoint reload and renewed refinery combat; shared cooperative
completion remains outside those proofs. The September26 migration inventory in
[the dated log](../progress_logs/2026-09-26-public-world-generation.md) and
[content evidence](../progress_logs/2026-09-26-public-world-content.json) records
the earlier state, not current runtime dependencies.
