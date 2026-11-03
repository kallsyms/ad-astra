#!/usr/bin/env python3
"""One bounded persistent read-only assignment sampler, with no field request."""
import argparse
import importlib.util
import json
import os
from pathlib import Path
import sys
import time

sys.path.insert(0, "/run/tools")
import read_assignment003 as reader


def sample_loop(client, binding, output, seconds, dependencies):
    end = time.monotonic() + seconds
    misses = 0
    with output.open("x") as stream:
        while time.monotonic() < end and not output.with_suffix(".stop").exists():
            started = time.monotonic()
            try:
                value = reader.sample(client, binding, **dependencies)
            except reader.ObservationRefused as error:
                # This exact bracket can change during ordinary goal updates.
                # Every next attempt repeats all owner/generation/source guards.
                # Other failures stop immediately and can never authorize a write.
                if str(error) not in ("member goal changed during observation",
                                      "assignment changed during observation"):
                    stream.write(json.dumps(dict(status="refused", error=str(error),
                                                 unix=time.time(), partial=error.partial)) + "\n")
                    stream.flush()
                    raise
                misses += 1
                stream.write(json.dumps(dict(status="discarded_goal_bracket", error=str(error),
                                             unix=time.time(), partial=error.partial)) + "\n")
                stream.flush()
                if misses > 8:
                    raise RuntimeError("consecutive goal-coherence miss bound exceeded") from error
            else:
                misses = 0
                stream.write(json.dumps(dict(status="sample", **value)) + "\n")
                stream.flush()
            time.sleep(max(0.01, 0.1 - (time.monotonic() - started)))


def main():
    from rpcs3ctl import PineClient
    from rpcs3_assist_probe import player_snapshot, process_identity
    from rpcs3_sensor_catalog import catalog
    from rpcs3_squad_targets import read_squad
    from rpcs3_transition_state import verify_peer
    from rpcs3_vitals import snapshot as cache_snapshot
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binding", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--seconds", type=float, default=75)
    args = parser.parse_args()
    if not 0 < args.seconds <= 90:
        raise RuntimeError("bounded sampler duration required")
    binding = json.loads(args.binding.read_text())
    if (not binding.get("members") or len(binding["members"]) != 5 or
            not binding.get("player_identity") or len(binding.get("process", [])) != 2):
        raise RuntimeError("complete prepared native/player/cohort binding required")
    source = Path(__file__).with_name("object-timer-reader010.py")
    spec = importlib.util.spec_from_file_location("retained_living_reader", source)
    living = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(living)
    living.CHARACTER = int(binding["character"], 16)
    fields = Path("/proc/self/stat").read_text().rsplit(")", 1)[1].split()
    metadata = dict(pid=os.getpid(), start_ticks=int(fields[19]), output=str(args.output),
                    script=Path(__file__).name, started_unix=time.time())
    with args.output.with_name("sampler-process.json").open("x") as stream:
        json.dump(metadata, stream)
    dependencies = dict(catalog=catalog, resolve=reader.resolve_handle, read_squad=read_squad,
                        process_identity=process_identity, verify_peer=verify_peer,
                        player_snapshot=player_snapshot, cache_snapshot=cache_snapshot,
                        living_reader=living)
    sample_loop(PineClient(28012), binding, args.output, args.seconds, dependencies)


if __name__ == "__main__":
    main()
