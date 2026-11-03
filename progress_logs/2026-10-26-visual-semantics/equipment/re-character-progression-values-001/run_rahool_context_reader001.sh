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
    'scripts/rahool_context_reader001.py': '7ab7fcdec5fde3866ad0939f3de19f900d386c76ab90ae170c566bce71c6676c',
    'scripts/rahool-context-native-contract001.json': 'c82562efc0c4404aee048fbbc4bb771753fc51270f7b27cf4e9b165e11b765d2',
}
for path, digest in expected.items():
    assert hashlib.sha256(Path(path).read_bytes()).hexdigest() == digest, path
PY
exec python3 /run/scripts/rahool_context_reader001.py \
  --pid "$1" --start-ticks "$2" --guardian "$3" --current "$4" \
  --character 0x200000000ef35ec8 --output "$5" \
  --contract /run/scripts/rahool-context-native-contract001.json \
  --contract-sha256 c82562efc0c4404aee048fbbc4bb771753fc51270f7b27cf4e9b165e11b765d2
