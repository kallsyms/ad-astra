#!/usr/bin/env python3
"""Check only the frozen ELF file; no PINE, profile, GPU or controller access."""

import argparse
import hashlib
import inspect
import json
from pathlib import Path
import struct
import sys


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--tools", type=Path, required=True)
    parser.add_argument("--elf", type=Path, required=True)
    parser.add_argument("--sha256", required=True)
    parser.add_argument("--output", type=Path)
    args = parser.parse_args(argv)
    sys.path.insert(0, str(args.tools))
    folder = Path(__file__).resolve().parent
    sys.path.insert(0, str(folder))
    try:
        from read_monitor046 import Image
        from analyze_selected_account_state_rows import load_elf_lookup
        from ps3_self_patch_in_place import elf64_program_headers
        proof_bytes = (folder / "native-source046.json").read_bytes()
        proof = json.loads(proof_bytes)
        image = Image(args.elf, args.sha256)
        rows = []
        for span in proof["critical_windows"]:
            words = image.words(int(span["start"], 16), span["bytes"] // 4)
            actual = struct.pack(">" + "I" * len(words), *words)
            if actual.hex() != span["raw_hex"] or hashlib.sha256(actual).hexdigest() != span["sha256"]:
                raise RuntimeError("frozen image differs at " + span["label"])
            rows.append({key: span[key] for key in ("label", "start", "bytes", "sha256")})
        functions = {function.__name__: hashlib.sha256(
            inspect.getsource(function).encode()).hexdigest()
            for function in (load_elf_lookup, elf64_program_headers)}
        result = dict(status="PASS", kind="immutable_ELF_file_only",
            image_path=str(args.elf), image_sha256=hashlib.sha256(image.raw).hexdigest(),
            windows=rows, shared_mapper_functions=functions,
            helper_sha256=hashlib.sha256((folder / "read_monitor046.py").read_bytes()).hexdigest(),
            checker_sha256=hashlib.sha256(Path(__file__).read_bytes()).hexdigest(),
            native_source_proof_sha256=hashlib.sha256(proof_bytes).hexdigest(),
            guest_reads=0, profile_reads=0, controls=0, guest_writes=0)
    except Exception as error:
        result = dict(status="REFUSED", kind="immutable_ELF_file_only",
            refusal=dict(type=type(error).__name__, reason=str(error)),
            guest_reads=0, profile_reads=0, controls=0, guest_writes=0)
    text = json.dumps(result, indent=2) + "\n"
    if args.output is not None:
        with args.output.open("x") as stream:
            stream.write(text)
    else:
        print(text, end="")
    return 0 if result["status"] == "PASS" else 2


if __name__ == "__main__":
    raise SystemExit(main())
