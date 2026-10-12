# 2026-10-09 — Blighted Chalice bounded static policy support

Moon retained the sole a3950x controller and handed off Chalice-only source,
test and catalog ownership. This work used no emulator controls, live writes,
registration changes or shared production edits. The earlier Cyclops identity,
Will roof and Founts admission support lanes remain separately documented.

## Carry recovery source freeze

Added a `strike.carry.batch-complete` handler in
`v2/internal/game/scripts/blighted_chalice.js`. It selects `husk-N` only during
the pits' active `husk-deposit` phase, with Husk ready, gate incomplete and fewer
than three earned locks, then delegates to the existing shared
`recoverRequiredCarry` API. The common API retains generation/epoch, prior-live,
completed-batch, accepted-deposit and idempotence guards.

Added all-three-lock tests in `v2/internal/game/blighted_chalice_test.go` for
wrong Husk, initial absence, stream absence, stale sequence and per-record death
before a completed batch. A current completed bound-death batch recovers once
without changing earned lock progress. Accepted deposit in the same batch wins
in both record orders. `go test ./v2/internal/game -run TestBlightedChalice
-count=1` passed in0.760s, and gofmt/diff checks passed. Parent accepted this
focused check and requested the next source snapshot. No subsequent local Go
build was run because local disk space is constrained.

## Regeneration ordering correction

The prior note and contract retained the right event offsets but said the
3.7-second sustained duration did not establish a restoration delay. Bounded
native tracing now establishes the child sequence:

- Event `80d57784`, SHA256
  `0d63debc12f51fc06c04da08af0302516827bfecee6dd5c6c03cf535dc6c87d5`,
  has trigger0 at1144, kind0 and packed children at1216: `01000000`, `02000000`.
- Sustained0 at1256, class`808006ce`, has initial-delay bounds0 and
  active-duration bounds`406ccccd` (3.700000047683716) at+14/+18.
- One_shots0 at1320, class`80802402`, kind24, has zero additional delay and
  references `80d554ce` at+24. Its `80802976` behavior at312 requests body1 and
  shield1 restoration in mode0.

Read-only/noanalysis Ghidra exports corrected compiler helper no-return metadata
in memory only and discarded changes on exit. `001ef5e8` sequential trigger
start, `001eeea0` sustained duration selection, `001f1c68` tick decrement and
`001efd58` / `001efa50` completion prove that this wait precedes the next child.
Unsupported vector instructions truncate unrelated kind2/kind6 decompilation
branches; the kind0 paths used in this finding are complete. The native export
retains those warnings. Canonical ELF SHA256 and patch manifest provenance are
recorded in the durable artifact. The lease was released to the reviewer.

Updated the regeneration contract and current notes. This does not prove live
restoration timing, trigger activation, filter106 recipients or repeat cadence.
The separate Shadow Touched polling and3.5-second paused countdown were not
combined into a new timing policy.

## Identifier receiver and passage source limits

Slowed resource `816e3cc0` has most-derived definition340 and embedded
`8080255d` at664; identifier `b8e3a61d`, +50 byte0a and +60 byte1 select a guarded
end-state path instead of direct removal. `004a299c` calls `004a269c`, copies
runtime+28/+30 into+2c/+31 and invokes `001e732c` when its group predicate holds.
Regen-delay `816e3ccd`, most-derived definition416 / embedded740, identifier
`20d02ecc`, bytes08/0 permits direct removal. Eventual slowed detachment remains
unproved; attachment presence cannot be replaced with an end-state flag.

Extracted12 narrow object configs through strict manifest-block verification
before tag_meta, with nice15/ionice3 on immutable a3950x packages. Both bounded
batches verified one compressed block with zero issues. Twelve raw placement
records, controller identities, source hashes and the five proposed spatial
clear relationships are preserved in
`captures/ps3/analysis/20261008-blighted-chalice/status-policy-review.json`.
The existing script's `entrance-blight` is central `pf_initial_blight`, not the
corridor entrance or outer-tunnel source. Reactor source Z lies below the
corresponding volume minima, so only X/Y association is claimed there.

`validate_status_policy.py` passed:12 placement records, ordered event timing
fields and2 receiver field sets agree with independent raw spans. No passage
source, recipient filter, modifier attribute consumer or activation/reset
policy was guessed into production. Activities335/336 remain unregistered;
native deposit and gameplay acceptance remain open.

Durable current model: `notes/blighted-chalice-status-policy.md`, linked from
`notes/strike-reconstruction.md`. Native chain:
`captures/ps3/analysis/20261008-blighted-chalice/status-policy-native.txt`.

## 2026-10-09 addendum — initial passage policy and isolated validation

Root authorized explicit reconstruction where original authority logic is
absent. The implementation now arms four distinct passage sources at shrine
entry, clears matching holder demand only after current bound destruction,
and rearms them on retry, shrine re-entry and reconstructed Malok refresh.
Reactor hall and the shared reactor floor/fence objects38/39 require both
reactor sources cleared; door and outer-tunnel flooring remain independent.
Polyp rearm requests native ObjectInitialState Restart, preserving generation
and observation-epoch rejection of old destruction reports. Earned Husk locks
remain intact. Completion requests all blights/floors disabled and all nine
status holders targetless. This is protocol projection, not native cleanup
acceptance.

Strict manifest-gated extraction of80d576ce,80d57644,80d576c5 and80d54fdb
verified two compressed blocks with zero issues. Filter106's80d576ce descriptor
has native definition8080069e at740, runtime8080071c at64, registry41a5545b and
packed family33/index106. Its authority metadata is80800750; it does not supply
an authored recipient predicate payload. The descriptor's raw span and SHA256
are retained in the focused status fixture. Filter106 now includes players and
excludes attached ShadowTouched by embedded identifierd1cbdbbd using the
existing native predicate schema. No extra regen-delay exclusion or guessed
global cadence was added. Retail guides support blight destruction for safe
areas and recurring central blights; extending Malok refresh to the passage
sources is explicitly reconstructed rather than a recovered retail edge.

Chalice-only source edits cover seven leaves: four BAP implementation/test
files (`blighted_chalice.go`, `_effects.go`, `_miasma.go`, `_miasma_test.go`),
the game definition/test and `scripts/blighted_chalice.js`. Catalogs and shared
registration were unchanged. Tests use independent raw placement, arena join
and modifier identifier fixtures. They cover isolated clears, both-source hall
clearance, shared floor retention, current death versus absence/stale generation,
refresh, wipe/re-entry, retained Husk progress and completion status demand.

For validation, copied the accepted1716-file bd81 carry source from
a7950x's frozen `venus-carry-next/source` into NEW isolated
`/home/nickgregory/d1-mode-audit-20261009/chalice-policy-current/source`.
Verified every parent file before applying the12-file owned source/fixture
overlay, then verified the merged1722-file snapshot. A first focused BAP
build found two int16/int mistakes in new tests; these were corrected. Focused
BAP/game tests then passed. Final gofmt and raw-field validator passed, followed
by full `go test ./v2/internal/bap ./v2/internal/game -count=1`:
BAP26.968s, game20.658s, exit0. No local Go cache/build was created.

Durable manifests and receipt are under
`captures/rpcs3/analysis/20261009-blighted-chalice-policy/`:

- Parent source manifest SHA256:
  `bd81f58f3d3c46e224630df5c6eacc43265f7a111668b8d349c4964540647204`.
- `source-overlay-manifest.json` SHA256:
  `76ab4d103181d1792d37af1a47cfb24016ba9cdf24ce881c0502e42c58efeec4`.
- `source-manifest.json` SHA256:
  `692975c9cb11bd25f549880e8afe55e2b7951ef5093d5523e9cfdf4bd71b1b8c`.
- `validation.json` records exact commands, output, file count and source root.

Current notes and the regeneration contract now distinguish implemented server
policy from native proof. Original authority passage timing, live recipient
behavior, holder cleanup, eventual slowed detachment, full modifier attribute
effects, native Husk deposit acceptance and reward timing remain unproved.
Activities335/336 remain unregistered pending parent/Moon integration review;
no native Chalice gameplay pass is claimed.

### Whole-C06 refresh correction, 2026-10-09

Independent review found a production lifetime race in the initial76ab freeze:
Malok's actor record could queue refresh before an old polyp death in the same
C06. The shared input copies authority once and drains after all records, so
that clear could disable the freshly rearmed source. The reverse record order
settled correctly. A new actual encoded actor-first regression fails against
initial76ab with `clearedBlights.blight-door=true`.

The Chalice-only adapter now defers refresh until the admitted primary packet's
old clear outbox finishes. Multiple thresholds coalesce; publication failure
keeps the exact existing outbox for retry. Scene/observation/retry/completion
boundaries cancel pending refresh, and malformed/unbound/old-generation-only
or auxiliary packets cannot flush it. Neither shared input nor wire decoding
changed. Encoded tests cover both orders, previously unseen sources, current
one-shot deaths without preceding live observation, duplicate packet delivery,
old-generation rejection and failed clear/refresh receipts. Game tests cover
replacement and same-batch completion cancellation.

The new isolated source copied and reverified all1722 files of accepted source
692975c9cb11bd25f549880e8afe55e2b7951ef5093d5523e9cfdf4bd71b1b8c.
The14-leaf overlay includes the two new Chalice input/test files and otherwise
preserves the initial owned leaves/fixtures. Exact receipt:
`captures/rpcs3/analysis/20261009-blighted-chalice-batch-policy/validation.json`.
Overlay422710676c448a64b1d547fc33fbe97a2f8871e5d056411758c17411c8517f87;
merged1724-file sourceb5917899dd993340b99a0694ce3c1a69836c13e7be22f7d8aef8dd64db503802.
Remote immutable review root is
a7950x:/home/nickgregory/d1-mode-audit-20261009/chalice-policy-batch-current/source.
Focused tests passed; full `go test ./v2/internal/bap ./v2/internal/game -count=1`
passed BAP26.398s and game20.514s. Owned gofmt/diff and independent raw-field
validator passed. Initial76ab manifests remain unchanged historical evidence.
This supersedes that source freeze without registering335/336 or claiming
native Chalice gameplay, holder cleanup or retail reset timing.
