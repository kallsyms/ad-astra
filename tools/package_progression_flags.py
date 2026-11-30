#!/usr/bin/env python3
"""Export native rank-derived unlock flags from the active PS3 progression table.

Native ApplyUnlockSourceToMergedState source8 enables every non-sentinel flag
in the first floor(rank) progression steps. Multiple producers for one flag
therefore combine with OR. This exporter does not infer owned progression,
grant XP, or turn a runtime flag into persisted character history.
"""

import argparse
import hashlib
import json
from pathlib import Path
import struct

from json_artifact import write_json
from package_sensor_catalog import array, word


def progression_flags(blob):
    if word(blob, 0) != len(blob):
        raise ValueError("progression table size mismatch")
    result = []
    seen_hashes = set()
    for index, offset in enumerate(array(blob, 4, 0x808016e3, 32)):
        public_hash = word(blob, offset)
        if public_hash in seen_hashes:
            raise ValueError("duplicate progression public hash")
        seen_hashes.add(public_hash)
        rules = []
        for step_index, step in enumerate(array(blob, offset + 8, 0x808017fa, 8)):
            progress, runtime_flag, reserved = struct.unpack_from(">Ihh", blob, step)
            if reserved:
                raise ValueError("nonzero progression step reserved halfword")
            if runtime_flag == -1:
                continue
            if not 0 <= runtime_flag < 8192:
                raise ValueError("invalid progression runtime flag")
            rules.append(dict(runtimeFlag=runtime_flag, minRank=step_index + 1,
                              stepOffset=step, stepProgress=progress))
        if rules:
            result.append(dict(progressionHash=public_hash, definitionIndex=index,
                               definitionOffset=offset, rules=rules))
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--table", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    blob = args.table.read_bytes()
    progressions = progression_flags(blob)
    result = dict(formatVersion=1, sourceTag="80a60da5", sourceSchema="80801779",
                  sourcePackage="ps3_investment_globals_0130_4",
                  sourceSHA256=hashlib.sha256(blob).hexdigest(),
                  nativeSource="ApplyUnlockSourceToMergedState00c5b068 source8",
                  rule="Runtime flag is enabled when any owned progression producer has floor(rank) >= minRank.",
                  limits="Definition indices are distinct from persistent source slots. "
                         "No ownership, progression values, history writes or grant policy inferred.",
                  progressions=progressions)
    args.output.parent.mkdir(parents=True, exist_ok=True)
    write_json(args.output, result, indent=2)
    print(json.dumps(dict(progressions=len(progressions),
                         rules=sum(len(row["rules"]) for row in progressions))))


if __name__ == "__main__":
    main()
