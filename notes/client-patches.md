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

## Narrow 1.24 Taken King Compatibility Patch

For preservation testing by an owner of Taken King content whose RPCS3 profile
does not contain the original add-on RAP/license material,
`tools/patch_eboot.py --patch-world-transition-dlc-rejection` applies two
bounded changes. The first changes the world-transition rejection branch at
VA `0x0036ea24`:

```text
41 82 00 1c    beq 0x0036ea40
48 00 00 1c    b   0x0036ea40
```

The second hooks the common runtime-unlock check at VA `0x00c5be34` and uses
an otherwise-zero code cave at `0x010d8ec0`. It returns true only for operand
`0x138b`, the local account-offer requirement for The Taken King, and branches
back to the unmodified evaluator for every other operand. This covers both the
outer DLC branch and the same TTK operand in the later activity requirement
expression without admitting unrelated offers or progression flags.

The patch does not change the server-selected activity, Director selection,
world state, scalar/rank predicate, possibility predicate, non-TTK
requirements, or completed-transition identity checks. Always generate and
retain a patch manifest; the validated combined manifest is
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.rawmanifest.ttk-license-bypass-20260816.patches.json`.

This is an owned-content compatibility workaround, not a generic server-side
entitlement implementation. Do not combine it with permission bypasses when
the purpose is to diagnose the next real admission boundary.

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

For RPCS3 with the original NPUB31202 01.24 executable, use the standalone
[runtime certificate patch](../patches/destiny/README.md). Import it through
Game Patches to apply the two-instruction callback bypass without modifying
the installed EBOOT. Network redirection remains separately configured.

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

For the capture CA patch plus local P2P session-key logging, use
`ps3_capture_patch_elf.py --ca-cert ... --p2p-keylog`. Build, retrieval,
record format, current addresses, and validation limits are in
[PS3 P2P key logging](ps3-p2p-keylog.md). The September 11 combined patch
has exact-image synthetic instruction execution and SELF round-trip
validation. Two HDD0-path builds survived live peer sessions but could not
create the log; the corrected HDD1-syscache build is installed and awaits a
post-relaunch peer session.
