"""Actual owned-image file/output canaries before starting RPCS3."""
import hashlib
import json
import os
from pathlib import Path

root = Path("/run")
elf = root / "client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf"
checks = {
    "boot_elf_readable": elf.is_file() and os.access(elf, os.R_OK),
    "binary_sha256": hashlib.sha256((root / "rpcs3").read_bytes()).hexdigest(),
    "qt_plugin": (Path(os.environ["QT_QPA_PLATFORM_PLUGIN_PATH"]) / "libqxcb.so").is_file(),
    "uid": os.getuid(),
    "icd": Path("/etc/vulkan/icd.d/nvidia_icd.json").is_file(),
}
for name in ["evidence/setup001", "evidence/client001", "client/rpcs3", "cache"]:
    path = root / name / ".owned-write-canary003"
    assert not path.exists()
    with path.open("xb") as output:
        output.write(b"a")
        output.flush()
        os.fsync(output.fileno())
    with path.open("ab") as output:
        output.write(b"b")
        output.flush()
        os.fsync(output.fileno())
    assert path.read_bytes() == b"ab"
    path.unlink()
    checks[name] = True
assert checks["boot_elf_readable"] and checks["qt_plugin"] and checks["icd"]
assert checks["binary_sha256"] == "fe2b034f1315a1bb62523b91cf4f9fd8d81fdee1e04b03eca78029840087a12a"
(root / "evidence/setup001/preflight003.json").write_text(json.dumps(checks, indent=2) + "\n")
