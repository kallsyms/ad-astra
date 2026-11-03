#!/usr/bin/env python3
"""Exercise the native second-triplet and signed-bank distinction offline."""
import hashlib
import json
from pathlib import Path
import sys

import read_crota_volume_source as reader


class Memory:
    def __init__(self):
        self.data = {}
    def put(self, address, value):
        self.data[address] = value
    def read(self, operation, address):
        assert operation == "read32"
        if address not in self.data:
            raise RuntimeError("unqualified offline read at " + hex(address))
        return self.data[address]
    def read_many(self, requests):
        return [self.read(*request) for request in requests]


def fixture():
    memory = Memory()
    registry, sensor = 0x61000000, 0x61100000
    tables, resource_root = 0x62000000, 0x62100000
    memory.put(0x01896D50, resource_root)
    memory.put(resource_root, tables)
    memory.put(registry + 4, 2)
    for address, values in [(registry + 8, [100, 0, 0xF72ADF7F]),
                            (registry + 28, [8, 100, 0x446CBBEE]),
                            (sensor, [0xF72ADF7F, 0x2100005E, 0xFFFFFFFF, 0x80800750])]:
        for index, value in enumerate(values):
            memory.put(address + index * 4, value)

    def allocation(handle, bank, address):
        descriptor = tables + bank * 64
        memory.put(descriptor + 0x10, address - (handle & 0x1FFF) * 0x100)
        memory.put(descriptor + 0x30, 0x100)
        memory.put(descriptor + 0x34, 0)
        memory.put(address + 8, 0)

    regular_handle, volume_handle, physical_handle = 0x40000033, 0x80AA9A13, 0x40002001
    regular_address, volume_address, physical_address = 0x63000000, 0x63100000, 0x63200000
    allocation(regular_handle, 0, regular_address)
    # 80aa9a13→bank554 is independently retained from prior signed-bank proof.
    allocation(volume_handle, 0x554, volume_address)
    allocation(physical_handle, 1, physical_address)
    for address, values in [(registry + 0x510 + 28 * 94, [regular_handle, 0, 19]),
                            (registry + 0x510 + 28 * 107, [0xFFFFFFFF, 0, 0]),
                            (registry + 0x51C + 28 * 107, [volume_handle, 0x80, 23])]:
        for index, value in enumerate(values):
            memory.put(address + index * 4, value)
    memory.put(volume_address + 0x84, physical_handle)
    memory.put(physical_address + 0x28, 0x63300000)
    memory.put(0x63300014, 0x63400000)
    memory.put(0x63300018, 1)
    memory.put(0x63400000, 845581056)
    catalog = dict(registry_address=registry, sensors=[dict(key="f72adf7f", variant=33, index=94,
                   auth_schema="80800750", sense_schema=None, resource_handle=regular_handle,
                   resource_address=regular_address, sensor_address=sensor)])
    return memory, catalog


def main():
    outcomes = []
    memory, catalog = fixture()
    result = reader.observe(memory, catalog)
    assert result["qualified_source_domain"] and result["after"]["volume"]["allocation"]["bank"] == 0x554
    assert result["after"]["volume"]["receiver"] == 0x63100080
    assert result["after"]["physical_handle"] == 0x40002001
    outcomes.append(dict(case="distinct-second-triplet-and-signed-bank", outcome="qualified"))
    for name, edit, expected in [
        ("absent-volume-source", lambda m, c: m.put(c["registry_address"] + 0x51C + 28 * 107, 0xFFFFFFFF), reader.VolumeSourceUnready),
        ("no-physical-instance", lambda m, c: m.put(0x63100084, 0xFFFFFFFF), reader.VolumeSourceUnready),
        ("no-contact-cache", lambda m, c: m.put(0x63200028, 0), reader.VolumeSourceUnready),
        ("foreign-F33-source", lambda m, c: c["sensors"][0].update(resource_handle=0x40000034), RuntimeError),
        ("wrong-controller", lambda m, c: m.put(0x61100000, 0xF72ADF80), RuntimeError),
        ("volume-index-out-of-span", lambda m, c: m.put(c["registry_address"] + 28, 7), RuntimeError),
    ]:
        memory, catalog = fixture()
        edit(memory, catalog)
        try:
            reader.observe(memory, catalog)
        except expected as error:
            if expected is reader.VolumeSourceUnready:
                assert error.observation
            outcomes.append(dict(case=name, outcome=type(error).__name__, message=str(error)))
        else:
            raise AssertionError(name + " did not refuse")
    output = Path(sys.argv[1])
    value = dict(status="passed", cases=outcomes,
                 reader_sha256=hashlib.sha256(Path(reader.__file__).read_bytes()).hexdigest(),
                 limit="Synthetic namespace/readiness checks only; no native volume, contact membership, live guard or visible effect acceptance.")
    with output.open("x") as stream:
        json.dump(value, stream, indent=2)
        stream.write("\n")
    print(json.dumps(dict(cases=len(outcomes), output=str(output))))


if __name__ == "__main__":
    main()
