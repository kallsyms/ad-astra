"""Fresh receipt archive, shared active request, old attempt held, no resend."""
import contextlib
import hashlib
import io
import json
from pathlib import Path
import sys
import tempfile
from unittest.mock import patch

HERE = Path(__file__).resolve().parent
sys.path[:0] = [str(HERE), str(HERE.parents[1] / 'environment/phase-index021')]
import request_reentry083 as sender
from test_request083 import fixtures

sender.caller.configure('B')
sender.caller.prior.PREFIX += '-reentry1'
sender.BINARY = sender.caller.prior.BINARY
sender.SOURCE = sender.caller.prior.SOURCE
with tempfile.TemporaryDirectory() as directory:
    sender.EVIDENCE = Path(directory)
    probe = sender.EVIDENCE / 'probe'
    old = probe / 'requests'
    old.mkdir(parents=True)
    original = old / 'inspect.receipt.json'
    original.write_text('retained original attempt')
    request = sender.caller.build('inspect', 'B', now=100)
    blob = (json.dumps(request, indent=2) + '\n').encode()
    digest = hashlib.sha256(blob).hexdigest()
    echo = dict(case_id='', action='', scope='', domain='', expected_session_id='',
                catalog='', registry=0, family=0, sensor_name='', baseline_id='',
                field='', value=None, setup_state=None, parameters=None, deadline_unix_milli=0)
    echo.update(request)
    receipt = dict(request=echo, request_sha256=digest, binary_sha256=sender.BINARY,
                   source_digest=sender.SOURCE, **fixtures('B')[0])
    (probe / 'receipt.jsonl').write_text(json.dumps(receipt) + '\n')
    with patch('time.time', return_value=100), contextlib.redirect_stdout(io.StringIO()):
        sender.send('inspect')
        try:
            sender.send('inspect')
        except FileExistsError:
            pass
        else:
            raise AssertionError('exclusive once boundary was not enforced')
    assert original.read_text() == 'retained original attempt'
    assert (probe / 'request.json').read_bytes() == blob
    assert (probe / 'requests-reentry1/inspect.json').read_bytes() == blob
    assert request['deadline_unix_milli'] == 103000
print(json.dumps(dict(status='PASS', native_or_network_writes=0,
                     controls=['fresh archive/shared active path', 'original held', 'second invocation refused', '3s absolute request TTL held'])))
