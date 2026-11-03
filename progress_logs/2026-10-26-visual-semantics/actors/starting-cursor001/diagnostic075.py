"""Read the exact source-qualified incoming authority under the Crota guard."""
import json
from pathlib import Path
import sys
import read_cursor001 as reader
sys.argv = [reader.__file__, 'prepare', '--pid', '67', '--start-ticks', '509889199',
            '--guardian', '905674752', '--binding', '/run/evidence/client001/unused-binding075.json',
            '--output', '/run/evidence/client001/unused-prepare075.json']
try:
    reader.main()
except RuntimeError as error:
    tb = error.__traceback__
    scope = None
    while tb:
        if tb.tb_frame.f_code is reader.main.__code__:
            scope = tb.tb_frame.f_locals
        tb = tb.tb_next
    if scope is None or str(error) != 'authored active Toggle baseline is not ready':
        raise
    client = scope['client']
    guard = scope['guarded_actor']
    before = guard()
    sensor = before['sensor_address']
    size, relative = reader.words(client, sensor + 0x24, 2)
    index = client.read('read16', sensor + 0x2c)
    assert size == 0x908 and 0 < index <= 1024
    header = reader.words(client, 0x01917100, 3)
    location = 0x01917100 + header[0] + index * header[2] + 0x30
    registry = client.read('read32', location)
    authority = registry + relative
    assert 0x10000 <= authority < 0x80000000 - size
    first = reader.words(client, authority + 0xb0, 4)
    final = reader.words(client, authority + 0xb0, 4)
    after = guard()
    assert before == after and first == final
    assert client.read('read32', location) == registry
    assert reader.words(client, sensor + 0x24, 2) == [size, relative]
    assert client.read('read16', sensor + 0x2c) == index
    output = {'status': 'qualified_read_only_diagnostic', 'authority': authority,
              'authority_words_b0_bc': first, 'sensor': sensor,
              'computed_state': scope['result'], 'same_actor_before_after': True}
    target = Path('/run/evidence/client001/authority-diagnostic075.json')
    with target.open('x') as stream:
        json.dump(output, stream, indent=2)
    print(json.dumps({key: value for key, value in output.items() if key != 'computed_state'}))
