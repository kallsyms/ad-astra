# Deferred early reservation release and guest rejoin

The same Tower candidate used in [shared crossing acceptance](../shared-crossing/proof.json) retained a host C0d while its guest remained admitted, applied the release after actual departure, then admitted the restarted guest with a new native session identity. Host activity connection1 survived. Guest connection5 loaded Plaza at epoch10, and both clients visibly rendered the other's named avatar. [proof.json](proof.json) pins source, binary, patch manifest, wire chronology, native observations and artifact hashes.

This is a bounded early-release lifecycle proof. The deliberate one-way UDP fault first hit an RPCS3 socket-error failure, so it does **not** prove graceful packet-loss handling or the originally planned fresh-client-BAP criterion.

## Observed order

| Frame | Observation |
| --- | --- |
| 2650 | Host C0d: generation1, revision36, guest hardware226701ab27380000. |
| 2656 /2659 | Subsequent host/guest S0b still have connected3/reserved3, revision37 and the original guest identity. |
| — | Independently measured guest main/activity TCP sockets remain ESTABLISHED after C0d. Guest native client is paused; no fresh guest BAP follows C0d. |
| 2906 | After standard guest stop, S0b revision38 invalidates the guest: connected1/reserved3, identity retained. |
| 2910 | S1b authority-reset query. |
| 2911 | Separate S0b revision39 clears reservation: connected1/reserved1 and empty guest slot. No second C0d was needed. |
| 3315 /3316 | Host requests and receives a new reservation for the same hardware with a new native session identity. |
| 3345 /3346 | New guest connection5 C03 receives successful S04 at epoch10. |
| 3689 | Guest reaches Current24/state2 with complete local scene records and one resident Plaza simulator. |

The general shared verifier passes the complete187-row transformed extract, including original roundtrips, native epoch sequencing, current active streams1/5 and settled ownership. Full-original and compact reports agree apart from input/provenance. One recovery claim is explicitly outside private C19/C20 release correlation: its epoch is checked, but this report does not independently prove the recovery allocation policy.

## Reproduce

From the repository root:

```sh
python3 captures/rpcs3/analysis/20261004-review-repairs/shared-crossing/run.py captures/rpcs3/analysis/20261004-review-repairs/reservation-rejoin/wire.jsonl --output /tmp/rejoin-wire-report.json --require-roundtrip 1 --require-roundtrip 3 --require-active 1 --require-active 5 --require-settled
python3 captures/rpcs3/analysis/20261004-review-repairs/reservation-rejoin/decode_events.py captures/rpcs3/analysis/20261004-review-repairs/reservation-rejoin/wire.jsonl --output /tmp/reservation-events.json
```

The second command recreates [events.json](events.json) through typed codecs and a temporary Go overlay. It is a chronology decoder, not an automated claim of native success. The early-release/mask ordering above was independently checked against the decoded events; TCP lifetime and screenshots are separate native observations. Both overlay sources use `.go.txt`, so ordinary `go test ./...` gains no permanent implementation-mirroring test.

Extraction follows [the shared verifier's privacy rules](../shared-crossing/README.md): only selected-account allowlisted rows, no auth/main/transport handshakes, typed routing-token redaction, and byte-identical unredacted roundtrip checks before transformation. Existing identifiers required for admission/ownership equality are retained. The native Tower used source `d4bd58ac…` / server `4da57a2d…`; later combat edits were not running here.

## Fault and visual limitations

The owned guest network namespace temporarily dropped exactly one UDP3074 packet (1182bytes) to the host's UDP3074 endpoint. RPCS3 then reported `get_last_error(... native_error=1): Unknown/illegal socket error` and paused. The orchestration script aborted, removed only its unique nft table, and left the existing NAT table untouched; an independently armed cleanup later confirmed the table was already absent. Original failed-script and cleanup receipts are retained. No second, broader fault was attempted and no serving code was changed to accommodate the emulator failure.

The host subsequently emitted C0d while the guest's TCP streams and server admission remained alive. That reproduces the original server's early-release ordering despite failing the stronger intended live-client criterion. After preserving this evidence, the supervisor stopped only the guest through standard RPCS3 control, restarted it, and completed the normal join flow.

The first automated host-side camera search after rejoin was blocked/incomplete; its summary remains preserved. Ordinary camera turns and movement around the vault kiosk then revealed the full named guest in [the final host image](host-sees-rejoined-guest.png). The guest independently shows the named host in [its final image](rejoined-guest-sees-host.png). No avatar, sensor, epoch or admission state was edited to obtain these observations.
