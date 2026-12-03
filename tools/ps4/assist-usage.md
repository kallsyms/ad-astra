# Build 56578 owned-player assists

These Linux tools are for the owned solo shadPS4 trial. Run them on the emulator
host with its host PID. Coordinate one controller/memory owner per trial.
`assist_memory.py` reuses `player_position.py`'s instruction, solo-player and
body guards, checks the process start time, resolves native component handles,
and requires the component's owner to match the local body. No raw addresses or
arbitrary write offsets are accepted from the command line.

Inspect maximum vitality without opening memory for writing:

```sh
python3 tools/ps4/vitality_assist.py HOST_PID
```

Scale the qualified maximum stats for a bounded interval, with automatic
same-lifetime restoration and a new, durable JSONL write journal:

```sh
python3 tools/ps4/vitality_assist.py HOST_PID \
  --scale 100 --seconds 60 --output /private/trial/vitality.jsonl
```

The supported baseline is 65/65/85/85, observed on the original level-one Hunter
and the equipped level-40 Hunter fixture. Other stats fail closed. Scale is
greater than 1 and at most 100; duration is greater than zero and at most 600
seconds. The helper does not reset damage meters or
renew the scale when native stats change. Respawn, owner/handle replacement or
an unrelated stat change stops it. Restoration refuses a replacement lifetime.
An uncertain write is not retried. Read the journal after an abnormal exit;
forced termination can prevent restoration. Stop helpers before stopping their
owned emulator.

The native trial established 100x stat readback and restoration, followed by
ordinary movement. It did not establish damage resistance, HUD health or
invincibility. [Evidence and limitations](../../progress_logs/ps4-port/roi-assists.md).

```sh
python3 tools/ps4/super_assist.py HOST_PID
```

Build 56578 supports the owned Gunslinger Golden Gun and Sunbreaker Hammer of
Sol. The subclass must be equipped, its super node acquired, and its world
ability selectors published by the server. The default selects Golden Gun.
Pass `--super hammer-of-sol` to select the exact Sunbreaker component. Optional
`--start-ticks` and `--body` match a previously observed process and solo body.

Refill once with a new journal:

```sh
python3 tools/ps4/super_assist.py HOST_PID \
  --fill --output /private/trial/super.jsonl

python3 tools/ps4/super_assist.py HOST_PID --super hammer-of-sol \
  --start-ticks START_TICKS --body BODY_HEX \
  --fill --output /private/trial/hammer.jsonl
```

The helper checks the same process, local body, owned component, three native
instruction fingerprints, charge counters and finite energy values. Three
increasing native charge samples are required before writing. An active cast
or a stalled simulation fails closed. The helper writes only the energy float to
0.9999 once, allowing a native charging tick to publish
readiness. It observes that transition for at most five seconds, then exits.
There is no ongoing refill loop, automatic cast, ammunition edit or timer edit.
An uncertain write is never repeated. A new body requires fresh discovery.
Read the receipt before another invocation after a failure. The consumed energy
is not restored, since doing so would overwrite subsequent native charge/spend.

Owned trials established ordinary activation and natural recharge for both
supers and one guarded refill followed by native readiness and an ordinary
second cast. See the [native trial evidence](../../progress_logs/ps4-port/roi-assists.md).

Run the safety regression checks with:

```sh
python3 -B -m unittest discover -s tools/ps4 -p test_assists.py -v
```

To regenerate the six qualified base subclass mappings, extract the installed
`80a5e227` grid registry, `80a5ffc4` progression registry and referenced `80801963`
grid entries, then run:

```sh
python3 tools/ps4/talent_index.py GRID_REGISTRY XP_REGISTRY EXTRACTED_GRIDS \
  v2/internal/investment/talent_grids.json.gz \
  v2/internal/investment/testdata/talent_activation_sources.json \
  /private/trial/talent-mapping.json
```

The exporter requires every independent source grid to match and rejects changed
node identities, bindings, activation prerequisites or XP thresholds. Its numeric
output qualifies selector publication; it does not purchase talents or grant XP.
