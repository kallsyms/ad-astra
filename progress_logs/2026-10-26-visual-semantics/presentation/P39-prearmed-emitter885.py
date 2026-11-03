"""One unchanged-Source104 ordinary restart with a prearmed bounded emitter reader."""
import argparse
import copy
import json
from pathlib import Path
import threading
import time

from importlib.util import module_from_spec, spec_from_file_location

spec = spec_from_file_location("block800", "/run/private/P39-source-block800.py")
block800 = module_from_spec(spec)
spec.loader.exec_module(block800)


def fast_sample(block, component, code_read, expected_owner, expected_source=(0x41D61614, 0x2C000068)):
    read = block.base.Read(block.client)
    read.deadline = time.monotonic() + 1
    result = dict(qualified=False, observed_unix=time.time(), retained_words=read.retained)
    try:
        words = read.words(component + 0x108, 11)
        if words[2] != 0 or words[6:8] != list(expected_source) or words[10] >> 24 != 2:
            raise ValueError("unchanged Source104 child is not active")
        pair = words[8:10]
        child = block.utility.pool_object(read, block.base, pair[1])
        prefix = read.words(child["address"], 8)
        if pair[0] == 0xFFFFFFFF or prefix[:3] != [0x80CC07B0, 832, 0x80800610]:
            raise ValueError("exact authored child is not retained")
        # Code and selected asset bytes are independently checked before arming
        # and after this bounded sample. Only dynamic pointer traversal is timed.
        dynamic_source = copy.copy(block.source)
        dynamic_source["native_spans"] = []
        dynamic_source["selected_child_asset_spans"] = []
        block.reader.emitter(read, block.base, block.utility, dynamic_source, child, result)
        read.recheck()
        result.update(qualified=True, authority_words=words[:8], child_pair=pair,
                      child=child, child_prefix=prefix, finished_unix=time.time())
    except Exception as error:
        result.update(error=str(error), finished_unix=time.time())
    return result


def execute(args):
    block = block800.Block(args)
    outcome = dict(id="P39-prearmed-emitter862", started_unix=time.time(),
                   status="started", Source_writes=0, attempts=[])
    original = False
    watcher = None
    try:
        block.base.process_guard(args.pid, args.start_ticks)
        owner_before = block.binding.snapshot(block.client, block800.CHARACTER, args.guardian)
        receipt = block.request("inspect", "inspect")
        block.session = receipt["result"]["session_id"]
        block.request("capture", "capture-original", "original")
        original = True
        block.request("publish", "stop-before-readiness", "original", "/Marker", 255)
        initial = block.observe("stopped-full-source")
        if initial["authority_words"][6:] != [block800.KEY, 0x2C000068]:
            raise ValueError("natural Source104 is not held")
        component = initial["controller"]["receiver"]
        code_read = block.base.Read(block.client)
        code_read.deadline = time.monotonic() + 3
        for span in block.source["native_spans"]:
            if block.utility.raw(code_read, int(span["start"], 16), span["bytes"]) != bytes.fromhex(span["raw_hex"]):
                raise ValueError("native emitter source differs")
        definition = block.base.resource(code_read, 0x80CC07B0)["resolved"]
        for span in block.source["selected_child_asset_spans"]:
            if block.utility.raw(code_read, definition + span["offset"], span["bytes"]) != bytes.fromhex(span["raw_hex"]):
                raise ValueError("selected emitter input differs")
        code_read.recheck()
        block.request("capture", "before-unchanged-start", "fresh")
        block.record("unchanged104-readiness")
        ready = threading.Event()
        finish = threading.Event()
        def watch():
            ready.set()
            deadline = time.monotonic() + 8
            while time.monotonic() < deadline and not finish.is_set():
                words = block.client.read_many([("read32", component + 0x130)])
                if words[0] >> 24 == 2:
                    sample = fast_sample(block, component, code_read, owner_before)
                    outcome["attempts"].append(sample)
                    if sample["qualified"]:
                        outcome["sample"] = sample
                        return
                    if len(outcome["attempts"]) >= 12:
                        return
                time.sleep(.002)
        watcher = threading.Thread(target=watch)
        watcher.start()
        if not ready.wait(timeout=1):
            raise ValueError("reader did not arm before ordinary start")
        outcome["start"] = block.request("publish", "unchanged104-start", "fresh", "/Marker", 0)
        watcher.join(timeout=10)
        finish.set()
        if watcher.is_alive():
            raise ValueError("bounded emitter reader did not terminate")
        code_read.deadline = time.monotonic() + 3
        code_read.recheck()
        after = block.binding.snapshot(block.client, block800.CHARACTER, args.guardian)
        if block.utility.identity(owner_before) != block.utility.identity(after):
            raise ValueError("selected owner lifetime changed")
        block.base.process_guard(args.pid, args.start_ticks)
        outcome["owner_before"] = owner_before
        outcome["owner_after"] = after
        if "sample" not in outcome:
            raise ValueError("no actual full-generation emitter captured in bounded activation")
        outcome["status"] = "actual_unchanged_Source104_emitter_captured_requires_review"
        time.sleep(3)
    except Exception as error:
        outcome.update(status="refused_or_incomplete", error=str(error))
    finally:
        if watcher is not None and watcher.is_alive():
            finish.set()
            watcher.join(timeout=2)
        block.stop_recording()
        if original:
            try:
                outcome["restore"] = block.request("restore", "restore-original", "original")
                outcome["native_after_restore"] = block.client.read_many([
                    ("read32", component + 0x108 + 4*i) for i in range(11)])
            except Exception as error:
                outcome["restore_error"] = str(error)
        outcome["steps"] = block.result["steps"]
        outcome["finished_unix"] = time.time()
        block800.save(block.out / "prearmed862.json", outcome)
    return 0 if outcome["status"].startswith("actual_") and "restore_error" not in outcome else 2


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--guardian", type=lambda value:int(value, 0), required=True)
    parser.add_argument("--label", required=True)
    args = parser.parse_args()
    args.mode = "readiness"
    return execute(args)


if __name__ == "__main__":
    raise SystemExit(main())
