"""Actual-image, no-game preflight for the two owned495 displays."""

import hashlib
import importlib.util
import json
from pathlib import Path
import subprocess
import time


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/identity/paired-public-inspect495")
spec = importlib.util.spec_from_file_location("controller495", ROOT / "input/setup/control495.py")
control = importlib.util.module_from_spec(spec)
spec.loader.exec_module(control)

DEVICE_CHECK = r'''
import ctypes,hashlib,json,os,struct,subprocess
from pathlib import Path
import yaml
for p in ['/dev/nvidia0','/dev/nvidiactl','/dev/nvidia-modeset','/dev/nvidia-uvm','/dev/nvidia-uvm-tools']:
 assert Path(p).exists(),p
assert os.environ['XDG_CONFIG_HOME']=='/run/client'
assert Path('/usr/plugins/platforms').is_dir()
assert os.environ.get('DISPLAY')==':99'
os.environ['XDG_RUNTIME_DIR']='/tmp/runtime-root'
def sha(p):
 d=hashlib.sha256()
 with Path(p).open('rb')as f:
  for b in iter(lambda:f.read(1048576),b''):d.update(b)
 return d.hexdigest()
assert sha('/run/rpcs3')=='fe2b034f1315a1bb62523b91cf4f9fd8d81fdee1e04b03eca78029840087a12a'
assert sha('/run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf')=='81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c'
c=yaml.safe_load(Path('/run/client/rpcs3/config.yml').read_text())
assert c['Core']['PPU Decoder']==c['Core']['SPU Decoder']=='Recompiler (LLVM)'
assert c['Video']['Renderer']=='Vulkan'
assert c['Net']['DNS address']=='172.31.195.10'
assert '172.31.195.11' in c['Net']['IP swap list']
v=ctypes.CDLL('libvulkan.so.1')
class Info(ctypes.Structure):
 _fields_=[('sType',ctypes.c_uint32),('pNext',ctypes.c_void_p),('flags',ctypes.c_uint32),('app',ctypes.c_void_p),('layers',ctypes.c_uint32),('layerNames',ctypes.c_void_p),('extensions',ctypes.c_uint32),('extensionNames',ctypes.c_void_p)]
v.vkCreateInstance.argtypes=[ctypes.POINTER(Info),ctypes.c_void_p,ctypes.POINTER(ctypes.c_void_p)]
v.vkEnumeratePhysicalDevices.argtypes=[ctypes.c_void_p,ctypes.POINTER(ctypes.c_uint32),ctypes.POINTER(ctypes.c_void_p)]
v.vkGetPhysicalDeviceProperties.argtypes=[ctypes.c_void_p,ctypes.c_void_p]
v.vkDestroyInstance.argtypes=[ctypes.c_void_p,ctypes.c_void_p]
instance=ctypes.c_void_p();assert v.vkCreateInstance(ctypes.byref(Info(sType=1)),None,ctypes.byref(instance))==0
try:
 count=ctypes.c_uint32();assert v.vkEnumeratePhysicalDevices(instance,ctypes.byref(count),None)==0 and count.value>0
 devices=(ctypes.c_void_p*count.value)();assert v.vkEnumeratePhysicalDevices(instance,ctypes.byref(count),devices)==0
 names=[]
 for device in devices:
  properties=ctypes.create_string_buffer(4096);v.vkGetPhysicalDeviceProperties(device,properties)
  api,driver,vendor,device_id,kind=struct.unpack_from('=5I',properties.raw)
  if vendor==0x10de and kind==2:names.append(properties.raw[20:276].split(b'\0',1)[0].decode())
 assert names,'no discrete NVIDIA Vulkan device'
finally:v.vkDestroyInstance(instance,None)
print(json.dumps({'customfe2b':True,'physicalELF81d':True,'NVIDIA_nodes':5,'actual_Vulkan_discrete_NVIDIA':names,'config':'LLVM/LLVM/Vulkan','DNS':'172.31.195.10'}))
'''


def run(cid, command, label):
    result = subprocess.run(["docker", "exec", cid, *command], capture_output=True,
                            text=True, timeout=45)
    log = ROOT / "evidence" / (label + ".txt")
    with log.open("x") as stream:
        stream.write(result.stdout)
        stream.write(result.stderr)
    if result.returncode:
        raise RuntimeError(f"actual-image {label} failed; preserved {log}")
    return dict(command=command, exit=0, log=str(log),
                sha256=hashlib.sha256(log.read_bytes()).hexdigest())


def main():
    rows = []
    for role in ["subject", "observer"]:
        actual = control.metadata(role)
        assert actual["State"]["Running"]
        donor = json.loads((ROOT / f"input/donors/{role}-inspect.private.json").read_text())
        expected = dict(value.split("=", 1) for value in donor["Config"]["Env"])
        expected.update(XDG_CONFIG_HOME="/run/client", DISPLAY=":99", RPCS3_BIN="/run/rpcs3",
                        RPCS3_RUNTIME_LOG="/run/client/rpcs3/RPCS3.log")
        assert dict(value.split("=", 1) for value in actual["Config"]["Env"]) == expected
        assert actual["HostConfig"]["DeviceRequests"] == donor["HostConfig"]["DeviceRequests"]
        assert actual["HostConfig"]["Devices"] == donor["HostConfig"]["Devices"]
        cid = actual["Id"]
        checks = [run(cid, ["python3", "-c", DEVICE_CHECK], role + "-devices495"),
                  run(cid, ["nvidia-smi", "--query-gpu=name,memory.total,memory.used",
                            "--format=csv,noheader"], role + "-GPU495"),
                  run(cid, ["xdpyinfo"], role + "-display495"),
                  run(cid, ["python3", "/run/observer/read_assembly493.py", "--help"],
                      role + "-readerCLI495")]
        status = subprocess.check_output(["docker", "exec", cid, "python3",
                                          "/run/tools/rpcs3ctl.py", "status"], text=True)
        parsed = json.loads(status)
        assert not parsed.get("processes") and parsed.get("tracked_pid") is None
        rows.append(dict(role=role, checks=checks, full_donor_environment_preserved=True,
                         devices_and_GPU_request_preserved=True, native_not_started=True))
    test = ("/run/observer/repository/progress_logs/2026-10-26-visual-semantics/"
            "identity/paired-public-inspect436/test_assembly493.py")
    controls = run(control.metadata("observer")["Id"], ["python3", test, "-v"],
                   "reader-controls495")
    receipt = dict(finished=time.time(), clients=rows, controls=controls, no_native=True)
    with (ROOT / "evidence/preflight495.json").open("x") as output:
        json.dump(receipt, output, indent=2)
        output.write("\n")
    print(json.dumps(dict(actual_image_checks="PASS", clients=2,
                          reader_control_methods=6, native_started=False)))


if __name__ == "__main__":
    main()
