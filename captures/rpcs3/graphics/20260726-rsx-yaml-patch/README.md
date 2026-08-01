# Destiny Preview RSX YAML Patch

This directory contains the clean-cache A/B evidence for replacing the
Destiny-specific RPCS3 source rewrite with Patch Manager shader microcode
entries.

- `baseline-preview-unpatched.png`: source workaround absent, YAML disabled;
  body-wide red/green/rainbow corruption reproduced.
- `orbit-patched.png`: orbit after enabling the YAML.
- `preview-patched-t12.png`: initial patched character preview.
- `preview-patched-rotated-t40.png`: patched preview after model rotation and a
  40-second hold.
- `preview-patched-rotated-t70.png`: the same preview still stable at the old
  source workaround's 70-second acceptance window.

In the character crop, pixels with RGB channel spread of at least 100 dropped
from 14.48% in the unpatched baseline to 0.15% at t+12 and 0.07% after the
rotated hold.

The canonical files are:

- `patches/rpcs3/rsx-fragment-patch-manager.patch`
- `patches/rpcs3/destiny-preview-rainbow.yml`

The verified YAML SHA-256 is
`014ff8c7593fb015cf14ddc1d2b63a99924e3407f540fdc70dff3fdf048be106`.
The run used RPCS3 `0.0.41-19545`, Destiny `NPUB31202` 01.24, and
`tools/input_examples/from_charselect_titan_orbit_nogate.yml`.
