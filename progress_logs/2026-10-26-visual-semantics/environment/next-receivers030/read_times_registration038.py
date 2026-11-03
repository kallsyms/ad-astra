"""Optional bounded metadata observation on an already qualified owned client.

This preserves tiny030's read set. It does not select a character/pool row,
write memory, pause, control, or stop RPCS3.
"""

import argparse
import hashlib
import json
from pathlib import Path
import sys
import time

sys.path.insert(0, "/run/tools")
from rpcs3ctl import PineClient
from rpcs3_memory import relocation_lifetime
from rpcs3_transition_state import verify_peer


UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"
PINE_PORT = 28012


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--plan", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args(argv)
    if args.output.exists():
        raise FileExistsError(f"Preserve existing observation: {args.output}")
    plan_bytes = args.plan.read_bytes()
    proof = {
        "plan_sha256": hashlib.sha256(plan_bytes).hexdigest(),
        "started_unix": time.time(),
        "status": "partial",
    }
    stage = "process"
    try:
        plan = json.loads(plan_bytes)
        client = PineClient(PINE_PORT)
        lifetime, _ = relocation_lifetime(client)
        proof["lifetime"] = lifetime
        # relocation_lifetime returns a native tuple, not a JSON-encoded list.
        assert lifetime["process"] == (args.pid, args.start_ticks), "process changed"
        assert lifetime["uuid"] == UUID, "PPU UUID changed"
        stage = "peer-before"
        verify_peer(PINE_PORT, lifetime["process"][0])
        stage = "game"
        metadata = client.snapshot()
        proof["metadata"] = metadata
        assert metadata["id"] == "NPUB31202", "title changed"
        assert metadata["game-version"] == "01.24", "game version changed"

        stage = "source-before"
        addresses = [int(row["address"], 16) for row in plan["source_guard_words"]]
        expected = [int(row["expected"], 16) for row in plan["source_guard_words"]]
        before = client.read_many([("read32", address) for address in addresses])
        proof["source_words_before"] = [f"{word:08x}" for word in before]
        assert before == expected, "source words differ"

        stage = "pointer1"
        first = client.read("read32", 0x018EB698)
        proof["pointer1"] = f"{first:08x}"
        assert first == 0x01BC1850, "metadata pointer differs"
        stage = "schema1"
        one = client.read("read32", first)
        proof["schema_word1"] = f"{one:08x}"
        stage = "pointer2"
        second = client.read("read32", 0x018EB698)
        proof["pointer2"] = f"{second:08x}"
        assert second == first, "metadata pointer changed"
        stage = "schema2"
        two = client.read("read32", second)
        proof["schema_words"] = [f"{one:08x}", f"{two:08x}"]
        assert one == two, "schema word changed"

        stage = "source-after"
        after = client.read_many([("read32", address) for address in addresses])
        proof["source_words_after"] = [f"{word:08x}" for word in after]
        assert after == before, "source words changed"
        stage = "process-after"
        relocation_lifetime(client, expected=lifetime)
        stage = "peer-after"
        verify_peer(PINE_PORT, lifetime["process"][0])
        proof["status"] = "sampled"
        proof["interpretation"] = (
            "Stable bounded type-path metadata only, including zero/other words; "
            "no clock/UI meaning, pool/model row or field-effect qualification."
        )
    except Exception as error:
        proof["refusal_stage"] = stage
        proof["refusal"] = f"{type(error).__name__}: {error}"
    proof["finished_unix"] = time.time()
    with args.output.open("x") as stream:
        stream.write(json.dumps(proof, indent=2) + "\n")
    print(json.dumps({key: value for key, value in proof.items()
                      if key not in ("source_words_before", "source_words_after", "metadata")}))
    return 0 if proof["status"] == "sampled" else 2


if __name__ == "__main__":
    raise SystemExit(main())
