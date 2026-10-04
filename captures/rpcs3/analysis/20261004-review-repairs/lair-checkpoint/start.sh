#!/bin/sh
set -eu
sleep 3
cd /run/server
exec /run/d1-v2-server serve \
 -rpcn-public-key /run/server/rpcn-public.pem \
 -db /run/server/native-review-fixes-20261004-lair.sqlite \
 -http 0.0.0.0:8080 -https 0.0.0.0:8443 \
 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key \
 -bap-main 172.29.26.10:10000 -bap-activity 172.29.26.10:30001 \
 -stun 172.29.26.11:3478,172.29.26.11:3074 -stun-alternate-ip 172.29.26.12 \
 -world-udp 172.29.26.10:3074 \
 -content-base-url http://172.29.26.10:8080/retail/v1 \
 -trace-dir /run/server/native-review-fixes-20261004-lair-traces \
 -shared-tower -seed none -metrics '' -changelog-git-dir ''
