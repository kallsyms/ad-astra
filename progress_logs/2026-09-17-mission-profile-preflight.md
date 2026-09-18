# Mission trial equipment audit and preflight — 2026-09-17

Warmind's first-person spawn had no held weapon or ammo HUD. A consistent SQLite
backup supplied by the Warmind agent contained five primary weapons owned by the
selected account, all in `backpack`, and no equipped primary/special/heavy.
The owned choices included Khvostov 7G-02 and MARSHAL-A. The equipment projection
correctly uses `items.container`, not the legacy `character_equipment` table.
No player-enable or fixture projection change was supported by this evidence.

Minimal decoded wire observations (no account credentials or transport keys):

| Source | Frame | Equipment observation |
| --- | --- | --- |
| Agent's live Warmind trial `traces-e` | 24 | Selected-character weapon keys at slots 6/7/8 are all zero. |
| Same live trial | 41 | World character weapon keys at slots 6/7/8 are zero; kinds are `7fff`. |
| `captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl` | 54803 | Sparse world update publishes primary key `60000019d593af0b`, kind `87ee`. Other absent sparse fields are not evidence of empty native slots. |
| Same native capture | 54804 | Selected keys: primary `60000019d593af0b`, special `60000019d5b19eef`, heavy zero. |

The agent was advised to equip an already owned primary using normal equipment
handling, then verify the resulting publication. No grant was needed. This audit
did not control the emulator, mutate the profile, or claim a subsequent live fix.
The supplied backup is ignored local evidence, not a committed dependency.

`tools/mission_trial_preflight.py` now checks an explicit account/character and
expected public RPCN display name, selection/ownership, progression-derived level,
and owned/equipped weapons. `--require-primary` is optional for intro profiles;
special and heavy are never mandatory. The exact progression catalog and its
SHA-256 are included in the JSON report. Reward counters override initial totals
only when joined to persisted layouts, matching the server's read path.
It never reads credential columns, configuration, or unlock flags.

Validation:

- Nine focused Python tests passed, covering backpack-versus-equipped weapons,
  absent intro equipment, identity/selection/ownership failures, duplicate/invalid
  equipped keys, level override versus native rank, reward precedence, new-profile
  zero, read-only enforcement, and rejected credential-column access.
- Read-only run against the agent's backup returned exit 1 and only
  `primary_not_equipped`: five owned primary weapons, zero equipped weapons.
  Corrected initial/reward total `346000` derived rank/level 40. This distinguishes
  the latest profile from the earlier level-40/total-101696 mismatch (rank 14).
- SHA-256 of the SQLite backup was unchanged after the preflight run.

Usage and exit-code interpretation are documented in `tools/README.md`.
