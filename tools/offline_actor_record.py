"""Lossless Guardian actor authority inspection for the offline dispatch audit.

Layouts are independently checked against actor-descriptors.json (retail ELF
roots), and the native type38 registry recorded in the Guardian generation log.
Raw float/quantized codes remain integers so comparison cannot lose bit identity.
This reader never creates server state or serializes expected output.
"""
import json
from functools import cache
from pathlib import Path

from verify_bubble_roundtrip import Bits


@cache
def schema_definitions():
    return json.loads((Path(__file__).resolve().parents[1] / "internal/bapwire/schema.json").read_text())


def schema_fields(reader, handle, count=None, depth=0):
    if depth > 32:
        raise ValueError("schema depth exceeds32")
    schema = schema_definitions()[str(handle)]
    capacity = schema.get("capacity", 0)
    repetitions = capacity or 1
    if capacity and count is not None:
        if not 0 <= count <= capacity:
            raise ValueError("schema array count exceeds capacity")
        repetitions = count
    result = []
    for _ in range(repetitions):
        previous = None
        for field in schema["fields"]:
            present = not field.get("presence") or bool(reader.u(1))
            value = None
            if present:
                if field.get("dynamic"):
                    raise ValueError("dynamic schema not needed by actor sensed state")
                if "nested" in field:
                    value = schema_fields(reader, field["nested"], previous if field.get("counted") else None, depth+1)
                    previous = None
                else:
                    value = reader.u(field["width"])
                    previous = value
            result.append(dict(present=present, value=value))
    return result


def reference(reader):
    return dict(key=f"{reader.u(32):08x}", family=reader.u(7) - 1,
                index=reader.u(16) - 32768)


def bounded_count(reader, width, capacity):
    count = reader.u(width)
    if count > capacity:
        raise ValueError(f"array count {count} exceeds {capacity}")
    return count


def argument(reader):
    return dict(name=reader.u(32), real_bits=[reader.u(32) for _ in range(4)])


def command(reader):
    key, value = reader.u(4) - 1, reader.u(2) - 1
    schemas = [0x80800547, 0x8080047d, 0x80800716, 0x8080040b, 0x80800842,
               0x80800335, 0x8080079f, 0x8080051e, 0x80800661, 0x808008d3]
    values = [0x808007b3, 0x80800453, 0x8080046b]
    if not 0 <= key < len(schemas) or not 0 <= value < len(values):
        raise ValueError("unknown native type38 selector")
    fields = {}
    if key in (0, 3, 8):
        fields = dict(reference=reference(reader), unknown_08=reader.u(8))
        if key == 3:
            fields["unknown_0c"] = bool(reader.u(1))
    elif key in (1, 2):
        fields["unknown_00_bits"] = reader.u(32)
    elif key == 5:
        fields = dict(unknown_00=reader.u(5), unknown_01=reader.u(5))
    elif key == 6:
        fields = dict(unknown_00=reader.u(32), unknown_04=bool(reader.u(1)))
    elif key == 7:
        fields = argument(reader)
    elif key == 9:
        fields = dict(unknown_00=reader.u(32), unknown_04=reader.u(32),
                      unknown_08=reader.u(32), reference=reference(reader),
                      unknown_14=reader.u(3) - 1, unknown_15=reader.u(8) - 128)
    return dict(key_schema=f"{schemas[key]:08x}", value_schema=f"{values[value]:08x}",
                fields=fields, value_code=reader.u(11) if value == 2 else None)


def actor_authority(reader):
    state = {}
    if reader.u(1):
        state["generation"] = reader.u(31)
    state.update(unknown_04=reader.u(2) - 1, unknown_05=reader.u(3) - 1,
                 enabled=bool(reader.u(1)))
    if reader.u(1):
        transform = {}
        if reader.u(1):
            pairs = []
            for _ in range(4):
                pair = {}
                if reader.u(1):
                    pair["unknown_00_bits"] = reader.u(32)
                if reader.u(1):
                    pair["unknown_04"] = reader.u(31)
                pairs.append(pair)
            transform["unknown_00"] = pairs
        if reader.u(1):
            transform["unknown_20_bits"] = reader.u(32)
        state["transform"] = transform
    if reader.u(1):
        route = dict(unknown_00=reader.u(31), unknown_04=reader.u(5), unknown_05=reader.u(5))
        route["unknown_08"] = [reader.u(32) for _ in range(bounded_count(reader, 3, 6))]
        route.update(reference=reference(reader), operation=reader.u(32) - 1)
        route["arguments"] = [argument(reader) for _ in range(bounded_count(reader, 3, 4))]
        state["route"] = route
    if reader.u(1):
        commands = dict(revision=reader.u(31), starting_cursor=reader.u(6))
        commands["entries"] = [command(reader) if reader.u(1) else None
                               for _ in range(bounded_count(reader, 6, 32))]
        state["commands"] = commands
    if reader.u(1):
        squads = [reference(reader) for _ in range(bounded_count(reader, 4, 8))]
        state["passengers"] = dict(squads=squads, cohort_generation=reader.u(31))
    return state


def decode_actor_record(record):
    reader = Bits(bytes.fromhex(record["payload_hex"]))
    result = dict(authority_reset=bool(reader.u(1)), authority_present=bool(reader.u(1)))
    if result["authority_present"]:
        result["authority"] = actor_authority(reader)
    result["sensed_present"] = bool(reader.u(1))
    if result["sensed_present"]:
        sense = dict(unknown_flag=bool(reader.u(1)), reset=bool(reader.u(1)),
                     state_present=bool(reader.u(1)))
        if sense["state_present"]:
            sense["fields"] = schema_fields(reader, 0x808005d9)
        sense["sequence"] = reader.u(32)
        result["sensed"] = sense
    if reader.pos != record["bits"]:
        raise ValueError(f"actor extent {reader.pos} differs from {record['bits']}")
    return result
