"""Read the actual container's Vulkan devices without an optional vulkaninfo CLI."""

import ctypes
import json
import struct


class InstanceCreateInfo(ctypes.Structure):
    _fields_ = [
        ('sType', ctypes.c_uint32),
        ('pNext', ctypes.c_void_p),
        ('flags', ctypes.c_uint32),
        ('pApplicationInfo', ctypes.c_void_p),
        ('enabledLayerCount', ctypes.c_uint32),
        ('ppEnabledLayerNames', ctypes.c_void_p),
        ('enabledExtensionCount', ctypes.c_uint32),
        ('ppEnabledExtensionNames', ctypes.c_void_p),
    ]


def main():
    library = ctypes.CDLL('libvulkan.so.1')
    library.vkCreateInstance.argtypes = [ctypes.POINTER(InstanceCreateInfo), ctypes.c_void_p,
                                       ctypes.POINTER(ctypes.c_void_p)]
    library.vkEnumeratePhysicalDevices.argtypes = [ctypes.c_void_p, ctypes.POINTER(ctypes.c_uint32),
                                                  ctypes.POINTER(ctypes.c_void_p)]
    library.vkGetPhysicalDeviceProperties.argtypes = [ctypes.c_void_p, ctypes.c_void_p]
    library.vkDestroyInstance.argtypes = [ctypes.c_void_p, ctypes.c_void_p]
    instance = ctypes.c_void_p()
    info = InstanceCreateInfo(sType=1)
    result = library.vkCreateInstance(ctypes.byref(info), None, ctypes.byref(instance))
    assert result == 0 and instance.value, result
    try:
        count = ctypes.c_uint32()
        assert library.vkEnumeratePhysicalDevices(instance, ctypes.byref(count), None) == 0
        assert 0 < count.value <= 16
        handles = (ctypes.c_void_p * count.value)()
        assert library.vkEnumeratePhysicalDevices(instance, ctypes.byref(count), handles) == 0
        devices = []
        for handle in handles:
            properties = ctypes.create_string_buffer(4096)
            library.vkGetPhysicalDeviceProperties(handle, properties)
            api, driver, vendor, device, kind = struct.unpack_from('=IIIII', properties.raw)
            name = properties.raw[20:276].split(b'\0', 1)[0].decode()
            devices.append({'name': name, 'vendor_id': vendor, 'device_id': device,
                            'device_type': kind, 'api_version': api, 'driver_version': driver})
        assert any(device['vendor_id'] == 0x10DE for device in devices)
        print(json.dumps({'Vulkan_instance_created': True, 'devices': devices,
                          'scope': 'Actual loader/device availability only; no RPCS3 boot or game rendering claim.'}))
    finally:
        library.vkDestroyInstance(instance, None)


if __name__ == '__main__':
    main()
