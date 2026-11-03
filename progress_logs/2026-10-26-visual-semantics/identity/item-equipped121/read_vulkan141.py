#!/usr/bin/env python3
"""Enumerate actual guest Vulkan devices without starting or accessing Destiny."""
import ctypes as c
import json


class Application(c.Structure):
    _fields_ = [('type', c.c_uint32), ('next', c.c_void_p), ('name', c.c_char_p),
                ('version', c.c_uint32), ('engine', c.c_char_p),
                ('engine_version', c.c_uint32), ('api_version', c.c_uint32)]


class InstanceInfo(c.Structure):
    _fields_ = [('type', c.c_uint32), ('next', c.c_void_p), ('flags', c.c_uint32),
                ('application', c.POINTER(Application)), ('layer_count', c.c_uint32),
                ('layers', c.c_void_p), ('extension_count', c.c_uint32),
                ('extensions', c.c_void_p)]


vk = c.CDLL('libvulkan.so.1')
vk.vkCreateInstance.argtypes = [c.POINTER(InstanceInfo), c.c_void_p, c.POINTER(c.c_void_p)]
vk.vkCreateInstance.restype = c.c_int
vk.vkEnumeratePhysicalDevices.argtypes = [c.c_void_p, c.POINTER(c.c_uint32), c.c_void_p]
vk.vkEnumeratePhysicalDevices.restype = c.c_int
vk.vkGetPhysicalDeviceProperties.argtypes = [c.c_void_p, c.c_void_p]
vk.vkGetPhysicalDeviceProperties.restype = None
vk.vkDestroyInstance.argtypes = [c.c_void_p, c.c_void_p]
vk.vkDestroyInstance.restype = None
application = Application(0, None, b'Equip121Preflight', 0, b'preflight', 0, 1 << 22)
info = InstanceInfo(1, None, 0, c.pointer(application), 0, None, 0, None)
instance = c.c_void_p()
assert vk.vkCreateInstance(c.byref(info), None, c.byref(instance)) == 0
try:
    count = c.c_uint32()
    assert vk.vkEnumeratePhysicalDevices(instance, c.byref(count), None) == 0
    assert 0 < count.value <= 8
    handles = (c.c_void_p * count.value)()
    assert vk.vkEnumeratePhysicalDevices(instance, c.byref(count), handles) == 0
    devices = []
    for handle in handles:
        properties = c.create_string_buffer(4096)
        vk.vkGetPhysicalDeviceProperties(handle, properties)
        words = c.cast(properties, c.POINTER(c.c_uint32))
        name = properties.raw[20:276].split(b'\0', 1)[0].decode()
        devices.append(dict(name=name, vendor_id=words[2], device_id=words[3]))
    assert any(device['vendor_id'] == 0x10de for device in devices)
    print(json.dumps(dict(status='actual NVIDIA Vulkan device enumerated', devices=devices)))
finally:
    vk.vkDestroyInstance(instance, None)
