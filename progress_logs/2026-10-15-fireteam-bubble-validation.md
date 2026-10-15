# October 15, 2026 — two-player mission bubble validation

Requested: form a native two-player fireteam on one server and complete a short
mission through different bubbles, checking mutual visibility, synchronization,
connection stability, completion, and rewards. Travel and player health/Super
assists are authorized. No mission-state edits count as gameplay evidence.

## Trial setup

- Normal server revision: `8e42d0795f3ad8587dd7fece3acfba6b67a3f96d`, extracted
  from its published CI-qualified AMD64 image. No private mission overlay.
- Host: a7950x, with two isolated client profiles/containers on a new private
  Docker network and one disposable shared server database. epyc2 is excluded.
- Distinct owned RPCN identities, distinct container MACs, PSID-derived MACs
  disabled. Custom PINE/remote-pad RPCS3 with LLVM PPU/SPU.
- Client patch provenance:
  `progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
- Two level-40 characters cloned from the existing unlocked validation fixture.
  Normalized item talent/visual state, account history/offers/preferences,
  currencies, equipment, and inventory ordering accompany the clone. Activity
  sessions, reward claims, and mission progress are not cloned into these new
  accounts. Foreign-key and SQLite integrity checks pass. This is explicit
  starting-state preparation, not earned progression.
- Game authentication uses verified signed RPCN tickets and explicit mappings
  from the two signed numeric identities to the prepared accounts. The initial
  legacy IP-bound setup failed SignOn: its local credential issuer cannot choose
  an account from a multi-account database. The trial switched to the ordinary
  authenticated path without changing server code.

The initial candidate is The Dark Within: established Steppes → Mothyards →
Lunar Complex routes plus a short final encounter. Shared Tower arrival is only
staging for Roster → Game → Join Fireteam; it is not itself fireteam formation.

Bulk traces, private profiles, credentials, disposable databases, and trial
screenshots remain ignored. This log will distinguish actual native results
from setup and any unresolved boundaries.

## Result: mission launch fails before bubble traversal

Both prepared level-40/Light-300 characters authenticated using the official
RPCN public signing key. Its DER SHA256 issuer is
`7970eb6b5f7fcc4d5cc0d32ab7cb1c83c17dbeb353454f276e1cf8e9f439883b`.
The client identities were `RPCS3_7KCJ0UIUcU` (intended fireteam leader) and
`RPCS3_zW1vui6EYA` (follower). They used separate containers, configuration
overlays, caches, MAC addresses, and accounts on a7950x with one shared server.
The server remained the unmodified published revision throughout.

Observed successful behavior:

- Both loaded Tower Plaza. The second admission reserved a distinct player
  slot and the server reported `shared Tower joined existing world`.
- The leader changed Friends Only to Public through the native privacy menu.
  The follower used Roster → Game → leader → Join Fireteam and confirmed Join.
  Both roster screenshots then contained two Fireteam entries; the follower's
  player-details view identified the intended leader as Fireteam Leader.
- Ordinary follower stick movement changed its avatar position on the leader's
  screen. No memory edits were used for formation or this movement check.
- The leader used the Ghost's Go To Orbit action. Both clients left the Tower
  and showed both ships/accounts in orbit. The follower displayed
  `Waiting for Fireteam Leader`.
- The leader selected the normal level-3 The Dark Within activity through the
  Director and pressed Launch. The two-player roster remained intact.

Failure evidence, October 15 UTC:

```text
12:42:02.619 mission instance created
  dark-within-ff74ce6380d5f400afc9b7315acdbed6
  owner=pair-leader/pair-leader:generated-destination:titan-light8
12:42:02.683 mission instance created
  dark-within-46bfd88aec304b63e0c46d9e58436702
  owner=pair-follower/pair-follower:generated-destination:titan-light8
12:42:05.827 v2 bap frame handling failed
  session=activity-e99df2d6-f49b-4811-a5c8-7c4485916ef9
  error="unsupported generated destination request kind 0xc"
12:42:05.827 leader activity session closed
```

Both screens subsequently displayed **honeydew** and returned to the paired
orbit. The follower still showed `Waiting for Fireteam Leader`. Both durable
mission instances remained at revision 1, and neither prepared character had
an `activity_awards` row. No mission arrival, bubble crossing, enemy encounter,
mission completion, or reward pass is claimed. No teleports, vitality/Super
assists, enemy edits, or mission-state edits were used in this attempt.

## Source diagnosis and required implementation

The immediate disconnect comes from the default rejection in
`v2/internal/bap/selected_account_core.go`:
`handleSelectedAccountCore` has no `SARequestPeerReservation` case for generated
destinations. This is an ordinary native multiplayer request, not an unknown
malformed packet. `handleSharedTower` in `tower_shared_state.go` already handles
the typed reservation, slot masks, membership update, and host validation,
but only when a session belongs to a shared Tower instance.

Accepting the request without implementing its semantics would not fix co-op:

1. `activity.go:selectMissionInstance` creates an independent game instance for
   each account's Director selection. A fireteam launch needs authenticated
   membership bound to one encounter state, while retaining each player's
   private inventory/progression context.
2. `generated_mission_binding.go:attachGeneratedMission` binds one primary
   stream to its main account. Its four socket slots represent replication
   roles for that account, not four players. Group membership needs a separate
   dimension, with validated reservations/admission and departure handling.
3. Shared scene/authority publication must retain per-player bubble state,
   entity ownership, readiness, and membership revisions when players cross
   boundaries at different times. Reuse the understood Tower protocols without
   importing Tower-specific scene generation into missions.
4. `mission_completion.go:completeMissionForSnapshot` expects one investment
   stream and awards `a.owner`. Cooperative objectives, checkpoints, stats,
   results, rewards, and quest credit need explicit per-participant delivery
   and idempotency around a common mission state.

The next validation must repeat the native group launch after that work, then
exercise staggered Steppes56 → Mothyards48 → Lunar Complex64 crossings, the
Ghost door and real final encounter, followed by both players' results,
persisted awards/progression, and group orbit return. The existing guarded
Dark Within travel routes can be reused once admission succeeds.

## Setup incidents kept separate from the mission failure

- Initial insecure local SignOn returned 503 for the multi-account fixture;
  switching to signed authentication resolved it without a server edit.
- One follower startup stopped responding on a destination-unlock card and was
  restarted before formation. No earned mission state existed or was restored.
- An accidental RPCN invitation-overlay opening preceded a leader
  baboon/weasel disconnect. The leader relogged before the successful native
  formation; that incident is not attributed to mission replication.
- The menu helper referenced the obsolete shared screenshot filename after
  screenshot capture had switched to unique names. It now passes the actual
  observation to its image check; the remote wrapper forwards stdin into Docker.
  Pillow was installed in these disposable containers. Remote stdin forwarding
  was exercised directly, and all four existing remote-driver unit checks pass.
- First-login unlock cards interrupted the old calibrated Tower launch
  sequence. Screenshot-reviewed bounded controller input recovered the menus.
  Emulator processes ran continuously during formation and group departure.

Bulk private evidence stays in the isolated trial directories, excluded from
version control. The redacted event sequence and source diagnosis above are
the durable record; no new capture directories were added for this task.

Teardown: both owned RPCS3 processes stopped through `rpcs3ctl.py`, followed by
the three isolated trial containers. Their profiles, database, and traces are
preserved. No unrelated containers were stopped. Final tooling checks: all
seven `test_visual_drive*.py` tests pass, both edited Python files compile, and
`git diff --check` passes. No server source change or new commit was made.
