#!/usr/bin/env python3
"""Owned same-host transport for the unchanged repository recording helper."""
from pathlib import Path
import json
import subprocess
import sys
sys.path.insert(0,'/home/nickgregory/d1-visual-semantics-20261026/shared/tools')
import rpcs3_recording as recorder
CLIENT='d1-visual-semantics-objective-count001-client'
def command(self,arguments,**kwargs):
 assert self.host in ['owned-local-docker','nickgregory@a7950x'] and self.container==CLIENT
 forward=kwargs.get('input') is not None or kwargs.get('stdin') is not None
 command=['docker','exec',*(['-i'] if forward else [])]
 environment=json.loads(Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/nvidia-objective-count001/tools/P09-count-client-env007.json').read_text())
 for key,value in environment.items():command += ['-e',key+'='+value]
 return subprocess.run(command+[CLIENT,*arguments],check=True,timeout=kwargs.pop('timeout',45),**kwargs)
recorder.Remote.command=command
if __name__=='__main__':recorder.main()
