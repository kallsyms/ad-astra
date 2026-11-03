#!/usr/bin/env python3
"""Reuse the proven post-Ghost qualification without invoking any publication."""
import argparse
import json
from pathlib import Path
import moon_capture_public_batch as common
from run_moon_capture_filter_batch005 import FilterBatch


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("qualification", "binding", "held-baseline", "recording", "filter-context", "output"):
        parser.add_argument("--" + name, type=Path, required=True)
    for name in ("session", "binary-sha"):
        parser.add_argument("--" + name, required=True)
    parser.add_argument("--character", type=lambda value: int(value, 0), required=True)
    args = parser.parse_args()
    root = Path("/run/evidence")
    if root not in args.output.resolve().parents:
        raise RuntimeError("output outside owned evidence mount")
    qualification, binding, held, recording, context = [json.loads(path.read_text()) for path in
        (args.qualification, args.binding, args.held_baseline, args.recording, args.filter_context)]
    common.check_recording(recording)
    batch = FilterBatch(root, args.output, qualification, binding, held, args.session, args.binary_sha,
                        recording, filter_context=context, character=args.character)
    batch.qualify_post_ghost()
    result = dict(batch.last_native, character_key=args.character,
                  scope="Ordinary defense baseline only; no private request or Filter treatment.")
    (args.output / "ordinary-binding.json").write_text(json.dumps(result, indent=2) + "\n")


if __name__ == "__main__":
    main()
