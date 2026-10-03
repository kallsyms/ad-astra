# Ambient player departure and observation ownership

Continuation of the accepted placement checkpoint. No emulator/runtime, new
native patches, commit or push. Builds and checks remain on a3950x.

July30 connection12 frame19363 contains, in row order, a connected-mask removal,
the empty player0 S05, and a later DisconnectReason5. Reserved still includes the
old slot. The initial survey grouped both membership rows by frame; the first
causal test failed because it correctly had only one preceding row. The final
oracle stops before S05 row86 and excludes the later disconnect row. Five earlier
full player snapshots establish retained authority/senses. The resulting empty
player record matches all244 bits. This is explicitly a row-level proof, not
complete packet generation or a reconstructed foreign-client departure event.

Ambient assignment now uses connected membership rather than connected|reserved.
Shared Tower reservations and admitted-group lookup retain their own semantics.
The shared core membership merge clears departed ambient instance authority and
observations on the observed roster transition; sparse loading State2 retains
them. The normal regression covers reservation lingering through departure and
same-character rejoin without previous tokens/senses. The checkpoint writer's
membership merge still happens only after its successful write receipt.

A separate survey of decoded ambient C06 records found4 matching admitted keys in
July28 and409 in July30, with no zero or different key. Nevertheless ingestion
now records the validated admission owner separately from the sensed schema.
An existing independent native Venus C06 fixture drives actual feedback ingestion;
its historical player identity cannot overwrite the fresh admitted authority.
A zero-key sensed buffer can retain live values through the explicit owner. Prior
S05 restoration derives the owner from earlier authority, never target metadata.
This does not resolve S05 UnknownFlag or reconstruct complete sensed state for a
new manager; that remains separate from server-side retained observation state.

Source artifacts:
- `captures/ps3/traffic/20260728-122404/decrypted/decrypted_bap.jsonl`,
  SHA256 `0c2043242759c2a7b76ed61ed23ee0013dbfc7dcc67283743051068f61ec8f12`.
- `captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl`,
  SHA256 `3d57d29347e62609ac18883943a3865703539d4c7b655f9938eac311e78897ae`.
- Native C06 fixture `v2/internal/bap/testdata/venus-prelude-senses.json` retains
  its original runtime-log provenance. These are not additional hardware runs.

Validation, base `a3950x:/home/nickgregory/d1-generated-acceptance-20260926`,
checkout `check-peer-parity`,1207-file manifest
`49ca8864f00d7f3e35b77b57a8166443115bef9191ac2256712b443f8e4d7f17`:
- Focused/native-fixture/oracle checks:3.635s, pass,
  `auxiliary-player-lifetime-focused.log`.
- Full BAP:17.399s, pass, `auxiliary-player-lifetime-full.log`.
- Affected BAP race plus offline departure/identity, membership and handoff:
  44.189s, pass, `auxiliary-player-lifetime-race.log`.
- Pinned staticcheck0.8.1: pass, `auxiliary-player-lifetime-staticcheck.log`.
- Prior five membership-body and five declared-event row-set checks still pass;
  auxiliary literal full-target equality remains0/2.

A subsequent review routes the primary-only checkpoint receipt through the same
core merge and clarifies a test message. Follow-up checks and delivery manifest
are recorded below; the next bounded investigation is Ishtar's remaining sequence
controller record and complete preload/commit output windows, not unseen foreign
player gameplay.

Follow-up delivery1207-file manifest:
`2a6e554a3ee72abd702c81f1c1117b9d4b3d5886673cd2d23ea395494f0d6c70`,
archive `source-auxiliary-player-lifetime-reviewed.tar.gz`. The delta after the
full checked tree is the checkpoint merge call, clarified assertion text,
additional read-only sequence survey output, and tool usage documentation.
Checkpoint session/lifetime/oracle race follow-up passes22.807s in
`auxiliary-player-lifetime-reviewed.log`; pinned staticcheck passes in
`auxiliary-player-lifetime-reviewed-staticcheck.log`. All680 present Go files
are formatted and `git diff --check` passes. Notes/logs are outside this source
manifest. No unchanged whole-repository/Postgres/UI checks were repeated.
