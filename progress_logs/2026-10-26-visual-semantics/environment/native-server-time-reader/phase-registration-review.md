# Bounded phase-helper registration check — 2026-10-26

This is static support only. It does not establish a period argument, daylight
consumer or other visible effect.

The [aligned ELF search](phase-registration-address-search.json) verified the
qualified boot ELF SHA256 `81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`.
The only aligned pointer to code `002fc8f0` is descriptor `01854058`, containing
the code address followed by TOC `01891798`. Its only aligned pointer occurs at
`013e7e50`. The [bounded adjacent-word inspection](phase-registration-array-bounds.json)
places that entry at index 88 of 169 contiguous descriptors beginning
`013e7cf0`; this layout alone does not assign a semantic registry name.

[Read-only Ghidra references](phase-registration-refs.json) independently confirm
those two data links against the exact existing `EBOOT.1.24.elf` program
SHA256 `c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.
The existing project contains no references to the table entry or base. No
analysis, function creation, rename, guest invocation or project mutation was
performed. The shared lease was released after this bounded check.

The [artifact manifest](phase-registration-manifest.json) retains hashes and
the output-permission diagnostic. Full logs remain at
`epyc2:/mnt/srv/tmp/d1-visual-semantics-20261026/shared-tower/trial-001/environment/client/phase-registration-001/`.
The dispatcher, actual period, content binding and render consumer remain open;
this branch stops here without another blind sky trial.
