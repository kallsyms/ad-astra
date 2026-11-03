#!/usr/bin/env python3
"""Read-only, finite C03/S04/S0b join for the normal005 paired Tower run.

C03, S04 and S0b are consumed completely. C15 uses the previously qualified
Current-tuple prefix only; its unparsed tail is not represented as a full decode.
Opaque profile fields are exported as hashes, never as connection credentials.
"""
import argparse
import hashlib
import importlib.util
import json
from pathlib import Path


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def load_parser(path):
    spec = importlib.util.spec_from_file_location("admission150", path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def profile(bits):
    result = {}
    fields = (("Unknown00", 4), ("ClientTag", 1024), ("Unknown88", 64),
              ("Unknown90", 64), ("Unknown98", 64), ("ConnectionIdentity", 64),
              ("UnknownA8", 32), ("UnknownAC", 32), ("HardwareID", 64))
    for name, width in fields:
        if not bits.u(1):
            continue
        value = bits.u(width)
        if name == "Unknown00":
            result[name] = value
        elif name in ("UnknownA8", "UnknownAC"):
            result[name] = value - 0x80000000
        else:
            result[name + "_sha256"] = sha(value.to_bytes(width // 8, "big"))
    return result


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--trace", type=Path, required=True)
    ap.add_argument("--parser150", type=Path, required=True)
    ap.add_argument("--result", type=Path, required=True)
    ap.add_argument("--capture-prefix", type=Path)
    args = ap.parse_args()
    decoder = load_parser(args.parser150)

    def world(bits):
        value = {}
        if bits.u(1):
            value["profile"] = profile(bits)
        if bits.u(1):
            for name in ("current", "requested"):
                reference = decoder.reference(bits)
                if reference is not None:
                    value[name] = reference
            for name, width, bias in (("flags", 8, 0), ("other_flags", 8, 0),
                                      ("state", 3, 1)):
                if bits.u(1):
                    value[name] = bits.u(width) - bias
        for width in (43, 85):
            if bits.u(1):
                bits.u(width)
        return value

    decoder.profile, decoder.world = profile, world
    raw = args.trace.read_bytes()
    raw = raw[:raw.rfind(b"\n") + 1]
    if args.capture_prefix is not None:
        with args.capture_prefix.open("xb") as output:
            output.write(raw)
    rows = [json.loads(line) for line in raw.splitlines()]
    streams = {}
    service_origins = {}
    for row in rows:
        if row.get("kind") != "bap_frame":
            continue
        conn = row["conn_index"]
        state = streams.setdefault(conn, dict(connection=conn, joins=[], admissions=[],
            current=None, membership={}, masks=[None] * 3, members=[]))
        data = bytes.fromhex(row.get("payload_hex", ""))
        frame = dict(frame=row["frame_order"], ts=row["frame_ts"])
        if row["direction"] == "server_to_client" and row["id"] == 7:
            assert len(data) == 139 and data[:2] == bytes.fromhex("00c8")
            state["service_token"] = data[3:11]
            service_origins[data[3:11]] = dict(connection=conn, **frame)
        if row["id"] not in (8, 9):
            continue
        request = row["id"] == 8
        assert row["direction"] == ("client_to_server" if request else "server_to_client")
        offset = 21 if request else 17
        assert len(data) >= offset and int.from_bytes(data[13:17], "big") == len(data) - offset
        kind, body = int.from_bytes(data[9:13], "big"), data[offset:]
        token = data[:8] if request else data[1:9]
        if (request and kind == 3) or (not request and kind == 4):
            bits = decoder.Bits(body)
            bits.u(32)
            inner_token = bits.u(64).to_bytes(8, "big")
            identity = bits.u(320).to_bytes(40, "big")
            value = dict(**frame, account_key=identity[16:24].hex(),
                character_key=identity[24:32].hex(), profile=profile(bits),
                own_hardware_sha256=sha(identity[:8]),
                inner_outer_token_matches=inner_token == token,
                matches_stream_S07=(token == state["service_token"] if
                    "service_token" in state else None),
                prior_S07_origin=service_origins.get(token))
            bits.u(1 + 17 + 32 + 16)
            if not request:
                value["result"] = bits.u(3) - 1
                bits.u(128 * 8 + 32 * 4 + 8 + 16 * 2 + 32 * 2 + 16)
            decoder.finish(bits)
            value["complete_schema"] = True
            state["joins" if request else "admissions"].append(value)
        elif request and kind == 0x15:
            bits = decoder.Bits(body)
            assert bits.u(1) == 1
            value = world(bits)
            if value.get("current", {}).get("index", -1) >= 0:
                state["current"] = dict(**frame, **value["current"],
                    decode_scope="qualified Current tuple; C15 tail unparsed")
        elif not request and kind == 0x0b:
            value = decoder.membership(body)
            for index, slot in value["slots"].items():
                previous = state["membership"].setdefault(index, {})
                for key, child in slot.items():
                    if key == "authority":
                        authority = previous.setdefault(key, {})
                        for field, scalar in child.items():
                            if field == "profile":
                                authority.setdefault(field, {}).update(scalar)
                            else:
                                authority[field] = scalar
                    else:
                        previous[key] = child
            state["masks"] = [old if new is None else new for old, new in
                zip(state["masks"], value["masks"])]
            if "members" in value:
                state["members"] = value["members"]
            state["membership_meta"] = dict(**frame, revision=value["revision"],
                complete_schema=True)
    result = dict(id="normal005-independent-runtime013", prefix_bytes=len(raw),
        prefix_sha256=sha(raw), parser150_sha256=sha(args.parser150.read_bytes()),
        reproducer_sha256=sha(Path(__file__).read_bytes()), streams=[], controls=0)
    for conn, state in streams.items():
        if not state["joins"]:
            continue
        state.pop("service_token", None)
        state["membership"] = {i: slot for i, slot in state["membership"].items()
            if slot.get("account_key", "0" * 16) != "0" * 16}
        state["members_current24"] = [dict(member_index=i, **member)
            for i, member in enumerate(state.pop("members")) if member["index"] == 24]
        state["admission_profile_matches_join"] = bool(state["admissions"]) and (
            [value["profile"] for value in state["joins"]] ==
            [value["profile"] for value in state["admissions"]])
        result["streams"].append(state)
    with args.result.open("x") as output:
        json.dump(result, output, indent=2)
        output.write("\n")
    print(json.dumps(dict(result=args.result.as_posix(), sha256=sha(args.result.read_bytes()),
        streams=[dict(connection=s["connection"], joins=[dict(frame=j["frame"],
            profile=j["profile"].get("Unknown00"), own_hardware=(j["profile"].get(
                "HardwareID_sha256") == j["own_hardware_sha256"])) for j in s["joins"]],
            current=s["current"], slots={i: v.get("account_key") for i, v in
                s["membership"].items()}, masks=s["masks"]) for s in result["streams"]])))


if __name__ == "__main__":
    main()
