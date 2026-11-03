"""Read actual owned guest launch inputs before starting Destiny."""
import hashlib
import json
from pathlib import Path
import resource
import yaml
import PIL

profile = Path("/run/client/rpcs3/config.yml")
configuration = yaml.safe_load(profile.read_text())
binary = Path("/run/bin/rpcn34/rpcs3")
boot = Path("/run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf")
result = {"ppu": configuration["Core"]["PPU Decoder"], "spu": configuration["Core"]["SPU Decoder"],
          "renderer": configuration["Video"]["Renderer"], "stack": resource.getrlimit(resource.RLIMIT_STACK),
          "custom_binary_sha256": hashlib.sha256(binary.read_bytes()).hexdigest(),
          "boot_sha256": hashlib.sha256(boot.read_bytes()).hexdigest(), "PIL": PIL.__version__}
assert result["ppu"] == result["spu"] == "Recompiler (LLVM)"
assert result["renderer"] == "Vulkan" and result["stack"][0] == 67108864
assert result["custom_binary_sha256"] == "fe2b034f1315a1bb62523b91cf4f9fd8d81fdee1e04b03eca78029840087a12a"
assert result["boot_sha256"] == "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c"
print(json.dumps(result))
