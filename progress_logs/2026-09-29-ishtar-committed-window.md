# Ishtar committed window and auxiliary handoff release — September29

This continues the accepted ambient-player lifetime checkpoint
`2a6e554a3ee72abd702c81f1c1117b9d4b3d5886673cd2d23ea395494f0d6c70`.
No runtime trial or gameplay patch was added.

## Input boundary corrections

The July28 conn4 later target14277 is a useful independent target after the
earlier preload14213. Restoring that earlier typed sequence command closes
its later record difference; the first preload's music activation remains
unresolved. Same component808026b9/asset80aabc31 also occurs in stopped
placements, so no name/component/asset rule was added.

Prior S05 sensed initialization is separate from extracted C06 feedback. The
audit now marks all earlier emitted keys visited, including controllers, but
retained S05 sensed metadata is only surveyed and is not yet a production
new-manager initializer. Patrol C06 header word2 remains undecoded.

An initial cutoff14268 omitted pending target C20 input14262. S0514272 is a
47-byte source-map10 ownership withdrawal, not evidence that C11 changes
sensor epochs. Moving the cutoff to14258 includes actual C20 dispatch and
normal write receipt. Primary/source pending release/reservation/incident
history is still incomplete; the test explicitly logs these limits and is
not a complete cross-stream causal parity claim. Unclassified prior request
kinds fail (initial extended run exposed Patrol C0c). The prior bounded
Patrol148-key/136-record result remains unchanged in scope.

## Native refresh fields

Native00274620 sends C11: word0 is membership revision from activity+e08,
confirmed by the same persistent object in00271494 membership application.
Word1 calls0014dcf4→00158dbc: current activity slice+110c converted to
`(slice>>3)&63`, retaining -1 for unload. It is MapBubbleIndex, not packed
slice index or S05 epoch. Shared typed parsing validates eight bytes and
-1/0..63; Guardian/checkpoint preserve their existing numeric input-order
behavior. Core/Tower/strike refresh entrypoints use the same decoder.

Analysis uses original ELF SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`,
with analysis-only save-thunk/NORETURN corrections discarded on completion.
No gameplay ELF changed. Original patch provenance remains
[the CA manifest](patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json).
Remote native logs: a7950x `/dev/shm/d1-peer-parity-20260929/`
`refresh-fields.log`, `refresh-revision.log`, `refresh-map-index.log`.

## Serving correction

Actual empty C20 succeeds through the existing private handler; an initially
suspected active-scene guard was in the separate Tower handler and was not
changed. The real defect is later: `b.handoff` alone made a sparse State2 C15
reacquire the source map and replay preload sensors before owned Current.
The corpus trace establishes this premature reacquisition. Initial normal-test
failures were later found to include a setup defect: the shared admission
helper supplied zero HardwareID, making C20 a correct no-op. The helper now
uses a synthetic nonzero hardware identity and the test asserts successful
withdrawal before testing sparse C15. Those initial failures are not counted
as production regression proof.
Auxiliary handoff scene demand now waits for owned Current, sharing one
predicate between demand and build branches. First preload stays independent
and cannot consume pending source release. Primary and release write-before-
commit behavior remain unchanged.

## Checks and remaining scope

Before-fix source1209 files:
`6f52e34c96d97a20530a29553d056b5b3b5f1d9b50c3b5989967bfa15cf1b387`.
Both overlap cases failed an assertion in
`a3950x:/home/nickgregory/d1-generated-acceptance-20260926/auxiliary-handoff-guard-before.log`.
Production candidate1209 files:
`b60acf095c67fd7e7eb3237b5958e2839813efcc332d179af4b20dbd6fec7c13`,
checkout `check-peer-parity` under the same remote base. Checks pending below.

Before this fix, actual target inputs generated12 rows versus4 captured rows:
C20 ownership withdrawal; C11 global17 refresh; State2 C15 membership,
reacquisition, global17 and globals; C16 membership; own Current C15 membership,
full89 and globals. Retail14268 has status,14272 withdrawal+membership,14277
combined ownership/full89. Scheduling/contexts/clock source remain independent
gaps. The89 keys match, but only17 complete records match:72 local full auth/
sense initializations remain open. Native constructor/default derivation is
next; expected target bytes must never provide those defaults.

### Checked checkpoint

Final checked source1209 files:
`f54d0e44bb45758a59e0044670ff8fe6e121e56218b5fd58e278b0a3cc006e84`.
The manifest covers internal/v2/tools/go files plus workflows/Docker/deploy;
notes and this log are separate documentation. Archive
`source-auxiliary-handoff-final.tar.gz`, checkout `check-peer-parity`, remote
base `a3950x:/home/nickgregory/d1-generated-acceptance-20260926`.

- Focused checks1.411s; full BAP17.528s.
- Affected race plus offline handoff/five membership windows39.246s.
- Pinned staticcheck0.8.1 passed (Go1.26.8).
- All682 present Go files formatted; git diff check clean.
- Logs: `auxiliary-handoff-final-{focused,full,race,staticcheck,audit}.log`.

An isolated remote `check-handoff-counterfactual-20260929` retains the same
corrected test hardware/role setup and replaces only selected_account_core.go
with the pre-predicate implementation. All four overlap cases then fail
` sparse preload update republished sensor initialization`; candidate passes.
`auxiliary-handoff-counterfactual.json` records both file hashes and exit1.
The earlier zero-hardware failures above remain excluded from this proof.
No gameplay, PostgreSQL, UI or whole-repo validation is claimed at this scope.

With the correction, later Ishtar generates9 rows versus4retail, down from12:
C20→S05context15; C11→S05context16; sparseC15→S0b17; C16→S0b18; ownCurrent
C15→S0b19, ownership S05context20, full scene S05context21, globals22/23.
The source map remains withdrawn until own Current. Retail combines ownership
with the final89-record stream. The full target still does not match:17/89
complete records match, and context/clock/flush/coalescing differences remain.
First Ishtar preload stays16/17 records; bounded Patrol stays136/148. The five
previous complete membership-body windows still pass independently.

Compact scope/native provenance: [window artifact](../captures/ps3/analysis/peer-parity-20260929/ishtar-committed-window.json).
