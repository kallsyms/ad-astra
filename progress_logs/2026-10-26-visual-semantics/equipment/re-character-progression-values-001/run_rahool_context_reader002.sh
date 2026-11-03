#!/bin/bash
set -euo pipefail
test "$#" -eq 5
export PYTHONDONTWRITEBYTECODE=1
export XDG_CONFIG_HOME=/run/client
export RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log
cd /run
python3 - <<'PY'
from pathlib import Path
import hashlib
expected = {
    'scripts/rahool_context_reader002.py': 'eb5a2c5c17ac5e7876a310821f208531a3f9f86e50c9303b86ebea3bb8df2d8a',
    'scripts/rahool-context-native-contract002.json': 'f62c48fb3278cf2b7b363b7642bb3b99968fbbeab251b917c70878385ac0f0b2',
}
for path, digest in expected.items():
    assert hashlib.sha256(Path(path).read_bytes()).hexdigest() == digest, path
PY
exec python3 /run/scripts/rahool_context_reader002.py \
  --pid "$1" --start-ticks "$2" --guardian "$3" --current "$4" \
  --character 0x200000000ef35ec8 --output "$5" \
  --contract /run/scripts/rahool-context-native-contract002.json \
  --contract-sha256 f62c48fb3278cf2b7b363b7642bb3b99968fbbeab251b917c70878385ac0f0b2
