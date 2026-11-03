"""Bounded read of the new owned normal SABER scene; no guest call or write."""
import json
from pathlib import Path
import time
from rpcs3ctl import PineClient
from rpcs3_assist_probe import process_identity, player_snapshot

client = PineClient(28012)
end = time.monotonic() + 100
last = None
while time.monotonic() < end:
    try:
        pid, start = process_identity()
        assert pid == 143 and client.query_string('uuid') == 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'
        outer = client.read('read32', 0x01abc8ac)
        assert 0x10000 <= outer < 0x80000000 - 0x94
        current = client.read('read32', outer + 0x90)
        if current != 40:
            raise RuntimeError('Current is not40')
        player, owner = player_snapshot(client)
        assert client.read('read32', 0x01abc8ac) == outer and client.read('read32', outer + 0x90) == 40
        result = dict(pid=pid, start_ticks=start, guardian=owner, current=40, player=player, time_unix=time.time())
        Path('/run/evidence/client/world-context500.json').write_text(json.dumps(result, indent=2) + '\n')
        print(json.dumps({key: result[key] for key in ('pid', 'start_ticks', 'guardian', 'current')}))
        break
    except Exception as error:
        last = str(error)
        time.sleep(.25)
else:
    raise RuntimeError('bounded world wait: ' + str(last))
