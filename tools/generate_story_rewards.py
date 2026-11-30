#!/usr/bin/env python3
"""Build base-campaign reward declarations, not an executable grant policy.

Quest values/order must match active PS3 package rows. Vendor offer quantities
come from the public manifest; hidden-category eligibility and random drops are
not inferred. No zero display value is promoted to a grant of one.
"""
import argparse
import hashlib
import json
import sqlite3
from pathlib import Path

from analyze_quest_rules import decode_package
from find_package_showcase_candidates import parse_active_kind_table
from json_artifact import write_json

# Scope selectors, not hand-written item/XP reward tables.
CHAINS = (447067225, 2045461165, 1072035740)
MISSIONS = (
    'A Guardian Rises', 'Restoration', 'The Dark Within', 'The Warmind',
    'The Last Array', 'The Dark Beyond', "The World's Grave", 'The Sword of Crota',
    'Shrine of Oryx', 'Chamber of Night', "A Stranger's Call", 'Ishtar Collective',
    'The Awoken', 'The Archive', 'Scourge of Winter', 'Eye of a Gate Lord',
    'A Key Awaits', 'Exclusion Zone', "The Garden's Spire", 'The Buried City',
    'A Rising Tide', 'The Black Garden', "A Hero's Return",
)
# Preserve legacy token exchanges and early-campaign hidden reward categories.
# A category's presence does NOT prove a quest-step -> category association.
VENDORS = {
    'VENDOR_SPEAKER': (0, 1, 10, 11, 12, 13, 14),
    'VENDOR_GUNSMITH': (1, 2, 3),
    'VENDOR_HUNTER_MENTOR': tuple(range(7)),
    'VENDOR_TITAN_MENTOR': (*range(7), 30, 31, 32),
    'VENDOR_WARLOCK_MENTOR': (*range(7), 30, 31),
}


def generate(manifest, kind_table, rows, references):
    kinds = parse_active_kind_table(kind_table)
    by_hash = {x['public_hash']: x for x in kinds}
    by_kind = {x['raw_bap_kind']: x for x in kinds}
    with sqlite3.connect(f'file:{manifest}?mode=ro', uri=True) as db:
        def table(name):
            return [json.loads(r) for r, in db.execute('SELECT json FROM '+name)]
        items = {x['hash']: x for x in table('DestinyInventoryItemDefinition')}
        activities, vendors = table('DestinyActivityDefinition'), table('DestinyVendorDefinition')

    def item(h):
        d, k = items[h], by_hash[h]
        return dict(hash=h, rawKind=k['raw_bap_kind'],
                    name=d['itemName'], classType=d.get('classType', 3),
                    itemType=d.get('itemType', 0), bucketHash=d.get('bucketTypeHash', 0),
                    tierType=d.get('tierType', 0))

    def declarations(values):
        return [dict(item=item(int(h)), declaredValue=v) for h, v in sorted(values.items(), key=lambda x: int(x[0]))]

    def checked(h):
        k = by_hash[h]
        matches = list(rows.glob(f"{k['definition_tag']:08x}_ref-80801806*.bin"))
        if len(matches) != 1:
            raise ValueError(f'expected one active package row for {h}')
        data = matches[0].read_bytes()
        decoded = decode_package(data)
        values = {str(by_kind[r['raw_kind']]['public_hash']): r['amount'] for r in decoded['rewards']}
        if decoded['public_hash'] != h or values != items[h].get('values', {}):
            raise ValueError(f'package/manifest mismatch for {h}')
        if h in CHAINS and decoded['steps'] is None:
            raise ValueError('missing package quest order')
        if len(values) != len(decoded['rewards']):
            raise ValueError('duplicate package reward identity')
        if decoded['steps'] is not None:
            order = [by_kind[s['raw_kind']]['public_hash'] for s in decoded['steps']]
            if order != items[h]['setItemHashes']:
                raise ValueError('quest order mismatch')
        return dict(definitionTag=k['definition_tag'], sha256=hashlib.sha256(data).hexdigest())

    chains = []
    for h in CHAINS:
        d = items[h]
        order = d['setItemHashes']
        steps = []
        for n, sh in enumerate(order):
            sd = items[sh]
            if sd['questlineItemHash'] != h:
                raise ValueError('quest backlink mismatch')
            steps.append(dict(item=item(sh), successorHash=order[n+1] if n+1 < len(order) else None,
                              declarations=declarations(sd.get('values', {})), package=checked(sh)))
        chains.append(dict(item=item(h), package=checked(h), steps=steps))

    selected = []
    for a in sorted(activities, key=lambda a: a['hash']):
        if a.get('activityName') not in MISSIONS or a.get('tier') != 1 or a.get('isPlaylist'):
            continue
        selected.append(dict(hash=a['hash'], name=a['activityName'], level=a['activityLevel'],
                             completionFlagHash=a['completionFlagHash'],
                             declarations=[dict(item=item(r['itemHash']), declaredValue=r['value'])
                                           for group in a.get('rewards', []) for r in group['rewardItems']]))
    missing = set(MISSIONS) - {a['name'] for a in selected}
    if missing:
        raise ValueError(f'missing normal campaign activities: {sorted(missing)}')

    groups = []
    seen_vendors = set()
    for v in sorted(vendors, key=lambda v: v['hash']):
        identifier = v['summary'].get('vendorIdentifier')
        if identifier not in VENDORS:
            continue
        if identifier in seen_vendors:
            raise ValueError(f'duplicate selected vendor: {identifier}')
        seen_vendors.add(identifier)
        for ci in VENDORS[identifier]:
            c = v['categories'][ci]
            token = c.get('overlayCurrencyItemHash', 0)
            offers = []
            for si, sale in enumerate(v['sales']):
                if sale['categoryIndex'] != ci:
                    continue
                if sale['quantityPurchased'] <= 0:
                    raise ValueError('nonpositive vendor offer quantity')
                offers.append(dict(sourceSaleIndex=si, item=item(sale['itemHash']),
                                   quantity=sale['quantityPurchased'], requiredLevel=sale['requiredLevel'],
                                   creationLevel=sale['creationLevel'], seedOverride=sale['seedOverride'],
                                   costs=[dict(item=item(cost['itemHash']), quantity=cost['quantity'])
                                          for cost in sale['currencies']]))
            if not offers:
                raise ValueError(f'empty selected vendor group: {identifier}/{ci}')
            groups.append(dict(vendorHash=v['hash'], vendorName=v['summary']['vendorName'],
                               categoryHash=c['categoryHash'], sourceCategoryIndex=ci,
                               tokenHash=token, hidden=c['hideFromRegularPurchase'],
                               offers=offers))
    if seen_vendors != set(VENDORS):
        raise ValueError('missing selected vendor definitions')
    documented = []
    for r in json.loads(references.read_text())['documentedChainRewards']:
        if r['questHash'] not in CHAINS or r['quantity'] <= 0 or not r['sources']:
            raise ValueError('invalid documented reward reference')
        documented.append(dict(questHash=r['questHash'], item=item(r['itemHash']),
                               quantity=r['quantity'], status=r['status'],
                               sources=r['sources'], note=r['note']))
    return dict(version=1, referenceSHA256=hashlib.sha256(references.read_bytes()).hexdigest(),
                documentedChainRewards=documented, manifestSHA256=hashlib.sha256(manifest.read_bytes()).hexdigest(),
                kindTableSHA256=hashlib.sha256(kind_table.read_bytes()).hexdigest(),
                scope='Base campaign declarations and vendor offers; no automatic grant, XP amount, eligibility or RNG policy.',
                chains=chains, activities=selected, vendorGroups=groups)


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--manifest', type=Path, required=True)
    p.add_argument('--kind-table', type=Path, required=True)
    p.add_argument('--rows', type=Path, required=True)
    p.add_argument('--references', type=Path, default=Path(__file__).parent/'data/story_reward_references.json')
    p.add_argument('--output', type=Path, required=True)
    a = p.parse_args()
    result = generate(a.manifest, a.kind_table, a.rows, a.references)
    write_json(a.output, result, indent=2)
    print(json.dumps({k: len(result[k]) for k in ('chains', 'activities', 'vendorGroups')}))


if __name__ == '__main__':
    main()
