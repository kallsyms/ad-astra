# Combined 25-mission integration

The frozen source starts from the previously validated 19-mission snapshot and
adds 223 accepted-source overlays. The six new missions are Buried City, Enemy
of My Enemy, The Warmind, Eye of a Gate Lord, Chamber of Night, and A Kell Rising.
The fourteen remaining missions and six cinematic handoffs are not accepted by
this snapshot. The later Lost to Light music-controller row is excluded.

## First combined run

Formatting passed for 1,880 Go files. The complete Go run failed in three
regression tests; source hashes stayed unchanged during that run. Its original
checks and source manifest are preserved under `attempt1/`. Bulk output remains
on the authorized build host/NAS under `assets/integration-25/attempt1/`.

- Eye of a Gate Lord: actual published ambient generation 1 was mistaken for a
  retained mission generation, suppressing the first mission takeover. The
  unchanged captured rev54 test exposes this production defect. A narrow shared
  ownership fix is being reviewed; do not relax that capture assertion.
- Enemy of My Enemy: the old retry driver killed the terminal defenders without
  entering their independently recovered trigger. It now supplies that trigger
  before the same quota and scan; recovery assertions are unchanged.
- A Kell Rising: the old cancellation driver used a targetless legacy reset
  that now correctly releases/restores music. The pending-reset test now supplies
  the real classified checkpoint target and expects its removal on cancellation,
  while preserving exact encounter state and no new commands. Separate actual
  writer tests cover both modern and targetless legacy music behavior.

The two fixture corrections and existing Kell writer lifecycle test pass five
cases. The first focused attempt omitted the expected checkpoint-target removal
and is retained separately. The new Rising Tide prerequisites in the shared
local test file are deliberately omitted from this accepted-25 source snapshot.

The reviewed Eye fix passes 240 focused checks and the original captured-message
regression. The combined full Go run then passes 10,179 cases (3,244 top-level,
30 packages), and the server builds. Staticcheck found one unused Buried City
test helper; removing it changes no production code or assertion. Focused Buried
tests and staticcheck v0.8.1 pass after that cleanup. Formatting passes for the
complete copied Go/tool source. The receipts distinguish the full-run source
from this subsequent unused-helper removal. Python tool checks are separate.
This is intermediate integration, not final 39-mission validation.

## Python source-scope correction

The complete tool suite discovers 655 tests: 641 pass and 14 skip. Pinned NumPy
2.5.3 and Pillow 12.3.0 are isolated in the owned dependency directory because
the host lacks ensurepip; no system packages were changed.

The original completeness test assumed every retained original S05 packet was
a full-controller study. Guardian volume brackets and Spire startup deliberately
select controllers while retaining whole messages. A separate, hash-pinned
`tools/tests/fixtures/capture_presentation_scopes.json` records those independently
chosen keys. The original fixture bytes, anchors, and clocks remain unchanged.
All other fixtures still require complete F5 coverage. One-off removal controls
fail for both selected-controller and full-controller fixtures; the baseline
passes. The initial failure and final receipts are preserved separately.
