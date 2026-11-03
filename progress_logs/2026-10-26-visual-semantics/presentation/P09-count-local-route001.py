#!/usr/bin/env python3
"""Owned same-host transport for the unchanged standard route implementation."""
import subprocess
import sys

sys.path.insert(0, '/home/nickgregory/d1-visual-semantics-20261026/shared/tools')
import rpcs3_mission_route as route

CLIENT = 'd1-visual-semantics-objective-count001-client'


def local_command(self, arguments, **kwargs):
    assert self.host == 'owned-local-docker' and self.container == CLIENT
    forward_stdin = kwargs.get('input') is not None or kwargs.get('stdin') is not None
    command = ['docker', 'exec', *(['-i'] if forward_stdin else []),
               '-e', f'DISPLAY={self.display}', '-e', 'XDG_CONFIG_HOME=/run/client',
               '-e', 'RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log', '-e', 'PYTHONPATH=/run/tools', CLIENT, *arguments]
    return subprocess.run(command, check=True, timeout=kwargs.pop('timeout', 45), **kwargs)


def local_ocr(remote, path):
    assert remote.host == 'owned-local-docker' and remote.container == CLIENT
    result = subprocess.run(['tesseract', str(path), 'stdout', '--psm', '11'],
                            capture_output=True, check=True, timeout=25)
    return result.stdout.decode(errors='replace')


if __name__ == '__main__':
    # No selector, scene, identity, physics, readback, liveness, write-journal or
    # route behavior is replaced. Only SSH transport and same-host OCR change.
    route.Remote.command = local_command
    route.ocr = local_ocr
    raise SystemExit(route.main())
