#!/usr/bin/env python3
"""Read one bounded Winter presentation/FIFO snapshot from exact Linux be149.

No debugger, process pause, native calls, memory writes or controller input.
Run inside the owner's process namespace with explicit PID/start/guardian.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import struct
import sys
import time


BINARY_SHA256 = "be149eae651d4452aded249d8ae6616685a533536fd37be1ffb90e134b6e733a"
CODE_CONTRACT_SHA256 = "61dbd0294649b99f487d18fb9c3efd2c16340d608700660aaef9615e25315b91"
UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"
CURRENT = 176
OPCODES = {
    0x0060B088: 0x90610070,  # Producer's zero payload.
    0x0060B0B0: 0x90C50000,  # Producer's pending-marker store.
    0x0060B0D8: 0x80637C48,  # Typed static command-context root.
    0x0060B0DC: 0x4839175D,
    0x00616618: 0x80C6D068,  # Previous marker root.
    0x00616654: 0x44000002,
    0x0099C850: 0x81630008,  # Command write cursor.
    0x0099C85C: 0x80030004,  # Command buffer end.
    0x0099D75C: 0x3800000B,  # Y32 destination format.
    0x0099D77C: 0x90BD0000,
}
FIXED_WORDS = (0x01ADD064, 0x01ADD068, 0x01ADDDAC, 0x01ADDDB0,
               0x01ADBEC4, 0x01BE7C48)
FIXED_TYPEMAP = 0x04B99280
TYPE_INITIALIZED_OFFSET = 0x04A7BEE8
TYPE_OBJECT_OFFSET = 0x04A7BEF4
VM_BASE = 0x07EFB008
CONFIG = 0x06BDED80


def load_contract(path):
    raw = Path(path).read_bytes()
    if hashlib.sha256(raw).hexdigest() != CODE_CONTRACT_SHA256:
        raise RuntimeError("exact be149 code contract hash differs")
    result = json.loads(raw)
    if result["binary"]["sha256"] != BINARY_SHA256:
        raise RuntimeError("unsupported code-contract executable")
    for span in result["spans"]:
        code = bytes.fromhex(span["raw_hex"])
        if len(code) != span["size"] or hashlib.sha256(code).hexdigest() != span["sha256"]:
            raise RuntimeError("invalid retained code span")
    return result


def parse_maps(text):
    rows = []
    for line in text.splitlines():
        fields = line.split(maxsplit=5)
        low, high = (int(value, 16) for value in fields[0].split("-"))
        major, minor = (int(value, 16) for value in fields[3].split(":"))
        rows.append(dict(low=low, high=high, permissions=fields[1],
                         offset=int(fields[2], 16), device=(major, minor),
                         inode=int(fields[4])))
    return rows


def load_bias(rows, executable, segments):
    def segment_page_matches(bias, offset, address):
        page_address = bias + (address & ~0xFFF)
        for row in rows:
            if row["inode"] != executable["inode"] or row["device"] != executable["device"]:
                continue
            if row["low"] <= page_address < row["high"]:
                mapped_offset = row["offset"] + page_address - row["low"]
                if mapped_offset == (offset & ~0xFFF):
                    return True
        return False

    candidates = set()
    for row in rows:
        if row["inode"] != executable["inode"] or row["device"] != executable["device"]:
            continue
        for offset, address in segments:
            if row["offset"] == (offset & ~0xFFF):
                candidates.add(row["low"] - (address & ~0xFFF))
    # RELRO can split a file mapping, and adjacent PT_LOADs can share a file
    # page at different virtual addresses. A start-offset match alone is not
    # sufficient: every segment's first page must agree with the same bias.
    validated = [bias for bias in candidates
                 if all(segment_page_matches(bias, offset, address) for offset, address in segments)]
    if len(validated) != 1:
        raise RuntimeError("ambiguous executable ELF load bias")
    return validated[0]


def elf_load_segments(header, program_headers):
    if len(header) != 64 or header[:6] != b"\x7fELF\x02\x01":
        raise RuntimeError("expected ELF64 little-endian executable")
    fields = struct.unpack("<16sHHIQQQIHHHHHH", header)
    if fields[1:3] != (3, 62) or fields[9] != 56 or not 1 <= fields[10] <= 128:
        raise RuntimeError("expected x86-64 PIE program-header layout")
    if len(program_headers) != fields[9] * fields[10]:
        raise RuntimeError("short executable program-header table")
    segments = []
    for offset in range(0, len(program_headers), 56):
        program = struct.unpack_from("<IIQQQQQQ", program_headers, offset)
        if program[0] == 1:
            segments.append((program[2], program[3]))
    if not segments:
        raise RuntimeError("executable has no PT_LOAD segments")
    return segments


def readable(rows, address, size):
    if not 0 < size <= 4096 or not 0x10000 <= address < 0x800000000000 - size:
        raise RuntimeError("unbounded host read")
    cursor = address
    for row in sorted(rows, key=lambda item: item["low"]):
        if row["low"] <= cursor < row["high"]:
            if not row["permissions"].startswith("r"):
                break
            cursor = min(address + size, row["high"])
            if cursor == address + size:
                return
    raise RuntimeError(f"host range unreadable: {address:x}+{size}")


class ProcessMemory:
    """Explicit, read-only procfs binding; never auto-adopt a different PID."""

    def __init__(self, pid, start_ticks, contract):
        if sys.platform != "linux":
            raise RuntimeError("Linux same-process namespace required")
        self.pid, self.start_ticks = pid, start_ticks
        self.fd = None
        self.root = Path(f"/proc/{pid}")
        self.check_identity()
        with (self.root / "exe").open("rb") as source:
            stat = os.fstat(source.fileno())
            self.executable = dict(inode=stat.st_ino,
                                   device=(os.major(stat.st_dev), os.minor(stat.st_dev)))
            digest = hashlib.sha256()
            while block := source.read(1024 * 1024):
                digest.update(block)
            if digest.hexdigest() != BINARY_SHA256:
                raise RuntimeError("unsupported emulator executable SHA256")
            source.seek(0)
            header = source.read(64)
            if len(header) != 64 or header[:6] != b"\x7fELF\x02\x01":
                raise RuntimeError("expected ELF64 little-endian executable")
            fields = struct.unpack("<16sHHIQQQIHHHHHH", header)
            if fields[1:3] != (3, 62) or fields[9] != 56 or not 1 <= fields[10] <= 128:
                raise RuntimeError("expected x86-64 PIE program-header layout")
            source.seek(fields[5])
            self.segments = elf_load_segments(header, source.read(fields[9] * fields[10]))
        self.refresh()
        self.base = load_bias(self.maps, self.executable, self.segments)
        self.fd = os.open(self.root / "mem", os.O_RDONLY)
        try:
            for span in contract["spans"]:
                actual = self.read(self.base + int(span["virtual_address"], 16), span["size"])
                if hashlib.sha256(actual).hexdigest() != span["sha256"]:
                    raise RuntimeError(f"loaded host code differs: {span['name']}")
            self.check_identity()
        except Exception:
            self.close()
            raise

    def check_identity(self):
        if (self.root / "comm").read_text().strip() != "rpcs3":
            raise RuntimeError("PID is not RPCS3")
        fields = (self.root / "stat").read_text().rsplit(")", 1)[1].split()
        if int(fields[19]) != self.start_ticks:
            raise RuntimeError("process start time changed")
        if hasattr(self, "executable"):
            stat = (self.root / "exe").stat()
            if (stat.st_ino, (os.major(stat.st_dev), os.minor(stat.st_dev))) != (
                    self.executable["inode"], self.executable["device"]):
                raise RuntimeError("process executable identity changed")
        return self.pid, self.start_ticks

    def refresh(self):
        self.check_identity()
        self.maps = parse_maps((self.root / "maps").read_text())
        if hasattr(self, "base") and load_bias(self.maps, self.executable, self.segments) != self.base:
            raise RuntimeError("executable mapping changed")

    def read(self, address, size):
        readable(self.maps, address, size)
        value = os.pread(self.fd, size, address)
        if len(value) != size:
            raise RuntimeError("short process-memory read")
        return value

    def close(self):
        if self.fd is not None:
            os.close(self.fd)
            self.fd = None


def number(host, address, size):
    return int.from_bytes(host.read(address, size), "little")


def lifecycle(client, host, owner, selected_user, player_reader):
    identity = host.check_identity()
    if (client.status()["status"] != "running"
            or client.query_string("id") != "NPUB31202"
            or client.query_string("game-version") != "01.24"
            or client.query_string("uuid") != UUID):
        raise RuntimeError("supported running Destiny required")
    if client.read_many([("read32", address) for address in OPCODES]) != list(OPCODES.values()):
        raise RuntimeError("native fence opcode guards differ")
    outer, user, controller = client.read_many([
        ("read32", 0x01ABC8AC), ("read32", 0x01897C48), ("read32", 0x01ABC89C)])
    if any(pointer % 4 or not 0x10000 <= pointer < 0x70000000 - 0x340
           for pointer in (outer, user, controller)):
        raise RuntimeError("invalid native lifecycle root")
    current, selected, stage = client.read_many([
        ("read32", outer + 0x90), ("read32", user + 0x33C),
        ("read32", controller + 0x118)])
    if (current, selected, stage) != (CURRENT, selected_user, 36):
        raise RuntimeError("Winter Current176/user/gameplay stage changed")
    if client.read_many([("read8", 0x01B6AF80 + selected_user * 0x20)])[0] & 1 == 0:
        raise RuntimeError("selected local user is inactive")
    actor, actual_owner = player_reader(client, owner)
    if actual_owner != owner or actor["camera"]["camera_mode"] != 4:
        raise RuntimeError("guardian/camera lifetime changed")
    return dict(process=list(identity), outer=outer, user=user, controller=controller,
                current=current, selected_user=selected, guardian=owner,
                actor=actor["address"], camera=actor["camera"]["address"])


def host_roots(host):
    base = host.base
    initialized = number(host, base + TYPE_INITIALIZED_OFFSET, 4)
    offset = number(host, base + TYPE_OBJECT_OFFSET, 4)
    if initialized >= 0x2000000 or offset + 0x208540 > 0x2000000:
        raise RuntimeError("RSX registry offsets outside exact typemap")
    if number(host, base + FIXED_TYPEMAP + 0x2000000 + initialized, 1) != 1:
        raise RuntimeError("RSX object is not initialized")
    renderer = base + FIXED_TYPEMAP + offset
    control = number(host, renderer + 0x18, 8)
    fifo = number(host, renderer + 0x208538, 8)
    guest_base = number(host, base + VM_BASE, 8)
    if any(value % 8 or value < 0x10000 for value in (renderer, control, fifo, guest_base)):
        raise RuntimeError("unaligned host layout root")
    return dict(renderer=renderer, control=control, fifo=fifo, guest_base=guest_base,
                initialized_offset=initialized, object_offset=offset)


def fifo_state(host, roots):
    raw = host.read(roots["fifo"], 56)
    thread, control, iomap, *words = struct.unpack("<QQQ8I", raw)
    if (thread, control, iomap) != (roots["renderer"], roots["control"], roots["renderer"] + 0x24):
        raise RuntimeError("FIFO thread/control/mapper identity differs")
    put, reported_get = struct.unpack(">II", host.read(roots["control"] + 0x40, 8))
    names = ("internal_get", "memwatch_io", "memwatch_comparison", "method_register",
             "method_increment", "remaining_arguments", "argument_ea", "last_command")
    return dict(raw56=raw.hex(), put=put, reported_get=reported_get, **dict(zip(names, words)))


def map_io(host, roots, offset):
    page = number(host, roots["renderer"] + 0x24 + (offset >> 20) * 4, 4)
    if page == 0xFFFFFFFF:
        return dict(io=offset, page_word=page, ea=None)
    if page & 0xFFFFF:
        raise RuntimeError("IO mapping page has unexpected low bits")
    return dict(io=offset, page_word=page, ea=page | (offset & 0xFFFFF))


def configuration(host):
    values = {"strict_rendering": number(host, host.base + CONFIG + 0x1C34, 1),
              "relaxed_zcull": number(host, host.base + CONFIG + 0x202C, 1),
              "accurate_rsx_access": number(host, host.base + CONFIG + 0x8C4, 1),
              "fifo_fetch_mode_raw": number(host, host.base + CONFIG + 0x954, 4)}
    if any(values[key] not in (0, 1) for key in values if key != "fifo_fetch_mode_raw"):
        raise RuntimeError("unexpected host configuration boolean")
    return values


def snapshot(client, host, owner, selected_user, *, player_reader=None, record=None):
    if player_reader is None:
        from rpcs3_assist_probe import player_snapshot
        player_reader = player_snapshot
    result = record if record is not None else {}
    host.refresh()
    before = lifecycle(client, host, owner, selected_user, player_reader)
    result["lifecycle"] = before
    roots = host_roots(host)
    result["host_roots"] = roots
    # Prove this procfs guest mapping belongs to the same PINE peer.
    first_opcode = next(iter(OPCODES))
    if host.read(roots["guest_base"] + first_opcode, 4) != struct.pack(">I", OPCODES[first_opcode]):
        raise RuntimeError("host guest mapping differs from PINE")
    fixed = client.read_many([("read32", address) for address in FIXED_WORDS])
    pending, previous, ring, index, main_base, context = fixed
    if (context != 0x01BE7C38 or index not in (0, 1) or ring % 4
            or not 0x30000000 <= main_base <= ring < 0x70000000 - 8
            or pending not in (0, ring, ring + 4) or previous not in (0, ring, ring + 4)):
        raise RuntimeError("typed ring/static command-context layout differs")
    context_raw = host.read(roots["guest_base"] + context, 16)
    context_words = struct.unpack(">4I", context_raw)
    result["native"] = dict(fixed_words={f"{address:08x}": value for address, value in zip(FIXED_WORDS, fixed)},
                            command_context_raw16=context_raw.hex(),
                            command_context_words=list(context_words),
                            ring_raw8=host.read(roots["guest_base"] + ring, 8).hex())
    first_fifo = fifo_state(host, roots)
    result["fifo_before"] = first_fifo
    mapping = map_io(host, roots, ring - main_base)
    result["marker_mapping"] = mapping
    result["main_memory_size"] = number(host, roots["renderer"] + 0x208418, 4)
    config = configuration(host)
    result["config"] = config
    get_mapping = map_io(host, roots, first_fifo["internal_get"])
    result["get_mapping"] = get_mapping
    # Retain at most one partial cache line at GET; never search the FIFO.
    if get_mapping["ea"] is not None:
        count = min(64, 0x100000 - (get_mapping["ea"] & 0xFFFFF))
        try:
            result["get_raw"] = host.read(roots["guest_base"] + get_mapping["ea"], count).hex()
        except RuntimeError as error:
            result["get_read_rejected"] = str(error)
    second_fifo = fifo_state(host, roots)
    after_fixed = client.read_many([("read32", address) for address in FIXED_WORDS])
    after_context = host.read(roots["guest_base"] + context, 16)
    after_mapping = map_io(host, roots, ring - main_base)
    after_get_mapping = map_io(host, roots, first_fifo["internal_get"])
    after_config = configuration(host)
    after_main_size = number(host, roots["renderer"] + 0x208418, 4)
    result["fifo_after"] = second_fifo
    result["native_after"] = dict(fixed_words=after_fixed, command_context_raw16=after_context.hex(),
                                  ring_raw8=host.read(roots["guest_base"] + ring, 8).hex())
    result["config_after"] = after_config
    result["marker_mapping_after"] = after_mapping
    result["get_mapping_after"] = after_get_mapping
    result["main_memory_size_after"] = after_main_size
    host.refresh()
    if host_roots(host) != roots or lifecycle(client, host, owner, selected_user, player_reader) != before:
        raise RuntimeError("process/world/guardian/host roots changed during snapshot")
    result["coherent"] = (first_fifo == second_fifo and fixed == after_fixed
                          and context_raw == after_context and mapping == after_mapping
                          and get_mapping == after_get_mapping and config == after_config
                          and result["main_memory_size"] == after_main_size
                          and result["native"]["ring_raw8"] == result["native_after"]["ring_raw8"])
    result["observations"] = dict(
        masked_put_equals_internal_get=(first_fifo["put"] & ~3) == first_fifo["internal_get"],
        memwatch_is_at_get=first_fifo["memwatch_io"] != 0
        and first_fifo["memwatch_io"] == first_fifo["internal_get"],
        mapped_marker_is_ring=mapping["ea"] == ring,
        space_for_expected_56byte_append=context_words[1] >= context_words[2] + 56)
    if "get_raw" in result:
        result["observations"]["get_word_matches_memwatch"] = (
            int.from_bytes(bytes.fromhex(result["get_raw"])[:4], "big")
            == first_fifo["memwatch_comparison"])
    result["limits"] = ["Snapshots do not prove past command append/publication or handler execution.",
                        "PUT/GET are IO offsets; command-context words are raw EA/callback fields.",
                        "An unmapped or unreadable GET is preserved without dereference or guard widening."]
    result.update(format_version=1, time=time.time(), qualified=True, writes=0, inputs_sent=0)
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--guardian", type=lambda value: int(value, 0), required=True)
    parser.add_argument("--selected-user", type=int, default=0)
    parser.add_argument("--port", type=int, default=28012)
    parser.add_argument("--samples", type=int, default=2)
    parser.add_argument("--interval", type=float, default=0.5)
    parser.add_argument("--code-contract", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if (args.pid <= 0 or args.start_ticks <= 0 or not 0 < args.guardian < 0xFFFFFFFF
            or not 0 <= args.selected_user <= 6 or not 1 <= args.samples <= 10
            or not 0.1 <= args.interval <= 2):
        parser.error("positive lifetime, valid guardian/user,1..10 samples and0.1..2s required")
    from rpcs3_transition_state import verify_peer
    from rpcs3ctl import PineClient
    args.output.parent.mkdir(parents=True, exist_ok=True)
    host = None
    with args.output.open("x") as journal:
        try:
            verify_peer(args.port, args.pid)
            host = ProcessMemory(args.pid, args.start_ticks, load_contract(args.code_contract))
            client = PineClient(port=args.port)
            for index in range(args.samples):
                record = dict(sample=index, time=time.time(), qualified=False, writes=0, inputs_sent=0)
                try:
                    verify_peer(args.port, args.pid)
                    snapshot(client, host, args.guardian, args.selected_user, record=record)
                    verify_peer(args.port, args.pid)
                except Exception as error:
                    record.update(qualified=False, error=f"{type(error).__name__}: {error}")
                    journal.write(json.dumps(record) + "\n")
                    journal.flush()
                    print(json.dumps(record), flush=True)
                    return 1
                journal.write(json.dumps(record) + "\n")
                journal.flush()
                print(json.dumps(record), flush=True)
                if index + 1 < args.samples:
                    time.sleep(args.interval)
        except Exception as error:
            record = dict(time=time.time(), qualified=False, error=f"{type(error).__name__}: {error}",
                          writes=0, inputs_sent=0)
            journal.write(json.dumps(record) + "\n")
            journal.flush()
            print(json.dumps(record), flush=True)
            return 1
        finally:
            if host is not None:
                host.close()
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
