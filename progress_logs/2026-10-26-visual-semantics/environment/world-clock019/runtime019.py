"""One environment for every owned ENV234 entry/control/read subprocess."""
import os
from pathlib import Path

ROOT = Path('/run/world-clock019/evidence/world-clock019')
BUNDLE = ROOT / 'bundle'
TOOLS = BUNDLE / 'tools'
VALUES = {
    'XDG_CONFIG_HOME': '/run/client', 'DISPLAY': ':99',
    'RPCS3_RUNTIME_LOG': '/run/client/rpcs3/RPCS3.log',
    'QT_QPA_PLATFORM_PLUGIN_PATH': '/usr/plugins/platforms',
    'RPCS3_BIN': '/run/bin/rpcn34/rpcs3',
    'PULSE_SERVER': 'unix:/run/world-clock019/pulse/native',
}


def environment():
    return dict(os.environ, **VALUES)


def apply():
    os.environ.update(VALUES)
