#!/bin/bash
set -euo pipefail
export TMPDIR=/tmp SQLITE_TMPDIR=/tmp
test ! -e /run/server/environment-probe-request.json
test ! -e /run/server/environment-cinematic203-entry.json
test ! -e /run/evidence/server/traces-run-001
mkdir /run/evidence/server/traces-run-001
python3 /run/configure_addresses.py 172.30.234.11 172.30.234.12
exec /run/bin/d1-v2-revision048 serve -insecure-local-auth -changelog-git-dir "" \
 -local-account-bindings /run/server/bindings048.json -db /run/server/revision048.sqlite -seed none \
 -http 0.0.0.0:8080 -https 0.0.0.0:8443 \
 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key \
 -bap-main 172.30.234.10:10000 -bap-activity 172.30.234.10:30001 \
 -stun 172.30.234.11:3478,172.30.234.11:3074 -stun-alternate-ip 172.30.234.12 \
 -world-udp 172.30.234.10:3074 -content-base-url http://172.30.234.10:8080/retail/v1 \
 -trace-dir /run/evidence/server/traces-run-001 -metrics "" \
 > /run/evidence/server/stdout.log 2>&1
