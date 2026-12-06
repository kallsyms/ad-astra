#!/usr/bin/env python3
"""Check actual client bubble references, authority replies and dwell traffic."""

from __future__ import annotations
import argparse
import json
from pathlib import Path


class Bits:
    def __init__(self, data):
        self.data, self.pos = data, 0

    def u(self, n):
        if n < 0 or self.pos < 0 or self.pos + n > len(self.data) * 8:
            raise ValueError("truncated schema")
        if n == 0:
            return 0
        # A sensor record can contain thousands of bits. Extract its byte
        # window once, retaining the same MSB-first unaligned boundaries.
        end = self.pos + n
        value = int.from_bytes(self.data[self.pos // 8:(end + 7) // 8], "big")
        value >>= -end % 8
        self.pos = end
        return value & ((1 << n) - 1)

    def absent(self):
        if self.u(1):
            raise ValueError("unsupported optional field")


def authority(data, *, allow_unparsed_tail=False):
    b = Bits(data)
    if b.u(1) != 1:
        raise ValueError("no authority")
    identity = {}
    if b.u(1):
        # 80800b1f can accompany the first new-host peer report. Arrays are
        # fixed-capacity raw wire bytes, not counted strings.
        for field in range(9):
            if b.u(1):
                if field in (1, 8):
                    identity[str(field)] = bytes(b.u(8) for _ in range(128 if field == 1 else 8)).hex()
                else:
                    identity[str(field)] = b.u(4 if field == 0 else 32 if field in (6, 7) else 64)
    if not b.u(1):
        result = {"identity": identity} if identity else {}
        tail_start = b.pos
        # ResetState and SliceTransitionState have independent presence bits.
        # Either can be sent without updating Current or Requested.
        for width in (43, 85):
            if b.u(1):
                if not allow_unparsed_tail:
                    raise ValueError("unsupported optional field")
                b.u(width)
                result["unparsed_tail_bit"] = tail_start
        remaining = len(data) * 8 - b.pos
        if remaining > 7 or b.u(remaining):
            raise ValueError("unexpected schema tail")
        return result
    d = {}
    if identity:
        d["identity"] = identity
    for name in ("current", "requested"):
        if b.u(1):
            ordinal, h, index = b.u(10) - 1, b.u(32), b.u(32) - 0x80000000
            kind, mode = b.u(2) - 1, b.u(2) - 1
            # worldReference carries an optional scalar byte before its peer.
            # Its meaning is unknown; native Orbis loader continuations use
            # both 1 and 0. Retain the value without changing Current identity.
            extra = b.u(8) if b.u(1) else None
            peer = None
            if b.u(1):
                # 0x80800b18: flags, role, counted peer bytes, owner token.
                # Story references include this even when the peer is empty.
                flags, role, count = b.u(8), b.u(2) - 1, b.u(8)
                if count > 128:
                    raise ValueError("peer record exceeds schema capacity")
                peer = {"flags": flags, "role": role,
                        "record": bytes(b.u(8) for _ in range(count)).hex(),
                        "owner": b.u(64)}
            d[name] = {
                "ordinal": ordinal,
                "hash": h,
                "index": index,
                "kind": kind,
                "mode": mode,
            }
            if extra is not None:
                d[name]["extra"] = extra
            if peer is not None:
                d[name]["peer"] = peer
    for name, n, bias in (("flags", 8, 0), ("other_flags", 8, 0), ("state", 3, 1)):
        if b.u(1):
            d[name] = b.u(n) - bias
    if allow_unparsed_tail:
        # Some intro C15 messages append goal/member deltas. The authority
        # prefix is independently delimited; retain its exact ending offset
        # rather than claiming to decode those unrelated fields.
        d["unparsed_tail_bit"] = b.pos
        return d
    b.absent()
    b.absent()
    if len(data) * 8 - b.pos > 7 or b.u(len(data) * 8 - b.pos):
        raise ValueError("unexpected schema tail")
    return d


def sensor_map(data):
    b = Bits(data)
    b.u(8)
    if not b.u(1):
        return []
    enabled = [bool(b.u(1)) for _ in range(65)]
    entries = []
    if b.u(1):
        if b.u(1):
            b.u(32)
        for slot in range(65):
            owner = b.u(64) if b.u(1) else None
            generation = b.u(16) if b.u(1) else None
            b.u(1)
            if owner is not None or generation is not None:
                entries.append(
                    dict(
                        slot=slot,
                        enabled=enabled[slot],
                        owner=owner,
                        generation=generation,
                    )
                )
    return entries


def read_activity_sessions(path, *, since=0, decode_sensor_state=True):
    """Read complete activity history; optionally omit expensive S05 details.

    Live control guards need connections, current/leave reports, ownership
    exchanges and fresh client times. Full acceptance additionally decodes S05
    records; that remains the default and is always used by analyze().
    """
    # Imported here because the shared framing decoder uses Bits/authority.
    from analyze_story_sensors import sensor_records
    sessions = {}
    connection_index = -1
    for line in Path(path).read_text().splitlines():
        try:
            row = json.loads(line)
        except json.JSONDecodeError:  # A live writer can leave a partial final line.
            continue
        if row.get("kind") == "bap_connection":
            connection_index += 1
        if row.get("kind") != "bap_frame":
            continue
        c = sessions.setdefault(
            row.get("conn_index", connection_index),
            {"transitions": [], "events": [], "context_events": [],
             "admissions": [], "last_client": 0},
        )
        ts = row["frame_ts"]
        client = row["direction"] == "client_to_server"
        if client:
            c["last_client"] = max(ts, c["last_client"])
            if c["admissions"]:
                admission = c["admissions"][-1]
                admission["last_client"] = max(ts, admission["last_client"])
        if row["id"] != (8 if client else 9):
            continue
        p = bytes.fromhex(row.get("payload_hex", ""))
        if len(p) < 17:
            continue
        k, n = int.from_bytes(p[9:13], "big"), int.from_bytes(p[13:17], "big")
        if len(p) != 17 + n + (4 if client else 0):
            continue
        if not client and k == 4:
            c["admission_token"] = p[1:9].hex()
            c["admitted_at"] = ts
            c["admissions"].append({"frame": row["frame_order"], "time": ts,
                                     "token": c["admission_token"], "last_client": 0})
        event = {
            "time": ts,
            "frame": row["frame_order"],
            "kind": k,
            "client": client,
            "bytes": n,
            "admission_frame": c["admissions"][-1]["frame"] if c["admissions"] else None,
            "admission_token": c.get("admission_token"),
        }
        if client and k == 0x15:
            event["selector"] = int.from_bytes(p[17:21], "big")
            try:
                event["authority"] = authority(p[21:])
            except ValueError:
                try:
                    event["authority"] = authority(p[21:], allow_unparsed_tail=True)
                except ValueError:
                    pass
            cur = event.get("authority", {}).get("current")
            if cur and cur["ordinal"] >= 0 and cur["index"] >= 0:
                if (
                    not c["transitions"]
                    or c["transitions"][-1]["index"] != cur["index"]
                    or c["transitions"][-1]["admission_frame"] != event["admission_frame"]
                ):
                    c["transitions"].append(
                        {"index": cur["index"], "time": ts, "frame": row["frame_order"],
                         "admission_frame": event["admission_frame"]}
                    )
        if k in ((0x19, 0x1A, 0x20) if client else (0x17, 0x18)):
            b = Bits(p[21:] if client else p[17:])
            try:
                if client:
                    event["selector"] = int.from_bytes(p[17:21], "big")
                if k in (0x19, 0x20):
                    event["source_slot"] = b.u(8)
                if k in (0x1A, 0x18):
                    event["mask_kind"] = b.u(3)
                if not client:
                    event["epoch"] = b.u(8)
                event["entity_mask"] = bytes(b.u(8) for _ in range(1536)).hex()
                if k in (0x19, 0x17):
                    event["mask_kind"] = b.u(3)
                remaining = len(b.data) * 8 - b.pos
                if remaining > 7 or b.u(remaining):
                    raise ValueError("invalid entity mask padding")
            except ValueError as exc:
                event["entity_error"] = str(exc)
        if decode_sensor_state and not client and k == 5:
            try:
                entries = sensor_map(p[17:])
                if entries:
                    event["sensor_owners"] = entries
            except ValueError:
                pass
            try:
                state = sensor_records(p[17:])
                event["scene_initialization"] = state["stream_start"] and len(state["records"]) >= 30
                event["sensor_record_count"] = len(state["records"])
            except ValueError:
                pass
        relevant = k in (0x15, 0x17, 0x18, 0x19, 0x1A, 0x20, 0x0E) or (
            not client and k == 5 and (event.get("scene_initialization") or "sensor_owners" in event)
        )
        if ts < since:
            c["transitions"] = c["transitions"][-1:]
            if c["transitions"]:
                c["transitions"][-1]["context_only"] = True
            if relevant:
                c["context_events"].append(event)
            continue
        if relevant:
            c["events"].append(event)
    return sessions


def verify_entity_exchange(events, *, context=()):
    """Correlate source lifetimes and masks, then apply native epoch rules.

    Native 008e674c accepts current/current+1 for S17. Distinct contributions
    can share an epoch; C1a/S18 advances it. Requests may be coalesced, but
    claims cannot invent bits, consume a different source, or replay old bits.
    This oracle is scoped to Tower map indices (index // 8). Overlapping
    pending sources are ambiguous and fail closed, not proof of a server bug.
    C19's unknown enum is retained but not equated to S17's authority kind;
    C1a/S18's directly echoed enum is checked.

    Context may seed selector/source/epoch state from before the observation
    window, but cannot contribute the required new claims or purges. It must
    belong to the same explicit S04 admission as every observed event.
    """
    combined = [(event, False) for event in context] + [(event, True) for event in events]
    if context or any("admission_frame" in event for event, _ in combined):
        admissions = {(event.get("admission_frame"), event.get("admission_token"))
                      for event, _ in combined}
        if len(admissions) != 1 or next(iter(admissions))[0] is None:
            return False
    pending, claimed = {}, {}
    current_slot = None
    selector = None
    issued = 0
    purge_requests = []
    epoch = None
    claims = purges = 0
    for event, observed in combined:
        kind, client = event["kind"], event["client"]
        if client and kind == 0x0E:
            return False
        current = event.get("authority", {}).get("current")
        if client and kind == 0x15 and current:
            selector = event.get("selector")
            if current["ordinal"] < 0 or current["index"] < 0:
                current_slot = None
                continue
            slot = current["index"] // 8
            if slot != current_slot:
                if pending.get(slot, 0):
                    return False
                claimed.pop(slot, None)
                current_slot = slot
        if kind not in ((0x19, 0x1A, 0x20) if client else (0x17, 0x18)):
            continue
        if event.get("entity_error") or "entity_mask" not in event:
            return False
        mask = int(event["entity_mask"], 16)
        if client and event.get("selector") != selector:
            return False
        if client and kind in (0x19, 0x20):
            slot = event["source_slot"]
            if slot != current_slot and slot not in claimed:
                return False
            new_bits = mask & ~claimed.get(slot, 0)
            pending[slot] = pending.get(slot, 0) | new_bits
            continue
        if client:
            if mask & ~issued:
                return False
            purge_requests.append((mask, event["mask_kind"]))
            continue
        received_epoch = event["epoch"]
        if kind == 0x17:
            sources = [slot for slot, bits in pending.items() if mask and mask & bits == mask]
            if len(sources) != 1:
                return False
            if epoch is not None and received_epoch not in (epoch, (epoch + 1) % 256):
                return False
            slot = sources[0]
            pending[slot] &= ~mask
            claimed[slot] = claimed.get(slot, 0) | mask
            issued |= mask
            claims += int(observed)
        else:
            if not purge_requests or purge_requests.pop(0) != (mask, event["mask_kind"]):
                return False
            if epoch is None or received_epoch != (epoch + 1) % 256:
                return False
            purges += int(observed)
        epoch = received_epoch
    return claims >= 2 and purges >= 2 and not any(pending.values()) and not purge_requests


def analyze(path, dwell=60, since=0, via=16):
    if via not in (0, 16):
        raise ValueError("supported Tower destinations: North 0, Hangar 16")
    sessions = read_activity_sessions(path, since=since)
    result = {"passed": False, "required_dwell_seconds": dwell, "sessions": sessions}
    for conn, c in sessions.items():
        t = c["transitions"]
        for i in range(len(t) - 2):
            a, b, end = t[i : i + 3]
            if [a["index"], b["index"], end["index"]] != [24, via, 24]:
                continue
            if b["time"] < since or end["time"] < since:
                continue
            admission_frame = a["admission_frame"]
            if admission_frame is None or b["admission_frame"] != admission_frame or end["admission_frame"] != admission_frame:
                continue
            admission = next(item for item in c["admissions"] if item["frame"] == admission_frame)
            finish = end["time"] + dwell
            start = max(a["time"], since)
            events = [
                e for e in c["events"] if start <= e["time"] <= finish
            ]
            context = [e for e in c["context_events"] + c["events"]
                       if e["time"] < start and e["admission_frame"] == admission_frame]
            claims = [e for e in events if not e["client"] and e["kind"] == 0x17]
            purges = [e for e in events if not e["client"] and e["kind"] == 0x18]
            snapshots = [
                e
                for e in c["events"]
                if not e["client"]
                and e["kind"] == 5
                and e.get("scene_initialization")
                and b["time"] <= e["time"] <= max(finish, end["time"] + 1)
            ]
            checks = {
                ("hangar_dwell" if via == 16 else "north_dwell"): end["time"] - b["time"] >= dwell,
                "plaza_dwell": admission["last_client"] - end["time"] >= dwell
                and (i + 3 >= len(t) or t[i + 3]["time"] >= finish),
                "same_admission": all(e["admission_frame"] == admission_frame for e in events)
                and not any(start <= item["time"] <= finish and item["frame"] != admission_frame
                            for item in c["admissions"]),
                "authority_replies": len(claims) >= 2 and len(purges) >= 2,
                "fresh_epochs": verify_entity_exchange(events, context=context),
                "destination_snapshots": any(e["time"] < end["time"] for e in snapshots)
                and any(end["time"] <= e["time"] <= finish for e in snapshots),
                "sensor_reacquisition": all(
                    any(
                        crossing["time"] <= e["time"] <= crossing["time"] + 30
                        and owner["slot"] == slot
                        and owner["enabled"]
                        and owner["owner"]
                        and (owner["generation"] or 0) >= 2
                        for e in events
                        for owner in e.get("sensor_owners", [])
                    )
                    for crossing, slot in ((b, 3), (end, via >> 3))
                ),
                "no_leave": not any(e["client"] and e["kind"] == 0x0E for e in events),
            }
            result.update(
                checks=checks,
                connection=conn,
                destination_dwell=end["time"] - b["time"],
                destination=via,
                plaza_dwell=admission["last_client"] - end["time"],
                verification_window={"start": start, "finish": finish,
                                     "admission_frame": admission_frame,
                                     "context_events": len(context), "observed_events": len(events),
                                     "initial_current_reference": a,
                                     "observed_crossings": [b, end]},
            )
            result["hangar_dwell" if via == 16 else "north_dwell"] = end["time"] - b["time"]
            result["passed"] = all(checks.values())
            if result["passed"]:
                return result
    return result


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("trace", type=Path)
    p.add_argument("--dwell", type=float, default=60)
    p.add_argument("--via", type=int, choices=[0,16], default=16)
    p.add_argument(
        "--since",
        type=float,
        default=0,
        help="Only validate crossings after this Unix timestamp",
    )
    p.add_argument("--output", type=Path)
    args = p.parse_args()
    result = analyze(args.trace, args.dwell, args.since, args.via)
    text = json.dumps(result, indent=2) + "\n"
    if args.output:
        args.output.write_text(text)
    print(text)
    return 0 if result["passed"] else 1


if __name__ == "__main__":
    raise SystemExit(main())
