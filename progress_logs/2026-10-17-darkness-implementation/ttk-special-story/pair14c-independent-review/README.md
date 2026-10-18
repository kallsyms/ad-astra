# Paired14c independent reset diagnosis

The actual release reports bypassed the checkpoint controller because its
envelope checks required `UnknownHeader == 0`. The guest's complete C19 carries
1; the host's complete C20 and C19 carry 2. The same words appear on ordinary
request kinds. Native selected-client `+6ba4` is a mutable bitmask passed by the
senders, with its narrower meaning still unresolved. It is not a release schema
selector or reset epoch. Earlier fixtures stripped C08 and rebuilt a zero header.

[review.json](review.json) pins the frozen prefix, integration source, native
ELF/patch manifest and all derived artifacts. [envelope-inventory.json](envelope-inventory.json)
retains exact full-envelope hashes and header counts without tokens or identities.
[joined.json](joined.json) contains the independently decoded ownership, reset,
player and lifetime order, with zero decode errors.

| Boundary | Host connection 6 | Guest connection 7 |
| --- | --- | --- |
| Countdown | F34 on/running, frame6536 | F34 on/running, frame6537 |
| Reset start | F34 off6568; epoch1 Initial6570 | F34 off6562; epoch1 Initial6564 |
| Native release | C20 frame6582, 16 bits; C19 frame6590, 8 bits; header2 | C19 frame6578, 12 bits; header1; no postarm C20 |
| Actual Current64/Requested−1/State5 | frame6636 | frame6651 |
| Own fresh epoch1/seq1 Ready+Started, alive | frame6665 | frame6670 |
| Native Extra4 | frame6722 | frame6724 |
| Retained stalled authority | Load2/Goal0, F16 Initial, B0 off | Load2/Goal0, F16 Initial, B0 off |

The guest was nonSIM through its C19 emission and had never been enabled for map8
before it. It later received a temporary normal grant at6589, revoked6645, without
emitting C20. Its initial reset role must remain separate from that later migration.
No actual checkpoint retry event occurred. Later scene/observation changes came
with new primary reconnects after the stall; they do not prove initial recovery.

Canonical C19 producer `008e8278` sends only after processing an eligible source
entry. Zero eligible entries can emit no C19; the sender itself permits an empty
mask. There is no C19 terminator or fragment count. Server allocation and prior
release ledgers are not a recovered copy of native eligibility, and the guest's
12-bit C19 disproves an assumption that nonSIM views cannot hold actors. Keep
`Seen20` factual and define simulator abdication and view release obligations
separately. Actual matching-source C19 still needs its own purge within the owned
operation before acquisition retires that allocation lifetime.

The role-specific repair, complete-envelope fixtures, frozen write retries and
stale scope guards belong to the Earth worker. This report is read-only diagnosis;
it makes no new source-test or native recovery claim. The bounded Ghidra session
used the existing project in read-only/no-analysis mode, discarded changes and
exited. No native controls or accounts were used.
