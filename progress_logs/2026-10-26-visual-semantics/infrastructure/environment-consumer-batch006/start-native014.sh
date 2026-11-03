#!/bin/bash
set -euo pipefail
ulimit -s 65536
exec python3 /run/tools/rpcs3ctl.py start \
  --rpcs3 /run/bin/rpcn34/rpcs3 \
  --boot-path /run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf \
  --wait-pine 20
