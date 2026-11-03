#!/bin/bash
set -euo pipefail
ulimit -s 65536
mkdir -p /etc/vulkan/icd.d
cp /run/nvidia_icd.json /etc/vulkan/icd.d/nvidia_icd.json
export XDG_CONFIG_HOME=/run/client
export DISPLAY=:99
export QT_QPA_PLATFORM_PLUGIN_PATH=/usr/plugins/platforms
CLIENT_DIR=/run/evidence/emblem-display001/client
mkdir -p "$CLIENT_DIR" /run/tmp /run/shots
test ! -e "$CLIENT_DIR/xvfb.log"
Xvfb :99 -screen 0 1280x720x24 -nolisten tcp >"$CLIENT_DIR/xvfb.log" 2>&1 &
for i in {1..30}; do xdpyinfo >/dev/null 2>&1 && break; sleep .2; done
matchbox-window-manager -use_titlebar no >"$CLIENT_DIR/wm.log" 2>&1 &
python3 -c 'import PIL,yaml'
python3 /run/tools/rpcs3ctl.py discover >"$CLIENT_DIR/discover.json"
python3 /run/tools/rpcs3ctl.py status >"$CLIENT_DIR/preboot-status.json"
exec sleep infinity
