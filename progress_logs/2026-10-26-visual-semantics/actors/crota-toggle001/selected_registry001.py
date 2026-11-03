"""Guard one qualified catalog entry using the catalog's exact native layout."""
BASE = 0x01917100
INDEX = 0x01A1DEC0


def words(client, address, count):
    return client.read_many([('read32', address + 4*i) for i in range(count)])


def resolve(client, handle):
    root = client.read('read32', 0x01896D50)
    tables = client.read('read32', root)
    table = tables + ((handle >> 13) & 0x3FF)*64
    data = client.read('read32', table + 0x10)
    size, mask = words(client, table + 0x30, 2)
    if not 0 < size <= 1 << 20:
        raise RuntimeError('selected resource stride changed')
    slot = data + (handle & 0x1FFF)*size
    return slot - (client.read('read32', slot + 8) & mask)


class SelectedRegistry:
    def __init__(self, client, sensor):
        self.client, self.sensor = client, sensor
        self.index = client.read('read16', INDEX)
        self.header = words(client, BASE, 3)
        offset, _, stride = self.header
        if not 0 < self.index <= 1024 or not 0 < stride <= 4096:
            raise RuntimeError('invalid selected registry')
        self.registry_pointer = BASE + offset + self.index*stride + 0x30
        self.registry = client.read('read32', self.registry_pointer)
        self.count = client.read('read32', self.registry + 4)
        if not 0 < self.count <= 64:
            raise RuntimeError('invalid selected key count')
        matches = []
        for index in range(self.count):
            address = self.registry + 8 + index*20
            values = words(client, address, 3)
            if values[2] == int(sensor['key'], 16):
                matches.append((address, values))
        if len(matches) != 1:
            raise RuntimeError('selected controller key is missing or ambiguous')
        self.key_address, self.key_values = matches[0]
        size, start, _ = self.key_values
        if not sensor['index'] < size <= 8192 or start + size > 16384:
            raise RuntimeError('selected controller span changed')
        self.slot = self.registry + 0x510 + 28*(start + sensor['index'])
        self.slot_values = words(client, self.slot, 3)
        self.check()

    def check(self):
        client, sensor = self.client, self.sensor
        if (client.read('read16', INDEX) != self.index or words(client, BASE, 3) != self.header
                or client.read('read32', self.registry_pointer) != self.registry
                or client.read('read32', self.registry + 4) != self.count
                or words(client, self.key_address, 3) != self.key_values
                or words(client, self.slot, 3) != self.slot_values):
            raise RuntimeError('selected registry/key/slot lifetime changed')
        handle, offset, _ = self.slot_values
        resource = resolve(client, handle) + offset
        sensor_handle = client.read('read32', resource + 0x104)
        if (handle != sensor['resource_handle'] or resource != sensor['resource_address']
                or resolve(client, sensor_handle) != sensor['sensor_address']
                or words(client, self.slot, 3) != self.slot_values
                or client.read('read16', INDEX) != self.index):
            raise RuntimeError('selected resource/sensor association changed')
