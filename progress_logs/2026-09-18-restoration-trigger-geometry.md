# Restoration Dock trigger geometry

Read-only package inspection while live P navigated Dock. The authored
`pt_final_fallback` trigger config `80cd0069` references
`7556a7bb:58:36`; the already extracted `80cd0066` config names that volume
`tv_final_fallback`. Its bounds and six floor vertices are recorded in
[`restoration-dock-trigger.json`](mission-markers-20260917-evidence/restoration-dock-trigger.json),
with source SHA256 values and offsets. The vertex array uses class80800094,
16-byte elements and the standard validated relative array header.

The reported stairwell pose [104.19,-591.37,7.34] lies inside the polygon and
vertical bounds. This prompted checking the persisted mission phase instead
of assuming navigation had missed the trigger. The live owner confirmed that
the incident had already arrived at23:55:41.820 on September17, immediately
after scene admission, and advanced the mission to `dock_combat`. Ordinary
movement then reached [92.014,-580.496,7.406], where Fallen were visible.
Detailed live evidence remains the mission owner’s separate run record.

These coordinates describe authored geometry, not safe player teleport poses.
The containment calculation does not recover all runtime trigger conditions.
No game state, emulator input, server policy or trigger enable value changed
in this inspection. An additional bounded extraction of entity placement
80ccbac0 was unnecessary to resolve this volume and is kept ignored.

The reusable exporter `tools/package_trigger_volumes.py` now reads these
80800937 configurations, preserving authored transforms and validating sized
headers, class/stride, family58 references and finite ordered bounds. Its seven
native results exactly match the retained Dock and Warmind geometry artifacts.
Malformed descriptor/array pointers and nonfinite bounds were rejected in the
local validation. It does not evaluate triggers or choose teleport destinations.
