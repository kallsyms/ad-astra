#!/usr/bin/env python3
"""Real RPCN request/cleanup for only the two leased test identities; no chat."""
import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import socket
import struct
import subprocess
import time
from urllib.parse import urlsplit
import yaml

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/publicslots001')
HERE = ROOT / 'private/session003'


class Reply:
    def __init__(self, body):
        self.body, self.pos = body, 0

    def take(self, size):
        assert 0 <= size <= 65536 and self.pos + size <= len(self.body)
        out = self.body[self.pos:self.pos + size]
        self.pos += size
        return out

    def u32(self):
        return struct.unpack('<I', self.take(4))[0]

    def z(self):
        end = self.body.index(0, self.pos)
        assert end - self.pos <= 4096
        return self.take(end - self.pos + 1)[:-1].decode()

    def names(self):
        count = self.u32()
        assert count <= 256
        return {self.z() for _ in range(count)}


def target_membership(body, target):
    r = Reply(body)
    r.z()  # Own online name: private and never exported.
    r.z()  # Avatar URL.
    r.take(8)  # User ID.
    count = r.u32()
    assert count <= 256
    friends = set()
    for _ in range(count):
        friends.add(r.z())
        r.take(1 + 12)  # Online and communication ID.
        for _ in range(3):
            r.z()
        r.take(r.u32())
    sent, received, blocked = r.names(), r.names(), r.names()
    assert r.pos == len(body)
    return {'friend': target in friends, 'request_sent': target in sent,
            'request_received': target in received, 'blocked': target in blocked}


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--action', choices=('cleanup',), required=True)
    args = parser.parse_args()
    output = HERE / ('temporary-friend-' + args.action + '003.json')
    assert not output.exists(), 'exclusive action receipt required'
    state = json.loads(subprocess.check_output(['docker', 'exec',
        'd1-equipment-publicslots004-observer', 'python3', '/run/tools/rpcs3ctl.py', 'status'], text=True))
    assert not state['processes'] and state['tracked_pid'] is None, 'observer native must be stopped'
    own = yaml.safe_load((ROOT / 'observer/client/rpcs3/rpcn.yml').read_text())
    peer = yaml.safe_load((ROOT / 'subject/client/rpcs3/rpcn.yml').read_text())
    assert own['NPID'] != peer['NPID'] and own.get('Host') == peer.get('Host')
    target = urlsplit('//' + own.get('Host', 'np.rpcs3.net'))
    assert target.hostname == 'np.rpcs3.net' and (target.port or 31313) == 31313
    spec = importlib.util.spec_from_file_location('transport', HERE / 'rpcn_transport.py')
    transport = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(transport)
    context, pin = transport.tls_settings(target.hostname, target.port or 31313)
    record = {'action': args.action, 'time_unix': time.time(),
              'only_owned_row1_row5_pair': True, 'cleanup_sender_role': 'observer', 'observer_native_stopped': True,
              'credentials_names_and_login_reply_exported': False,
              'friend_command_sent': False}
    try:
        with socket.create_connection((target.hostname, target.port or 31313), timeout=15) as tcp:
            with context.wrap_socket(tcp, server_hostname=target.hostname) as tls:
                assert pin and hashlib.sha256(tls.getpeercert(binary_form=True)).hexdigest() == pin
                kind, _, _, hello = transport.receive(tls)
                assert kind == 3 and len(hello) == 4 and struct.unpack('<I', hello)[0] == 34
                record['pinned_TLS_protocol34'] = True
                body = transport.command(tls, 0, 1, transport.z(own['NPID']) +
                    transport.z(own['Password']) + transport.z(own.get('Token', '')))
                before = target_membership(body, peer['NPID'])
                record['initial_target_relation'] = before
                if args.action == 'request':
                    assert not any(before.values()), 'initial relation is not clean nonfriend'
                    command = 8
                else:
                    initial = json.loads((HERE / 'temporary-friend-request003.json').read_text())
                    assert initial['friend_command_sent'] and initial['server_reply_success']
                    assert not any(initial['initial_target_relation'].values())
                    assert before['friend'] or before['request_sent'] or before['request_received']
                    assert not before['blocked']
                    command = 9
                record['friend_command_sent'] = True
                transport.command(tls, command, 2, transport.z(peer['NPID']))
                record['server_reply_success'] = True
    except Exception as error:
        record['refusal'] = type(error).__name__ + ': ' + str(error)
        raise
    finally:
        record['finished_unix'] = time.time()
        output.write_text(json.dumps(record, indent=2) + '\n')
        print(json.dumps(record))


if __name__ == '__main__':
    main()
