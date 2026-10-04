#!/usr/bin/env python3
"""Obtain a short-lived signed Destiny NP ticket using your local RPCN config.

Quit RPCS3 first: RPCN permits only one login for an account. RPCN credentials
stay on this machine and are sent only over verified/pinned TLS to RPCN. The
Ad Astra account service receives just the ticket. Output is a mode-0600 base64
file, never a terminal dump. Run with `uv run --with PyYAML`.
"""
import argparse
import base64
import hashlib
import os
import socket
import ssl
import struct
from pathlib import Path
from urllib.parse import urlsplit

HEADER = struct.Struct('<BHIQ')
# Public RPCN uses a self-signed TLS certificate. Operator pin observed through
# independent Mac and deployment-VM network paths on 2026-09-16; see
# notes/ad-astra-api-and-accounts.md. A rotation requires reviewing this pin.
PUBLIC_RPCN_TLS_SHA256 = '7028ad2117139eea9e1fe14713d0cb4fcd8815b2f39ab4e10ff6725a38afd155'


def tls_settings(hostname, port, ca_file=None, pin=None):
    if not ca_file and not pin and hostname.lower() == 'np.rpcs3.net' and port == 31313:
        pin = PUBLIC_RPCN_TLS_SHA256
    if pin and (len(pin) != 64 or any(c not in '0123456789abcdefABCDEF' for c in pin)):
        raise ValueError('TLS pin must be 64 hex characters')
    ctx = ssl.create_default_context(cafile=ca_file)
    if pin:
        ctx.check_hostname = False
        ctx.verify_mode = ssl.CERT_NONE  # get_ticket checks the certificate before login
    return ctx, pin


def read_exact(sock, size):
    out = bytearray()
    while len(out) < size:
        part = sock.recv(size-len(out))
        if not part:
            raise ValueError('RPCN closed the connection')
        out.extend(part)
    return bytes(out)


def receive(sock):
    kind, command, size, request_id = HEADER.unpack(read_exact(sock, HEADER.size))
    if not HEADER.size <= size <= 1 << 20:
        raise ValueError('invalid RPCN packet size')
    return kind, command, request_id, read_exact(sock, size-HEADER.size)


def command(sock, cmd, request_id, payload):
    sock.sendall(HEADER.pack(0, cmd, HEADER.size+len(payload), request_id)+payload)
    for _ in range(128):
        kind, returned_cmd, returned_id, data = receive(sock)
        if kind == 2:  # friend/status notifications may interleave replies
            continue
        if kind != 1 or returned_cmd != cmd or returned_id != request_id or not data:
            raise ValueError('unexpected RPCN reply')
        if data[0] != 0:
            raise ValueError(f'RPCN rejected command {cmd} with status {data[0]} (is RPCS3 still logged in?)')
        return data[1:]
    raise ValueError('too many RPCN notifications')


def z(value):
    if not isinstance(value, str) or '\0' in value:
        raise ValueError('invalid RPCN config string')
    return value.encode()+b'\0'


def get_ticket(sock, config, service, tls_pin=None, challenge=None):
    if tls_pin and hashlib.sha256(sock.getpeercert(binary_form=True)).hexdigest() != tls_pin.lower():
        raise ValueError('RPCN TLS certificate does not match pin; no credentials sent')
    kind, _, _, hello = receive(sock)
    if kind != 3 or len(hello) != 4 or struct.unpack('<I', hello)[0] not in (30, 31, 32):
        raise ValueError('unsupported RPCN protocol version (expected 30–32)')
    if not config.get('NPID') or not config.get('Password'):
        raise ValueError('RPCN config needs NPID and Password')
    command(sock, 0, 1, z(config['NPID'])+z(config['Password'])+z(config.get('Token', '')))
    cookie = ('ad-astra:link:' + challenge).encode('ascii') if challenge else b''
    if len(cookie) > 256:
        raise ValueError('link challenge is too long')
    payload = command(sock, 28, 2, z(service)+struct.pack('<I', len(cookie))+cookie)
    if len(payload) < 4:
        raise ValueError('truncated ticket reply')
    size, = struct.unpack_from('<I', payload)
    if size != len(payload)-4 or not 8 <= size <= 65536:
        raise ValueError('invalid ticket length')
    return payload[4:]


def main():
    import yaml
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument('--rpcn-config',type=Path,required=True)
    p.add_argument('--output',type=Path,required=True)
    p.add_argument('--service-id',default='UP0002-BLUS31181_00')
    p.add_argument('--challenge',required=True,help='Link challenge from the signed-in Ad Astra account page')
    p.add_argument('--ca-file',help='trusted RPCN TLS CA/certificate file')
    p.add_argument('--tls-cert-sha256',help='override trusted SHA256 TLS certificate pin (DER); public RPCN is pinned by default')
    a=p.parse_args()
    if a.output.exists():
        p.error('output exists; choose a new ticket file')
    config=yaml.safe_load(a.rpcn_config.read_text())
    target=urlsplit('//'+config.get('Host','np.rpcs3.net'))
    if not target.hostname or target.username or target.path:
        p.error('invalid RPCN Host')
    ctx,pin=tls_settings(target.hostname,target.port or 31313,a.ca_file,a.tls_cert_sha256)
    with socket.create_connection((target.hostname,target.port or 31313),timeout=15) as tcp:
        with ctx.wrap_socket(tcp,server_hostname=target.hostname) as tls:
            ticket=get_ticket(tls,config,a.service_id,pin,a.challenge)
    a.output.parent.mkdir(parents=True,exist_ok=True)
    with os.fdopen(os.open(a.output, os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600), 'wb') as f:
        f.write(base64.b64encode(ticket)+b'\n')
    print('Saved short-lived ticket to '+str(a.output)+'; paste its contents into the RPCN link form.')


if __name__=='__main__':
    main()
