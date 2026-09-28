# Enemy population and carrier spawning

September 27, 2026: generated spawning is dynamically verified for the Guardian
intro's ordinary Vandal and both Divide carrier drops. The first carrier allocated
four members; the second allocated two squads of two and three. Rendered attackers,
one deliberate first-drop kill, and corresponding sensed feedback were observed.
This is bounded encounter acceptance, not full Guardian/City/Tower completion or
proof of every mission's eligibility policy. See the
[trial](../progress_logs/2026-09-27-spawn-stages-gameplay.md) and
[compact evidence](../captures/rpcs3/analysis/20260927-spawn-stages/README.md).

## Policy and simulation have different owners

Authored packages define squad member types, candidate placements, actor behaviors,
carrier interfaces and attachment slots. The server publishes desired member
counts, objective/routing policy and lifecycle revisions. The client/world host
then selects eligible candidates, reserves/allocates actors, runs their authored
behaviors and reports sensed members and incidents. Publishing a squad record is
not equivalent to creating enemies.

The ordinary allocation path starts at native `0020c218`. It computes per-type
deficits from runtime demand at squad `+0x384`, existing unattached members and
reservations at `+0x128`, then calls candidate builder `00248704` at `0020c43c`
and allocation `00247300` at `0020c44c`. Field 6's PRNG seed is a candidate-scoring
input; zero is valid, not an activation failure. Authored placement and detailed
candidate eligibility still matter. Constructor and independent ordinary-spawn
evidence are in [the initialization review](mission-initialization-review.md).

The carrier branch shares candidate selection but adds attachment capacity and
pending squad/member vectors. Actor `00256788` arms a changed cohort generation;
`00256144` resolves the carrier and referenced squads. Attachment method
`00c962f0` sets up the carrier phases. Phase 3 (`00c94638`) obtains available
attachments through `0109f004` and requests candidates through `0020da00`.
Zero total deficit can satisfy and remove a pending squad without allocating a
member. Completion callback `002587b0` clears cohort activity; later demand does
not by itself restart an already completed equal generation. This explains why
dependent demand must be available when the cohort is applied, without requiring
a special encounter delay or artificial generation bump.

## Revisions and application boundaries

These are separate state domains:

- `ActorSensorState.Generation` identifies the actor allocation lifetime. A new
  route must not respawn the actor.
- `ActorCommandChanges.Revision` identifies command changes. Native `00256e30`
  loads `StartingCursor` only when this revision changes; equal-revision refresh
  does not restart execution. Sparse omitted slots retain their existing values,
  including inactive capacity later exposed by a grow.
- `ActorPassengerState.Generation` identifies the attached cohort, compared at
  authority `+0x904` and actor runtime `+0x138`. Clearing a cohort retains its revision;
  a genuinely new cohort advances it.
- Sensor stream, ownership and scene initialization have their own lifetimes.
  A refresh must not reset an active actor merely because authority is republished.

Native `001df644` decodes a complete S05 record chain before applying changed
authority and deferred callbacks (`001e0bbc` / `0027a304`, then `0027a47c`).
Separate S05 messages are separate application boundaries even within one TCP
write or server enqueue batch. Repeating a sensor key inside one message does
not create an intermediate callback barrier.

The shared Guardian/story/Lair publisher therefore emits ordered stages:
distinct keys share an S05; a repeated key or role switch starts another stage.
This preserves intermediate route/objective updates while keeping a dependent
cohort and squad demand coherent. Sparse emitted commands remain separate from
retained full state. Per-command logical clocks are retained; a stage uses its
final reserved tick and one response context. No capture filename, sensor index,
timer or encounter-specific grouping rule selects these boundaries. See the
[implementation and independent capture comparisons](../progress_logs/2026-09-27-mission-application-stages.md).

## Dynamic evidence and limits

On the verified candidate, first-drop S05 frame 9295 carries objective + route;
9296 carries cohort + squad demand. The guarded observer saw generation 1 and
demand `[3,1]`, carrier phase 3, then members 1→2→3→4 over 0.724 seconds,
phase 5 and return to phase 0. Actor path acknowledgments and passenger
acknowledgments are independent: C06 family 2 field 2 drives path progression,
field 7 drives unload readiness. The server retains both and handles either
arrival order. Actor 11 repeated that handshake for the second drop; frame 9872
coherently carries that actor and squads 15/16, which resolved to two/three
distinct owned members and rendered attackers.

After a controller-fired kill of independently resolved squad-14 Dreg
1526432593, C12 kill event 2396 at frame 10441 was followed by squad field 3
changing 4→3 at 10444. Count changes alone are not kill proof: an earlier transient
4→3→4 also occurred. Screenshots, ownership, ammunition and the incident establish
the deliberate kill. No enemy health, mission sensor or completion counter was
written. Guarded travel, player vitality assistance and camera assistance were
used and restored.

Resource storage moved while stable actor/entity/interface handles remained the
same. Re-resolving those handles and double-checking identity each sample followed
three storage epochs at 24.947 Hz with no torn-sample rejection. Old cached-pointer
failure was not proof of a component reset. The observer ended when the carrier
lifetime retired; it did not instrument every instruction or candidate rejection.

The successful staged-publication intervention supports the application-boundary
diagnosis. The exact zero-demand transient of the old failed run was missed and
is not retroactively claimed observed. The indirect registration from generic
binding `+0x78` to a particular actor callback remains unresolved, as do complete
candidate eligibility rules and all authored timing policies. Native evidence
and those limits are preserved in the [RE ledger](../progress_logs/2026-09-27-spawn-lifecycle-re.md).
