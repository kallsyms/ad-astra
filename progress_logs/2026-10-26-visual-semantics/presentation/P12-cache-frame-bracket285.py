"""Read-only reuse of the frozen P12 source/cache/full endpoint guards."""

import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import time
from types import SimpleNamespace

from rpcs3ctl import PineClient


WRITER_SHA256 = "94046d1a01fd4d6d7ed0ec2d009bd76559beb07ae8f5c50e4bfec35a5677cb66"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--receipt", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if args.output.exists():
        parser.error("new exclusive output required")
    writer = Path("/run/local-tools/P12-maxima-contrast249.py")
    if hashlib.sha256(writer.read_bytes()).hexdigest() != WRITER_SHA256:
        raise ValueError("unqualified source")
    spec = importlib.util.spec_from_file_location("p12_maxima249", writer)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    receipt = json.loads(args.receipt.read_text())
    lifetime = SimpleNamespace(**receipt["lifetime"])
    result = {
        "id": "P12-source-cache-bracket285", "receipt": str(args.receipt),
        "started_unix": time.time(), "original": receipt["original"],
        "expected": receipt["expected"], "lifetime": receipt["lifetime"], "read_only": True,
    }
    try:
        client = PineClient(28012, timeout=3)
        reader = module.load_reader(Path("/run/local-tools/P12-direct-wrapper-read192.py"))
        state = module.observe(client, lifetime, reader)
        result["before"] = state
        result["cache_sample"] = module.cache_sample(client)
        expected = receipt["expected"]
        if (state["resource_handle"] != receipt["original"]["resource_handle"]
                or state["limits"] != expected["limits"]
                or state["scalars"] != expected["scalars"]
                or not module.coherent_cache(result["cache_sample"], expected)):
            raise ValueError("frame source/cache drifted")
        module.bracket_endpoint(client, lifetime, reader, result, expected)
        result["status"] = "qualified_same_state"
    except Exception as error:
        result.update(status="refused", error=f"{type(error).__name__}: {error}")
    result["finished_unix"] = time.time()
    with args.output.open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps({"status": result["status"], "error": result.get("error")}))
    return 0 if result["status"] == "qualified_same_state" else 2


if __name__ == "__main__":
    raise SystemExit(main())
