#!/bin/bash
set -euo pipefail
ulimit -s 65536
cd /run
export XDG_RUNTIME_DIR=/tmp/runtime-root
exec python3 /run/tools/rpcs3ctl.py start --rpcs3 /run/rpcs3 \
 --boot-path /run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf \
 --extra-arg=--config --extra-arg=/run/client/rpcs3/config.yml \
 --wait-pine 30 --log /run/evidence/stdout495.log
