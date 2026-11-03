"""One bounded read-only sampler; all reads, including refusals, stay ordered."""
import argparse
import json
import os
from pathlib import Path
import time

import read_source284 as reader


def sample_loop(native, binding, output, seconds, deps):
    end = time.monotonic() + seconds
    discarded = 0
    with output.open("x") as stream:
        while time.monotonic() < end and not output.with_suffix(".stop").exists():
            start = time.monotonic()
            try:
                row = reader.sample(native, binding, deps)
            except BaseException as error:
                row = getattr(error, "observation", dict(status="refused", error=str(error), end_unix=time.time()))
                stream.write(json.dumps(row) + "\n")
                stream.flush()
                if not isinstance(error, reader.CoherenceRead):
                    raise
                discarded += 1
                if discarded > 8:
                    raise RuntimeError("bounded whole-read coherence discard limit reached") from error
            else:
                discarded = 0
                stream.write(json.dumps(row) + "\n")
                stream.flush()
            time.sleep(max(.01, .4 - (time.monotonic() - start)))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binding", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--seconds", type=float, default=88)
    args = parser.parse_args()
    if not 0 < args.seconds <= 90:
        raise RuntimeError("at most90 seconds of read-only sampling permitted")
    binding = json.loads(args.binding.read_text())
    if not binding.get("player_identity") or not binding.get("glyph_owner"):
        raise RuntimeError("full prepared player and held glyph binding required")
    deps = reader.dependencies(binding)
    fields = Path("/proc/self/stat").read_text().rsplit(")", 1)[1].split()
    metadata = dict(pid=os.getpid(), start_ticks=int(fields[19]), output=str(args.output),
                    script=Path(__file__).name, started_unix=time.time())
    with args.output.with_name(args.output.stem + "-process.json").open("x") as stream:
        json.dump(metadata, stream)
    sample_loop(deps["rpcs3ctl"].PineClient(28012), binding, args.output, args.seconds, deps)


if __name__ == "__main__":
    main()
