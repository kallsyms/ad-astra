#!/usr/bin/env python3
"""Enumerate the actual Vulkan physical device before the owned game boot."""
import ctypes as c
import json


class Application(c.Structure):
    _fields_ = [('sType', c.c_uint32), ('pNext', c.c_void_p),
                ('name', c.c_char_p), ('version', c.c_uint32),
                ('engine', c.c_char_p), ('engineVersion', c.c_uint32),
                ('apiVersion', c.c_uint32)]


class InstanceInfo(c.Structure):
    _fields_ = [('sType', c.c_uint32), ('pNext', c.c_void_p),
                ('flags', c.c_uint32), ('application', c.POINTER(Application)),
                ('layers', c.c_uint32), ('layerNames', c.c_void_p),
                ('extensions', c.c_uint32), ('extensionNames', c.c_void_p)]


vk = c.CDLL('libvulkan.so.1')
vk.vkCreateInstance.argtypes = [c.POINTER(InstanceInfo), c.c_void_p, c.POINTER(c.c_void_p)]
vk.vkEnumeratePhysicalDevices.argtypes = [c.c_void_p, c.POINTER(c.c_uint32), c.c_void_p]
vk.vkGetPhysicalDeviceProperties.argtypes = [c.c_void_p, c.c_void_p]
vk.vkDestroyInstance.argtypes = [c.c_void_p, c.c_void_p]
app = Application(0, None, b'PublicSlots preflight', 1, None, 0, 1 << 22)
info = InstanceInfo(1, None, 0, c.pointer(app), 0, None, 0, None)
instance = c.c_void_p()
assert vk.vkCreateInstance(c.byref(info), None, c.byref(instance)) == 0
try:
    count = c.c_uint32()
    assert vk.vkEnumeratePhysicalDevices(instance, c.byref(count), None) == 0
    devices = (c.c_void_p * count.value)()
    assert vk.vkEnumeratePhysicalDevices(instance, c.byref(count), devices) == 0
    result = []
    for device in devices:
        properties = c.create_string_buffer(4096)
        vk.vkGetPhysicalDeviceProperties(device, properties)
        header = (c.c_uint32 * 5).from_buffer(properties)
        result.append({'vendor_id': header[2], 'device_id': header[3],
                       'device_type': header[4],
                       'name': properties.raw[20:276].split(b'\0', 1)[0].decode()})
    assert any(device['vendor_id'] == 0x10DE and device['device_type'] == 2 for device in result)
    print(json.dumps({'devices': result, 'NVIDIA_discrete_device_present': True}))
finally:
    vk.vkDestroyInstance(instance, None)
