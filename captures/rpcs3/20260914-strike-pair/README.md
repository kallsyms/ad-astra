# Two-player strike admission

September 14 run 16: both headless custom RPCS3 clients on A7950X entered native
2/3 Devils' Lair matchmaking, then the same private strike/public Rocketyard
worlds. The paired screenshots show the actual named avatars in both directions.
Controller rotation, backward movement, jumping and firing were exercised.
`verification.json` contains timing, stream counts, emulator/patch provenance
and the limits of the result. `controller-inputs.jsonl` records in-world inputs;
later entries include commands attempted after the guest stalled and are not
all evidence of applied movement.

The guest later stopped rendering/sending BAP traffic near 20:33:04 UTC, after
over three minutes in-world. RPCS3 logged a burst of illegal fragment opcodes.
The host continued. This later stall is unresolved; do not infer indefinite
stability from the initial admission result. Native 2/3 and mutual visibility
were established before it. The world screenshots here are extracted from the
earlier recording at 165 seconds, before the stall.

Bulk recordings and full traces remain ignored. The local side-by-side demo is
`.d1/runlogs/strike-pair-live-20260914/strike-2-of-3-demo.mp4`: a three-second
paired matchmaking still followed by the 180-second simultaneous fly-in/world
recording. This edited demo stops before the later stall. Local setup/run details
are in `progress_logs/2026-09-14-strike-pair-live.md`; the reusable menu driver is
`tools/rpcs3_strike_pair.py`.
