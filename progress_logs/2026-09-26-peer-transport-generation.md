# September 26: generated peer transport and refusal semantics

This stage replaces historical peer profiles/control packet scheduling. It does
not complete destination selected-account serving (R1), wire BAP admission
cancellation, or establish a playable peer replication implementation. The
orchestrator explicitly split destination work into the next stage.

## Native evidence

Read-only Ghidra analysis used `EBOOT.1.24.elf`, CA-only 1.24 SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`;
provenance: `progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
No project writes, binary patches, or emulator runs occurred. Headless commands
used `-readOnly -noanalysis`, function decompilation and bounded instruction /
immediate searches. Several routines begin with ABI register-save thunks;
decompiling after both integer and float-save calls exposed otherwise missing
bodies. Addresses below are native virtual addresses for this image.

- `008c8ab4` registers connect-request4/native2c, response5/34,
  refuse6/0c, establish7/08 and closed8/0c. `008cbc04` registers join-request9/b28,
  peer-connect10/18, complete11/18, abort12/18 and refuse13/18.
- `008c8f08` writes two 32-bit words and three-bit connect refusal reason.
  `008ccd50` writes two 64-bit IDs and six-bit join refusal reason.
  The earlier decrypted plaintexts `c6000c0000000000000c4540` and
  `cd0018cb270b4d732282da4134b404be8e49ba10` are **refusals**, reasons 2/4.
  Earlier successful bdDTLS authentication/HUD observations did not establish
  successful application peer admission. Historical logs are preserved.
- `008cf1b0` checks checksum and finds the controller identified by join-request
  native+10. If absent or not in joinable states 6/7/8/9, it replies kind 13,
  reason 4, echoing request+10/+18. `00903600` constructs the request using
  `008f6740` to copy the current destination session ID from the session table
  and copies the remaining current join operation/membership. Thus historical
  cb270b4d732282da is the destination session, distinct from the server host
  credential36e86051aba87a95 and from join transaction4134b404be8e49ba.
- `008c8d18` encodes connect-response four 32-bit fields plus 36-byte address;
  `008ccb60` encodes join-complete two 64-bit IDs plus 32-bit field. Response
  observation is transaction-scoped and never promotes BAP/game readiness.
- `0093e380` derives compatibility checksum from version/getter state, XOR 49
  and a string hash. `008970e8` uses build getter 000b99b4 for both words and
  protocol 5. Getter backing storage019138a0/01891aa8/019138c0 is runtime state,
  not initialized in the static ELF; supported 1.24 defaults be72/c953 remain
  explicit compatibility values. Their complete runtime derivation is pending.
- Constructor008aa468 (body008aa478) copies configuration+20 into unknown
  state+00, configuration+04 into+08, counts parties by size into+174,
  occupied/available slots into+19c/+1a0, and sets publication-valid bit 0 of
  +1bd. Activity hash supplies+08 but the wire field retains its unknown name
  until the native configuration's semantic identity is established further.
- `0091b894` unpartitioned branch computes capacity for each requested party
  size: min(maximumGroups-currentGroups, freePlayerSlots/requestedPartySize).
  Team/partition branches0091b5c4/0091b728 are distinct and not implemented.
- Constructor stores three floats from config+38/+3c/+40 into+1ac/+1b0/+1b4.
  Consumer00944e90 (body00944ea0) normalizes each separately through
  008ac0a0/008ac0f8/008ac150 and aggregates matchmaking measures. This disproves
  the previous current-note claim of a genuinely opaque 96-bit tail. Individual
  meanings remain Unknown1AC/Unknown1B0/Unknown1B4; coordinates are not proven.
- Player-set serializer008a9f08/body008a9f18 names the 19-bit quantizer
  "least-qualified-player-difficulty-delta". Empty construction chooses its
  lower bound, encoded 0. Current headless host has no local player entries.
- QoS008ac718 copies the current peer record security ID into the publication
  envelope. It does not establish that the nested activity constant
  90e7330801f4d000 is a credential. That remains UnknownActivity00.

## Implementation and ownership

`internal/worldwire` now parses complete linked controls and QoS suffixes.
Native object sizes are not serialized lengths: each supported kind has its
own bounded parser; unsupported kinds fail without partially mutating an
attempt. Truncation, nonzero padding and trailing bytes are rejected. Refusals
remain terminal across repeated/reordered datagrams; unrelated transaction
replies do not mutate current state. The incoming-sequence2 retry heuristic and
stale-endpoint third application packet are removed.

`internal/peerprofile` now owns `Advertisement`, `Compatibility`,
`ConnectionAttempt`, `JoinAttempt`, `EmptyAdvertisement` and
`UnpartitionedCapacity`. No historical Tower/Venus/remote-host profile remains.
The current host provides its sender endpoint; authenticated BAP supplies a
separate destination record; random per-attempt IDs provide correlation.
No captured RPCN name/player/security key is emitted. The production historical
security-key lookup table was removed; independent cipher test fixtures retain
only their own fixture keys.

`worldhost.Identity` retains process-owned Record/Name and synchronizes cloned
advertisements with `PublishAdvertisement`/`Advertisement`. Unpublished state
has empty-definition activity and zero capacity. Publish before advertising a
reservation; refresh on activity/membership changes; withdraw capacity and
retire current admission on leave/reselection. Multiple worlds require distinct
owners. BAP has not yet integrated these operations in this stage.

App parses the existing account-scoped BAP callback into a typed PeerRecord.
STUN dials that record's endpoint, not listener IP plus client port. Session lookup
remains endpoint plus security ID; replacing its key retires old tag, attempt
and queued packets. Same credentials preserve the existing session.

**Required first next-stage integration:** the legacy BAP registry claim is not
generation-aware and cannot cancel a queued stale notification. Follow
`noteDirectorPeerSetup` / `recordWorldMissionClientPeer` →
`noteWorldMissionClientPeerRecord` → `claimWorldMissionPeerDial` →
`notifyVenusPeerDial` → app callback → `stun.VenusPeerSetup`. Bind this path to
current authenticated account/character, `currentResourceActivity()` generation,
and the full endpoint/ID/key tuple using existing resource admission lifecycle.
Reject obsolete claims at dispatch; reset notification on a genuinely new
admission. Transport alone cannot establish that an otherwise well-formed BAP
record is current. Publish the advertisement before `venusPeerReservationStatus`
and replace captured host/client membership in remaining Venus R1 paths.

## Limits and verification

Fresh introduction `Unknown03[14]byte` replaces the old reflected block; its
internal semantics remain unrecovered. Fresh per-introduction correlation is
an implementation policy, not a demonstrated native RNG algorithm. Probe
nonce is fresh and sequence increments within the attempt. Existing intro,
probe and 33 ms application pacing is preserved; the observed timings are not a
recovered timer state machine. Existing bdDTLS diagnostic crypto/cookie policy
is outside this bounded stage. New generated headless join semantics need
remote trials; no full application replication or peer acceptance is claimed.

A one-off independent historical Venus QoS suffix comparison reproduced the
old bytes exactly with renamed capacities and three float32 fields, including
parse/serialize parity; the temporary large golden test was removed. This
checks the codec change, not remote acceptance of the new generated profile.
Permanent behavioral checks cover empty/full/multiple parties and overcapacity,
distinct sender/destination/transaction ownership, current activity publication,
cloned and concurrent snapshots, foreign/refused/malformed/reordered replies,
changed credentials, retired tags, queue cancellation and preserved send pacing.

Focused tests passed for worldwire, peerprofile, stunwire, worldhost, STUN,
BAP and app. Staticcheck v0.8.1 passed for transport and app packages. Focused
STUN/worldhost race tests passed (including concurrent publication/read).
No commit, push, remote emulator trial, or gameplay readiness claim was made.
