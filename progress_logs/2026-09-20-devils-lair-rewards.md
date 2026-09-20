# Devils’ Lair reward policy follow-up

User requested web research, rewards, commit/push, and explicitly no further
full playthrough. No RPCS3 process was started for this work.

Research distinguishes the original PS3 level-8 strike from Rise of Iron's
Sepiks Perfected. The original has no unique strike weapon; ordinary rewards
vary. Named later exclusives and Skeleton Key rewards were excluded. Source
links, uncertainty, the explicit curated pool and chosen probabilities are in
`notes/devils-lair-rewards.md`. Exact Bungie drop odds remain unknown.

New completions select a weapon plus class-matching armor using a versioned,
instance/character-scoped hash. Uncommon pool for low-level characters; 25% rare
per slot from level20. These are documented preservation defaults, not recovered
retail rates. Existing package talent defaults are retained. The first atomic
award stores exact choices; completion retries use that receipt. Results stage
the items, Continue delivers them, and duplicate return requests do not grant
additional copies. Pre-existing XP-only receipts remain unchanged.

Explicit known limitation: **Sepiks does not teleport right now.** This is now
stated directly in both current runtime and reward notes. Movement/attack proof
from AC does not establish teleport behavior.

Verification used an isolated RAM checkout on a7950x, Go1.26.3:
`go test ./v2/internal/investment ./v2/internal/bap -run 'TestDevilsLair|TestMissionCompletion' -count=1`
passed (investment0.085s, BAP1.324s). Coverage includes all three classes, both
rarities, low-level exclusion, stable selection and varied pool coverage,
completion outbox drain, existing XP-only receipt retries, exact published reward
identities, pending results membership, and Continue/duplicate delivery.
The first test attempt exposed an obsolete zero-item assertion in the drain test
and missing remote evidence fixtures; the assertion now requires two deferred
items, and the tracked fixtures were copied before rerunning successfully.
`gofmt` and `git diff --check` passed. Full live reward validation was deliberately
not repeated, as requested.
