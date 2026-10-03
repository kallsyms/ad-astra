# Strike matchmaking

Director strike search currently offers only the searching client's own peer
record, permitting solo insertion. Concurrent accounts have independent search
state; another account's search cannot suppress solo checkpoint recovery.
Duplicate selections preserve the current search deadline. Launch acknowledgment
follows the client's request and does not wait for the 60-second search timeout.

The experimental shared-strike queue/admission paths were removed on October 3.
Reliable peer application replication and shared wipe semantics are prerequisites
for enabling cross-account offers. The historical two-player insertion trial
is documented in `progress_logs/2026-09-14-strike-pair-live.md`; it did not prove
complete multiplayer strike behavior. Native reservation findings remain in
`notes/strike-admission.md`.

Level 8/Normal Devils' Lair is the supported strike definition. Other strikes
fail explicitly. Its private/public streams derive identity, membership,
entities and sensors from the admitted account and generated mission state.
See `notes/devils-lair-runtime.md` for progression and checkpoint support.

Metrics `ad_astra_matchmaking_searches` and `ad_astra_matchmaking_groups` count
unexpired searches, not admitted fireteams. Search state is local to a server.

For an isolated gameplay trial, use the custom RPCS3 build through
`tools/rpcs3ctl.py`. `tools/rpcs3_strike_setup.py` drives Director selection with
screenshots/OCR checks; the timing-only equivalent is
`tools/input_examples/orbit_launch_devils_lair.d1script`. Use an eligible owned
character; raising level alone does not establish coherent activity eligibility.
