"""Thin023 F16 sample extension for the exact native parameter collection."""
import sample023 as original

base_lifetime = original.lifetime


def lifetime(client):
    value = base_lifetime(client)
    guards = {0x00C0F84C: 0x80840060, 0x00C0F890: 0x80840028,
              0x003AD8EC: 0x80780118, 0x003AD910: 0x30970004,
              0x003AD914: 0x4BED8AB1, 0x003AD918: 0x32F70018,
              0x00E49970: 0x7C043000, 0x00E499C4: 0x907F0004,
              0x00E499C8: 0x909F0008}
    original.eligibility.require(client.read_many([('read32', a) for a in guards]) ==
                                 list(guards.values()), 'parameter consumer source differs')
    address = value['catalog_entry']['resource_address'] + 0x118
    count = client.read('read32', address)
    original.eligibility.require(0 <= count <= 50, 'native F16 parameter count exceeds schema')
    reads = [('read32', address + 4 + i * 4) for i in range(count * 6)]
    words = client.read_many(reads)
    original.eligibility.require(client.read('read32', address) == count and
                                 client.read_many(reads) == words,
                                 'native parameter collection changed')
    entries = []
    for i in range(count):
        row = words[i * 6:(i + 1) * 6]
        entries.append(dict(index=i, key=f'{row[0]:08x}', type=f'{row[1]:08x}',
                            words=row, boolean=bool(row[2] >> 24)
                            if row[1] == 0x80800004 else None))
    value['parameters'] = dict(address=address, count=count, entries=entries)
    return value


original.lifetime = lifetime
if __name__ == '__main__':
    original.main()
