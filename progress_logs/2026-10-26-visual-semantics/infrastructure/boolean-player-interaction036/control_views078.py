"""Preserve original per-client frames for control freshness; never synthesize time."""
import argparse
import ipaddress
import json
from pathlib import Path
import time


def write_views(source, outputs, owners, *, follow=False):
    connections = {}
    connection_index = -1
    while True:
        position = source.tell()
        line = source.readline()
        if not line or not line.endswith("\n"):
            if not follow:
                return
            source.seek(position)
            time.sleep(0.25)
            continue
        row = json.loads(line)
        if row.get("kind") == "bap_connection":
            connection_index += 1
            connections[connection_index] = owners.get(row["client"].rsplit(":", 1)[0])
            # Keep every header, including unrelated connections: original
            # connection indices must retain their meaning in both views.
            for output in outputs.values():
                output.write(line)
            continue
        if row.get("kind") != "bap_frame":
            continue
        role = connections.get(row.get("conn_index", connection_index))
        if role is None:
            continue
        client = row["direction"] == "client_to_server"
        if client and row["id"] == 0x2A:
            # The actual party leader's selection applies to both clients.
            for output in outputs.values():
                output.write(line)
        elif client:
            # last_client in the canonical activity reader counts every client
            # frame. Filtering by C08 kind hid real kind6 traffic in076.
            outputs[role].write(line)
        elif row["id"] == 9:
            payload = bytes.fromhex(row["payload_hex"])
            if len(payload) >= 17 and int.from_bytes(payload[9:13], "big") == 4:
                outputs[role].write(line)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--subject-ip", required=True)
    parser.add_argument("--observer-ip", required=True)
    parser.add_argument("--subject-output", type=Path, required=True)
    parser.add_argument("--observer-output", type=Path, required=True)
    parser.add_argument("--follow", action="store_true")
    args = parser.parse_args()
    ips = [str(ipaddress.IPv4Address(value)) for value in (args.subject_ip, args.observer_ip)]
    if ips[0] == ips[1] or args.subject_output == args.observer_output:
        parser.error("two distinct owned client IPs and new output paths are required")
    with args.source.open() as source, args.subject_output.open("x", buffering=1) as subject:
        with args.observer_output.open("x", buffering=1) as observer:
            write_views(source, {"subject": subject, "observer": observer},
                        {ips[0]: "subject", ips[1]: "observer"}, follow=args.follow)


if __name__ == "__main__":
    main()
