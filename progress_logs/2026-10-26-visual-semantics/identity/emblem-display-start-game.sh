#!/bin/bash
set -euo pipefail
export XDG_CONFIG_HOME=/run/client
export DISPLAY=:99
export QT_QPA_PLATFORM_PLUGIN_PATH=/usr/plugins/platforms
cd /run
python3 /run/tools/rpcs3ctl.py status
python3 /run/tools/rpcs3ctl.py start \
  --rpcs3 /run/bin/rpcn34/rpcs3 \
  --boot-path /run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf \
  --wait-pine 30 --log /run/evidence/emblem-display001/client/client-stdout.log
