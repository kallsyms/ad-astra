# 2026-09-26 Director and activity-state capture replacement

## Scope and result

Completed capture-plan R3 and R5. Serving code no longer opens Director or
activity-state capture files. Their historical loaders, registration tables,
fixture names, and obsolete Director byte-search rewrite helpers now live only
in `v2/internal/bap/director_capture_test.go`.

All eleven selection variants use `BuildDirectorSelectionStatus`:
Tower; Moon/Dark Beyond; Mars/Exclusion Zone; Cosmodrome Patrol; Venus/Ishtar;
Guardian; City Arrival; Restoration; Dark Within; Warmind; Devils' Lair.
The selected activity chooses typed search policy. All nine story/patrol/City/
Guardian variants share the same policy; Tower and Strike differ in the header.
All eleven share identical candidate rules. Strike's search timeout derives
from the same `strikeMatchmakingWait` used by the server matchmaker. Existing
explicit carrier overrides choose the target's policy.

`internal/bapwire/director.go` contains typed policy, candidate, reservation,
and peer messages. Shared Tower/strike and experimental Venus reservations
use the same serializer. Tokens still come from the current request, including
its original varint representation. No response is selected by capture order,
body size, or historical identity.

The experimental local world host now has a fresh security ID, security key,
and name for each app process. `v2/internal/worldhost.NewIdentity` owns those
values; app wiring passes the same `*worldhost.Identity` to BAP and the world
STUN listener. A Director-advertised host ID resolves to that same DTLS key.
No world listener means no fabricated Venus host advertisement. Ordinary
shared Tower and strike still advertise the actual live client's peer record.

R5 now uses `bapwire.ActivityStateReport`, `ActivityStateCommon`,
`ActivityStateIPv4`, and `ActivityStateMode16`. The report's 36-byte address is
shared `worldwire.PeerAddress`; `PeerKeyLength` and the final `Unknown26` short
are separate from the address. Unknown server blocks have the exact recovered
native boundaries. The mode union has separate serializers/parsers. Ordinary
C12c handling retains its pre-existing local report/endpoint behavior and
zero unowned security blocks. The opt-in mode4/mode16 debug pushes use the same
codec and retain their explicitly synthetic diagnostic values.

## Evidence and RE attempts

Program: Ghidra `EBOOT.1.24.elf`, version 1.24, CA-only SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.
Patch provenance:
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
All Ghidra work used `-readOnly -noanalysis`; no ELF or project changes were
saved. Existing analysis-only `NearbyDecompile` bypasses the misclassified
nonreturning ABI save thunk in memory so the real function body is visible.

Director recovery:

- Scalar search identifies message-ID getter `00477d94` (returns 43).
- Decoder `00477d9c` calls protobuf decoder `00bfc00c` with descriptor
  `01306900`, output size `2020`.
- Status field4 points to descriptor `013067dd`. Its policy child points to
  `01306628`; candidate-rules child points to `013067a4`.
- Descriptor interpreter `00bfbeac` establishes packed 19-byte descriptors,
  per-field native alignment/size, optional presence and repeated counts;
  `00bfb514` is the tag parser. Descriptor/reference searches and decompilation
  were used rather than interpreting raw payload bytes as undocumented blobs.
- Dispatch table `0185e740` leads to handlers `005b2f68`/`005b2fb8`, forwarding
  to `005b52b0`/`005b5358`. Subtype4 reaches `004909b0`/`00490a30`.
  `00490a30` tests response presence at `+1b80` and copies the `418`-byte policy
  object from `+1b84` to request-owner `+34`, then notifies its continuation.
  This and searches for matchmaking strings establish configuration ownership,
  but do not prove individual scalar/hash/float meanings. Unknown policy and
  rule fields therefore use `UnknownFieldN` (protobuf IDs), not invented names.
- Header field3 is the search timeout: the prior Strike capture/live evidence
  in `progress_logs/2026-09-14-strike-matchmaking.md` independently establishes
  the 60-second native timeout. Other policy field intent remains unresolved.
- Reservation floats field3/field5 remain unknown; candidate scoring is an
  inference only. Generated local peers use the existing shared-Tower value 1,
  not the captured Venus peer's measured value approximately 0.9344634.

R5 recovery rechecked `00478b80`, instructions through `00478d70`, handler
`005b45a0`, keyed-table helper `002a78f0`, and helper `00becf3c`. The latter
copies only the first eight bytes of the 16-byte blocks into table handles;
this does not prove either block's application meaning. Exact blocks remain
`Unknown00[16]`, `Unknown10 uint64`, `Unknown40[16]`, `Unknown50 uint64`,
`Unknown58[16]`. Report tail `Unknown26` is outside the table lookup key.
`ModePrefix` is the separate native `+78` short; mode is native `+7a`.
Mode16 reads eight shorts at native `+68`, then the shared final word at `+7c`.
An IPv6 interpretation is plausible, but no consumer proving it was found,
so the mode16 member remains `Unknown68`.

Independent byte references:

- Tower: traffic `20260608-231701`, frame227.
- Moon: traffic `20260616-172247`, frame246.
- Mars/Patrol: traffic `20260730-222358`, frames37912/13451.
- Venus selection/reservation: traffic `20260728-122404`, frames13785/14102.
- Restoration/Dark Within/Warmind: traffic `20260616-161919`,
  frames1886/44723/54845.
- Guardian/City: analysis `guardian-intro/reassembled-full-mission.jsonl`
  frame459, `reassembled-city-arrival.jsonl` frame3489.
- Strike: analysis `20260914-strike-matchmaking/devils-lair-startup.jsonl`
  frame1650.
- S12d: traffic `20260609-154432`, frame723.

All capture paths above are under `captures/ps3/` (traffic files use
`decrypted/decrypted_bap.jsonl`).

## Validation

One-off tests matched all eleven selection responses byte for byte, using each
captured token. A typed reservation instantiated from decoded historical
fields matched the Venus reservation exactly. S12d matched its captured body;
both diagnostic modes matched the preceding implementation. These temporary
full-payload equality tests were removed after passing.

Retained behavior checks cover current request tokens of different widths,
variable host-name length, host versus client identity, missing hosts, fresh
identity per server lifetime, BAP-advertised key continuity into DTLS, foreign
ID isolation, and rejection of truncated/wrong-mode/wrong-key-length S12d.
The obsolete test requiring the historical Venus host name and credentials
was replaced.

Focused checks: `go test ./internal/bapwire ./internal/worldwire
./v2/internal/worldhost ./v2/internal/bap ./v2/internal/stun ./v2/internal/app`;
`gofmt` on edited Go files; `git diff --check`. No emulator run, commit, or push
was performed in this bounded task. Remote dynamic validation remains an
orchestrator acceptance step after the other capture consumers are replaced.

## Required cross-lane integration

R1 must distinguish the local world host from the live client and other peers
when generating selected-account membership/admission/peer-prep state. Use
`Server.WorldHost.Record`/`.Name` for this server-owned host, and the actual
client record for client slots. `worldwire.PeerRecord`/`ParsePeerRecord` supplies
the common 60-byte layout. Do not replace every peer record with one identity.
Current partial/exact projection in `selected_account_rewrite.go` and callers
in `server.go` still operate on capture rows. In particular,
`SAFixtureVenusMissionPeerPrep`, `SAFixtureVenusMissionPostPeerAuth`, and
`SAFixtureVenusWorldPostPeerAuth` require host/client ownership reconciliation
as they are replaced. The old reservation host was security ID
`36e86051aba87a95`; **any occurrence of that identity in generated membership
must use the new owner**, or BAP and DTLS will disagree.

The remaining typed transport diagnostics are not validated as coherent with
fresh host state: `peerprofile.VenusProbe`/`RemoteHostProbe`,
`peerprofile.VenusJoinRequest`, and `VenusConnectRequest` feed
`stun.Server.demonwarePeerProbeResponse` and
`demonwareVenusBDDTLSPayloads` (called by `handleDemonwareBDDTLSCookieAck`).
The join request currently has SecurityID `cb270b4d732282da`, a different
historical participant, plus old player/name/activity fields; its exact
relationship to the new host must be resolved, not blindly overwritten.
Connection/probe state that identifies the advertised host must use the same
current identity; client-originated join state must use the corresponding
live client. This is a **required R1/transport integration follow-up** before
claiming the Venus diagnostic branch works. The old STUN security-key table
remains solely for still-unmigrated diagnostics; newly advertised local host
credentials already bypass it. Preserve the prior STUN locking, unique tags,
endpoint correction and paced message ordering while migrating these paths.

R6 still owns resources scheduled by Moon/Mars Director selection and all
post-Director/preparation resources. This task removes only their Director
response dependency; it does not mark those resource readers complete.
