# Client Patching

This note lists current patching techniques that are still useful. Historical
force/marker patch experiments from the old Stage20 investigation were removed
from the live reference set.

## Current Policy

- Prefer server/protocol fixes over client force patches.
- Keep runtime/client patches structural: trust local certs, allow local
  manifest/auth flows, or avoid local networking conflicts.
- Use marker patches only for narrow diagnostics that preserve original control
  flow.
- Do not resurrect old bootflow force/skip patches unless explicitly comparing
  against a historical checkpoint.

## PS3 Installed EBOOT Patching

For the physical PS3 on Evilnat PEX, the working SELF patching path is
documented in `notes/ps3-eboot-self-patching.md`.

Current practical points:

- Patch the installed updated `EBOOT.BIN`, not the stale beta-era binary.
- Preserve the original SELF container shape and use the console klicense/rap
  path described in that note.
- The known working method is in-place encrypted SELF patching; simple
  `make_fself`/`make_self_npdrm` outputs failed on this setup.

## RPCS3 1.24 Bootstrap Patching

The current updated-client helper is:

```sh
python3 tools/patch_eboot_124_bootstrap.py --help
```

It patches the 1.24/Taken King ELF used for local RPCS3 replay work. Current
uses include local SignOn routing/trust, Demonware auth bypass, and local
manifest acceptance. Keep generated ELF names explicit so clean and patched
builds remain distinguishable.

`--patch-content-verification-skip` changes the 1.24 bootflow gate at
`0x00363154` from conditional to unconditional, but RPCS3 runtime verification
showed it does not remove the visible "Verifying Content" wait. Treat this as a
failed/diagnostic hook, not a working speed patch. See
`progress_logs/2026-05-29-content-verification-skip.md` before generating new
PS3 or RPCS3 binaries from it.

## Low Local UDP Bind Patches

The old local beta/RPCS3 bring-up found two PS3 client bind paths that can use
privileged ports on macOS:

- Demonware game socket originally binds local UDP `3074`.
- A voice-adjacent path initializes `1000`/`1001` and binds the second value.

For old local runs using `tools/patch_eboot.py`, the useful replacements were:

```text
Demonware game socket -> UDP 10001
voice-adjacent socket -> UDP 10002
```

These are infrastructure patches only. They should not be mixed up with
protocol progress, and they are less central now that the current work is based
on the updated 1.24 binary and real PS3 captures.

## TLS / CA Patch

For capture and local SignOn MITM work, either embed the test CA or disable the
specific validation path needed for the target binary. The physical PS3 capture
workflow uses:

```sh
python3 tools/ps3_capture_mitm.py --help
python3 tools/ps3_capture_patch_elf.py --help
python3 tools/ps3_self_patch_in_place.py --help
```

Do not wildcard-hijack all `*.signon.*` DNS during physical capture; leave
`stun*.signon.*` upstream unless deliberately testing NAT behavior. See
`notes/network-observations.md`.
