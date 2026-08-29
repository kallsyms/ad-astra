# Mars/Deltas Slice-Order Traces

These compact RPCS3 trace-ring dumps preserve the clean A/B that localized the
missing selected-account kind `0x20` in the primary-Deltas-on-Mars carrier.
They were captured with the v1.24
`activity-slice-kind20-source-v124` probe in `tools/rpcs3_rsp_probe.py`.

- `native-3s-run263.log`: native Mars installs runtime slice index `0x91`, then
  its world-controller completion notifier observes `0x91` and reaches the
  kind-`0x20` generator.
- `hybrid-3s-run262.log`: the Deltas-primary hybrid completion notifier sees
  `-1`; runtime slice index `0x18` is installed successfully afterward, so no
  current-slice callback or kind `0x20` occurs.
- `hybrid-1s-run264.log`: publishing Mars prep at +1 second makes the notifier
  observe `0x18` and restores the callback, but all activity transport slots
  still have a null live state object. The generator is skipped and the client
  reports `porpoise`.
- `hybrid-2s-run265.log`: the +2-second midpoint has the same early-prep/null-
  transport result as +1 second. Its expanded trace also records the
  world-controller event-`0x11` handler.

SHA-256:

```text
f09cffa2563675b8cea801aa8e5d213c5680e0f6934ac52d3478843a79698369  hybrid-1s-run264.log
9e2f62944098785109ec882287461c187a6d8c28dc8653afdef512d62cc8bf67  hybrid-2s-run265.log
5635d2b653dcdc104cbf90c6a3e9dacdbe690d63469b80983d94807bc62ed97b  hybrid-3s-run262.log
d9501f0ffaa0508df443ed9d06cb939f7b7a4b46d9b19e14ab47f10cb89c1fd9  native-3s-run263.log
```
