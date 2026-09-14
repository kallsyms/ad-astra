#!/usr/bin/env python3
"""Call a Destiny or Sandbox API. Bearers come from AD_ASTRA_ACCESS_TOKEN."""
import argparse
import json
import os
from pathlib import Path
import urllib.parse
import urllib.request


def request_json(url, body=None, *, timeout=30):
    parsed = urllib.parse.urlsplit(url)
    if parsed.scheme != 'https' and not (parsed.scheme == 'http' and parsed.hostname in ('localhost', '127.0.0.1', '::1')):
        raise ValueError('use HTTPS or a loopback SSH tunnel for authenticated APIs')
    headers = {'Content-Type': 'application/json'}
    token = os.environ.get('AD_ASTRA_ACCESS_TOKEN', '')
    if token:
        headers['Authorization'] = 'Bearer ' + token
    elif body is not None or parsed.path.startswith('/Sandbox/'):
        raise ValueError('set AD_ASTRA_ACCESS_TOKEN using an OAuth token from the account UI')
    class NoRedirect(urllib.request.HTTPRedirectHandler):
        def redirect_request(self, req, fp, code, msg, headers, newurl):
            return None
    req = urllib.request.Request(url, data=None if body is None else json.dumps(body).encode(), headers=headers)
    with urllib.request.build_opener(NoRedirect()).open(req, timeout=timeout) as response:
        return json.load(response)


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('url')
    p.add_argument('--body', type=Path, help='JSON file to POST; otherwise GET')
    a = p.parse_args()
    print(json.dumps(request_json(a.url, None if a.body is None else json.loads(a.body.read_text())), indent=2))


if __name__ == '__main__':
    main()
