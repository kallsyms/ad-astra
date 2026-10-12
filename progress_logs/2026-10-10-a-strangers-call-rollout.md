# A Stranger's Call normal rollout — 2026-10-10

The first Venus story trial uses ordinary node181 (`caa57e48`, Story
`648999f4`) from the existing unlocked level40 Titan. It is a disposable copy
of the preserved Echo24 earned account, with strict own RPCN authentication on
network109. No mission restoration hook is enabled. The accepted composed
production source is `b2c24c53`, binary `d53f4665`; the exact launch plan and
independent release are recorded in
`captures/rpcs3/analysis/20261010-venus-story-preflight/normal-launch-plan.json`
and `captures/rpcs3/analysis/20261010-a-strangers-call-policy/independent-review.json`.

Normal title, account selection, destination reveals and Director controls
reached the unlocked A Stranger's Call / level10 / Easy card. The actual launch
sent selector `08c8fc95d50c10f4b3a6a406`. The client reported intro Current161
and load0, rendered the Venus introductory movie, then emitted owned
`7b7ae5f8:6:0` cinematic Started2120 and Retired734 incidents. The common bridge
published retirement and a playable160 load. The client next requested160 as
public kind1 with an empty role1 peer, then remained on a black loading screen.
No completed Current160, mission Ready, objective, kill or gameplay assist is
claimed at this boundary. Persisted mission revision1 remains `loading`.

The compact complete packets, decoded incidents, Director/movie/loading views,
bounded transition/error samples and source pins are retained in
`captures/rpcs3/analysis/20261010-a-strangers-call-normal-admission/receipt.json`.
The full ignored trace prefix is hash-pinned there. PINE `running`, continued
rendering and server keepalive ticks do not establish gameplay liveness.

Two preparation errors were caught before gameplay: copying the remote wrapper
with a replacement in the wrong order produced a nonexistent control-script
path, and the first observer tried to decode unrelated imported mission rows.
The corrections change only the local wrapper path and observer query scope.
The exact errors and prior scripts remain ignored with their hash receipts.
Neither is evidence of a mission policy failure. The current native loading
boundary is being reviewed before any restart or source correction.
