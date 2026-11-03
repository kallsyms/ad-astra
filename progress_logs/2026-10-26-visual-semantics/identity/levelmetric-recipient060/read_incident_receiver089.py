"""Read one source-qualified incident receiver; no calls, writes, or tracing."""

import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import time

from rpcs3ctl import PineClient


BASE_SHA = "cb4d5c38103c4608cef87a2ed0ac5f9f9b85f93a1958dd3871e36f31a30b73f4"
BINDING_SHA = "5ddbee24d3b6c07bb3497e8b18edf37cdbe28984d83c090d6f2e1130fb72d2cc"
WRAPPER = 0x01AD5C90
WRAPPER_VTABLE = 0x013E99C8
LISTENER_VTABLE = 0x013ECF68
RECEIVER_VTABLE = 0x013ECEE8
CODE = {
    0x00469B7C: 0x3C6001AD,
    0x00469B80: 0x30635C90,
    0x00469928: 0x907F0004,
    0x0046992C: 0x4BFFFDF9,
    0x00469750: 0x907E0004,
    0x00469810: 0x807E000C,
    0x00469874: 0x90A30000,
    0x005AF09C: 0x90BF44E8,
    0x005AF0A0: 0x987F44E4,
    0x013E99C8: 0x01858978,
    0x01858978: 0x004698F0,
    0x013ECF18: 0x0185DF78,
    0x0185DF78: 0x005AE46C,
}
OWNER_FIELDS = (
    "character", "guardian", "metadata_row", "full_player_handle",
    "F12_handle", "F12_resource", "selected_handle", "selected_offset",
    "selected_state", "selected_mode", "pool_words",
)


def load_module(path, expected, name):
    if hashlib.sha256(path.read_bytes()).hexdigest() != expected:
        raise ValueError("frozen reader dependency differs")
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def snapshot(client, args, base, binding, result):
    started = time.monotonic()
    base.process_guard(args.pid, args.start_ticks)
    if (client.query_string("id") != "NPUB31202"
            or client.query_string("game-version") != "01.24"
            or client.query_string("uuid") != base.UUID
            or client.status()["status"] != "running"):
        raise ValueError("game build or lifecycle differs")
    before = binding.snapshot(client, args.character, args.guardian)
    result["owner_before"] = before
    read = binding.Reader(client)
    if read.words(CODE) != list(CODE.values()):
        raise ValueError("incident source or export entries differ")
    wrapper_vtable, container = read.words([WRAPPER, WRAPPER + 4])
    if wrapper_vtable != WRAPPER_VTABLE:
        raise ValueError("incident wrapper type differs")
    binding.pointer(container, 0x18)
    listener, receiver = read.words([container + 4, container + 0xC])
    if listener != LISTENER_VTABLE:
        raise ValueError("incident container listener type differs")
    binding.pointer(receiver, 0x4830)
    if read.word(receiver) != RECEIVER_VTABLE:
        raise ValueError("incident receiver type differs")
    initialized = client.read_many([("read8", receiver + 0x44E4)])
    if initialized != [1]:
        raise ValueError("incident receiver is not initialized")
    read.words(list(read.saved))
    after = binding.snapshot(client, args.character, args.guardian)
    result["owner_after"] = after
    if any(before[key] != after[key] for key in OWNER_FIELDS):
        raise ValueError("selected F12 owner or buffer changed")
    read.words(list(read.saved))
    if client.read_many([("read8", receiver + 0x44E4)]) != initialized:
        raise ValueError("incident initialization changed during read")
    base.process_guard(args.pid, args.start_ticks)
    if client.query_string("uuid") != base.UUID or client.status()["status"] != "running":
        raise ValueError("game lifecycle changed after read")
    elapsed = time.monotonic() - started
    if elapsed > 3:
        raise ValueError("incident observation exceeded its three-second bound")
    result.update(
        qualified=True, wrapper=WRAPPER, wrapper_vtable=wrapper_vtable,
        container=container, listener_vtable=listener, receiver=receiver,
        receiver_vtable=RECEIVER_VTABLE, initialized_byte=initialized[0],
        receiver_bytes_read=read.bytes + 2,
        selected_binding_bytes_read=before["guest_bytes_read"] + after["guest_bytes_read"],
        retained_words={f"{address:08x}": f"{word:08x}" for address, word in read.saved.items()},
        elapsed_seconds=elapsed,
    )


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--character", type=lambda word: int(word, 0), required=True)
    parser.add_argument("--guardian", type=lambda word: int(word, 0), required=True)
    parser.add_argument("--base-reader", type=Path, required=True)
    parser.add_argument("--binding-reader", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    result = dict(id="incident-receiver089", pid=args.pid, start_ticks=args.start_ticks,
                  observed_unix=time.time(), qualified=False, read_only=True,
                  guest_calls=0, data_writes=0,
                  limit="Receiver binding only; no getter invocation, LevelMetric read/use, or effect claim.")
    code = 2
    with args.output.open("x") as output:
        try:
            if (args.pid <= 0 or args.start_ticks <= 0 or args.guardian in (0, 0xFFFFFFFF)
                    or args.character in (0, 0xFFFFFFFFFFFFFFFF)):
                raise ValueError("explicit process and player lifetime required")
            base = load_module(args.base_reader, BASE_SHA, "incident_base192")
            binding = load_module(args.binding_reader, BINDING_SHA, "incident_binding060")
            snapshot(PineClient(28012, timeout=1), args, base, binding, result)
            code = 0
        except Exception as error:
            result.update(error_type=type(error).__name__, error=str(error))
        json.dump(result, output, indent=2)
        output.write("\n")
    print(json.dumps(dict(status="qualified" if code == 0 else "refused", output=str(args.output))))
    return code


if __name__ == "__main__":
    raise SystemExit(main())
