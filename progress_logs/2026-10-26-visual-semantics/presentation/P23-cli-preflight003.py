#!/usr/bin/env python3
"""Exercise the private Timer CLI in fresh mocked processes, without PINE."""
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys


def main():
    root = Path(__file__).resolve().parent
    output = Path(sys.argv[1]).resolve()
    output.mkdir(exist_ok=False)
    common = ["--base", str(root / "P23-timer-reader-base001.py"),
              "--binding", str(output / "binding.json"),
              "--plan", str(output / "plan.json")]
    cases = [("A", "prepare", True), ("A", "sample", True),
             ("B", "sample", True), ("wrong-owner", "sample", False),
             ("retired", "sample", False), ("new-pointer", "sample", False),
             ("A", "watch", True), ("B", "watch", True),
             ("retired", "watch", False)]
    results = []
    for model, mode, expected_success in cases:
        result_path = output / (model + "-" + mode + ".json")
        command = [sys.executable, str(root / "P23-coalesced-cli-model003.py"),
                   model, mode, *common, "--output", str(result_path)]
        command += (["--generation", "8", "--sample-tick", "42"]
                    if mode == "prepare" else ["--seconds", "0.03"])
        result = subprocess.run(command, capture_output=True, text=True,
                                env={**os.environ, "P23_OFFLINE_CLI_MOCK": "1"})
        row = dict(model=model, mode=mode, returncode=result.returncode,
                   expected_success=expected_success, stdout=result.stdout.strip(),
                   error_tail=result.stderr[-1200:])
        if result_path.exists():
            rows = ([json.loads(line) for line in result_path.read_text().splitlines()]
                    if mode == "watch" else [json.loads(result_path.read_text())])
            row["output_sha256"] = hashlib.sha256(result_path.read_bytes()).hexdigest()
            row["records"] = len(rows)
            if mode == "watch":
                assert rows and all(value["qualified"] == expected_success for value in rows)
                if expected_success:
                    expected_label = "A-unexpired" if model == "A" else "B-completed"
                    assert all(value["label"] == expected_label for value in rows)
        results.append(row)
        assert (result.returncode == 0) == expected_success, row
        if not expected_success and mode == "sample":
            assert not result_path.exists(), "Refused single sample must not publish a qualified file"
    files = ["P23-timer-reader-base001.py", "P23-coalesced-timer003.py",
             "P23-fake-memory001.py", "P23-coalesced-cli-model003.py",
             "P23-cli-preflight003.py"]
    receipt = dict(status="pass", scope="CPU-only fresh-process mocked CLI; no live timing or field proof",
                   python=sys.version, source_sha256={name: hashlib.sha256((root / name).read_bytes()).hexdigest()
                                                     for name in files},
                   runs=results, live_memory_writes=0, live_controller_inputs=0)
    (output / "receipt.json").write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps(dict(status="pass", cases=len(results), output=str(output))))


if __name__ == "__main__":
    main()
