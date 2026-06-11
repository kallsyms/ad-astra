# RPCS3 Patches

This directory stores repo-tracked patch files for the ignored custom RPCS3
source tree under `.d1/rpcs3-src`.

Apply patches from the RPCS3 source root:

```sh
cd .d1/rpcs3-src
git apply ../../patches/rpcs3/d1-remote-pad-control.patch
```

`d1-remote-pad-control.patch` adds the D1 PINE remote-pad opcodes and pad-thread
overlay used by `tools/rpcs3ctl.py pad ...` and `tools/rpcs3ctl.py cursor ...`.

`d1-rsx-invalid-fragment-shader-tolerance.patch` relaxes a few RSX fragment
program hard aborts that Destiny can hit while loading Tower content in the D1
private-server replay environment. It lets invalid/unimplemented fragment
program paths fail soft instead of pausing RPCS3.
