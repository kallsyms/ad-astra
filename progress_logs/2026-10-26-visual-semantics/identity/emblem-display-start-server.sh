#!/bin/bash
set -euo pipefail
export TMPDIR=/tmp
export SQLITE_TMPDIR=/tmp
python3 /run/configure_addresses.py 172.30.231.11 172.30.231.12
cd /run/server
TRACE_DIR=/run/evidence/emblem-display001/server/traces
test -f /run/server/emblem-display001/server.sqlite
test ! -e /run/experiment/display-emblem.json
test ! -e "$TRACE_DIR"
mkdir -p "$TRACE_DIR"
exec /run/bin/emblem-display001/d1-v2-server serve \
  -insecure-local-auth -db /run/server/emblem-display001/server.sqlite \
  -http 0.0.0.0:8080 -https 0.0.0.0:8443 \
  -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key \
  -bap-main 172.30.231.10:10000 -bap-activity 172.30.231.10:30001 \
  -stun 172.30.231.11:3478,172.30.231.11:3074 -stun-alternate-ip 172.30.231.12 \
  -world-udp 172.30.231.10:3074 \
  -content-base-url http://172.30.231.10:8080/retail/v1 \
  -trace-dir "$TRACE_DIR" -seed none -metrics "" -changelog-git-dir ""
