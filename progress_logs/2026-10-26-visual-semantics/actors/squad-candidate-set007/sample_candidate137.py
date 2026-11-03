"""Bounded read-only placement sampler; every accepted row has full guards."""

import argparse
import json
import os
from pathlib import Path
import time

import read_candidate137 as reader


def sample_loop(client, binding, output, seconds, deps):
    end = time.monotonic() + seconds
    misses = 0
    with output.open("x") as stream:
        while time.monotonic() < end and not output.with_suffix(".stop").exists():
            started = time.monotonic()
            try:
                value = reader.sample(client, binding, **deps)
            except reader.CoherenceRace as error:
                misses += 1
                stream.write(json.dumps(dict(status="discarded_coherence_bracket", error=str(error), diagnostic=getattr(error, "diagnostic", None),
                                             unix=time.time())) + "\n")
                stream.flush()
                if misses > 8:
                    raise RuntimeError("placement coherence miss bound exceeded") from error
            except Exception as error:
                stream.write(json.dumps(dict(status="refused", error=str(error),
                                             diagnostic=getattr(error, "diagnostic", None), unix=time.time())) + "\n")
                stream.flush()
                raise
            else:
                misses = 0
                stream.write(json.dumps(dict(status="sample", **value)) + "\n")
                stream.flush()
            time.sleep(max(0.01, 0.1 - (time.monotonic() - started)))


def main():
    from rpcs3ctl import PineClient
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binding", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--seconds", type=float, default=145)
    args = parser.parse_args()
    if not 0 < args.seconds <= 150:
        raise RuntimeError("bounded placement sampler duration required")
    binding = json.loads(args.binding.read_text())
    if set(binding["entries"]) != {"31"} or not binding.get("player_identity"):
        raise RuntimeError("complete prepared owned placement binding required")
    fields = Path("/proc/self/stat").read_text().rsplit(")", 1)[1].split()
    metadata = dict(pid=os.getpid(), start_ticks=int(fields[19]), output=str(args.output),
                    script=Path(__file__).name, started_unix=time.time())
    with args.output.with_name(args.output.stem + "-process.json").open("x") as stream:
        json.dump(metadata, stream)
    sample_loop(PineClient(28012), binding, args.output, args.seconds,
                reader.dependencies(binding["character"]))


if __name__ == "__main__":
    main()
