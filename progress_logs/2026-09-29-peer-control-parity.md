# Peer control causal parity checkpoint — 2026-09-29

Sole implementation delegate, root review. No gameplay, emulator, server,
controller or assist started; no commit/push. Existing dirty work preserved.
Baseline was exact `check-final-acceptance`; task-owned build checkout is
`a3950x:/home/nickgregory/d1-generated-acceptance-20260926/check-peer-parity`.

Compared `69fe05b`, capture-removal `a0a5019`, current source and authenticated
retail peer traffic. Old generic ACK/Open/Ready were synthetic ordinal replies;
old Venus path used captured player/session fields and ordinal connect retry.
Those are not correct reliable semantics to restore. Actual old transient
Venus HUD reach remains a regression to recover using valid current roles.
Machine-readable inventory is
`captures/ps3/analysis/peer-parity-20260929/baseline.json`.

Fixed proven refusal lifetime error: native `0089a28c` distinguishes terminal
0/4/5 from recoverable 1/2/3/6; 7 has no action. Same initiating pair survives
reason2 at retail frame506 and succeeds at518; second neighborhood repeats it.
Closed attempts no longer answer requests with retired generations. Reopening
inside an existing DTLS association still needs the session-owner transition.
Known connection fields now name generation and initial channel sequence,
including sender/recipient pairs in responses. Native initialization remains
next work; names alone do not establish a correct constructor.

Native join validator `00900a54` explains current reason21: each joining peer
needs a valid referenced player. Current empty headless request fails this
structural check. No captured player identity or guessed role was installed.
Native acceptance queues kind7 through reliable messages, so a standalone
kind7 control serializer would not restore establishment. Current findings and
next native entry points: `notes/peer-connection.md`.

Four real-handler control outputs at frames508/518/12944/12955 match expected
bytes, using earlier local request state and preceding incoming controls.
Expected targets never seed generation. Two neighborhoods/both roles in one
independent retail run, not four independent runs. Complete encrypted packets
also match with session key selected by authenticating the earlier local
request, plus explicit captured tag/transport sequence. No target-based key
selection or plaintext normalization. This is bounded control generation proof,
not full packet scheduling, reliable stream, world membership or gameplay parity.

Exact checked source: 1190 files, manifest
`83d9e23da6c5e7c4fbc2ac4ccbb03acf2c56f82de9c35e29a1af595faae24e03`,
remote `source-peer-channel-fields-manifest.json`. Focused checks passed:

```
D1_TRANSPORT_CORPUS=../strict-transport-private go test -tags offlineaudit \
  ./internal/worldwire ./internal/peerprofile ./v2/internal/stun -count=1
go test -race ./internal/worldwire ./internal/peerprofile ./v2/internal/stun
go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 \
  ./internal/worldwire ./internal/peerprofile ./v2/internal/stun
```

Logs in remote parent directory: `peer-fields-focused.log`,
`peer-fields-race.log`, `peer-fields-staticcheck.log`. Four-field declaration
formatting and notes added after that source snapshot; no behavior change.
No full repository/PG/UI rerun at this checkpoint; final integration owns those.

Native RE uses task-owned Ghidra project copy
`a7950x:/dev/shm/d1-peer-parity-20260929/project`. Original project was mounted
read-only during copy. Headless analysis runs discard changes on exit; within
analysis only, ABI register-save instructions were replaced with NOPs and bad
nonreturning annotations on normal bitstream helpers corrected. Neither original
ELF nor gameplay binaries were patched. ELF/capture/fixture hashes and compact
native excerpts are tracked in the analysis directory above. Private session
keys remain ignored and are not included in evidence. Remote detailed RE logs
remain task scratch; current durable facts are summarized in the note.

Continuing directly into native reliable envelope, generation/clock ownership,
and role-correct admission. First checkpoint is not overall completion.
