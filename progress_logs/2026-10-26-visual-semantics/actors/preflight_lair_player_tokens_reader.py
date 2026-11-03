#!/usr/bin/env python3
"""Exercise the exact read-only token guard with a bounded memory fixture."""
import copy
import hashlib
import json
from pathlib import Path
import sys


HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parents[2] / "tools"))
import read_lair_player_tokens as reader


class Memory:
    def __init__(self):
        self.words = {}

    def read(self, kind, address):
        if kind == "read64":
            return (self.words.get(address, 0) << 32) | self.words.get(address + 4, 0)
        return self.words.get(address, 0)

    def read_many(self, requests):
        return [self.read(kind, address) for kind, address in requests]


def fixture(tokens):
    memory = Memory()
    owner, character = 0x1234, 0x200000000EF35EC8
    root, tables, data, row, sensor = 0x60100000, 0x60100100, 0x60200000, 0x60400000, 0x60300000
    mapping, players = 0x30300000, 0x60500000
    first, provider = data + 0x101 * 0x400, data + 0x102 * 0x400
    memory.words.update({0x01896D50: root, root: tables, tables + 0x10: data,
                         tables + 0x30: 0x400, tables + 0x34: 0,
                         first + 0x14: 0x101, provider + 0x14: 0x102,
                         first + 0x1C: owner, row + 0x0C: owner,
                         0x01A1D714: mapping, 0x01A1D728: players, 0x01A1D72C: 0x1B0,
                         mapping + 8: owner, players + 0x18: character >> 32,
                         players + 0x1C: character & 0xFFFFFFFF, players + 0x50: 0x102, players + 0x54: owner,
                         provider: 0x80CD0D12, provider + 4: 0x27C, provider + 8: 0x8080295E,
                         provider + 0x14: 0x80802236, provider + 0x1C: 0x102,
                         provider + 0x13C: 0x102, provider + 0x140: 0x180,
                         0x018DEFCC: 0x01AAD590, 0x01AAD590: 0x80800952,
                         provider + 0x104: 0x103})
    for index, value in enumerate([0x4786C0E0, 0x0C000005, 0x80802C30, 0x808022A5]):
        memory.words[sensor + index * 4] = value
    cache = [0] * 29
    cache[0], cache[1], cache[15], cache[16], cache[18] = 19, 0xAABBCCDD, character >> 32, character & 0xFFFFFFFF, len(tokens)
    cache[19:19 + len(tokens)] = tokens
    for index, value in enumerate(cache):
        memory.words[provider + 0x144 + index * 4] = value
    entry = dict(key="4786c0e0", variant=12, index=5, auth_schema="808022a5", sense_schema="80802c30",
                 resource_handle=0x102, resource_address=provider, sensor_address=sensor,
                 initial_pending=False, update_pending=False)
    return memory, dict(address=row + 0x90), owner, entry, character


def main():
    outcomes = []
    for tokens in ([0x1C450A3D], [], [11, 0x1C450A3D, 22]):
        values = fixture(tokens)
        result = reader.read_tokens(*values, tokens)
        assert result["tokens"] == tokens and result["character_key"] == "200000000ef35ec8"
        outcomes.append(dict(tokens=tokens, qualified=True))
    for failure in ("selector", "namespace", "owner", "generation", "provider", "offset", "character", "tokens", "pending"):
        memory, actor, owner, entry, character = fixture([0x1C450A3D])
        row = actor["address"] - 0x90
        first = memory.words[0x60100110] + 0x101 * 0x400
        provider = entry["resource_address"]
        if failure == "selector":
            memory.words[0x01AAD590] = 0x8080091D
        elif failure == "namespace":
            entry["index"] = 6
        elif failure == "owner":
            memory.words[0x60500000 + 0x54] = owner + 1
        elif failure == "generation":
            memory.words[provider + 0x1C] = 0x201
        elif failure == "provider":
            entry["resource_handle"] = 0x999
        elif failure == "offset":
            memory.words[provider + 0x140] = 0x184
        elif failure == "character":
            character += 1
        elif failure == "tokens":
            memory.words[provider + 0x18C] = 9
        elif failure == "pending":
            memory.words[entry["sensor_address"] + 0x42] = 1
        try:
            reader.read_tokens(memory, actor, owner, entry, character, [0x1C450A3D])
        except RuntimeError as error:
            outcomes.append(dict(failure=failure, rejected=True, error=str(error)))
        else:
            raise AssertionError("guard accepted " + failure)
    result = dict(scope="Offline fixture only; no process, native, input, server or memory mutation.",
                  reader_sha256=hashlib.sha256((HERE / "read_lair_player_tokens.py").read_bytes()).hexdigest(),
                  outcomes=outcomes)
    with (HERE / "player-tokens-reader-offline-preflight003.json").open("x") as output:
        json.dump(result, output, indent=2)
        output.write("\n")
    print(json.dumps(result))


if __name__ == "__main__":
    main()
