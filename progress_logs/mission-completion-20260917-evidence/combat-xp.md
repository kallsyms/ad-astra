# Retail combat XP audit, 2026-09-17

`retail-combat.json` records every kill and the following subclass XP update:
22 Restoration kills earn850XP;63 Warmind kills earn1685XP. The source is the
June16 capture cited in `README.md`. Complete item schema decoding consumes
each record with only zero padding; all three subclass counters have identical
deltas. Ordered matching handles several distinct kills in one TCP frame and
suppresses only identical envelopes within one connection.

| Incident tag | Restoration XP / count | Warmind XP / count |
| --- | --- | --- |
|2547|20 /5|20 /36|
|2633|35 /12|35 /9|
|658|20 /4|20 /6|
|1411, accompanied by198 and2954|250 /1|absent|
|1899, accompanied by2226|absent|55 /6|
|3055|absent|35 /4|
|605|absent|30 /2|

The boss report5133 advances XP2495->2745 at5136. Its250 exceeds the previous
script command maximum200. Tag658 also differs from May28's introductory
mission policy10; Warmind1899+2226 gives55, versus introductory2226's50.
Do not reuse either the introductory or Dark Within table unchanged. These
are explicit captured mission policies, not a recovered universal difficulty
or enemy-class formula. Companion tags must not produce duplicate XP.

Warmind baseline XP10585 increases to12270 at60615. Restoration baseline2000
increases to2850 at5313. Neither total includes the later separate quest500
or mission awards1800/3700. Character selected-slot snapshots agree at their
available boundaries; the subclass updates supply the complete per-kill series.

Reproduce from repository root, with the local retail ELF available:

```sh
python3 progress_logs/mission-completion-20260917-evidence/extract-combat.py \
  --elf .d1/ps3-capture/EBOOT.1.24.elf \
  --output progress_logs/mission-completion-20260917-evidence/retail-combat.json
```

This script reads capture and schema metadata only. The JSON omits packet
bodies and identities. It asserts every mapped amount, all three counter
deltas, ordering, sub-second response timing and total reconciliation.
