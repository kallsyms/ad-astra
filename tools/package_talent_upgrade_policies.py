#!/usr/bin/env python3
"""Extract free deterministic upgrades and same-set subclass switch policies.

Inputs retain complete pinned grid rows and exact progression row/step bytes.
The property array header is activation-8, not the activation itself. Native
00c54a24 reads the required set at activation+0x10 and accepts any acquired
member; every explicit node prerequisite must also be acquired.
"""
import argparse
import hashlib
import json
import struct
from pathlib import Path

NO_SET = 0x811C9DC5
SOURCE = "captures/ps3/analysis/20261014-talent-upgrade-prerequisite-correction/source-contract.json"


def word(data, offset):
    return struct.unpack_from(">I", data, offset)[0]


def decode_grid(source):
    data = bytes.fromhex(source["gridHex"])
    if hashlib.sha256(data).hexdigest() != source["source"]["sha256"]:
        raise ValueError("grid source hash changed")
    count, start = word(data, 8), word(data, 12) + 28
    if not 0 < count <= 36:
        raise ValueError("invalid native grid node count")
    nodes = [start + index * 36 for index in range(count)]
    progression = source["progression"]
    row = bytes.fromhex(progression["rowHex"])
    records = bytes.fromhex(progression["stepRecordsHex"])
    if word(row, 0) != progression["hash"] or len(records) != word(row, 8) * 8:
        raise ValueError("progression source row mismatch")
    amounts = [word(records, index * 8) for index in range(word(row, 8))]
    def decode_node(index):
        node = nodes[index]
        activation = node + word(data, node + 16) + 40
        property_header = activation - 8
        # Broader costs, conditions, random rolls, alternate actions or bound
        # item restrictions require separate policy; do not silently omit them.
        if any(word(data, node + offset) for offset in (4, 20)) or word(data, node + 12) != 1 or data[node + 32]:
            raise ValueError("unsupported explicit prerequisites/random/multiple steps")
        if word(data, property_header) != 1 or any(word(data, activation + offset) for offset in (0, 8, 52)) or data[activation + 21]:
            raise ValueError("activation is not a qualified free deterministic step")
        required_set = word(data, activation + 16)
        members = [] if required_set == NO_SET else [i for i, address in enumerate(nodes) if word(data, address + 28) == required_set]
        if (required_set != NO_SET and not members) or index in members:
            raise ValueError("unresolved or self-dependent native node set")
        rank = data[activation + 20]
        if rank > len(amounts):
            raise ValueError("activation rank exceeds source progression")
        policy = dict(gridHash=source["gridHash"], nodeIndex=index, nativeStep=0,
                      xpIndex=0, minimumXP=sum(amounts[:rank]), requiredNodeSetHash=required_set,
                      definitionVersion="ps3-1.24-free-talent-upgrade-v2", sources=[SOURCE])
        if members:
            policy["requiredAnyNodes"] = members
        evidence = dict(node=index, nodeOffset=node, activationOffset=activation,
                             propertyHeaderOffset=property_header, minimumGridRank=rank,
                             requiredNodeSetHash=required_set, requiredAnyNodes=members,
                             explicitPrerequisiteCount=0, materialCount=0, conditionCount=0,
                             alternateActionFlag=0, boundItemRestrictionRelative=0, nodeFlags=0)
        return policy, evidence

    pending, seen, policies, evidence = [source["superNode"]], set(), [], []
    while pending:
        index = pending.pop(0)
        if index in seen:
            continue
        seen.add(index)
        policy, proof = decode_node(index)
        pending.extend(policy.get("requiredAnyNodes", []))
        policies.append(policy)
        evidence.append(proof)

    switches, switch_evidence = [], []
    for index, node in enumerate(nodes):
        own_set = word(data, node + 28)
        members = [i for i, address in enumerate(nodes) if word(data, address + 28) == own_set]
        if own_set in (0, NO_SET) or len(members) < 2:
            continue
        try:
            policy, proof = decode_node(index)
        except ValueError:
            # Unsupported costs, conditions, random/sequential steps remain
            # outside the switch domain, even if a sibling is supported.
            continue
        policy.update(nodeSetHash=own_set, sameSetNodes=members,
                      definitionVersion="ps3-1.24-free-talent-switch-v1")
        switches.append(policy)
        switch_evidence.append(dict(proof, nodeSetHash=own_set, sameSetNodes=members))
    return policies, evidence, switches, switch_evidence


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--fixture", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--evidence", type=Path, required=True)
    args = parser.parse_args()
    fixture = json.loads(args.fixture.read_text())
    policies, switches, grids = [], [], []
    for source in fixture["grids"]:
        decoded, evidence, switch_rows, switch_evidence = decode_grid(source)
        policies.extend(decoded)
        switches.extend(switch_rows)
        grids.append(dict(gridHash=source["gridHash"], source=source["source"], nodes=evidence,
                          switches=switch_evidence))
    policies.sort(key=lambda policy: (policy["gridHash"], policy["nodeIndex"]))
    switches.sort(key=lambda policy: (policy["gridHash"], policy["nodeIndex"]))
    args.output.write_text(json.dumps(dict(version=1, policies=policies, switchPolicies=switches), indent=2) + "\n")
    args.evidence.write_text(json.dumps(dict(grids=grids, fixtureSHA256=hashlib.sha256(args.fixture.read_bytes()).hexdigest()), indent=2) + "\n")
    print(f"{len(policies)} upgrade and {len(switches)} switch policies across {len(grids)} grids")


if __name__ == "__main__":
    main()
