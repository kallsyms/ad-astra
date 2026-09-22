# 2026-09-21: Quest parent identity and related callers

Fixed the captured `98b9 -> 98ba` quest builder bypassing `ParentKeyHex`.
`BuildQuestUpdateBundle` now resolves and validates the parent before choosing
the general or captured-step path, and passes that resolved key to the latter.
Omitted keys retain the existing default. Explicit malformed or overflowing
keys now fail on either path. The selected-character child still uses the
existing fixture alias; that is a different identity resolved at send time.

Audited the other explicit parent-key resource builders: item-received bundles,
single-item resource updates, container claims, and Xander quest acceptance.
They already apply supplied parent keys; container claims also update the
account-summary child key. Reviewed identity lookup constructors, character
roster construction, API membership projection, and the legacy builders taking
numeric parent keys. No additional ignored-parent argument was found there.

The quest and item debug APIs had a related wrong-account fallback: when an
explicit character belonged to another account, a failed owner lookup retained
the selected account. They now share `debugCharacterAccount`, which propagates
owner lookup failures and rejects missing persisted parent keys. Existing quest,
bounty, and unlock operations using the same character resolver get the same
failure behavior. Explicit debug item owner overrides retain their existing
semantics; this change concerns resolving the target character's account.

Normal self-resource sends already pass through
`projectLocalAccountResourceKeys`, remapping captured account/character aliases
to the session's identity. That can mask the quest builder defect during live
play, but does not repair the builder's returned resource list or debug preview.
Rahool and initial progression factories have no account-key parameter and
continue to produce historical defaults for that projection stage. Shared
peer resources deliberately bypass self projection.

Regression coverage checks both quest paths with default, alternative,
malformed, and overflowing keys. The existing quest replacement behavior test
now uses a different account key. HTTP tests verify that quest/item previews
address another character's actual owner and fail when its parent key or owner
record is missing. These are identity/error behavior assertions, not packet
snapshots. The missing-owner scenario uses a disposable SQLite database with
foreign keys briefly disabled to model inconsistent legacy state.

Validation passed: `go test -p 2 ./...`, the full debug API package again after
adding the missing-parent-key guard, staticcheck v0.8.1, gofmt, and
`git diff --check`. No emulator trial, commit, or push was performed.
