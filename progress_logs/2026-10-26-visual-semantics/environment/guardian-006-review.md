# First-movie Phase2/3 contrast — 2026-10-27

The result is **inconclusive for the enum's general meaning**. The first
authored Guardian movie continues its visible pan after a Phase3 publication;
there is no immediate stop, freeze or native retirement in this bounded window.
This does not rename the existing `CinematicStopping` value.

The separate canonical case is
`environment::runtime.CinematicSensorState.Phase.guardian_first_movie_2_3` in
[the runtime ledger](runtime-semantic-cases.json). It retains the earlier
Guardian003 play/retire observation unchanged.

The [fixture](guardian-006-trial-binding.json) is an unchanged SQLite backup of
the stopped eligible Guardian003 setup. Inventory and progression are disclosed
test fixtures. The exact reviewed private binary and tests are in
[the build receipt](cinematic-v5-build-receipt.json). Guardian005 was a timing
failure with no field treatment; its closed trace and original video remain
separate. Guardian006's complete automation was armed before boot.

[Independent native decoding](guardian-006-native-phase-proof.json) of the
closed original trace establishes:

| Event | Frame | UTC Unix time |
| --- | ---: | ---: |
| Owned Started2120, `992bb471:6:1` | 176 | 1793085176.394820 |
| Disclosed same-character normalization setup | 182 | 1793085178.891637 |
| Unchanged Playing2 control | 188 | 1793085182.648965 |
| Phase3 treatment | 190 | 1793085185.646768 |

The measured F6 records are both 233 bits, reset=true, epoch=0 and activation=96.
The native ELF reader consumes every record bit and finds only the Phase field
at native offset+4 differs. Exactly record bit65 changes. All other native
fields, including `Unknown08=true` and the one-character vector, remain equal.
Reset follows the ordinary full-authority serializer; it is distinct from the
movie's playing handle and does not establish a replay command.

Seven client frames continue through 1793085194.461532, about 8.815 seconds after
the treatment. There is no Ended1393 or Retired734 in that interval. The
[17.6-second original video](guardian-006-closure-receipt.json) visibly advances
after the approximate treatment offset of 8.7 seconds. The
[contact sheet](guardian-006-contact.jpg) is a review derivative; original frames,
capture brackets, source video and raw packets remain remote and hashed.
Host video launch times are not claimed as frame-accurate wire synchronization.

`rpcs3ctl.py memory actor` correctly refused because this is not a playable
camera context; that guard was not bypassed. The native Started tuple and
authored movie imagery qualify the movie context, but its retained F6 phase and
camera-owner pointer were not measured through PINE. Packet emission alone
therefore does not establish native retained acceptance of Phase3.

The existing source applies `CinematicStopping` after an authentic Ended1393 and
also changes `Unknown08` and the participant vector
(`v2/internal/bap/cinematic_lifecycle.go`). This measured treatment of Phase alone
is not that compound transition. `mission_world_publication.go` preserves
activation for Stopping but retimes a later Playing activation; no false
A/B/A, repetition or activity-lifetime claim is made. The owned client and
server were stopped, and all originals are in [the closure receipt](guardian-006-closure-receipt.json).
