"""Read-only frame bracket with current variation measured alongside fixed maxima."""

import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import time
from types import SimpleNamespace

from rpcs3ctl import PineClient


WRITER_SHA256 = "304780e76b8756e21af34c5fc857e67ca4df707446e8f9b3b94594eb0b8f07b1"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--writer", type=Path, required=True)
    parser.add_argument("--reader", type=Path, required=True)
    parser.add_argument("--receipt", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if args.output.exists():
        parser.error("new exclusive output required")
    if hashlib.sha256(args.writer.read_bytes()).hexdigest() != WRITER_SHA256:
        raise ValueError("unqualified observational helper")
    spec = importlib.util.spec_from_file_location("p12_observed324", args.writer)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    previous = json.loads(args.receipt.read_text())
    if previous["status"] not in (
            "qualified_original", "applied_coherent_endpoint", "observed_coherent_endpoint"):
        raise ValueError("successful same-lifetime phase receipt required")
    result = {
        "id": "P12-observed-frame326", "started_unix": time.time(),
        "read_only": True, "receipt": str(args.receipt),
        "lifetime": previous["lifetime"], "original": previous["original"],
        "expected": previous["expected"],
        "scope": "fixed maximum/source ownership with separately measured current; no held-current causality",
    }
    try:
        reader = module.load_reader(args.reader)
        module.observed_endpoint(PineClient(28012, timeout=3),
                                 SimpleNamespace(**previous["lifetime"]), reader,
                                 result, previous["expected"])
        result["status"] = "observed_same_maximum"
    except Exception as error:
        result.update(status="refused", error=f"{type(error).__name__}: {error}")
    result["finished_unix"] = time.time()
    with args.output.open("x") as output:
        json.dump(result, output, indent=2)
        output.write("\n")
    print(json.dumps({"status": result["status"], "error": result.get("error")}))
    return 0 if result["status"] == "observed_same_maximum" else 2


if __name__ == "__main__":
    raise SystemExit(main())
