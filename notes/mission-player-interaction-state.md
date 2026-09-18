# Per-player interaction-object token state

Native Restoration's authoritative player schema `808022a5` includes a counted
u32 list at `root.2.3`: child `80800646` → `8080419a` → `80804345`, capacity 8.
The authoritative object stores the count at `+0x48` and inline elements at
`+0x4c`. The token values can be resolved to authored interaction objects;
the exact client consumer semantics remain unresolved. In particular, calling
the list an interaction allowlist is a hypothesis, not an established name.

| Token | World object | Mission slot reference |
| --- | --- | --- |
| `6607d3fa` | `d7f68da0:4:52`, ship `obj_placement_m0_5_o1._object` | `1200a031:61:40` |
| `de0933db` | `d7f68da0:4:53`, network `obj_placement_m0_5_o2._object` | `1200a031:61:41` |

Both tokens occur at descriptor `+0x34` in their world object configuration and
mission slot-reference configuration. Exact tags, byte offsets, and source
hashes are preserved in
[`restoration-object-tokens.json`](../progress_logs/mission-player-state-20260917-evidence/restoration-object-tokens.json).
Token resolution must preserve scenario and placement scope, just like sensor
resolution; this does not justify one global registry for all activities.

After the ship scan, native main frame 2840 publishes `[de0933db]` to player
`4786c0e0:12:5`; world frame 2851 publishes the same list to
`eaaf16e2:12:0`. The corresponding earlier rows 2646/2654 carry an empty list.
All other decoded fields are unchanged within each stream. Main `root.4=0`
and world `root.4=-1`, so copying the entire main record into the world stream
would change unrelated state. The owner key also requires live identity
projection. These are per-player state updates, not an account unlock grant.

Trial J's main stream received the network token, while the inspected world
stream retained an empty list. Adding the missing mirrored state is an
experiment pending live confirmation; no successful fix is claimed here.

Static schema provenance: local `.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`,
matching `output_sha256` in
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`
(TLS CA bundle only). Native wire provenance:
`captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`.
