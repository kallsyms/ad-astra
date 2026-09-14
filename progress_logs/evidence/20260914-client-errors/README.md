# Reduced native error evidence

`native-error-hits.txt` contains two reduced records from the September 14
shared-strike investigation: run 10 Cockatoo and run 13 Olive. Both request
world-controller stage 25 through LR `0x0035fa80`. Only the hook header and
arguments r3/r4 remain; all other registers, memory and peer material were
removed. These are saved prior trials, not new live reproductions.

`decoded-errors.jsonl` is reproducible with:

```sh
python3 tools/client_error_catalog.py trace \
  progress_logs/evidence/20260914-client-errors/native-error-hits.txt
```

The corresponding peer-identity and resource-lookup observations remain in
`progress_logs/evidence/20260914-strike-pair-live/` and
`progress_logs/2026-09-14-strike-pair-live.md`.
