# Quest successor and reward metadata inspection

Investigated the distinction between existing generic objective persistence,
quest advancement and rewards. The public inventory manifest provides explicit
parent/backlink and ordered set membership. Joined to active kind table80a5f241,
96 chains contain510 steps, all with active wire kinds. Added
`tools/analyze_quest_rules.py` to emit successors and reward metadata and to
validate supplied package rows.

Read local package rows from the prior collection survey and extracted six
additional tags with the existing Linux tiger-pkg under
`/dev/shm/d1-collection-pkg` on a7950x. The `pkg4` analysis view resolves
0131_patch4 against the active compact table. Local extracts remain ignored in
`.d1/runlogs/quest-rules-20260912/rows`; no package bodies or binaries were added
to tracked evidence. No emulator launch, client patch or server mutation occurred.

Decoded item relative component+1c/schema808019e0 and its ordered80801a1b
records. BountyHunter972b lists972c→972d, matching hardware replacements, and
Arc sword parent9737 lists9738..973d in the observed semantic order. Decoded
relative component+2c/schema80801908: count plus six compact-kind/value slots.
Invincible96fe contains XP2500/Vanguard50 and Eliksni96f3 contains3000/65,
matching current implemented policies. Sword final steps identify the three
exotic swords but carry numeric zero. Essential Elements carries three zero
XP/reputation entries.

Cross-checked41 distinct active item rows (one duplicate extract deduplicated)
with the manifest; no reward/order mismatches. The derived catalog contains884
reward records,247 with nonzero numeric values. None has nonzero public
rewardItemHash. Not all884 rows were independently package-checked.

A useful counterexample prevents treating display metadata as a full award rule:
BountyHunter parent's2500XP/50rep differs from the final Xander capture's +500
cumulative XP. The step itself declares0. This pass does not infer the missing
context/award rule or execute parent rewards on every step.

Durable catalog: `captures/ps3/analysis/20260912-quest-rules/catalog.json`.
Current interpretation: `notes/quest-definition-rules.md`.
Validation: four decoder regression tests (valid mappings, every truncation,
corrupt relative pointer, invalid counts/order/duplicate steps),41 package vs
manifest checks, Python CLI import and git diff whitespace checks passed.
