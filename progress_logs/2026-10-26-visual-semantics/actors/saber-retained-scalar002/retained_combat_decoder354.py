"""Exact function bodies reused from previously fixture-validated offline incident audit."""
import json
import struct
from pathlib import Path

class Bits:
    def __init__(self, data, offset=0):
        self.data = data
        self.offset = offset

    def u(self, width):
        if width < 0 or self.offset + width > len(self.data) * 8:
            raise ValueError("bit read exceeds source")
        value = 0
        for position in range(self.offset, self.offset + width):
            value = (value << 1) | ((self.data[position // 8] >> (7 - position % 8)) & 1)
        self.offset += width
        return value

    def optional(self, read):
        return read() if self.u(1) else None

    def f32(self):
        return struct.unpack(">f", self.u(32).to_bytes(4, "big"))[0]

    def padding(self):
        left = len(self.data) * 8 - self.offset
        if left > 7 or self.u(left) != 0:
            raise ValueError("nonzero or excessive padding")

def player(r):
    return {
        "character_key": f"{r.u(64):016x}",
        "team": r.u(6) - 3,
        "unknown10": f"{r.u(64):016x}",
        "unknown18": f"{r.u(64):016x}",
        "unknown20": bool(r.u(1)),
        "unknown21": r.u(3) - 1,
        "unknown22": r.u(2) - 1,
    }

def header(r):
    return {"serial": f"{r.u(32):08x}", "subject_kind": r.u(3) - 1, "subject_key": f"{r.u(64):016x}"}

def actor(r):
    result = {"identity_flags": [bool(r.u(1)) for _ in range(3)]}
    result["name_hash"] = r.optional(lambda: f"{r.u(32):08x}")
    result["unknown08"] = r.u(3) - 1
    result["unknown09"] = r.u(2) - 1
    result["unknown0a"] = r.u(6) - 3
    result["unknown0b"] = r.u(2) - 1
    result["unknown0c"] = r.optional(lambda: f"{r.u(32):08x}")
    result["unknown10"] = r.optional(lambda: f"{r.u(32):08x}")
    result["character_key"] = r.optional(lambda: f"{r.u(64):016x}")
    result["unknown20"] = r.optional(lambda: f"{r.u(64):016x}")
    result["unknown28"] = r.optional(lambda: f"{r.u(64):016x}")
    return result

def tail(r, schema):
    result = {"schema": schema}
    if schema == "80803023":
        result["unknownc0"] = r.optional(lambda: r.u(32))
        result["unknownc4"] = r.optional(lambda: r.u(32))
    count = r.u(4)
    if count > 9:
        raise ValueError("contributor capacity exceeded")
    result["contributors"] = []
    for _ in range(count):
        result["contributors"].append({"unknown00": r.u(3) - 1, "player": player(r), "unknown30": r.u(8) - 128})
    result["unknown2c0"] = r.f32()
    for name in ["unknown2c4", "unknown304", "unknown344"]:
        result[name] = [r.u(32) for _ in range(r.u(4))]
    result["unknown384"] = r.u(32)
    result["unknown388"] = r.u(32)
    result["bits"] = r.offset
    r.padding()
    return result

def combat(payload, events):
    if 606 not in events:
        raise ValueError("not a combat incident")
    r = Bits(payload)
    result = {"header": header(r)}
    context = {}
    context["unknown18"] = r.optional(lambda: r.u(8) - 128)
    context["unknown19"] = r.optional(lambda: r.u(8) - 128)
    context["position"] = [r.f32() for _ in range(3)]
    context["unknown30"] = r.optional(lambda: r.u(16) - 32768)
    context["unknown34"] = r.optional(r.f32)
    context["unknown38"] = f"{r.u(32):08x}"
    context["unknown3c"] = r.u(32) - 2147483648
    context["unknown40"] = r.u(3) - 1
    context["unknown41"] = r.optional(lambda: [r.u(8), r.u(3)])
    context["unknown43"] = bool(r.u(1))
    for name in ["unknown44", "applied_hit_tags", "unknown52"]:
        context[name] = bytes(r.u(8) for _ in range(7)).hex()
    result["context"] = context
    result["attacker"] = actor(r)
    result["victim"] = actor(r)
    result["compatible_tails"] = []
    for schema in ["80803021", "80803023"]:
        try:
            result["compatible_tails"].append(tail(Bits(payload, r.offset), schema))
        except ValueError:
            pass
    if not result["compatible_tails"]:
        raise ValueError("no compatible combat tail")
    subject = result["header"]
    def owned(who):
        return subject["subject_kind"] == 1 and subject["subject_key"] != "0000000000000000" and who["character_key"] == subject["subject_key"]
    result["attacker_owned"] = owned(result["attacker"])
    result["victim_owned"] = owned(result["victim"])
    result["mission_kind"] = ""
    if 1662 in events and result["victim_owned"]:
        result["mission_kind"] = "death"
    elif 1484 in events and 1893 in events and 1662 not in events and result["attacker_owned"]:
        result["mission_kind"] = "kill"
    return result

def envelope(data):
    r = Bits(data)
    count = r.u(5)
    if count > 25:
        raise ValueError("event capacity exceeded")
    events = [r.u(12) for _ in range(count)]
    arguments = []
    if r.u(1):
        count = r.u(5)
        if count > 25:
            raise ValueError("argument capacity exceeded")
        arguments = [r.u(32) for _ in range(count)]
    count = r.u(9)
    if count > 500:
        raise ValueError("payload capacity exceeded")
    payload = bytes(r.u(8) for _ in range(count))
    r.padding()
    return events, arguments, payload

def validate_fixtures():
    rows = json.loads(Path("v2/internal/bap/testdata/combat-actor-reports.json").read_text())
    for row in rows:
        result = combat(bytes.fromhex(row["payload_hex"]), row["events"])
        expected = row["candidates"]
        assert [x["schema"] for x in result["compatible_tails"]] == [x["schema"] for x in expected], row["frame"]
        assert result["mission_kind"] == row["expected_kind"], row["frame"]
        for candidate in expected:
            assert result["header"]["subject_key"] == candidate["subject"], row["frame"]
            for got, want in zip([result["attacker"], result["victim"]], candidate["actors"]):
                assert got["character_key"] == want["player_key"], row["frame"]
                assert got["name_hash"] == want["unknown04"], row["frame"]
        assert [x["bits"] for x in result["compatible_tails"]] == [x["bits"] for x in expected], row["frame"]
    return len(rows)
