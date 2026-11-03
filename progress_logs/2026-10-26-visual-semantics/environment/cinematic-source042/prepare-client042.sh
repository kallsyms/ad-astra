#!/bin/bash
set -euo pipefail
ulimit -s 65536
Xvfb :99 -screen 0 1280x720x24 -nolisten tcp >/run/evidence/setup/xvfb042.log 2>&1 &
for i in {1..30}; do xdpyinfo >/dev/null 2>&1 && break; sleep .2; done
matchbox-window-manager -use_titlebar no >/run/evidence/setup/wm042.log 2>&1 &
python3 -c 'import PIL,yaml'
python3 /run/tools/rpcs3ctl.py enable-ipc >/run/evidence/setup/ipc042.json
python3 /run/tools/rpcs3ctl.py network --dns 127.0.0.11 --d1-server-ip 172.30.234.10 --d1-stun-ip 172.30.234.11 >/run/evidence/setup/network042.json
exec sleep infinity
