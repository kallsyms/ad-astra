# Wrath of the Machine, Nest encounter and checkpoint recovery

December 2, 2026. The normal raid Titan resumed from the earned Foundry
retreat. The ordinary doorway transition admitted the Nest. After assisted
travel to the upper approach, ordinary movement fired volume 223 and armed
the Nest boss checkpoint. From the arena ledge a short walk and Titan Lift
landed at (765.788, -92.986, 84.178). Volume 148 started Vosik's fight. The
raid produced its first charge batch and later the density failure and rooms
0 and 1 when the charge window expired.

The first real wipe recovered from scene epoch 6 to 7. A second death after
another teleport stalled at the checkpoint reload screen. The ordinary combat
death set `interrupted=true` and `failure=party-wipe`. A false
`checkpointRequired` is expected on this path. Forced failures use a separate
flag so an individual resurrection cannot cancel a terminal failure.

The private activity trace (connection 003) distinguishes the two operations.
During the first wipe the server withdrew and reacquired map 24 at frames
7119 and 7125. During the later same-map teleport, the client acknowledged
the new membership at frame 7531, abdicated map 24 at frame 7533 (33 entity
bits), and abandoned entities in maps 24 and 23 at frames 7534–7535. The only
S17 at frame 7536 matched the 13 bits from map 23 exactly. There was no
withdrawal or reacquisition of map 24. At the following wipe the client sent
only C19 for map 24 (frame 7768), then Requested 192 and Current −1, eventually
reaching load state 4 and replacing the connection without regaining a body.

The completed checkpoint still consumed source-slot releases to protect the
new allocation from old, unnumbered C20/C19 fragments. A subsequent load
delivered to that same admission, from the restored Current, has its own
membership revision. Once the complete write and its client acknowledgement
exist, the ordinary crossing handler takes the source release again. Other
checkpoint state, including peer reloads, keeps its existing lifetime. The
regression exercises an actual checkpoint reload, a failed and retried travel
write, and the identical source release before and after acknowledgement.

## December 3, native retest

The private corrected build
`26f1aff59834bbcfcaf1dc60f34f67ab79284f8a8c7a9c443705bd6b7944f378`
restored the earned retreat and survived four consecutive real deaths or falls
with new bodies and a reset Vosik encounter. The checkpoint, travel and exit
load Go test selection passed, including the focused regression with the race
detector.

An early sample found no charge near the center dispenser after an attempted
pickup. A continuous sample spanning the next actual fight start established
that the dispensers work. The server recorded activation at Unix
1796285852.569. Two original carry components appeared 2.684 seconds later.
All three were present together and unheld through the final sample at
+18.951 seconds. In a separate 179-sample interval, every F22 placement
37–45 had one device and one event graph on the same live entity.
Devices 37, 40 and 43 physically reported position and target 1 at revision
1, and the six unselected placements reported 0 at that revision. The overhead
placement coordinates identify the devices. They don't identify where an
unheld charge will settle or establish pickup reach.

A later fall revealed a different cause for the same restart screen. This
time the server closed connection 001 on frame 5864 with
`checkpoint extra did not start at phase1`. The first native reload C15
already carried reset phase 2, transition phase 2, Requested 192, loading
state 2 and generation 20. No new source release had arrived. The peer
reconnected within two seconds. The planner now retains this scene-bound
early request and continues to wait for the independent release before
withdrawing the map. The regression decodes the original C15 body, repeats
it, and then supplies release. Only the last step publishes withdrawal.
The native connection was already closed in the original run, so it cannot
establish when a subsequent C20 would have arrived.

## December 3, Nest charge pickup and aiming

Ordinary Square input at the settled charge produced a native pickup by the
current Guardian, including both carry effects `817ec398` and `817ec399`.
The pickup journal alone does not establish an impact. One early attempt lost
the held effects without a shield update. Another still had the charge after
the first trigger press.

The Normal Nest fixed-actor source `817a4641` exposes the current Vosik
through its AI member at runtime offset `+0x218`. The client's member-to-entity
lookup yields the physical entity handle. Matching the full handle in the
object pool and reading its pose at `+0xe0` placed Vosik's feet at
`(759.810, -69.780, 83.354)` in this life. The earlier wall estimate was
about 26 meters away. A carried-camera aim using the measured X/Y and
Z 86.1 visibly centered Vosik in the saved prethrow frame. This particular
charge expired while the frame was under review, before any throw.
