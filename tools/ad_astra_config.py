#!/usr/bin/env python3
"""Create private config for one identity service and live/sandbox consumers.
Existing files are never overwritten. Source the generated .env files in your
shell; use separate game databases in each environment.
"""
import argparse
import base64
import json
from pathlib import Path
import secrets
import shlex


def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument('--directory',type=Path,default=Path('.d1/ad-astra'))
    p.add_argument('--origin',default='https://ad-astra.ghost.enterprises')
    p.add_argument('--live-url',required=True)
    p.add_argument('--sandbox-url',required=True)
    a=p.parse_args()
    a.directory.mkdir(mode=0o700,parents=True,exist_ok=True)
    names=['consumers.json','auth.env','live.env','sandbox.env']
    if any((a.directory/name).exists() for name in names):
        p.error('configuration exists; refusing to overwrite credentials')
    consumers=[]
    for name,url in [('live',a.live_url),('sandbox',a.sandbox_url)]:
        url=url.rstrip('/')
        consumers.append(dict(id=name,name=name.title(),secret=secrets.token_urlsafe(32),api_url=url,redirect_uri=url+'/AdAstra/Callback/'))
    values={'consumers.json':json.dumps(consumers,indent=2)+'\n',
            'auth.env':'export AD_ASTRA_ENCRYPTION_KEY='+shlex.quote(base64.b64encode(secrets.token_bytes(32)).decode())+'\n'}
    for c in consumers:
        env=dict(AD_ASTRA_IDENTITY_URL=a.origin.rstrip('/'),AD_ASTRA_CLIENT_ID=c['id'],AD_ASTRA_CLIENT_SECRET=c['secret'],AD_ASTRA_API_ORIGIN=c['api_url'])
        values[c['id']+'.env']=''.join('export '+k+'='+shlex.quote(v)+'\n' for k,v in env.items())
    for name,data in values.items():
        path=a.directory/name
        with path.open('x') as f:
            path.chmod(0o600)
            f.write(data)
    print('Created private config in '+str(a.directory))
    print('Bungie callback: '+a.origin.rstrip('/')+'/oauth/bungie/callback')


if __name__=='__main__':
    main()
