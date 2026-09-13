"""Read observed Destiny 1.24 local-player HUD vitals.

Writes change the displayed bar but did not prevent death during sustained
attacks, even when both current fields were restored. These are observations,
not verified authoritative health or an invulnerability control.
"""
import json
import math
import struct

VITALS = 0x01AB6B30


def snapshot(client):
    from rpcs3_memory import pose_snapshot
    if (client.query_string("id") != "NPUB31202"
            or client.query_string("game-version") != "01.24"
            or client.status()["status"] != "running"):
        raise RuntimeError("expected running Destiny NPUB31202 01.24")
    pose = pose_snapshot(client)
    if pose["player_index"] != 0 or pose["camera_mode"] not in (0, 4):
        raise RuntimeError("verified local-player gameplay camera required")
    words = client.read_many([("read32", VITALS + off) for off in (0, 4, 12, 16)])
    health, maximum_health, shield, maximum_shield = [
        struct.unpack(">f", struct.pack(">I", word))[0] for word in words]
    if (not all(math.isfinite(v) for v in (health, maximum_health, shield, maximum_shield))
            or not 0 < maximum_health <= 10000 or not 0 < maximum_shield <= 10000
            or not 0 <= health <= maximum_health or not 0 <= shield <= maximum_shield):
        raise RuntimeError("vitals outside observed finite ranges")
    return dict(health=health, maximum_health=maximum_health, shield=shield,
                maximum_shield=maximum_shield, camera_mode=pose["camera_mode"],
                player_index=pose["player_index"])



def run(args):
    from rpcs3ctl import PineClient
    print(json.dumps(snapshot(PineClient(args.ipc_port))))
    return 0


def configure(commands):
    parser = commands.add_parser("vitals", help="Read observed local-player HUD vitals; not an invulnerability control")
    parser.add_argument("--ipc-port", type=int, default=28012)
    parser.set_defaults(func=run)
