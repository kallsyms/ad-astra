# Server review: remaining issues after v1 removal — 2026-09-26

Reviewed revision: `69fe05b` (after `2952832` removed the v1 server and
`69fe05b` pointed the PS3 capture launcher at `d1-v2-server`). This log records
the issues that remain in the tree the deployed services use. It is a review
record, not an implementation change. Paths and line numbers refer to
`69fe05b`.

## Scope and method

- The deployed binaries are `v2/cmd/d1-v2-server` and `v2/cmd/ad-astra-auth`
  (`Dockerfile`, `deploy/vm/compose.yml`: `-seed none -sandbox -shared-tower`).
  Their `go list -deps` closure is `v2/internal/*` plus the shared
  `internal/{bapwire,bitstream,demonware,httpcommon,manifest,peerprofile,
  signon,stunwire,wire,worldwire}`. The remaining offline commands are
  `d1-db-copy`, `d1-fixture-catalog`, `d1-p2p-decode`, `d1-sensor-inspect` and
  `tools/fnv-recover`.
- Every non-`bap` Go package in that closure was read in full. In
  `v2/internal/bap`, the connection, selected-account dispatch, fixture
  loading, projection and identity-rewrite paths were read in full. The
  mission adapters (Devils' Lair, Warmind, Restoration, Tower, Shore,
  Mothyards, Guardian, Dark Within) were sampled, not read line by line.
- Automated passes: `go vet` (clean); `golang.org/x/tools/cmd/deadcode` rooted
  at all remaining `main` packages; exact duplicate-function detection over
  normalized function ASTs; reachability of `tools/*.py` from docs and other
  tools; `python3 -m unittest discover -s tools/tests` (269 tests pass).
- Two STUN findings were checked against
  `captures/ps3/traffic/20260728-122404/traffic.pcap` with tshark.

## 1. The server still replays captured traffic

This is the largest remaining issue. It is on the deployed path, not only in
removed v1 code.

- **Capture files are read at runtime.** `deploy/README.md:127` states that the
  game depends on operator-provided capture fixtures mounted at
  `/app/captures`; `deploy/vm/compose.yml` mounts them. Non-test `v2` code has
  14 `resolveRepoRelativePath` call sites over 11 capture JSONL files, located
  by walking up from the working directory to `go.mod`
  (`v2/internal/bap/projector.go`, `resolveRepoRelativePath`). With the
  deployed flags:
  - Login preface prefers the captured retail preface
    (`v2/internal/bap/auth.go:39`); a typed fallback exists.
  - Generated responses other than the roster come from captures
    (`server.go:2347`). The only fallback is a bare completion, which the
    comment at `server.go:2340` says breaks City→Tower.
  - Shared Tower join fails without the capture
    (`tower_shared_state.go:610`); Tower admission reads another capture
    (`bubble_sensors.go:53`).
  - Devils' Lair reads three more capture sources
    (`devils_lair_bubble.go:13`, `devils_lair_projection.go:79`,
    `devils_lair_checkpoint_roster.go:22`).
- **Replies are chosen by request ordinal.** `fixtures.go:844-934` maps
  (selected-account kind, per-connection ordinal) to captured frames from one
  Jun 8 hardware session, and `selectedAccountNoResponseByKindOrdinal` lists
  ordinals that get no reply (Kind06 #1,3,4,6…61). `server.go:3086-3260`
  applies this and, when ordinals drift, falls through heuristics:
  `shouldReleaseSelectedAccountDelayedAuth9`, `LateAuth9`,
  `PostShortWorldStateHeartbeat`, `PostAuthHeartbeat`, `TerminalBurst`,
  `late_poll_minimal_status`.
- **Loading cost shapes timing.** `fixtures.go:1260-1290` pre-warms fixtures
  because lazy parsing "takes several seconds" and caused "a disk timing
  race"; `server.go:4800-4830` preloads cold Mars rows during a timer.
- **Identities are patched by raw-bit search.** Captured keys and tokens are
  replaced by scanning every bit offset of captured bodies:
  `server.go:1436` (every outgoing profile gate: captured
  `defaultAccountParentKey` → live key), `account_projection.go:78` (outgoing
  resource lists), `appearance.go:112`, `fixtures.go:561/570`,
  `guardian_identity.go:34`, `scene_identity.go:25`, `restoration.go:649`.
  `progress_logs/2026-09-21-clean-server-api-review.md` §7 flagged the same
  pattern (`created_loadout.go:94`, `strike.go:12`,
  `tower_shared_state.go:115`, `guardian_goal.go:56`). A coincidental 64-bit
  window can be rewritten, and fields with a bias or different width are
  missed.
- **RPCS3-specific request shapes are special-cased** by body length or first
  byte rather than decoded: `server.go:488` (43/64/85/126-byte siblings),
  `fixtures.go:309-365, 447, 478, 775`,
  `selected_account_rewrite.go:679, 726, 1097`, and the "low-FPS RPCS3" path at
  `server.go:3059-3065`. `server.go:3168-3186` composes two named Venus fixtures
  by fixture-name equality.

## 2. Confirmed bugs

1. **Two Venus peer probes are malformed** (`v2/internal/stun/server.go:61-62`).
   Templates [3] and [4] are 17 bytes; all five probes in the pcap (frames
   21081, 21086, 21089, 21091, 21094) are 18 bytes. The trailing flag byte
   was lost in transcription. `copy(probe[13:17], securityID[:4])` then
   overwrites the tail, so probe 5 also loses its `01` flag. The server's own
   probe parser requires 18 bytes.
2. **Every InitAck advertises a captured IP** (`stun/server.go:77`,
   `demonwareBDDTLSInitAckTail = 6b82630a1728`, i.e. 107.130.99.10 plus a
   port). In retail InitAcks (pcap frames 1196, 3904) this field is the
   requester's observed endpoint (`49e6e27f 020c` = 73.230.226.127:3074), so it
   should be built from `remote`. Offset 8 is also `03000000` here but
   `00000000` in those retail frames. The cookie, server tag `0x1225` and ECDH
   private scalar are fixed for every session.
3. **Item-key allocation can fail permanently after a quest claim.**
   `v2/internal/db/store.go:1508` allocates max(`items` ∪ `bounty_claims`)+1
   but ignores `quest_reward_claims`; `grantItemWithPoliciesTx`
   (`store.go:1071`) rejects keys present in `quest_reward_claims`. If the
   highest allocated key was a quest step that was then claimed and deleted
   (`quest_rewards.go`, `mission_quests.go`), every later sequential
   allocation (GrantItem without a key, split stack transfers, demo
   materialization) fails with "runtime key was redeemed".
4. **Mission instances reject all events after 8192.**
   `v2/internal/game/runtime.go:250` caps the `Seen` dedupe set and never
   prunes it; each combat report, sensor signal or encounter state consumes a
   slot.
5. **Membership lookups are ambiguous for legacy accounts.**
   `v2/internal/destinyapi/server.go:101-124` resolves membership and
   character IDs by listing the whole accounts/characters tables per request.
   Membership IDs derive from `parent_key_hex`, and the SQLite column default
   (`store.go:316`, `migrations.go`) gave every pre-existing account
   `4000000007bad13f`, so the first match wins.
6. **One idle client can stall all HTTPS accepts** with
   `-https-accept-cleartext` (`v2/internal/app/server.go:654`:
   `reader.Peek(1)` in the Accept loop with no deadline). The PS3 capture
   launcher enables this flag in its default insecure mode.
7. **STUN session state is shared without synchronization.**
   `dialVenusPeer` mutates session fields (`clientTag`, `venusInit`,
   `securityKey` via `ensureBDDTLSSessionWithKey`) from its goroutine while the
   read loop uses them; `bddtlsMu` only guards the map. `time.Sleep(33ms)` runs
   inside the UDP read loop (`stun/server.go:672`). `findBDDTLSSession`
   (`:914`) picks a session by map iteration, which is nondeterministic when a
   remote has more than one security ID.
8. **`Store.EquipItem` leaves stale equipment rows** (`db/store.go:1251`,
   reachable through `/Sandbox/events` `equip_item`): it moves the item to the
   target character without clearing another character's
   `character_equipment` row, trusts the caller's bucket, and does not rebuild
   selected references (`MoveItem` does).
9. Smaller:
   - `internal/stunwire/wire.go:378` `fnv1a32` implements FNV-1 (multiply then
     XOR), not FNV-1a.
   - `internal/bapwire/activity_defaults.go:34` `LocalActivityMode4` slices
     `Marshal()[:0x74]`, cutting the u64 at 0x70 in half.
   - `internal/bapwire/schema.go:127-165`: `last` is not reset when an
     optional scalar is absent, so a following counted array can use a stale
     count.
   - `v2/internal/investment/talents.go:164` takes `% step.PropertyCount`
     without the `<= 0` guard used at `:124`. Current data has no such step.
   - `v2/internal/db/api.go:194` checks for `PullFromPostmaster`, which the
     action switch rejects; postmaster pull is unimplemented.
   - `internal/manifest/manifest.go:160` uses `file.Read` for a fixed header;
     use `io.ReadFull`.
   - `internal/httpcommon/handlers.go:90` truncates bodies at 4096 bytes
     (v2 HTTP rejects truncated bodies, so the `body_truncated` branch in
     `v2/internal/http/server.go:75-77` is dead).

## 3. Workarounds whose root cause should be found

- **bdDTLS keys are guessed at runtime.** `internal/stunwire/candidates.go`
  and `research.go` enumerate on the order of 10⁴ KDF/MAC combinations and 29
  IV constructions, scored by plaintext heuristics. v2 already derives the
  proven combination (`stun/server.go:823-834`, Tiger/Tiger with Murmur
  LE-tail MAC and `IVTigerSeqLETagBE`) but still appends the full guess list.
  `decryptData` (`:932-1030`) falls back to the full scan whenever the active
  candidate's plaintext scores zero, and the "legacy FNV" fallback accepts
  zero-score plaintext as success. `d1-p2p-decode` / `DecodeCapturedP2P`
  already implement the strict decoder and are the natural replacement.
- **Captured wall-clock timing instead of protocol events:**
  - Venus peer dial: 631 ms intro, 202/1400/267 ms probes, 1469 ms before Init
    (`stun/server.go:246-300`).
  - 1200 ms "safety window" (`bap/server.go:4407`).
  - Moon activity prep on a 3100 ms timer; Mars prep optionally waits on a
    gate file written by another process (`server.go:4773-4830`).
  - 4 s Devils' Lair checkpoint delay
    (`devils_lair_checkpoint_session.go`, `schedule(…, 4*time.Second, …)`).
  - The same 100 ms `time.AfterFunc` debounce for authority-release masks,
    duplicated in `bubble.go:511`, `guardian_bubble.go:208`,
    `dark_within_lunar.go:271` and `shore.go:435`; the terminator of the
    0x20/0x19/0x1a release sequence is not modeled.
- **Incomplete protocol.** `stun/server.go:1059-1073` sends a 48-byte payload
  where retail sends a 56-byte one whose plaintext is not recovered;
  `venusData[2]` is built but never sent.
- **Guess-both code.** `internal/bapwire/crypto.go:61` checks the session MAC
  with both the full key and its first 16 bytes; `SealCBCRecord` uses 16.
  `stunwire.DemonwareBDDTLSHMACInputs` tries three MAC inputs.
- **Mission policy is explicitly reconstructed.** `scripts/warmind.js:93-112`
  and `scripts/devils_lair.js:2-4, 47-48, 142` state that squad gates and
  Sepiks add rounds are capture-supported policy, not recovered retail
  predicates.

## 4. Captured constants and hard-coded bytes

- **Captured peer identity in live responses.** `internal/peerprofile/*` holds
  a May 30 peer's LAN IP 192.168.1.196, public IP 107.130.99.10, RPCN name
  `RPCS3_7KCJ0UIUcU`, player ID and security ID; v2 STUN serves it
  (`stun/server.go:52-54, 704-714`). Also: captured bdSecurityKeys by security
  ID (`:82-86`), cookie-echo metadata and transport tail (`:590-608`).
- **SignOn** (`internal/signon/signon.go`): captured server time 1779866995
  and expiry 1780039795 as defaults, unexplained root field 5 and field 14
  values, `"ProdRetail:500"`, base64 field 9/10 blobs (field 10 is itself a
  small protobuf), `content_config.go:158` `Varint(1, 21485036951714816)`. In
  `-insecure-local-auth` mode the captured retail auth ticket
  (`session_ticket.go`) is sent to every client. `AccountDetailMatrixResponse`
  emits fields 5 and 6 in four wire types as an experiment. The retail BAP
  token keys exist twice (`internal/signon` base64 and
  `v2/internal/bap/crypto.go` byte arrays).
- **Database seeds and policy:**
  - Captured identity values (parent key `4000000007bad13f`, service token
    `0000f1376a2dc728`, key bases `0x60000019d457b198` and
    `0x200000000ef38648`) repeated across inserts; `createCharacterTx` bumps
    new keys past "captured fixture ranges" (`store.go:935`).
  - Unnamed capacities 320 and 112 (`store.go:425, 1170`,
    `activity_awards.go:279`, `import_references.go`).
  - XP progression slots hardcoded as 3/5 (`activity_awards.go:107`,
    `mission_quests.go:240`) and 3/17 (`investment/bounties.go:55-57`) instead
    of `investment.ProgressionByHash(...).Slot`.
  - Only three missions in `missionQuestBindings` (`mission_quests.go:45`)
    and two bounties with hardcoded history indices 1491/1480
    (`investment/bounties.go:38-40`).
  - Warmind sparrow raw kind `0x8dc9` and history `{530,613,617,708}`
    (`warmind_sparrow.go`).
  - `starter_loadout.go` overrides `starterLoadoutTemplates` by array index.
  - Two hand-synchronized encodings of the same history entries
    (`activity_awards.go:184` writes 3 for false; `completeNativeHistoryTx`
    writes 7 for true).
- `internal/bapwire/setup_rewrite.go` derives rewrite pairs as shifted
  bit patterns rather than field offsets.

## 5. Structure and duplication

- **Migrations.** Schema is `CREATE TABLE IF NOT EXISTS` only;
  `schema_migrations` is created but never used, so column changes to existing
  tables do not apply. `Open` runs four legacy repair passes on every start
  (`store.go:248-275`). PostgreSQL DDL is produced by string replacement and
  writes a different timestamp text format than the Go code
  (`dialect.go:67`). One global `pg_advisory_xact_lock` serializes every write
  transaction.
- **`/Sandbox/*` is the old debug API.** `destinyapi/sandbox.go:158` rewrites
  the path to `/debug/<route>` and calls `debugapi.Server` (3.2k lines).
  Ownership is enforced by walking JSON field names; a parameter with another
  name is not checked, and some reached Store methods
  (`SelectedItemReference`, `ListSelectedItemReferences`) are not
  account-scoped. `debugapi` responses embed capture paths, frame orders,
  screenshot paths and "known_missing" lists; `/cutscene_play` always returns
  unsupported.
- **Reads with write side effects.** `destinyapi.chooseAccount` calls
  `ResolveRPCNAccount`, which can create an account and updates the display
  name.
- **Second persistence layer.** `v2/internal/accountservice/store.go` has its
  own SQLite/PostgreSQL switch, advisory lock and unversioned schema.
- **Duplicated helpers.** `observability/routes.go` repeats
  `httpcommon`'s route heuristics. URL validation borrows
  `identity.Client.Validate` with a fake ID/secret
  (`app/server.go:263`, `accountservice/server.go:100, 109, 116`). Four copies
  of "parse embedded demo JSON per call by intro flag" in `investment`;
  `CustomizationHash` re-parses its JSON per call. `waitContext` /
  `waitForContext` and `random` / `oauthRandom` are exact duplicates. The
  bucket-to-layout block is duplicated inside `rebuildCharacterReferencesTx`.
- **Configuration.** `app/server.go:112-140` re-defaults every flag already
  defaulted in `main.go`; the default content manifest and package directory
  are cwd-relative and macOS-specific (`app/server.go:145, 570`).
- **Changelog cannot open this checkout.** The local repository has
  `extensions.worktreeconfig=true`, which go-git rejects, so `d1-v2-server`
  exits at startup with the default `-changelog-git-dir .`. The capture
  launcher now defaults to `-changelog-git-dir ''`.

## 6. Experiment leftovers and dead code

- **About 20 experiment flags ship in `d1-v2-server`**
  (`v2/cmd/d1-v2-server/main.go:56-74`): `-activity-key`,
  `-activity-launch-override`, `-activity-authority-override` (10 variants),
  `-roster-level-override`, `-character-inventory-fixture`,
  `-activity-prep-delay/-gate-file/-gate-delay/-gate-row-delay`,
  `-activity-post-director-gate-file`, the Warmind/Restoration
  local-initialization modes, `-tower/-patrol-sensor-probe-file`,
  `-venus-peer-reservation-sequence`, `-remote-host-join-sequence`,
  `-experimental-strike-peers`.
- **Probe harnesses in the server.** `tower_probe.go` and `patrol_probe.go`
  inject sensor records read from files and write `<path>.result`;
  `D1_DEBUG_MOON_WORLDS_GRAVE_ITEM_PATCHES` applies byte overlays inside the
  normal fixture loader (`debug_runtime_item_patch.go`, `projector.go:2878`);
  `quest_update_captured.go` holds constants for one captured quest
  transition.
- **Dead code.** `deadcode` rooted at all remaining `main` packages reports
  100 unreachable functions, including:
  - The Venus paired-commit state machine and its fields
    (`server.go:201-203, 393-470`).
  - Xander vendor builders (`tower_vendor.go`, `vendor_sensor_defaults.go`,
    `membership_defaults.go`, `investment_defaults.go`), all of
    `container_claim.go`, `buildRestorationDockInitial`,
    `buildMissionStatsSensor`.
  - Four `selected_account_rewrite.go` rewriters and seven `fixtures.go`
    loaders; 38 `packets.go` parse/marshal functions used only by tests.
  - Five `v2/internal/signon` wrappers, `app.shouldInitiateVenusInboundPeer`,
    `stun.newBDDTLSSession` and the package-level
    `demonwarePeerProbeResponse`, three `investment/story_rewards.go` lookups.
  - `bapwire.SessionPlaintextFromLoginPayload` and `validSessionRecordMAC`
    are kept because v2 tests use them to decode captured logins.
- **Tools.** Python tests under `tools/tests` pass locally but CI does not run
  them. `tools/bootflow_probe.py` only drove v1 and nothing references it;
  16 other `tools/*.py` scripts are referenced only from progress logs
  (including the Stage20 tools). Five `tools/README.md` examples still use
  removed v1 launcher options and are marked as such.

## Not covered

- Line-by-line reading of the `v2/internal/bap` mission adapters (roughly 20k
  lines); they were sampled and covered by the automated passes only.
- Most of `tools/*.py` beyond reachability and the unit tests.
- The CI PostgreSQL test configuration was not run locally.
