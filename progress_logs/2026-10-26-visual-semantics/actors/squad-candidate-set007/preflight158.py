"""Read-only target-image imports, Vulkan enumeration, and immutable inputs."""
import ctypes as c
import hashlib
import json
from pathlib import Path
import resource
import yaml

import rpcs3ctl
import rpcs3_memory
import rpcs3_mission_target
import rpcs3_vitality_assist
import read_candidate137

class InstanceInfo(c.Structure):
    _fields_ = [('sType', c.c_uint32), ('pNext', c.c_void_p), ('flags', c.c_uint32),
                ('application', c.c_void_p), ('layerCount', c.c_uint32),
                ('layers', c.c_void_p), ('extensionCount', c.c_uint32), ('extensions', c.c_void_p)]

v = c.CDLL('libvulkan.so.1')
v.vkCreateInstance.argtypes = [c.POINTER(InstanceInfo), c.c_void_p, c.POINTER(c.c_void_p)]
v.vkCreateInstance.restype = c.c_int32
instance = c.c_void_p()
result = v.vkCreateInstance(c.byref(InstanceInfo(sType=1)), None, c.byref(instance))
if result:
    raise RuntimeError('actual Vulkan instance failed: ' + str(result))
try:
    v.vkEnumeratePhysicalDevices.argtypes = [c.c_void_p, c.POINTER(c.c_uint32), c.c_void_p]
    v.vkEnumeratePhysicalDevices.restype = c.c_int32
    count = c.c_uint32()
    if v.vkEnumeratePhysicalDevices(instance, c.byref(count), None):
        raise RuntimeError('actual Vulkan count failed')
    devices = (c.c_void_p * count.value)()
    if v.vkEnumeratePhysicalDevices(instance, c.byref(count), devices):
        raise RuntimeError('actual Vulkan list failed')
    v.vkGetPhysicalDeviceProperties.argtypes = [c.c_void_p, c.c_void_p]
    names = []
    for device in devices:
        properties = c.create_string_buffer(4096)
        v.vkGetPhysicalDeviceProperties(device, properties)
        names.append(properties.raw[20:276].split(bytes([0]), 1)[0].decode())
    if 'NVIDIA GeForce RTX 2060 SUPER' not in names:
        raise RuntimeError('expected actual host GPU absent: ' + repr(names))
finally:
    v.vkDestroyInstance.argtypes = [c.c_void_p, c.c_void_p]
    v.vkDestroyInstance(instance, None)

config = yaml.safe_load(Path('/run/client/rpcs3/config.yml').read_text())
assert config['Core']['PPU Decoder'] == config['Core']['SPU Decoder'] == 'Recompiler (LLVM)'
assert config['Video']['Renderer'] == 'Vulkan'
assert config['Audio']['Renderer'] == 'Null'
assert config['Net']['DNS address'] == '172.30.185.10'
assert resource.getrlimit(resource.RLIMIT_STACK)[0] == 65536 * 1024
hashes = {}
for path, expected in [('/run/rpcs3', 'fe2b034f1315a1bb62523b91cf4f9fd8d81fdee1e04b03eca78029840087a12a'),
                       ('/run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf', '81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c')]:
    hashes[path] = hashlib.sha256(Path(path).read_bytes()).hexdigest()
    if hashes[path] != expected:
        raise RuntimeError('immutable input mismatch: ' + path)
print(json.dumps(dict(status='PASS', Vulkan_devices=names, imports=True, stack_bytes=resource.getrlimit(resource.RLIMIT_STACK)[0], hashes=hashes, audio='private unchanged Null')))
