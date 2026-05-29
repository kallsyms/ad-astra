# BAP Replay to Character Select

Date: 2026-05-28

This note documents the replay milestone from the current working context. It
does not come from a fresh code or Ghidra review.

## Result

The updated 1.24 client was brought past the previous Stage20/server-data
boundary by replaying real BAP traffic from the PS3 capture. The important
accomplishment is that RPCS3 could be driven through sign-on, content manifest
fetch, BAP login/session setup, and enough resource/session traffic to reach the
character selection screen.

Follow-up visual verification showed that a smaller replay is enough to hold
the character selection screen. The stable roster baseline is the replayed BAP
session through the first large `0x7b` record-list push, with no forced replay
schedule after keepalives. In that mode, the client remained at character
selection for the full observation window and only disappeared when the harness
stopped RPCS3.

This is not yet a clean private-server implementation. It is a capture-guided
replay/minimization scaffold that proves the old blocker was mainly missing or
incorrect backend traffic, not a local-only client state problem.

## Inputs Used

- Updated PS3/RPCS3 client: Destiny `01.24`, `NPUB31202`.
- Boot ELF used in the replay runs:
  `/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf`
- Custom RPCS3 build with the local GDB fix:
  `.d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off/bin/rpcs3.app/Contents/MacOS/rpcs3`
- Real PS3 capture source:
  `.d1/ps3-captures/20260527-002932/decrypted-retail-preface-timed/decrypted_bap.jsonl`
- Captured retail content manifest:
  `.d1/ps3-captures/20260527-002932/http-objects/51273.16.07.06.1706-14_02d6012764c74bdb.pb%3fd=636053246375711299`

The visible version check for this branch is the Taken King title screen, not
the old beta title art.

## What Changed Conceptually

Earlier work was stuck at a repeated Stage20 boundary. The client was producing
some expected local rows, but downstream state stayed incomplete; the manual RE
thread had narrowed into selector rows, active/sibling owner flags, and whether
to force `0x20000` onto the active owner.

The PS3 capture changed the shape of the problem. The live server sends a much
larger and more specific BAP resource corpus than the synthetic local server
had been sending. Replaying that corpus moves the client through the boundary
that pure static RE had been circling.

The durable conclusion is:

- The old Stage20 stall should be treated as a backend-data/protocol mismatch.
- More pure RE on the row selector is now secondary.
- The next useful work is to minimize and understand the replayed traffic until
  it can be generated intentionally.

## Replay Behavior That Mattered

The replay path did more than byte-copy a socket stream. It adapted captured BAP
frames into the current emulator session after local sign-on/BAP setup.

Important pieces:

- Local SignOn accepted the 1.24 client request and pointed content URLs back at
  the local server.
- The server returned the captured retail manifest instead of a guessed local
  manifest.
- BAP TCP was advertised/listened on `127.0.0.1:7501`.
- The replay loaded the decrypted capture and sent the clear preface/login
  responses, encrypted handshake/NAT statuses, generated responses, record-list
  pushes, and keepalive statuses in a timing/order compatible enough for the
  client.
- Server-initiated captured frames, especially `0x7b` record-list pushes, were
  forced after selected keepalive counts once the client had reached the right
  part of the launch flow.

A representative successful replay configuration used this shape:

```text
--server-arg=-signon-retail-content-config
--server-arg=-signon-retail-content-base-url
--server-arg=http://127.0.0.1:8080/retail/v1
--server-arg=-content-manifest-file
--server-arg=.d1/ps3-captures/20260527-002932/http-objects/51273.16.07.06.1706-14_02d6012764c74bdb.pb%3fd=636053246375711299
--server-arg=-bap-tcp
--server-arg=127.0.0.1:7501
--server-arg=-bap-advertise
--server-arg=127.0.0.1:7501
--server-arg=-bap-replay-capture
--server-arg=.d1/ps3-captures/20260527-002932/decrypted-retail-preface-timed/decrypted_bap.jsonl
--server-arg=-bap-replay-force-after-keepalives
--server-arg=3,7,8,9,10,11,12,13,14,15,16,17,18,19,20
--server-arg=-bap-replay-force-server-initiated-only
--bap-push-mode off
--bap-0a-response off
```

Representative run/log family:

```text
20260528-192633-v124-replay-force-many-batch-loose02be-preserveorder-noresponse-serveronly-norsp
```

The corrected stable character-select run is:

```text
summary=.d1/runlogs/summary-20260528-195318-v124-replay-no-force-visual.json
server=.d1/runlogs/server-20260528-195318-v124-replay-no-force-visual.log
screens=.d1/runlogs/screens-20260528-195318-v124-replay-no-force-visual/
```

Representative screenshots:

```text
shot-01.png  2026-05-28T19:55:05-0700  character selection visible
shot-10.png  2026-05-28T19:56:01-0700  character selection still visible
shot-18.png  2026-05-28T19:56:49-0700  character selection still visible
```

In this run the server sent the early clear/login, encrypted handshake/NAT
statuses, generated responses for `01f7` and `00ce`, the generated ack status,
the first large `0x7b` record-list context `1`, `0x21`, `0x16`, and then only
keepalive statuses. It did not send the captured context-2 `0x7b`, did not
respond to `02bd/02be`, and did not emit the later forced replay frames.

By contrast, the visual run with
`-bap-replay-force-after-keepalives=3,7,8,9,10,11,12,13,14,15,16,17,18,19,20`
showed the roster briefly at `19:48:37`, then transitioned to loading/cinematic
after the keepalive-3 forced `0x7b` context `2` and the subsequent `02bd/02be`
cluster around `19:48:39..19:48:41`.

## Protocol Observations

The live BAP flow corrected several bad assumptions from the synthetic server:

- Common generated `0x0b` responses are compact status envelopes, not the large
  guessed sentinel/key-alignment bodies.
- The real response shape preserves the request token and references a server
  sequence, for example `00 c8 <request-token-u16> 18 <server-sequence-u32>`.
- Some early generated responses are genuinely larger and should remain special
  cases until decoded.
- The live `0x7b` record-list pushes use real session/content-derived keys such
  as `4000000007bad13f`, `200000000ef35ec8`, and the
  `60000019d42416a*` family.
- The old synthetic `0000000100000000` bootstrap family is not representative
  of the successful live flow.

## Current Limitations

The current replay should not be mistaken for a finished backend:

- It is probably tied to the captured account/session/content shape.
- It reuses real captured resource data instead of constructing it from first
  principles.
- The minimum stable character-select subset is now narrower than the old
  force-schedule baseline: first large `0x7b` plus early generated responses.
  The internals of those records still need to be named and generated.
- Late requests after the character-selection transition still need protocol
  names and generated responses.
- The replay scheduler is useful as a scaffold, but the long-term server needs
  deterministic builders for these records.

## Next Work

The next phase should be capture-guided minimization:

1. Keep the successful replay path as the baseline.
2. Treat the no-force replay as the stable character-select baseline.
3. Name and decode the required `0x7b` record-list records.
4. Replace replayed records with generated records one family at a time.
5. Reintroduce later captured frames one cluster at a time only when the goal is
   to advance beyond roster; the keepalive-3/context-2 cluster currently
   launches the captured character into the cinematic path.
6. Use Ghidra only to answer specific structure questions raised by the diff.

The high-level blocker has changed. The effort should no longer spend most of
its time forcing local selector bits in isolation; the replay proves the client
will advance when it receives the right backend resource/session corpus.
