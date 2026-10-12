# Public-world AI routing

Ambient squads must attach only to an authored AI policy row. Selector names
and policy rows are separate tables: a selector does not imply that a row
exists, and a row's selector number is not its routing index. The public-world
catalog now retains the exact sibling objective key/index, source tag/hash,
selectors and policy rows from the manifest-selected package view.

An unpaused ordinary Will of Crota approach reproduced a native unlink
self-cycle at the Forgotten Shore vehicle bay. The executing squad and parent
headers join exactly to `amb_smpl_pikes01` (`96268dc5:1:23` and
`96268dc5:3:24`). That objective has one selector and no policy rows, while the
old public producer published attachment0 unconditionally, even for zero
demand. Native `0020b7a4` skips parent-policy unlinking for attachment−1.
The [compact native witness](../captures/ps3/analysis/20261008-strike-trials/epyc2-will-ambient-policy-cycle.json)
records the zero-handle dummy-list cycle and exact source joins.

Objectives with no policies now remain detached at−1; their authored AI
reference and existing population demand remain intact. For other objectives,
the first authored policy row remains the explicit solo reconstruction policy;
its actual row index also selects the reset revision. This does not recover
retail encounter scheduling. The Pike objective and another Shore objective
have no policies; Mars also contains such objectives, so the rule is generic.

The independent byte fixture and native-contract regressions are in
`tools/tests/test_public_world_catalog.py` and
`v2/internal/bap/public_world_ai_routing_test.go`. The isolated fixed build
passed the same three guarded floor hops and ordinary bay crossing with the
emulator and ELF unchanged. Both primary and world Current advanced88→72;
native pose and traffic continued, and the Terrestrial indoor encounter
activated. The [before/after witness](../captures/ps3/analysis/20261008-strike-trials/epyc2-will-ambient-policy-fix.json)
records the exact source/build and assistance boundary. No Will completion or
rewards are established by this traversal check.
