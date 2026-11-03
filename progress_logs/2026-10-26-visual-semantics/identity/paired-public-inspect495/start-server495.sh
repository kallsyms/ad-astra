#!/bin/bash
set -euo pipefail
# New495 setup derived from tracked063, with explicit current shared admission.
# This is not a byte-exact reconstruction of the unavailable071 shell script.
python3 /run/configure-addresses495.py
test -x /run/server492
test -f /run/working.sqlite
exec /run/server492 serve -insecure-local-auth -shared-tower \
 -local-account-bindings /run/bindings.json -seed none -db /run/working.sqlite \
 -http 0.0.0.0:8080 -https 0.0.0.0:8443 \
 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key \
 -bap-main 172.31.195.10:10000 -bap-activity 172.31.195.10:30001 \
 -stun 172.31.195.11:3478,172.31.195.11:3074 -stun-alternate-ip 172.31.195.12 \
 -world-udp 172.31.195.10:3074 -content-base-url http://172.31.195.10:8080/retail/v1 \
 -trace-dir /run/active-traces495 -metrics '' -changelog-git-dir '' -log-level debug \
 > /run/active-stdout495.log 2>&1
