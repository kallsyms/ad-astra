"""Run inside each owned display container before native boot."""
import ctypes as c
import hashlib
import json
from pathlib import Path
import socket
import urllib.request
import yaml

document = yaml.safe_load(Path('/run/client/rpcs3/config.yml').read_text())
assert document['Net']['DNS address'] == '172.30.186.10'
assert document['Core']['PPU Decoder'] == document['Core']['SPU Decoder'] == 'Recompiler (LLVM)'
assert document['Video']['Renderer'] == 'Vulkan'
vulkan = c.CDLL('libvulkan.so.1')
instance = c.c_void_p()
create = (c.c_uint32*16)()
create[0] = 1
vulkan.vkCreateInstance.argtypes = [c.c_void_p, c.c_void_p, c.POINTER(c.c_void_p)]
result = vulkan.vkCreateInstance(c.byref(create), None, c.byref(instance))
assert result == 0, ('vkCreateInstance', result)
count = c.c_uint32()
vulkan.vkEnumeratePhysicalDevices.argtypes = [c.c_void_p, c.POINTER(c.c_uint32), c.c_void_p]
assert vulkan.vkEnumeratePhysicalDevices(instance, c.byref(count), None) == 0 and count.value
devices = (c.c_void_p*count.value)()
assert vulkan.vkEnumeratePhysicalDevices(instance, c.byref(count), devices) == 0
vulkan.vkGetPhysicalDeviceProperties.argtypes = [c.c_void_p, c.c_void_p]
names = []
for device in devices:
    raw = c.create_string_buffer(4096)
    vulkan.vkGetPhysicalDeviceProperties(device, raw)
    names.append(raw.raw[20:276].split(b'\0')[0].decode())
assert any('NVIDIA' in name for name in names), names
listeners = []
for port in [8080, 8443, 10000, 30001]:
    with socket.create_connection(('172.30.186.10', port), timeout=3):
        listeners.append(port)
request = urllib.request.Request('http://172.30.186.10:8080/SignOn', data=b'', method='POST')
response = urllib.request.urlopen(request, timeout=3)
body = response.read()
assert response.status == 200 and body
out = dict(vulkan=names, listeners=listeners, signon_status=response.status,
           signon_response_sha256=hashlib.sha256(body).hexdigest(), LLVM=True,
           DNS='172.30.186.10', profile_sha256=hashlib.sha256(Path('/run/client/rpcs3/rpcn.yml').read_bytes()).hexdigest())
Path('/run/evidence/preflight132.json').write_text(json.dumps(out, indent=2)+'\n')
print(json.dumps(out))
