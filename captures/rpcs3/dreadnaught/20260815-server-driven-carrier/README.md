# 2026-08-15 Server-Driven Dreadnaught Carrier

These artifacts record two launches made through the ordinary unlocked Venus /
Ishtar Collective Director card. The server replaced the subsequent authority
identity without projecting a Dreadnaught Director unlock.

- `touchdown-node272-*` uses `mission_touchdown`, hash `0x368a1501`, and active
  Activity-node short ID `272` (public activity `0xbe2a2b4d`, The Dreadnaught).
- `touchdown-prelude229-*` is a negative diagnostic that keeps the touchdown
  root but uses the level-1 Prelude node `229`, which has no direct simple node
  requirements.

Both launches opened activity BAP and then displayed `banana`. They prove the
server-selected identity can differ from the local Director selector, but do
not show a rendered Dreadnaught world. The remaining boundary is the profile's
client-local Taken King entitlement. The Prelude mismatch is not retained as a
server mode.

The run used only the established SignOn/network and raw-content-manifest
compatibility EBOOT. Patch provenance is
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.rawmanifest-20260811.patches.json`.
There was no destination, activity, DLC, or permission bypass.

See `progress_logs/2026-08-15-dreadnaught-server-driven-load.md` for the full
chronology and the correction distinguishing package-local root ordinals from
active Activity-node short IDs.
