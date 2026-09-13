# Package-derived bounty rewards and counter semantics

Clarified that the30 Invincible counter updates address the runtime item's
80801732.root.6 slot0. They are per-instance objective progress, with meaning
from the bound item definition. General client combat incidents feed this
investment state separately from mission statistics. The kill family is also
observed in story captures. Invincible's public objective hash1730759188 names
Kills Without Dying; it is not an untyped global kill counter. Package reference
0142 and bookkeeping selector0184 are separate from the final manifest index431.

Extracted all261 active bounty item definitions using the existing tiger-pkg
binary on a7950x under `/dev/shm/d1-collection-pkg`, with its pkg4 view. Local
raw rows are ignored under `.d1/runlogs/bounty-definition-rewards-20260912/rows`.
No emulator was launched, no game binary was patched, and no live DB was altered.

Added `tools/generate_bounty_rewards.py`: amounts come directly from decoded
80801908 slots, compact reward IDs resolve through active80a5f241, and every
row's identity/amounts are independently checked against the public manifest.
All261 matched;211 contain a nonzero value. Missing rows, mismatched identities,
duplicate rewards and unsupported signed amounts fail generation. The generated
`v2/internal/investment/bounty_rewards.json` embeds only derived metadata and
provenance hashes, not extracted binary rows.

Added validated catalog loader/accessor. `BountyByRawKind` now sources its
reward identities and amounts from this catalog; only claim-history indices
1491/1480 and the generic XP/Vanguard progression-slot mappings remain explicit.
Unknown history, unknown reward types or zero/negative amounts reject the whole
claim rather than partially granting a known subset. Existing scope and receipt
idempotence remain unchanged. All261 metadata records are inspectable even when
live claim support is not yet established for that kind.

Validation: all package/manifest comparisons pass; new Go tests check the two
native reward vectors, altered input amounts flowing through the adapter,
non-aliasing catalog access, rejection of unmapped histories/unknown reward
entries/zero values, and malformed catalogs. Existing DB and BAP tests exercise
claim persistence, exact retry, removal and native projection with the generated
amounts. No live UI rerun was needed for this reward-source substitution.
