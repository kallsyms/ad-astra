# Verified fireteam formation — September 16, 2026

Two headless custom RPCS3 clients on a3950x (`0.0.42-19737`) using the
isolated `d1-fireteam-20260916` server and local RPCN protocol30. Accounts
`RPCS3_7KCJ0UIUcU` and `D1TowerGuest` are friends through RPCN AddFriend.
These are emulator observations, not a retail hardware capture.

- `orbit-host.png`, `orbit-guest.png`: native Join Fireteam from the Friends
  list; two ships/cards, correct leader, guest Waiting for Fireteam Leader.
- The guest subsequently left through Circle / Proceed and retained its
  correct level2/Light8 card in solo orbit.
- Host loaded Tower Plaza alone (bubble24 at10:03:23 UTC). Guest selected
  Join Fireteam after the host was already in-world; the corrected live
  joinability projection allowed the action.
- Host reserved slot1 at10:05:13; guest was admitted at10:05:15 and reported
  Plaza at10:05:38.
- `tower-host.png`, `tower-guest.png`: each client renders the other player
  with a green fireteam name.
- `tower-guest-moved.png`: the host view after guest left-stick movement.
- `tower-dwell-movement.png`: another guest movement visible to the host
  after more than three minutes. PINE still reported both emulators running.
- `events.json`: redacted server trace summary, including resource7 row tokens,
  activity joins, bubble reports and last observed client activity traffic.
  Peer descriptors, keys, tickets and unrelated payloads are omitted.

The friend's text label can still say In Orbit while the leader is in Tower;
this cosmetic presence label is separate from the now-live joinability flags.
This trial covers direct friend joins in orbit and an existing Tower, not every
mission/strike or Nearby invitation route.

Boot provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No new game or emulator patches. LLVM and the existing
`D1_RPCS3_EAGER_DESCRIPTOR_UPDATES=1` workaround were enabled for this run.
See `notes/friends-and-fireteams.md` and the September16 progress log for the
protocol findings, earlier failed trials, and implementation details.
