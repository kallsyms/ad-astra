Retained Privacy review, October 30, 2026

This review reuses the September 16 two-client Tower test. Changing the host's
native privacy selection from Friends Only to Public removed the guest's red
Friends Only reason and enabled Join Fireteam in the same selected-player menu.
The guest subsequently completed the native Join flow and re-entered the host's
Tower. No new runtime or production change was needed.

The complete 2,403-byte host C02be reports before and after the action differ
only in Privacy: decoded 1 to 0, encoded 2 to 1. The guest's actual remote compact
record preserves capacities 5/5, blocking flags 0, both public-join companions,
the target account/character and its activity short/class. Its complete nine-byte
public update differs at two wire bits, 23 and 24. Earlier coordination called
this a single-bit change; that was an arithmetic error, corrected before these
receipts were written. It is one field and two bits.

`retained-wire001.json` contains the safe public records and full-report
equality/decode metadata. `decode_retained_privacy.py` reproduces that receipt
from ignored original traces and the pinned native executable. The raw C02be
reports contain peer credentials and remain ignored; they are never exported by
the reader. `native-source001.json` retains the exact checker and mode-1 UI model
call. `original-evidence001.json` hashes the selected original pictures and
records the identity and timing joins. `result001.json` proposes the narrow
one-way causal result for root review, without editing any audit inventory.

The original test deliberately removed RPCN friendship. Empty Friends, Send
Friend Request and the Friends Only refusal support that context, but no native
friendship flag or denial-mask sample exists. The enabled-details picture has no
exact screenshot clock in the retained controller journal; no precise UI latency
is claimed. The final authored button property and refusal-string getter were
not decoded here. Values 2/3 retain only their source predicates; the other
encoded values retain no semantic names or visible trial claim.

Reproduce the minimized wire receipt from this repository root:

```sh
python3 progress_logs/2026-10-26-visual-semantics/equipment/privacy-review001/decode_retained_privacy.py \
  --trace-dir .d1/runlogs/privacy-review001/raw \
  --elf .d1/ps3-capture/EBOOT.1.24.ca.elf \
  --output .d1/runlogs/privacy-review001/reproduced-wire001.json
```

The original traces survive read-only on a3950x under
`/home/nickgregory/d1-fireteam-20260916/traces/`. This review did not start or
alter that stopped trial or any other client's containers.
