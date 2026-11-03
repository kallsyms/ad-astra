#!/usr/bin/env python3
"""Read actual stopped deployment files/inspect before a future owned launch.

This creates no Docker objects, authenticates nobody, and grants no runtime
lease. The expected manifest is supplied by the coordinating owner beforehand.
"""
import argparse
import hashlib
import ipaddress
import json
from pathlib import Path
import sqlite3


def digest(path):
    return hashlib.sha256(Path(path).read_bytes()).hexdigest()


def check(spec):
    client = json.loads(Path(spec['client_inspect']).read_text())
    server = json.loads(Path(spec['server_inspect']).read_text())
    if isinstance(client,list):
        if len(client)!=1: raise ValueError('one actual client inspect required')
        client=client[0]
    if isinstance(server,list):
        if len(server)!=1: raise ValueError('one actual server inspect required')
        server=server[0]
    for label, item in (('client',client),('server',server)):
        if item['Id'] != spec[label+'_cid'] or item['State']['Running'] or item['State']['Pid'] != 0 or item['State'].get('OOMKilled'):
            raise ValueError('exact explicitly stopped owned '+label+' required')
    if client['Image']!=spec['client_image'] or server['Image']!=spec['server_image']:
        raise ValueError('actual image differs from pinned recipe')
    requests=client['HostConfig'].get('DeviceRequests') or []
    if not any(row.get('Count')==-1 and ['gpu'] in row.get('Capabilities',[]) for row in requests):
        raise ValueError('actual --gpus all request absent')
    devices={row['PathOnHost'] for row in client['HostConfig'].get('Devices',[])}
    if devices != set(spec['nvidia_devices']) or len(devices)!=5:
        raise ValueError('actual five explicit NVIDIA devices differ')
    if set(client['HostConfig'].get('CapAdd') or []) != {'CAP_SYS_PTRACE'} or set(server.get('HostConfig',{}).get('CapAdd') or []) != {'CAP_NET_ADMIN'}:
        raise ValueError('owned client/ordinary server capabilities differ from the qualified recipe')
    host=spec['client_ip']
    ipaddress.IPv4Address(host)
    networks=client['NetworkSettings']['Networks']
    if len(networks)!=1:
        raise ValueError('one explicit owned network required')
    network=next(iter(networks.values()))
    actual=network.get('IPAddress','')
    assigned=(network.get('IPAMConfig') or {}).get('IPv4Address')
    if (actual and actual!=host) or (assigned and assigned!=host) or not (actual==host or assigned==host):
        raise ValueError('actual leased client address differs')
    if json.loads(Path(spec['bindings']).read_text()) != {host:'generated-destination'}:
        raise ValueError('actual exact single-account IP binding absent')
    dbpath=Path(spec['db']).resolve(strict=True)
    with sqlite3.connect(dbpath.as_uri()+'?mode=ro',uri=True) as db:
        rows=db.execute('SELECT parent_key_hex,selected_character_id FROM accounts WHERE id=?',('generated-destination',)).fetchall()
        if len(rows)!=1 or int(rows[0][0],16)!=0x400000000abad13f:
            raise ValueError('actual owned account key absent')
        chars=db.execute('SELECT runtime_key_hex FROM characters WHERE id=? AND account_id=?',(rows[0][1],'generated-destination')).fetchall()
        if len(chars)!=1 or int(chars[0][0],16)!=0x2000000011f35ec8:
            raise ValueError('actual selected character/key differs')
    required={'server_binary','rpcs3_binary','boot_elf','config','server_script','client_script','reader','pid_binding'}
    if set(spec['files']) != required:
        raise ValueError('complete reviewed deployment file pins required')
    pins={}
    for label,row in spec['files'].items():
        if digest(row['path'])!=row['sha256']: raise ValueError('actual '+label+' bytes differ')
        pins[label]=dict(path=row['path'],sha256=row['sha256'])
    for label,item in (('client',client),('server',server)):
        mounted={row['Destination']:row for row in item['Mounts']}
        for destination,want in spec[label+'_mounts'].items():
            actual=mounted.get(destination)
            if actual is None or actual['Source']!=want['source'] or actual['RW']!=want['rw']:
                raise ValueError('actual '+label+' mount differs: '+destination)
            if not Path(want['source']).exists(): raise ValueError('mount source absent')
    # Startup must use these actual flags; standalone strings in a note do not
    # establish a listener or an auth binding. Listener readiness is post-start.
    argv=server['Config'].get('Cmd') or []
    if argv != spec['server_cmd']: raise ValueError('actual server command differs')
    return dict(status='stopped_deployment_preflight_pass',client_cid=client['Id'],server_cid=server['Id'],
                client_ip=host,files=pins,memory_writes=0,inputs_sent=0,
                limits='No runtime lease/boot/listener/native identity, safe floor or measurement qualification. Before client start require actual owned listeners; before treatment require current native/script/probe guards.')


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--spec',type=Path,required=True)
    parser.add_argument('--output',type=Path,required=True)
    args=parser.parse_args()
    if args.output.exists(): raise ValueError('fresh exclusive output required')
    value=check(json.loads(args.spec.read_text()))
    value['spec_sha256']=digest(args.spec)
    with args.output.open('x') as stream: json.dump(value,stream,indent=2);stream.write('\n')


if __name__=='__main__': main()
