#!/usr/bin/env python3
"""Replay the actual401 F5 read prefix through the generic typed observer core."""
import argparse
import copy
import hashlib
import importlib.util
import json
from pathlib import Path
import sys


def module(path, name):
    spec = importlib.util.spec_from_file_location(name, path)
    loaded = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(loaded)
    return loaded


class RecordedClient:
    def __init__(self, words, drift=None):
        self.words = words
        self.drift = drift
        self.reads = {}

    def read_many(self, requests):
        result = []
        for kind, address in requests:
            assert kind == 'read32'
            value = self.words[address]
            self.reads[address] = self.reads.get(address, 0) + 1
            if address == self.drift and self.reads[address] > 1:
                value ^= 1
            result.append(value)
        return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--observer', required=True, type=Path)
    parser.add_argument('--base', required=True, type=Path)
    parser.add_argument('--utility', required=True, type=Path)
    parser.add_argument('--recorded401', required=True, type=Path)
    parser.add_argument('--tools', required=True, type=Path)
    parser.add_argument('--output', required=True, type=Path)
    args = parser.parse_args()
    sys.path.insert(0, str(args.tools))
    raw = args.recorded401.read_bytes()
    assert hashlib.sha256(raw).hexdigest() == '38a85a9d0bde4a04cf463a2ae76404e931d3a3c57e83dc8b0e1991c1697460dc'
    sample = json.loads(raw)
    words = {int(address): value for address, value in sample['retained_words'].items()}
    observer = module(args.observer, 'observer1628')
    base = observer.load(args.base, observer.BASE_SHA, 'base192')
    utility = module(args.utility, 'utility399')
    assert utility.KEY == observer.KEY
    registry = sample['context']['registry']
    component = sample['F5']['receiver']
    sensor = base.resource(base.Read(RecordedClient(words)), words[component + 0x104])['resolved']
    pair = sample['F5']['pair_address']
    controls = [
        ('actual401-prefix', None, None, True),
        ('wrong-runtime-class', (pair + 8, 0x808026b8), None, False),
        ('wrong-sensor-key', (sensor, 0x811c9dc5), None, False),
        ('pending-source', (sensor + 0x14, words[sensor + 0x14] | 0x10000), None, False),
        ('foreign-map', (sensor + 0x3c, 7), None, False),
        ('invalid-argument-count', (component + 0x110, 4), None, False),
        ('late-authority-drift', None, component + 0x108, False),
        ('late-source-handle-drift', None, pair, False),
    ]
    results = []
    for name, mutation, drift, expected in controls:
        image = copy.deepcopy(words)
        if mutation:
            image[mutation[0]] = mutation[1]
        read = base.Read(RecordedClient(image, drift))
        accepted, error = False, None
        try:
            row = observer.authority(read, base, utility, registry, 14, 64)
            read.recheck()
            assert row['authority_words'] == sample['authority_words']
            assert row['binding'] == sample['F5']
            accepted = True
        except (ValueError, AssertionError) as exception:
            error = str(exception)
        assert accepted == expected, (name, accepted, expected, error)
        results.append(dict(name=name,accepted=accepted,error=error))
    result = dict(id='P44-f5-authority-controls1628',status='pass',controls=results,
                  original401_sha256=hashlib.sha256(raw).hexdigest(),
                  observer_sha256=hashlib.sha256(args.observer.read_bytes()).hexdigest(),
                  limits='Actual268-word first-value journal replay of the existing F5:14 core, not ordered rereads, current lifetime, F5:0/9 live proof or full CLI/PINE execution. Inherited owner/CLI guards remain separately required.')
    args.output.write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps(dict(status='pass',controls=len(results))))


if __name__ == '__main__':
    main()
