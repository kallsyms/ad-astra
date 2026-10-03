#!/bin/sh
set -eu
sleep 15
cd /run/server/native-lair-ac-empty
. /run/server/auth/auth.env
. /run/server/auth/game.env
/run/server/ad-astra-auth -listen 127.0.0.1:8090 -origin http://127.0.0.1:8090 -db /run/server/auth/auth.sqlite -consumers /run/server/auth/consumers.json -metrics "" >/run/server/auth/service.log 2>&1 &
exec /run/d1-v2-server serve -rpcn-public-key /run/server/rpcn-public.pem -db /run/server/native-lair-ac-20261003.sqlite -http 0.0.0.0:8080 -https 0.0.0.0:8443 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key -bap-main 172.29.26.10:10000 -bap-activity 172.29.26.10:30001 -stun 172.29.26.11:3478,172.29.26.11:3074 -stun-alternate-ip 172.29.26.12 -world-udp 172.29.26.10:3074 -content-base-url http://172.29.26.10:8080/retail/v1 -trace-dir /run/server/native-lair-ac-20261003-traces -shared-tower -sandbox -identity-url http://127.0.0.1:8090 -identity-client-id validation -api-origin http://127.0.0.1:8080 -seed none -metrics '' -changelog-git-dir ''
