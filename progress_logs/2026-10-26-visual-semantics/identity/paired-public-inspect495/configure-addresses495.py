"""Configure only the new owned server container's two SignOn NAT aliases."""

import ipaddress
import fcntl
from pathlib import Path
import socket
import struct


SERVER = "172.31.195.10"
ALIASES = ["172.31.195.11", "172.31.195.12"]


def main():
    if not Path("/.dockerenv").is_file():
        raise RuntimeError("owned Docker network namespace required")
    network = ipaddress.ip_network("172.31.195.0/24")
    # Linux SIOCGIFADDR/SIOCSIFADDR/SIOCSIFNETMASK operate only inside this
    # explicitly owned container namespace. The image has no ip executable.
    with socket.socket(socket.AF_INET, socket.SOCK_DGRAM) as control:
        def address(interface):
            request = struct.pack("256s", interface.encode())
            answer = fcntl.ioctl(control.fileno(), 0x8915, request)
            return socket.inet_ntoa(answer[20:24])

        if address("eth0") != SERVER:
            raise RuntimeError("new495 server address does not match this namespace")
        for index, alias in enumerate(ALIASES, start=1):
            if ipaddress.ip_address(alias) not in network:
                raise RuntimeError("foreign alias")
            interface = f"eth0:{index}"
            for operation, value in [(0x8916, alias), (0x891C, "255.255.255.0")]:
                request = struct.pack("16sH2x4s8x", interface.encode(), socket.AF_INET,
                                      socket.inet_aton(value))
                fcntl.ioctl(control.fileno(), operation, request)
            if address(interface) != alias:
                raise RuntimeError("owned alias verification failed")


if __name__ == "__main__":
    main()
