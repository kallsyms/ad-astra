# Bounded native peer startup parity — September 29

This continues `2026-09-29-peer-control-parity.md`. No emulator, console,
game server or capture-backed runtime was started. No commit/push. Existing
shared Tower client replication was not changed.

Implemented authenticated control/channel demultiplexing, native manager/slot
generation and monotonic initial sequence allocation,500ms opening request
retry, first reliable kind7 publication, actual-carrier ACK retirement,
header-demand-driven ACKs,7s establishment timeout/kind8 close, incoming close
and same-admission fresh-generation reopen. Session ownership changes allocate
fresh transports; cancellation and listener termination stop owned pumps.
Application prepare/write/commit retains queued state on failed writes without
reusing a bdDTLS nonce/sequence. The native initial9999ms loss gate occurs after
the7s phase4 close; no artificial first-record timer retransmitter was added.

Meaningful behavioral tests cover failed-write publication, send-floor gating,
foreign/future ACKs, settled idle, zero initial sequence, timeout ordering,
late responses, close correlation, same-admission reopen including refusal
before a remote transaction is installed, and cancellation of live pending work.
The earlier module-status2 duplicate-delivery test remains: valid world-module
mismatch delivers the first reliable message once while withholding carrier ACK.

Causal oracle: ten complete plaintext/encrypted targets508/509/510/511/518 and
12944/12945/12946/12947/12955, from preceding local requests and incoming
messages. First reliable/ACK targets now exercise the production session pump
and compare every emitted packet. Encryption selects keys from an earlier
request; target routing tag and transport sequence remain explicit exogenous
inputs. One independent hardware retail run, two connection neighborhoods—not
two independent runs. Retries use recovered500ms eligibility; observed intervals
500.105ms and499.837ms corroborate it without equating pcap arrival with native
processing time. Targets512/12948 retain unresolved unsaturated dispatch clocks.
1,033 initial-profile codec roundtrips remain separately classified.

Native provenance: `captures/ps3/analysis/peer-parity-20260929/provenance.json`
and `native-startup.txt`. Original ELF SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`,
patch manifest `progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Task Ghidra analysis uses temporary NOPs of register-save thunks and corrected
no-return annotations, discarded on exit. Gameplay ELF and original project
were untouched. All20 frozen project hashes verified through a read-only
container (ordinary host account cannot read four root-owned index files).
Owned RE/hash containers removed; unrelated containers preserved.

## Checks and exact source

Remote source workspace:
`a3950x:/home/nickgregory/d1-generated-acceptance-20260926/check-peer-parity`.
Final streamed snapshot `source-peer-startup-handoff.tar.gz`, manifest
`source-peer-startup-handoff-manifest.json`:1198 files, SHA256
`5f40d91bea070b8b1acc856536f9dffd23d572f75210d6e7d8fcdf7dffe09d77`.
This manifest covers internal/v2/tools/go.mod/go.sum/workflows/Docker/deploy;
current notes/evidence/log hashes are separately in
`captures/ps3/analysis/peer-parity-20260929/startup-delivery-manifest.json`.
Remote scratch corpus-survey test removed before final checks.

Passed final source:

```sh
go test ./internal/worldwire ./internal/peerprofile ./v2/internal/stun
go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 \
  ./internal/worldwire ./internal/peerprofile ./v2/internal/stun
D1_TRANSPORT_CORPUS=/home/nickgregory/d1-generated-acceptance-20260926/strict-transport-private \
  go test -tags offlineaudit ./v2/internal/stun \
  -run TestRetailConnectionEncryptedCausalAudit -v
```

Logs in the remote parent directory:
`peer-startup-final-focused.log`, `peer-startup-final-staticcheck.log`,
`peer-startup-final-encrypted.log`.
Focused race `go test -race` on the same three packages passed on preceding
manifest `ad4f0383567700e483ffdbe5c82363d71bb3bc2ad20f1a43872de79ec7735908`
(`peer-startup-race.log`). Final code delta names the two sequential parser bit
reads to satisfySA4000, plus a comment; focused/causal/staticcheck were repeated,
not unchanged race/whole-repo/UI/PG suites. An initial unused test import was
corrected before the passing tests. All673 present Go files formatted; intentional
historical deletions excluded from formatting inputs. `git diff --check` passed.

## Next boundary

Venus admission still uses an empty playerless JoinRequest which native
`00900a54` rejects with21. The pre-removal typed fixture supplied captured player
identity and transiently reached HUD; it never proved full server-peer gameplay
replication. Next reconstruct producer00903600 and destination/session source
008f6740 with BAP-owned role/membership, preserving working shared Tower.
Attached world modules (first unsupported full packet970), later reliable
messages/fragments/general loss windows and full-stream crypto sequence lifecycle
are not claimed complete. The later BAP parity lane must reconstruct retained
history before a cutoff, not compare fresh starter state to historical worlds.

Clock provenance clarification: the explicit9900/10000ms audit clocks are an
abstract saturation equivalence class, not recovered absolute native chronology
consistent with the earlier captured initial-sequence constructor. Causal target
equality uses declared state/clock inputs; unsaturated clocks remain unresolved.
