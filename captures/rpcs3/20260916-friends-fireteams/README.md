# Friends/fireteam research evidence — September 16, 2026

Two headless custom RPCS3 clients on a7950x, isolated D1 server and self-hosted
RPCN protocol30. This is emulator evidence, not a retail hardware capture.

- `friends-roster.png`: guest sees the host as a friend while both are in orbit.
  Fireteam contains only self; this does **not** demonstrate group formation.
- `received-invitation.png`: native RPCN Game Invitations page received
  `Play Destiny!` from the other account.
- `join-resource-events.json`: bounded C0c/C0e subscriptions and status replies
  around direct Join Fireteam and invitation acceptance. Resource6 accompanies
  player details; resource7 accompanies both join routes. No resource7 state
  was supplied. Peer security material and unrelated packet bodies are omitted.

Boot provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No new game patches. See `notes/friends-and-fireteams.md` for findings and limits.
