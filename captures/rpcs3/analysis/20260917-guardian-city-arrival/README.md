# Guardian completion → City cinematics → Tower

Trial P used a fresh isolated Guardian-intro database and the normal client
activity selections. `p-completion-proof.json` records mission statistics,
movie and admission events, persisted rewards/history, and controller movement
in Tower. `p-results.png` and `p-tower-moving.png` show the corresponding UI.

`p-handoff-route.json` preserves the abbreviated 43-checkpoint travel used for
this regression. It required guarded resumes and extra ordinary walking pulses
on slow emulation. Combat used one continuous Luna low conversation followed by
supervised camera aiming and normal fire/reload inputs, with bounded player
vitality assistance. It is not an unattended full-route replay. Neither mission
completion nor the City/Tower selections were forced.

The other compact extracts document the bugs isolated before P:

- `authority-ordering.json`: independent C15 fields split/coalesced by RPCS3.
- `natural-movie-retirement.json`: retirement without the optional skip event.
- `summary-third-request.json`: O's malformed third summary and P's corrected response.

Hardware comparison comes from
`captures/ps3/analysis/guardian-intro/reassembled-city-arrival.jsonl`.
See `notes/guardian-intro.md` for the protocol model and
`progress_logs/2026-09-17-guardian-city-arrival.md` for trial history, build
provenance and limitations. Raw local traces, DBs, credentials and game binaries
are not included.
