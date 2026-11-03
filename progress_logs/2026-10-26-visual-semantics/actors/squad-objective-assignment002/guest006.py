"""Run one recorded command only in this trial's owned client container."""
import json
from pathlib import Path
import subprocess
import sys
import time

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/actors/squad-objective-assignment002")
CLIENT = "d1-actor-squad-assignment006-client"


def main():
    label, *arguments = sys.argv[1:]
    if not label.replace("-", "").isalnum() or not arguments:
        raise RuntimeError("unique simple label and explicit argv required")
    output = ROOT / "evidence/client" / (label + ".command.json")
    if output.exists():
        raise RuntimeError("refuse an existing recorded command")
    environment = json.loads((ROOT / "runtime-environment006.json").read_text())
    command = ["docker", "exec"]
    for key, value in sorted(environment.items()):
        command += ["-e", key + "=" + value]
    command += [CLIENT, *arguments]
    started = time.time()
    result = subprocess.run(command, capture_output=True, text=True, timeout=120)
    record = dict(argv=command, started_unix=started, finished_unix=time.time(),
                  returncode=result.returncode, stdout=result.stdout, stderr=result.stderr)
    with output.open("x") as stream:
        json.dump(record, stream, indent=2)
        stream.write("\n")
    print(json.dumps(dict(label=label, returncode=result.returncode, output=str(output))))
    if result.stdout:
        print(result.stdout)
    if result.stderr:
        print(result.stderr, file=sys.stderr)
    return result.returncode


if __name__ == "__main__":
    raise SystemExit(main())
