# Echo wall episodes

This is an explicit reconstruction of the moving-wall part of the Restorative
Mind encounter. Both authored walls allocate on the first earned boss summon.
After one accepted combat capacitor delivery, the next current, selected-player
pickup starts their motion. Motion remains active through subsequent deliveries,
drop/regrasp and damage-window expiry. The complementary pair reverses together
only after both walls report their own requested endpoint with their current
applied authority revision. The revisions need not be numerically equal. There
is no server timer for wall motion.

[Twinfinite's guide](https://twinfinite.net/general/destiny-ttk-how-to-unlock-and-beat-echo-chamber-strike/)
places the two walls at summon and describes moving walls during repeated
capacitor runs. [Prima's guide](https://primagames.com/news/destiny-taken-king-echo-chamber-strike-find-relics-beat-restorative-mind)
places the revolving arena later in the fight. Neither gives a controller
schedule, normalized polarity or numeric phase threshold. The selected pickup
boundary supplies a concrete later-stage reconstruction; it is not a recovered
retail health gate. The guides' conflicting initial damage timing remains in
[the shield notes](echo-shield-ai-scheduling.md).

The authored joins identify object spawners `9a907e17:4:1/2`, physical wall
components and controllers `9a907e17:22:45/46`. Native interpolation takes 60
game seconds and stops at its requested target. The
[same-wall measurement](../captures/rpcs3/analysis/20261010-echo19-wall-inflight-native/review.json)
observed about 125 degrees of actual collision-body rotation during the first
0.348 of one normalized leg, followed by an approximately identical endpoint
pose. A 126-second measurement gap remains. The positive samples fit roughly
360 degrees per normalized unit, but do not decode a global animation curve or
prove every intervening pose. An endpoint-only comparison would have missed the
motion.

The clips have opposite physical directions: sampled wall45 motion advances
roughly +360 degrees per normalized unit, while wall46 advances roughly -360.
Fresh allocation initializes wall45 at0 and wall46 immediately at1, once.
Targets [1,0] followed by [0,1] preserve a common revolving sector in this
empirical model. Retained-lifetime reentry never repeats the immediate
initialization. The [paired-phase review](../captures/rpcs3/analysis/20261010-echo-wall-paired-phase-review/retail-and-geometry-model.json)
separates measured co-motion and qualitative retail footage from unproved exact
retail angle, range, speed, reversal and dwell. Full-turn capability and the
60-second native profile alone do not establish retail scheduling.

[The sensed-endpoint contract](../captures/ps3/analysis/20261010-echo-wall-sensed-endpoint-review/contract.json)
grounds optional float32 motion current and optional signed32 applied revision
in Family22 schema `80803167`. Authority revisions are signed16 and therefore
have a different bias and width. The
[native fixture](../captures/ps3/analysis/20261010-echo-wall-sensed-endpoint-review/native-f22-fixture.json)
retains a real revision2 acknowledgment, subsequent current-only update and
exact current1 endpoint. Omitted revision fields are retained only after a
matching revision witness in this observation epoch; pre-acknowledgment current,
stale revisions and duplicate sequences cannot renew a leg.

Both current-generation wall objects must first report live allocations.
Observation or scene restart suspends renewal and discards all feedback
witnesses. Ordinary reentry retains object generation and controller targets;
a new owned pickup and fresh allocation witnesses are required to resume. No
same-target publication increments the controller revision.

After those fresh allocation witnesses, valid feedback may accumulate while
motion is suspended. A later genuine pickup consumes a cached settled endpoint
once, or retains an acknowledged mid-leg target. This handles native feedback
that sends its revision before pickup and then sends only current values. It
does not renew motion before pickup or borrow an old epoch's acknowledgment.
The [reentry correction](../captures/rpcs3/analysis/20261010-echo-wall-reentry-sparse-fix/review.json)
checks both packet orders against complete native fixtures and an old-script
negative control.

If a current-generation object explicitly reports missing after a live witness,
the reconstruction retires both walls for the rest of that attempt. It also
retires them on solo interruption, boss completion or revision exhaustion.
This is a disclosed allocation-loss recovery policy, not retail semantics.
First-unbound, omitted and old-generation reports do not trigger it. Ordinary
reentry cannot recreate colliders around players after retirement; a true wipe
starts a new attempt. Carry access, optional enemies and boss completion never
depend on a wall acknowledgment. Frozen publication retries retain the same
bytes, IDs and revisions.

All 29 arena-control hazard removals remain unchanged. Independent pit284 and
transition285 retain their authored defaults. Wall motion does not restore any
hazard sector or grant kills, deposits or completion. The current finite hulls
and conservative sweep can intersect charge routes; this establishes potential
contact, not unavoidable death or an obstruction. Native trials now establish
actual paired co-motion, both matching endpoint witnesses followed by joint
reversal, and real pickup and extensive ordinary carrying. The
[targeted deposit](../captures/rpcs3/analysis/20261010-echo24-moving-wall-deposit-native/review.json)
used one disclosed original guarded carrier teleport to a previously measured
socket floor, then an actual Place prompt and ordinary Square input. Complete
native feedback and persisted cycle4→5/route1→2 establish the accepted delivery;
camera4 and rifle return are positively observed. The old carry's retained
selected-parent cache is disclosed, and omitted bound data is not called a
null-parent acknowledgment. The episode remained active after delivery.
Uninterrupted unaided traversal, swept or party route safety, retreats, late
Hobgoblin phase and Medusa mechanics remain unproved. Prior core boss, Results,
rewards and Orbit acceptance is retained without a full replay.
