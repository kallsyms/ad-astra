# Server Code Review — 2026-10-03

Scope: every non-test implementation file under `internal/`, `v2/cmd/` and
`v2/internal/`. Notes and progress logs were used for context only. No code
was changed.

Paths are relative to `v2/internal/` unless prefixed with `internal/` or
`v2/cmd/`. Line numbers reflect commit `c80b20f`.

Categories: bugs/security, workarounds needing root cause, test-run artifacts,
hard-coded bytestreams, duplicated implementations, dead/incomplete code.
The summary lists the highest-value items; the appendix has the complete
per-package findings.

## 1. Bugs and security

- **Any BAP session can be passively decrypted.** The token/MAC keys are fixed
  (`internal/bapwire/token_keys.go`) and advertised in SignOn. The per-session
  BAP key is sealed under them with a fixed IV `"d1-local-bap-iv"`
  (`bap/server.go:894-911`, `local_session.go`). In insecure mode the session
  key itself is constant.
- **RPCN ticket replay.** `rpcnauth/ticket.go` has no single-use tracking
  (15-minute lifetime) and accepts any ticket for the shared service ID.
  Demonware auth does not require TLS (`http/server.go:182`) while SignOn does.
  A sniffed ticket can be replayed for a Demonware session, or pasted into
  `accountservice` `linkRPCN` to claim a victim's not-yet-linked account.
- **Unbounded STUN state (DoS).** `stun/server.go:545-597`: every
  unauthenticated bdDTLS Init (arbitrary security ID, spoofable source) does a
  P-224 keygen and inserts a map entry. Entries are only marked `retired`,
  never deleted, and the tag-uniqueness scan walks the whole map per insert.
- **One player's state can disconnect another.** These loops return an error
  when a session other than the requester's has no selected character, and the
  requester's connection drops:
  - `bap/bounties.go:248`: all main sessions, every account.
  - `bap/guardian.go:138`: other sessions on the same account.
  - `bap/public_peers.go:31-46`: the peer whose online name matched.

  Each also costs one DB query per session.
- **Sandbox bypasses equip rules.** With the sandbox enabled,
  `destinyapi/sandbox.go` routes `equip_item`/`move_item` to
  `db.EquipItem`/`MoveItem`, which skip class/level/exotic eligibility and
  accept any container value (`equipped` without a `character_equipment` row;
  `vault` keeps `character_id`).
- **Wrong metrics.** `bap/metrics.go:35` labels any activity "cosmodrome"
  (including moon/mars/venus). The bounded activity list (`guardian-rises`,
  `*-replay`) does not match real kind names, so warmind/guardian/city/moon/
  mars/venus are reported as "unknown".
- **"First account" fallbacks.** With an unscoped store (insecure mode, more
  than one account), these pick the lexicographically first account:
  `ListAccounts()[0]` (`bap/roster.go:193`, `bap/generated_responses.go`),
  `db.Store.SelectedAccount` (`LIMIT 1`), `createCharacterTx`,
  `issueLocalLogin`.
- **Captured retail key as silent fallback.** `defaultAccountParentKey =
  0x4000000007bad13f` (`bap/projector.go:16`) is used when the DB lookup fails;
  it is also the schema default for `accounts.parent_key_hex`.
- **Smaller bugs:**
  - `internal/stunwire/wire.go:468` `AppendDemonwareSockAddr` uses
    `net.IPv4(127,0,0,1)` without `.To4()`, writing 16 address bytes.
  - `Session.clientIDs`/`serverIDs` grow for the session's lifetime.
  - `activityServiceLeases` are never removed and retain `*Session`.
  - `associatedMain` scans every main session on almost every activity request.
  - `db/api.go` TransferItem checks the vault count before its error, and
    ignores `InventoryLayout`'s `ok`.
- **Deploy hazard.** `game/runtime.go` refuses to open a persisted mission whose
  script hash differs. Any JS edit (including `mission_common.js`, which is
  prepended to every script) strands in-flight missions. `Reload()` exists for
  this but has no caller.

## 2. Workarounds from dynamic testing whose root cause is unknown

- **Combat, XP and objective credit are inferred from incident event-tag sets
  and payload lengths.** `bap/mission_stats.go` `classifyMissionCombat`
  (tags 606/1484/1893, lengths 168 or 176–220, a "Devils' Lair J" fall-death
  special case); respawn by `len==76` plus tags {469,2952,174}; wizard kill
  2620+402; Ghost interaction by 2934/len 13 or 2805/len 58; near-duplicate
  `bounties.go` `classifyPatrolBountyIncident` with different thresholds.
  Root-cause pointer: `readMSBUintBits(payload,32,3)==2` and
  `readMSBUintBits(payload,35,64)` are the subject kind and key of
  `SensorIncidentHeader`, which `readIncidentHeader` already decodes. What is
  missing is decoding each event's payload schema.
- **Ordering derived from capture timing.** Resource push after the second ack
  gate (`ackGateSeen >= 2`); Director `0x20`/`0x0068` deferred until `0x12`;
  `writeMessages` coalesces batches into one TCP write because the client
  "rejects partial bursts", which TCP does not guarantee
  (`bap/server.go:679, 1227-1350`).
- **Devils' Lair checkpoint `advance()`** special-cases what trials "M",
  "Refinery L", "P" and "Z" sent, copies `unknownCountdownOffset=630720000`
  from a capture, and is solo-only. Extra/Goal phase semantics are unknown.
- **Guardian scene** sends an extra status during C06 traffic to avoid the
  "baboon" error seen in runs Z/AA; cue timings are replayed from capture
  frames 1083–1194.
- **Other capture/trial values:** Warmind link flags from frames 55863/55865
  (`investment/warmind_link_policy.go`); `HistoryInitialRestoration=673` from
  RPCS3 trials; Sepiks demand tuned from "trial AA"; Blast/Hangar door
  "empirical candidates" pending verification; Warmind wave-2 gate is a
  "conservative" stand-in until the retail overlap rule is recovered.

## 3. Test-run artifacts

- Captured key `60000019d4579372` special-cased in `bap/guardian.go:119`
  ("upgrade previous local demo grant"); the `db` showcase seed rewrites the
  same key in place based on the capture's slot layout.
- Captured identity hard-coded three times in `db/store.go`:
  `local-account`/`User_1`, keys `4000000007bad13f` and `200000000ef35ec8`,
  token `0000f1376a2dc728`.
- Capture/run names in code: `DestinationProjectionMode` values
  (`venus_20260728_mission`, `moon_p0_p2`, ...), effect names
  `warmind_*_release_9/10/11` and `dark_lunar_47..55`, `*-replay` metric names,
  captured request payloads in `bap/generated.go` compared with `bytes.Equal`
  only to produce log labels.
- DB migrations key off `titan-light8`, `fixture_runtime_key_aliases`,
  `bap-0x01f5`.

## 4. Hard-coded bytestreams that should be structs

- `bap/packets.go`: Director status, launch gate `{0x2a,0x00}`, config `0x13`
  response are hand-assembled protobuf; `TokenRaw` echoes the client's raw
  varint bytes.
- `bap/announcements.go` `{0x00,0xc8,0x20,0x00}`; `bap/character_change.go`
  9-byte body that `AccountCharacterLinks` already encodes.
- `bap/tower_shared_state.go:489, 700-728`; `bap/tower_recovery.go` raw `0xa0`
  claim byte instead of `EntityAuthorityClaim`.
- Post-serialization bit pokes: `data[0] |= 0x80`,
  `writeMSBUintBits(body,41,…)`; exact-extent asserts (414, 199, 341 bits;
  `len == 106`).
- `bap/mission_rewards.go` copies 1238 bits of a pre-serialized item row.
- About 11k lines of machine-transcribed command tables
  (`bap/*_effect_commands.go`, `bap/*_scene_commands.go`): no generator checked
  in, fields named `Field0..Field8`.

## 5. Duplicated implementations

- Bit helpers: `internal/bitstream` vs `bap/projector.go`
  (`writeMSBUintBits`/`readMSBUintBits`/`setMSBBit`), `readOpaqueBits`,
  `copySchemaBits`, `bubbleReader`; `encodeProtoVarint` vs `wire.Encoder`.
- Sensor-record list writer re-implemented about 12 times although
  `marshalOrderedSensorRecords` exists.
- Two encoders for the same schemas (`SensorInitialState` vs `*SensorState`);
  two command types (`guardianSensorCommand` vs `storySensorCommand`); two
  parsers for `80800c56`; Devils' Lair late phases implemented as both byte
  builders and typed commands.
- Three cinematic state machines (guardian, city, destination startup).
- Conflicting XP tables (`guardian_combat.go` 658=10 vs
  `cosmodrome_combat_xp.go` 658=20); Devils' Lair uses Dark Within's table.
- Per-activity definition spread over about eight tables/switches:
  `activityGlobalDefinition`, `activityResourceDefinition`,
  `destinationCatalog`, `completionPolicy`, `generatedStoryKind`,
  `handleDirector`, `investment.MissionRewardByKind`,
  `investment.SupportedMissionQuestObjective`. Script selection in
  `bap/activity.go` repeats `game.BuiltinDefinition`.
- "Initial progressions + `ListRewardProgressions`" in at least four files;
  `pushCharacterInventory` vs `pushConstructedCharacterInventory`;
  `equipment_sync` vs `pushAPIInventory` (diverged: talents omitted); quest
  chains in two catalogs; `db` account history vs offers; 12 sites of
  `req.Marshal()[21:]` instead of `req.Body`.

## 6. Dead or incomplete code

- 88 functions referenced only by tests. Risky one:
  `Registry.DispatchDebugEvent` broadcasts to every account.
- Dead: non-retail SignOn branch; 30 IV and 8 HMAC variants in `stunwire`
  (one of each used); `bap/resource.go` wrapper types;
  `bap/quest_update.go` quest table (only `debugapi` uses it); `containers`
  table and `activity_sessions` runtime columns (written, never read);
  `SelectedAccountResponse.generated` (set in ten places, never read).
- Incomplete: Rahool decryption always fails; non-Lair strikes rejected;
  Devils' Lair checkpoints solo-only; 8 of 12 activity globals have no source;
  `peerprofile` implements only startup-carrier retirement; checkpoint/respawn
  only resumes observation (no rollback).

## Suggested order

1. Session key derivation and RPCN ticket replay.
2. STUN session limits and cross-session error propagation.
3. Decode incident payloads properly (removes most of section 2).
4. Merge the activity definition tables and the duplicate encoders.
5. Delete dead code and capture-era remnants.

---

## Appendix: detailed findings by package

Tags: `[bug]`, `[security]`, `[workaround]`, `[artifact]`, `[bytestream]`,
`[dup]`, `[dead]`, `[incomplete]`, `[remnant]`, `[magic]`, `[perf]`,
`[capture-fingerprint]` (logic matching an exact captured shape rather than a
decoded schema).

### internal/
- [dup] bit helpers: internal/bitstream (WriteBits/SetBit/BitAt + SchemaBitWriter/Reader) duplicated by v2/internal/bap/projector.go:191-212 writeMSBUintBits/setMSBBit/readMSBUintBits, tower_membership.go:62-69 readOpaqueBits/writeOpaqueBits, stored_progression.go:3 copySchemaBits, bubbleReader. bap/bitstream_compat.go + schema_bits.go are pure alias shims ("Both server generations" comment stale; v1 removed).
- [dup] packets.go:953 encodeProtoVarint duplicates wire.Encoder.rawVarint; packets.go:963-968 protoRawVarintField/replace wrappers around internal/wire/raw.go (raw.go comment: "preserve original varint bytes when rewriting captured records" -> capture-rewrite remnant).
- [security/bug] bapwire/token_keys.go DefaultTokenKeys: fixed token key/MAC key advertised in SignOn; session login record (server.go:894-911) encrypts the random per-session BAP key under these fixed keys with fixed IV "d1-local-bap-iv" (local_session.go:12). Anyone who has the client/SignOn constants can passively decrypt any session. Should generate per-login token keys in SignOn (or per-session IV at least). In insecure mode the session key itself is a constant (SessionPlaintext "d1-local-bap-session") and duplicate-login is not rejected.
- [dup] server.go:899-904 inline PKCS7 pad (plaintext[28:]=4) duplicates SessionPlaintext padding logic; SealPKCS7CBCRecord is unused outside tests.
- [remnant] bapwire/crypto.go:18 DecodeCapturedSessionLogin "accepts either captured key length" (MAC compat workaround) - offline-only; no non-test caller in v2/internal.
- [dead] internal/signon/signon.go:113-118,143-165: non-retail SignOn branch ("d1-local-token-a/b/c", opts.SiloID, normalizedFeatureFlags, FeatureFlags/FeatureFlagsSet) unreachable: only caller app/server.go:355 sets RetailContent+RetailKeys+RetailRoot. opts.SiloID=1 passed but retail root ignores it (uses retailRootMetadata.SiloID). Remove dead branch/options.
- [hardcoded-retail] signon/content_config.go:131-145 retail upload host + 4 retail Bungie peer IPs (205.234.x/205.209.x:3074), captured RequestToken 0x004c5486fb7e3c00, manifest GUID/path sent verbatim to clients. Peer endpoints point at dead retail infrastructure; should be local/configurable or omitted. RequestToken is captured constant echoed by client in BAP 0x12.
- [incomplete] peerprofile/channel_window.go:14-16,267: only startup-carrier retirement supported; general reliable send base history unimplemented (self-documented).
- [low] httpcommon/handlers.go:40-92: catch-all Fallback returns 200 JSON for any path; IsContentManifestRequest matches any path containing "manifest"; NormalizeHost breaks on IPv6 literal hosts.
- [low] manifest: default manifest re-parsed + RSA-verified on every request (Response->Default->ParseJSON->Marshal twice). Cache once.
- [remnant] stunwire/wire.go:30-63,199-366 + data.go:13-50: 30 IVKind and 8 HMACKind research variants (FNV, SHA1/256, MD5, Tiger2, lane-reversed, Murmur endian permutations, seq±1). Only IVTigerSeqLETagBE + HMACMurmurBEBlocksLETailBEOut used; no non-test callers of EncryptDataPacket/DecryptDataBlocks/PacketMAC with other kinds outside the package. Collapse to the one derivation. Package doc "legacy and v2 STUN listeners" stale.
- [bug] stunwire/wire.go:466-471 AppendDemonwareSockAddr: fallback `net.IPv4(127,0,0,1)` is the 16-byte form, so non-IPv4 remote appends 16 IP bytes (malformed 22-byte addr). Same pattern in signon.go:183 is fine because it calls .To4(). Use .To4().
- [low] stunwire/peer_packets.go:24 LooksLikeWorldActivityPacket = length==78 heuristic; WorldActivityLogAttributes logs full packet hex (diagnostic).
- [low] internal/demonware/tickets.go ServerTicket carries SessionKey in clear with label "d1-local-server-ticket" (no sealing); demonware auth (http/server.go:182) does not require TLS under RPCN unlike signon. auth_task 19/code 700 magic.
### v2/cmd, app, http
- [low] app/server.go:326 newGameHTTPHandler(cfg, stores ...*db.Store) variadic only to let tests omit store; config.go withDefaults "zero-Config compatibility". Dockerfile default CMD listens 0.0.0.0 -> advertisedBAPEndpoint/retailContentBaseURL advertise 127.0.0.1 (deploy compose passes explicit IPs so OK).
- [low] cmd/ad-astra-auth/main.go:57 -consumers documented optional but os.ReadFile("") fails; shutdown defer inside loop.
### Dead / test-only production code (88 functions with no non-test reference)
Notable: bap/server.go hasWorldMissionSelection/hasCosmodromePatrolSelection (their optional `account ...string` matches ANY account when omitted); packets.go ~15 Parse*/New* (ParseSelectedAccountUint32Body etc, NewApplicationChallenge*, BodyLen, replaceProtoRawVarintField); resource.go BuildAccountCharacterLink/BuildCharacterStateChild/BuildSelectedActivityChild/BuildRuntimeItemChild/BuildAccountContainerChild; publishSelectedAccountCore (72 test refs), queuePreparedSelectedAccountPublication, readInitialSensorRecords (86 test refs); SealPKCS7CBCRecord; db HasAccountImport, SeedDefault, ClaimQuestReward, UpdateAccountHistory/Offers, InitializeRewardProgression; investment Story* reward accessors; stun runBDDTLSHandshake/handleControl/newPeerConnectionAttempt/demonwareBDDTLSInitRequest (test-only handshake drivers); game Runtime.Reload.
- [pattern] variadic `account ...string` / `stores ...*db.Store` used as optional args so tests can omit them (server.go:218-262, app/server.go:326). Empty key collapses accounts into one clock bucket.
### bap/server.go
- [bug/leak] Session.clientIDs/serverIDs (server.go:179-180, recordClientMessage/recordServerMessage ~1853-1869) append every message ID for the lifetime of the session; unbounded growth on long sessions (sensor traffic). Only used by Snapshot/debug.
- [bug?/remnant] fixed BAP context 2 for resource lists: server.go:1186 (create-character) and :2057 pushCharacterInventory, while pushConstructedCharacterInventory (near-duplicate, :2060-2098) uses nextAppSeq. Context 2 looks like a captured value; duplicated functions.
- [dead+dangerous] Registry.DispatchDebugEvent (server.go:366) broadcasts to every session of every account; production uses accountDispatcher->DispatchAccountEvent. Only tests call it. Remove.
- [magic] unnamed msg IDs in handleEncrypted: 0x0c/0x0d, 0x0e/0x0f, 0x12/0x13, 0x79/0x7a (server.go:980-995, 1290); generated token 0x0068/0x0069 unnamed (1126,1140,1198,1284); RowKind==2 (1506); default branch silently drops unknown encrypted messages (client may wait forever) - at least log/metric.
- [workaround] ack-gate: session resources pushed after the 2nd 0x0c gate (noteGeneratedAckGate, `ackGateSeen >= 2`, :1227-1254) and Director 0x20/0x0068 deferral until 0x12 (deferDirectorStatus20/deferDirector0068/handleClientConfig12 :1257-1350, markDirectorSelection comment "client rejects the transition"). Ordering state machine derived from capture timing rather than an understood client precondition. Also writeMessages coalesces batches into one TCP write because "client can reject the transition if it observes only the first row" (:679-684) - TCP gives no such guarantee; root cause should be understood.
- [incomplete] Rahool decryption always returns generated status 1 (:1150-1154). Strikes other than Devils' Lair rejected (:1628-1632).
- [smell] handleDirector selection: 9 directorSelectionMatches booleans with order-dependent overrides; `restorationSelected` is set for restoration||darkWithin||warmind||strike (legacy name used as "story mission"), plus per-mission bool fields on Session (moon/mars/world/cosmodrome/tower/restoration, guardian* timers). Session is a god object (~100 fields).
- [dup] handleGenerated parses SelectCharacter twice and UseRewardPackage/QuestProgression/Rahool once for logging then again in handlers (:1072-1153).
- [low] noteGeneratedAckGate redundant `if ready` (:1236); nextResourceSeqForParent dead `if seed==0` after max(seed,1) (:1960-1966); handleActivityHandoff hard-coded fallback "127.0.0.1:30001"; per-message DB round-trips for NextAppSequence/NextResourceSequence and accountProjectionState in observeOutboundResourcePayload.
- [low] pushQuestProgressionBundle takes anonymous struct; Marker/Sequence fields unused.
### bap/packets.go
- [bytestream] Hand-assembled protobuf: BuildDirectorActivityStatus (:888-895 `0x00,0xc8,0x08,...,0x10` + raw client token bytes), BuildLaunchGateDirectorStatus `[]byte{0x2a,0x00}` (:902), BuildHandleDirectorStatus manual 0x2a+len framing (:906-914), BuildClientConfigResponse13 `0x00,0xc8,0x08,..,0x10,0x00` (:972-980). Should be a struct + wire.Encoder. TokenRaw copies the client's raw varint bytes (protoRawVarintField/encodeProtoVarint) to preserve capture byte-equality.
- [dead] SelectedAccountUint32Body/ByteBody/Uint64Body/Uint32PairBody/ClientAuthoritativeDataUpdateBody/ClientIdentityUpdateBody/SensorSenseUpdate (+Request)/Status05, NewApplicationChallenge(+Response)/Parse*, ApplicationWrapper, BodyLen: not used by production. DirectorActivityRequest.Fields unused.
- [remnant] SelectedAccountResponse.generated "owned state; skip transitional capture projections" (:247) - flag still threaded through 10 sites (see dead entry below).
- [magic] GeneratedStatus SequenceTag 0x18 (:535); ServiceSelect LocatorKind 2; IsKnownIdentityLookupRequestLen {40,76,112,148,256} allow-list from captures (:603-610).
- [dead] SelectedAccountResponse.generated / bubble generated field: written in 10 places, never read.
### bap misc
- [smell/dup] stringly-typed activity kinds ("restoration","warmind","devils-lair","dark-within","guardian-intro","city-arrival","cosmodrome-patrol","venus","moon","mars") dispatched by if-chains in activity.go:77-107 (script select), :157,192-197 (drain), :213-241 (input), server.go handleDirector. city-arrival uses inline empty JS script. A per-kind definition table/interface would remove the chains.
- [capture-exact] activity.go:244-258 restorationGhostSense matches an exact sensor record (key d7f68da0/4/52, exact words/values/reals) - capture fingerprint predicate rather than semantic decode.
- [incomplete] activity_global_variables.go:43-79: 8 of 12 activity globals have no known source; read from free-form ProgressionJSON keys "activity_global_<hash>" (manual/debug inputs).
### Mission effect tables (major)
- [hardcoded/replay] ~11k lines of Go-literal sensor command tables: story_effect_commands.go (3307, mixes restoration+dark-within+warmind), devils_lair_effect_commands.go (3270), guardian_effect_commands.go (2220), devils_lair_entry_commands.go (1394), guardian_scene_commands.go (796), story_scene_commands.go. Machine-transcribed layout (odd literal wrapping, `Field0..Field8`, `0x00000000` args) with capture-sequence case names (`warmind_amplifier_ship_release_9/10/11`, `warmind_amplifier_coast_release_9..11`, `dark_lunar_47..55`); no checked-in generator; struct form but effectively replayed capture deltas. Mission logic is split between JS (game/scripts/*.js emits named effects, with raw sensor keys like `41d61614:29:(4[7-9]|5[0-5])`) and these Go tables. Recommend: move authored tables to data next to package catalogs (or generate with checked-in tool), name ObjectArgumentFields fields, and derive per-step deltas from state instead of numbered releases.
- [leak/incomplete] activity_service_lease.go: main.activityServiceLeases[sessionID] entries (holding *Session) are deleted only on in-place replacement (generated_mission_binding.go:184, story_generation.go:324); closed activity sessions and retired generations stay until the main session closes. validateActivityServiceLease returns nil for non-owned sessions: "Mission families retain their owner until their migration" (:76-78) - unfinished migration.
- [magic] activity_event_inputs.go: authorityKind==3, city result tags 2305/1620/509, Load.Goal.Index==26; activity_admission.go stat counts 23/20.
- [bytestream] announcements.go:27,68 empty response `{0x00,0xc8,0x20,0x00}` and status prefix hand-written; use encoder.
- [dup/inefficient] api_inventory.go BuildAPIInventoryUpdate builds full ProjectCharacterInventory payload, re-parses it and filters children; loads Character twice (:24,:78). pushAPIInventory duplicates server.go "equipment_sync" world-delta construction (buildGameplayEquipmentBody + world parent) with an extra talents/progression step - the two paths diverge (equipment_sync omits talents => stale stats bug per comment :135-137).
- [dead] bounties.go buildBountyRuntimeRow "matches July 30 frame 11323 byte-for-byte" (selectors 388/377) - only tests call it.
- [bug] bounties.go:248-252 handlePatrolBountyIncident loops over ALL main sessions (every account) calling pushPersistedQuestProgress; any other session whose selectedCharacterID errors (e.g. a player sitting at character select, sql.ErrNoRows) returns an error that propagates up handleFrame and disconnects the *reporting* player. Should target the owning account (Registry.DispatchAccountEvent) and not fail on foreign sessions.
- [capture-fingerprint] bounties.go:178-201 classifyPatrolBountyIncident: kill/death by event-tag sets {606,1484,1893,3044}/{1662,2184}, payload length window 176..220, readMSBUintBits(payload,32,3)==2, character key at bit 35 ("present in all 348 kill reports in the reference"); objective hash 1730759188 applied to every Invincible bounty (:241). Heuristic not decode.
- [bytestream/dup] character_change.go:65-66 P0/P2 selected-character clear as `make([]byte,9); body[0]=0x40` while bapwire.AccountCharacterLinks{SelectedCharacter:&0} encodes exactly this.
- [remnant/magic] bubble.go: "legacy" solo/shared-room paths (:197-198,:259); unnamed row kinds 0x02/0x17/0x18/0x19/0x1a/0x20 (:247-256,:546-562) beside named SA* constants; body length 1538 magic; Tower detection by ActiveActivityIndex==1 && checksum 0xdf967705 (:244); activation heuristic `revision >= 5 && len(members) == 40` (:487); handoff filter drops hard-coded registries 0x40aebf90/0xf2d88bd0 (:519-521); state==4 readiness write dropped because "retail coalesces it" (:495). handleTowerBubble also checks 4 per-mission Session bools (:462).
- [smell] 12 sites do `DecodeStory*(req.Marshal()[21:])` (re-serialize envelope to get back req.Body): bounties.go:207, dark_within_objectives.go:18,41, devils_lair_objectives.go:77,153, guardian_dropships.go:52, guardian_activity.go:28,53, mission_stats.go:89, restoration_mission.go:65, warmind_objectives.go:30,69. Use req.Body.
- [capture-fingerprint] cosmodrome_combat_xp.go: per-kill XP keyed by incident event tags (2547/658=20, 2633=35, 1411+198+2954=250, 1899+2226=55, 3055=35, 605=30) per mission; dark_within_objectives.go:37 Ghost interaction recognized by incident 2934 with payload len 13 / 2805 with len 58, and :46 exact sense-record match.
- [magic] city_arrival.go/city_publication.go: scene indices 25/26, MapBubble 3, lifetime phase 8 (unnamed ActivityLifetimePhase), Goal Unknown00 2; registry 0x4786c0e0/16/3 lifetime key repeated as literal in many files (should be one named var like activityScoreboardKey).
- [remnant/dead] devils_lair_blast_door.go: devilsLairWalkerDoor "empirical opening candidate, not a recovered retail script ... Live verification is pending" sending guessed [2,0,1] triplet; only tests call it. Delete or verify. devils_lair_hangar_door.go:7 "Empirical ready-entry candidate" is similar.
- [hardcoded content] destination_startup.go:46-99,137-153 per-catalog (moon/mars/venus) registry hex strings, cinematic/objective sensor names, playable indices (8,144), spawn hash 0x4398aad3, Venus HUD waypoint floats; activity_global_definition.go & activity_resource_state.go per-activity tables (index/level/scenario/checksums) duplicated across two switch statements (ActivityIndex 161/162/163... appears in both). Merge into one activity definition table.
- [inconsistency] registries passed as hex strings to sensorNamed("4786c0e0", ...) but as uint32 literals 0x4786c0e0 elsewhere; 0x4786c0e0/0xeaaf16e2 player registries and FirstPlayer 5 repeated (destination_sensors.go:52,150,313-316, destination_players.go:48,78).
- [dup] sensor-initialization record list writer (presence bit, key32, variant+1 /7, index+32768 /16, bits32, opaque bits) re-implemented ~12 times: devils_lair_bubble.go:37-44, devils_lair_checkpoint_lair.go:65-70, devils_lair_checkpoint_player.go:79-84, devils_lair_checkpoint_roster.go:192-198, devils_lair_late_objectives.go:63, devils_lair_waypoints.go:53, mission_completion.go:441, package_scene_catalog.go:369, selected_account_core.go:126, sensor_initialization_records.go:111,170, tower_players.go:105 - while marshalOrderedSensorRecords exists. Also scene header `WriteUint(0,8); WriteBit(false); WriteUint(0,32); WriteBit(gate)` repeated.
- [byte-patching] post-serialization bit pokes instead of structured fields: devils_lair_checkpoint_roster.go:159 `data[0] |= 0x80` (force reset bit), devils_lair_checkpoint_control.go:67 and devils_lair_checkpoint.go:387 writeMSBUintBits(body,41,1,x) (scene start gate), bubble_sensors.go:50-53 overwrite epoch byte + sequence at bit 9 of an encoded body; exact-extent asserts `bits != 414` (blast door), `r.Bits != 199` (wipe), `len(result) != 106` (Lair global roster), devils_lair_results.go:69 `Bits!=341||len!=43||...` capture fingerprints.
- [policy/remnant] devils_lair_checkpoint_scene.go/_release.go: "Refinery/Lair entry resets are reconstruction policies, not recovered retail checkpoint selection"; devilsCheckpointCapturedPurgeKind=2 "retain only the captured Blast checkpoint policy"; checkpoint only for solo (devils_lair_checkpoint_hooks.go:5 "Until shared strike wipe semantics are implemented"). Incomplete fireteam support.
- [workaround/trial-driven] devils_lair_checkpoint.go advance() (:127-323): checkpoint state machine special-cases observed message orderings from named trials ("M's first report was Extra2+Goal2", "live Refinery L sent Goal1 with Extra1, then Extra2 with Goal3", "P advances Extra4 after Load2", "Z's second checkpoint changes field1") with a large compound out-of-order guard (:240). Encodes trial traces rather than the client's actual load-phase protocol; root semantics of Extra/Goal phases still unknown. Action kinds are strings ("membership","scene","withdraw","acquire","retry"). unknownCountdownOffset=630720000 copied from July 27 capture (:511). devilsCheckpointExtra "fixture convenience" (:478-482) is test helper in prod; buildDevilsLairWipeCountdown test-only.
- [dup] Devils' Lair late objectives/phases implemented twice: devils_lair_late_objectives.go devilsLairLateObjective + devils_lair_late_phase.go devilsLairLatePhaseController (hand-serialized record bodies, FNV-computed phase hash) vs devils_lair_projection.go devilsLairLateCommands (typed storySensorCommand with literal hashes 0x45bc13ab/0x45bc13a8). Same command names, same objective transitions; checkpoint_lair.go uses the byte version, live mission the typed one -> can drift.
- [roundtrip] devils_lair_results.go/late_phase.go: build initialActivityLifetimeState -> record -> validDevilsLairController (asserts Bits==341, len==43, bit offsets 106/338) -> readActivityLifetimeRecord -> modify -> record. Self-fingerprinting of own output; just construct the state. buildDevilsLairPostgameBody is test-only.
- [capture-fingerprint] devils_lair_objectives.go:158 incident acceptance by (tag,payload len) pairs 2665/49, 2934/13, 2805/58; :169 character key at bit 35; walker report sensors hard-coded (:125-130); devilsBarrierInteractionSense exact-match (:231).
- [dup/dead] devils_lair_sepiks_initialization.go devilsLairSepiksEncounterEffect and devils_lair_sepiks_reinforcements.go devilsLairSepiksReinforcementEffect are test-only byte builders duplicating the guard/boss/reinforcement cases of devils_lair_projection.go devilsLairLateCommands (typed). Tuning comment "A demand of one here produced two live Sepiks in trial AA" (:201) = trial-driven constant. devils_lair_sepiks_globals.go:38-54 hand-writes SequenceSensorState bits (0x7fffffff/255/0x811c9dc5...) although SequenceSensorState{StartTick:-1,Marker:255}.record() exists (used in scene_generation.go:100).
- [inconsistency] director_selection.go:63,69 devilsLairActivity/cityArrivalActivity use literal 4110605575/1299744814 instead of directorActivityTypeStrike/Cinematic consts; patrol category 3497767639 unnamed.
- [hardcoded] devils_lair_waypoints.go HUD waypoint float positions; devils_lair_scene_generation.go lifetime 0x45bc13aa/0x45bc13ae + map 2/20 literals and map-bubble->state switch (:180-187) duplicating devilsBindings.
- [bytestream/remnant] generated.go:27-29 captured request payloads (rahoolDecryptionEngramTo8149RequestPayload, questProgressionZavalaRestorationRequestPayload, questProgressionInitial975BTo98B4RequestPayload) compared with bytes.Equal to assign a string Marker; Marker is only logged (server.go:1088-1101). Exact-capture request recognition vestige; parse the request structurally (0x0388/0x0385 bodies) or drop. ParseUseRewardPackageRequest (:98-110) decodes by raw bit offsets (16/17/81/97/129) with Tail=payload[10:] inconsistent with its bit layout.
- [magic] generated_responses.go:44-46 profile Unknown10 0x98895613 / Unknown14 0x9f5b1e4d and summary Unknown108 {37,2}/Unknown2DC 14 copied from captures (documented as unresolved).
- [perf] fireteam.go subscribeFireteamTarget (:246-261) and public_peers equivalents iterate every main session and run Store.SelectedAccount (DB query) per session to find the key owner; O(sessions) DB queries per subscription. observeFireteamTarget also iterates all main sessions.
- [dup] two mission command types: guardian_command_state.go guardianSensorCommand (+sensorKey linear scan over all guardian scenes per call) vs story_command_state.go storySensorCommand; per-mission kill-XP tag tables duplicated with conflicting values (guardian_combat.go 658=10/2226=50 vs cosmodrome_combat_xp.go 658=20/2226 ignored) - one table keyed by activity would do.
- [naming remnant] Session.restorationSent / restorationSocket / restorationWire() used for every mission (guardian dropships use restorationSent["guardian-effect/..."], devils lair uses restorationSocket==1). "restoration" was the first mission; names now mean "mission".
- [maintainability] guardian_command_state.go applyMissionSensorCommand: PlayerObjectiveState (17 fields) and mergeSquadSensorState (15 fields) merged by hand-written nil-coalescing; adding a field silently drops retention.
- [dup] three parallel cinematic-incident state machines with the same Started/Ended/Retired + serial-dedupe + observed-revision tracking: guardian_generation.go observeGuardianCinematic/observeGuardianState/acknowledgeGuardianObservations, city_arrival.go cityArrivalState.incident + city_publication.go observeCityState/acknowledgeCityObservations, destination_startup.go observeDestinationCinematic/acknowledgeDestinationObservations. Extract one cinematic-sequence helper.
- [stringly state] Guardian progress tracked as string flags in Session.restorationSent ("guardian-setup", "guardian-gameplay-current", "guardian-wall-current", "guardian-gameplay-spawn", "guardian-effect/<name>") on the transport session (copied on resume, generated_mission_binding.go:174) rather than typed mission state; bubble indices 14/24/105/112 and goal Unknown00 2/3 literals (guardian_final.go, guardian_generation.go).
- [capture-fingerprint] guardian_object.go decodeGuardianObjectReport accepts only one exact observed record shape (prefix 0|512, key fc0e45a3/3/0x805b, specific absent-field pattern).
- [test-run artifact] guardian.go:119-122 "Upgrade a previous local demo grant": hard-coded runtime key "60000019d4579372" from an old local run is looked up on every first-weapon grant. Also the Khvostov grant hard-codes item definition (PublicHash 0x1cba8a98, RawBAPKind 0x8e0e, name, bucket, power 5, selected slot 93) instead of resolving through investment catalog; key derived from sha256("guardian-first-weapon/..."). guardian.go:134-149 returns error (dropping the activity connection) if any same-account main session has no selected character.
- [workaround] guardian_scene.go:90-104 guardianSensedTrafficStatus: extra empty S05 status during C06 traffic because "runs Z/AA ... 20-second server-silent interval ... baboon (0x68)" - root cause (what liveness the client actually requires) not established; generic mission_liveness/sense_status exist separately. guardian_scene.go:20-40 Ghost/light/weapon cues are wall-clock offsets replayed from capture frames 1083..1194.
- [byte-splicing/dead] import_talents.go buildImportedItemDelta copies bits 4..617 of a separately serialized talent delta into a new message (magic 617); test-only.
- [bytestream] inventory_actions.go:51,66-71 VaultTransferRequest.Tail decoded ad hoc (Tail[:2] kind, Tail[2:6] biased amount, Tail[6] must be 0) - should be typed fields in bapwire.VaultTransferRequest. bapwire Equip/Select/Change requests also keep unexplained `Tail byte`.
- [bug] metrics.go: noteMetricsAdmission sets destination "cosmodrome" whenever s.activity != nil (:35-37), but activity instances also exist for moon/mars/venus (activity.go:105-108) -> Moon/Mars/Venus missions counted as cosmodrome. Collect's bounded activity list (:87) contains "guardian-rises","moon-replay","venus-replay","mars-replay","dreadnaught-replay" but a.kind values are "guardian-intro","warmind","city-arrival","moon","venus","mars" -> warmind/guardian/city/moon/mars/venus all reported as "unknown". "*-replay" names and "legacy solo worlds" comment are replay-era remnants.
- [remnant] item_received.go + inventory_mutation.go: ItemReceivedSterling954B marker aliases ("sterling","yellow_chroma","954b"), InventoryMutation.Marker/SelectedReferenceMode ("historical/sparse item-reference modes are retired") - debug-marker vestiges from capture-replay bundles; debug event names "item_received_bundle"/"quest_update_bundle"/"rahool_decryption_bundle" (server.go:2148) map to the same generic mutation.
- [dup] "parse ProgressionJSON.initial_progressions into [127][3]int32 then overlay Store.ListRewardProgressions" copied in api_inventory.go:146-159, devils_lair_checkpoint_player.go:174-191, guardian_final.go:108-125, mission_progression_world.go:62-79 (and others, see grep) - make one helper. Magic 127.
- [policy/capture] mission_completion.go:18-52 fixed per-mission reward item kinds "preserve observed Titan rewards" applied to every character/class (e.g. restoration 0x80cf/0x87e7, warmind 0x80e2/0x87ea); intro progressions slots 3/5 +500; reward reference slots 163..165; 30s results deadline. buildMissionRecordBody copies bits one by one via readMSBUintBits (dup of writeOpaqueBits). storyEffectCommands("results.prepare/..") called only as an existence probe with error discarded (:300).
- [major/heuristic+dup] mission_stats.go classifyMissionCombat: kill/death/precision derived from incident event-tag fingerprints (606 required; 1484+1893 kill; 1662+2184 death; 1948+3053 precision), payload length window 168/176..220 and %4, bits 32..34 == 2, plus a trial special case ("Live Devils' Lair J: fatal fall ... 168 bytes" with tags 1165/1662/2658/2184). classifyMissionRespawn = exact len 76 + exact tag set {469,2952,174}; darkWithinWizardKill tags 2620+402; missionPrimaryWeaponKill tag 2396. The incident payload schema is not decoded - all combat/XP/objective credit rests on capture-correlated tag sets. bounties.go classifyPatrolBountyIncident is a near-duplicate with different thresholds (176 vs 168, extra 3044 tag). missionCombatInput sets "xp": darkWithinCombatXP for every mission then overrides for guardian/restoration/warmind (devils-lair gets dark-within's XP table).
- [byte-copy] mission_rewards.go writeMissionRewardItems copies exactly 1238 bits of a pre-serialized item row bit-by-bit; validateMissionRewardItem requires len==155 and padding pattern - embeds serialized RuntimeItemState instead of writing the typed struct.
- [remnant] projector.go:26-37,101-133 DestinationProjectionMode constants named after capture runs ("venus_20260728_mission","reef_20260731_inventory","moon_p0","moon_p0_p2","moon_p0_p2_p4","moon_pre2a","moon_full_companions") still accepted from ProgressionJSON; error text says "capture inventory bisections were retired". `const ()` empty block (:39). ProjectCreatedCharacterInitialResources is an identical wrapper of ProjectCharacterInventory. CharacterUnlockFlagValues reads 3-bit windows offset by 2 ("legacy API exposes value<<1|presence(next)") feeding NativeHistoryFromLegacyProbe - legacy probe encoding kept alive for demo export.
- [captured default] projector.go:16 defaultAccountParentKey = 0x4000000007bad13f (a captured retail account key) used as fallback parent key in server.go nextResourceSeq/observeOutboundResourcePayload/identity lookup and NewIdentityLookupStatus when the DB lookup fails - silently publishes resources under someone else's key instead of failing.
- [artifact] peer_publication.go:325-328 `if err == nil { }` empty block.
- [bug-class: cross-session failure] public_peers.go:31-46 handleLocalIdentityLookup and :102-112 sendPublicPeerResources iterate every main session and `return true, err` if the matched peer's Store.SelectedAccount fails (e.g. it has no selected character) -> the requesting client's message handler errors and its connection is dropped. Same pattern, broader: bounties.go:248 (any session), guardian.go:138-141 (same-account sessions); fireteam.go continues instead (ok). Also O(N) DB queries per lookup.
- [hardcoded content] public_world_entry.go per-catalog filter tokens/objects (patrol_world/venus_world name->hash tables), Ishtar map28 ambient music special-case; public_world_state.go ambientSquadName prefix list and patrol candy/beacon name prefixes - authored-content policy as string tables in code.
- [dead/remnant] resource.go:37-141 opaque wrapper types AccountContainerB5DF, SelectedActivityEB4B, CompactActivityE274, CharacterState30D, RuntimeItem0EB6, AccountCharacterLink (Field23Raw/Root1Raw/... fields never used; only .Raw) and their Build*Child helpers are unused in production (BuildCompactActivityState is the only live one). Duplicate ResourceList doc comment (:23-27) copied from bapwire.
- [dead/remnant] quest_update.go: knownQuestKinds hand-curated 28-entry quest table (names, tail selectors, slots) + KnownQuestKind* lookups + QuestUpdateBundleInput + questRuntimeTailSelectorOffset (unused) - only debugapi sandbox uses the table; duplicates investment quest catalog (744 defs). quest_progression.go QuestProgressionInitial975BTo98B4/ZavalaRestoration and rahool_decryption.go marker normalization survive only to label logs. quest_persistence.go:70-71 orphan comment with no code at end of file.
- [magic] resource_state.go:317 CharacterCapacity: 3; account history/offers etc fine.
- [remnant/dead] restoration_scene.go buildRestorationDockInitial "candidate initialization path pending live A/B validation; capture-backed private admission remains the baseline" - capture baseline no longer exists; test-only.
- [bug (insecure/unscoped store)] roster.go:193-212 rosterDatabaseState uses ListAccounts()[0] as the roster account, while other paths use Store.SelectedAccount; with an unscoped store (insecure-local-auth, multiple accounts) the roster can show another account than the one being played. Generated profile (generated_responses.go:35) uses the same accounts[0].
- [hardcoded] roster_equipment.go:30-38 default ship/sparrow visuals 0x8dbd/0x8dc9 from capture frame389 injected into every roster card; roster.go:124-127 copies appearance bit-by-bit via readMSBUintBits (dup of copySchemaBits).
- [maintainability] selected_account_core.go handleSelectedAccountCore (:395-948) single ~550-line switch; SAClientAuthoritativeDataUpdate branch alone ~300 lines with manual bubbleMu lock juggling (bubbleLocked flag). Row kinds 0/2/4 and request kind 0x13 are literals. admitSelectedAccountCore re-parses its own request via ParseSelectedAccountJoinRequest(req.Marshal()) (:145). Auxiliary catalog remap story-missions -> "patrol_world" by name list (:183-190). SARefreshInspirations stored but unused ("server currently owns no inspiration entries"). Unknown tower-stream kinds fall through to `return true, nil` (silently swallowed).
- [dead/dup consts] selected_reference.go:10,14 selectedReferenceArrayStartBit (0x26) and selectedCharacterResourceKey (0x200000000ef35ec8, a captured character key) unused; selected_schema.go Schema* uint32 consts duplicate bapwire.SchemaID consts (SchemaRuntimeItem/SelectedCharacter/AccountInvestment/WorldCharacter) which are themselves unused outside bapwire.
- [legacy dup] sense_status.go "Legacy pre-publication fallback" claimSenseStatus watchdog (intro 2s / mission 1s) coexists with sensorIdlePublication; guardian_scene.go and mission_liveness.go still use the legacy path. selected_sense_replay.go file name ("replay") and comment about removed SelectedAccountRequest.Trailer are vestigial.
- [dup encoders] Two parallel typed models for the same native authority schemas: sensor_initialization.go SensorInitialState{Actor,Performance,Object,Trigger,Squad,AIObjective} + encodeSensorState (inline bit writes for 80800868 actor, 8080071e squad, 808004fa AI objective) vs the missionSensorState types ActorSensorState / SquadSensorState (squad_sensor_state.go) / PerformanceSensorState. ObjectInitialState/TriggerInitialState.record call encodeSensorState with hard-coded schema strings (sensor_commands.go:92-101). Squad has both SquadInitialState{Field5,Field12,Field13} and SquadSensorState{Generation,Unknown68,ObjectiveAttachment}: same wire fields, different names.
  - NOTE (root cause pointer): the bit checks in classifyMissionCombat/classifyPatrolBountyIncident/devils_lair_objectives/restoration_mission (`readMSBUintBits(payload,32,3)==2`, `readMSBUintBits(payload,35,64)` = character key) are exactly SensorIncidentHeader{Serial(32), Subject.Kind+1(3), Subject.Key(64)} which sensor_incident.go already decodes via readIncidentHeader. Use the typed header (subject kind==1 => character) and decode per-event payload schemas (80800d14/80800595 style) instead of byte-length windows.
- [magic] story_generation.go:282-290 bindStoryWorld maps auxiliary world role by map bubble (7,12->2; 6->3; 11->4) - Cosmodrome-specific constant table applied to every story catalog. advanceStoryStartup (:170) is a pass-through wrapper with an ignored request param. generatedStoryKind (:21) is yet another selection->kind table (see stringly-typed kinds finding: destinationCatalog, activityResourceDefinition, activityGlobalDefinition, completionPolicy, generatedStoryKind, handleDirector all switch on the same selections).
- [perf] tower_instance.go:50-72 associatedMain scans every main session (Registry RLock) on each call; it is called on nearly every activity request (lockDestinationAdmission, validateActivityServiceLease, attachGeneratedMission, ...). Cache the binding on the Session at admission.
- [byte offsets] tower_instance.go:318-331,350 bindTowerFireteamGuest reads the C03 join body with raw offsets (data[36:44] character key, data[12:44] identity) instead of ParseSelectedAccountJoin, which exists. towerInstance.managed comment "never fall back to solo replay" - replay-era wording.
- [hardcoded] story_scene_commands.go:17-29,96-104,153-196 per-mission scene annotations keyed by (kind, map bubble) with hash tokens 1051069757 / 2649989166 / 3522179077 / 1711789050 / 3725145051 and trigger name lists - authored content in code.
- [bytestream] tower_shared_state.go:489 releasedTowerAuthority GoalState `[]byte{0x20,0,8,0,0,0,4,0,0,0,0}` - WorldAuthorityGoal{...}.Marshal() exists (used in selected_account_host_state.go:133); :498 Hash 2166136261 literal (= EmptyDefinitionHash); identity maps with magic slots {0:3, 7:0x80000001} etc. tower_recovery.go:113-116 builds S17 claim as `append([]byte{epoch}, mask...) + 0xa0` ("authority kind 1, biased by four") instead of EntityAuthorityClaim.marshal() (entity_authority.go). publishMigratedSensors (:151-194) re-implements the sensor-ownership map writer (dup of sensorMapResponse/initialSensorOwnership). Unnamed SA row kinds 0x13,0x17,0x18,0x1a-0x1f,0x2a,0,1,2,4,5 across tower code; joinSharedTower re-parses via req.Marshal().
- [bytestream] tower_shared_state.go:700-728 joinSharedTower hand-writes an unnamed schema (8-bit 0, 1, 65 zero bits, 1,1, 0x80000005, owners, seq+1, 0x40aebf90, 16/7, 32768, scoreboard) inline; magic default bubble index 24 (:754,:835,:859). :738 sets responses[i].generated (never read). :903 unnamed kind 0x13 (entity allocation) in switch beside named SA kinds.
- [dup] world_authority.go comments that "narrower Tower bubble parser remains" - two parsers for 80800c56 (decodeWorldAuthority vs tower bubble reference parser).
- [heuristic/dup] warmind_objectives.go:30,:69 req.Marshal()[21:]; :60 interaction evidence = single event 2934 && len(payload)==13 or 2805 && len==58, owner via readMSBUintBits(payload,35,64) (= incident header subject key, again). Role carried in Session.restorationSocket (misnomer reused across missions).
- [incomplete] warmind_defense.go:39-41 wave2 gate "conservative preservation policy until that overlap condition is recovered". warmind_amplifier_projection.go:96 hard-coded waypoint XYZ/map bubble 11.
- [dup/perf] warmind_sparrow.go:38-45 pushAPIInventory (which projects inventory) then ProjectCharacterInventory again; scans all main sessions to find owner.
### db
- [artifact/security] store.go seedDefault/EnsureDefaultAccount/ensureDefaultAccountTx (3 copies) hard-code captured identity: account "local-account"/"User_1", parent key 4000000007bad13f, service token 0000f1376a2dc728, character key 200000000ef35ec8. migrations.go:accounts.parent_key_hex DEFAULT '4000000007bad13f' (schema default = captured retail key); account_identity.go reserves it. EnsureDefaultAccount is also called implicitly from read paths (AccountCurrencies on unscoped store, issueLocalLogin, createCharacterTx with empty account).
- [artifact] store.go showcaseSeedItems: "The capture already occupies primary slots 93 and 94 with Khvostov and Marshal-A. Rewrite those two captured instances in place" — rewrites captured key 60000019d4579372 (same key bap/guardian.go special-cases); fixed keys 60000019d6000003.. and fixed slots/orders derived from the capture layout.
- [bug-ish] "first account" fallbacks: SelectedAccount() ORDER BY id LIMIT 1, createCharacterTx `SELECT id FROM accounts ORDER BY id LIMIT 1`, issueLocalLoginAttempt accounts[0]. Unscoped store with >1 account silently picks lexicographically-first.
- [dead] containers table: only INSERTed (seed + createCharacterTx), never read. activity_sessions.tower_phase/activity_endpoint/selected_account_token_hex: written from bap/server.go but ActivitySession() has no production reader. item_plugs only reachable via debugapi grant.
- [redundant] items.id == runtime_key_hex always (grantItemWithPoliciesTx `id := item.RuntimeKeyHex`), yet code alternates between `item_id=?` with the key and `(SELECT id FROM items WHERE runtime_key_hex=?)`.
- [dup] account_history.go vs account_offers.go: near-identical decode/update (only length/nil-baseline differ). 3 copies of the default account INSERT. Class index→name `[]string{"titan","hunter","warlock"}` in import.go and quest_rewards.go (investment.Class exists). defaultSubclass/classScopedStarterName duplicate tables. starterLoadoutTemplates carries Warlock kinds that starterLoadoutForClass then overwrites for all classes (prototype remnant).
- [magic] import_progressions.go:50 entry_count literal 37 while progression_baseline uses len(ProgressionDefinitions()); mission_quests.go 500 XP literal twice (:result.XP and awardMissionQuestXPTx); demo glimmer hash 3159615086 literal twice (store.go, demo_inventory.go); legendaryMarksHash literal; starter_bucket_repair raw kinds.
- [design] progression_json is an untyped bag of ~20 ad-hoc keys (native_history, unlock flags + "legacy" duplicate, guardian_intro, first_run_cinematics_played, initial_progressions, inventory_state_version, import_history_*, mission_item_grants, warmind_sparrow_granted, showcase_seed_version, fixture_runtime_key_aliases, created_by "bap-0x01f5", ...). Receipts are stored inconsistently: some in tables (activity_awards, bounty_claims), some as JSON keys (mission_item_grants, warmind_sparrow_granted). completeNativeHistoryTx maintains two parallel representations (native_history + legacy unlock flags).
- [design] Runtime item keys come from two strategies: sequential high-water allocator and sha256-derived keys (questRewardKey, warmind sparrow, account parent repair). observeRuntimeKeyTx then jumps the high-water to a random point; the "established local starter allocation range" minimum (createCharacterTx 0x6001000000000000) becomes meaningless.
- [unsafe debug paths] EquipItem/MoveItem (debugapi only) skip eligibility, allow arbitrary container, and MoveItem to 'vault' keeps character_id; DeleteItemByRuntimeKey doesn't rebuild references (debugapi/bounties.go).
- [minor] api.go TransferItem: vaultBucketCountTx error checked only after `count >= layout.Capacity`; `layout, _ := InventoryLayout` ignores ok (unknown vault bucket -> Capacity 0 -> "vault full").
- [legacy migrations] demo_inventory.go/demo_baseline.go key off appearance source "titan-light8" and "fixture_runtime_key_aliases"; appearance.go legacy "bap-0x01f5" create-body offset 27. Fine as migrations but encode test-run identities into schema repair.
### debugapi / destinyapi
- [bug/security if Sandbox enabled] destinyapi/sandbox.go exposes debugapi "events" equip_item/move_item to players. They route to db.EquipItem/MoveItem, which skip itemEquipEligibility/exoticEquipEligibility (wrong class, under-level, 2 exotics) and accept any container (MoveItem 'equipped' with no character_equipment row; 'vault' leaves character_id). grant_item/item_received let a player mint any item (intentional sandbox?, but it bypasses every receipt/once-only rule in db).
- [remnant] debugapi/server.go lastDestinationLiveVerified/UnlockVerified are constant `return false`; responses embed narrative strings ("notes/capture-replacement-plan.md...", "June 16 captures", "uses_runtime_capture_file": false, "embedded_fixture": false) and literal child tokens "0xeb4b8439,0x0eb6ac38" in logs (:954,:1007). rahool handler logs packetPlan["payload_len"/"payload_sha256"] which inventoryMutationPacketPlan never sets. markResourcePacketPlanLiveAllocated has an unused param. debugapi quest tools depend on bap/quest_update.go's hard-coded knownQuestKinds (the only consumer).
- [perf] destinyapi/server.go character(): ListCharacters on the *unscoped* store and linear scan per mutation request (whole-DB scan).
- [magic/dup] destinyapi/projection.go:276 `hash = 215593132` (= investment.BucketLostItems). MyAccount/Vault ignores WithAccount error. EquipItems always replies equipStatus 1.
### investment
- [workaround] warmind_link_policy.go replays 4 history flags because they appeared in capture frames 55863/55865; "retail server write predicates have not been recovered". character_history.go HistoryInitialRestoration=673 justified by "Isolated RPCS3 trials". mission_quest_policy.go hard-codes activity→(rawKind, objective hash) for 3 activities (another per-activity table).
- [dup] quest chains exist in two catalogs: storyRewards.Chains and rewardPolicies.Chains; QuestChainStepByKind merges them (first wins). MissionRewardByKind keys by activity string — yet another activity table alongside bap's completionPolicy/destinationCatalog etc.
- [artifact] demo_*.json seeds are capture-derived (PayloadSHA256 field), plus db Showcase seed; fine as seeds but they tie the demo profile to capture slot layout.
- [ok] *_generated.go have generators under tools/.
### game
- [ops risk] runtime.go openDefinition rejects any persisted instance whose ScriptHash differs (any JS edit, including mission_common.js prepended to every script) -> in-flight missions become unopenable after deploy. Reload() exists to change the hash but has no caller (dead).
- [legacy/dup] Two open paths: Open (legacy, BuiltinDefinition with inline dark-within/guardian-intro/city-arrival) vs OpenDefinition (restoration/warmind/devils-lair have their own files; restoration also in BuiltinDefinition). legacySeen migration of in-snapshot dedupe set. city-arrival script is an empty no-op.
- [dup] activity.xp bounds: runtime.go emit hard-codes 1..250 while each Definition sets MaxAmount (200/250/55); Devils' Lair has no activity.xp capability.
- [weak typing] State round-trips through JSON (clone) so Go reads numbers as float64 (`scan["stage"].(float64)` in bap/warmind_scan.go); script deadline is wall-clock 100ms.
- [workaround] scripts repeatedly note "Capture-supported ... not a recovered retail predicate" (devils_lair.js:2,50,145; warmind.js:93,110) and checkpoint/respawn is "resume observation only", no rollback.
- [dup] bap/activity.go:~70-97 selects script per kind with if-chains (incl. city-arrival empty script literal, duplicated from game.BuiltinDefinition), then passes it to game.Open which overwrites d.Source anyway.
### stun
- [bug: unbounded state/DoS] stun/server.go:545-597 ensureBDDTLSSessionWithKey: every bdDTLS Init (unauthenticated UDP, arbitrary securityID, spoofable source) does a P-224 keygen and inserts `remote/securityID` into bddtlsSessions; entries are only marked `retired`, never deleted. The tag-uniqueness scan iterates the whole map per insert (O(N^2)). No securityID check before allocation when WorldHosts lookup misses (key nil).
- [noise] every packet (incl. keepalives, handshake packets) logged at Info with full hex (server.go handlePacket and handshake paths).
- [perf] alternate SignOn NAT probe opens a fresh UDP socket per probe (server.go ~handlePacket packet[3]==2).
- [remnant] p2p_capture.go: one-line wrapper DecodeCapturedP2P for capture tools.
### auth / misc
- [security] rpcnauth/ticket.go Verify has no replay protection (no single-use tracking; 15-min lifetime) and accepts any ticket for the shared service ID. Combined with v2/internal/http/server.go handleDemonwareAuth not requiring TLS (SignOn does), a sniffed ticket can be replayed for a Demonware session, or pasted into accountservice linkRPCN (first-come link) to take API control of a not-yet-linked victim account.
- [dup/magic] Bungie OAuth client ID "54896" hard-coded in both cmd/ad-astra-auth/main.go:37 and accountservice/server.go:125. worldhost/directory.go Retire uses 0x811c9dc5 literal (= EmptyDefinitionHash/FNV basis, also 2166136261 in tower code). LookupProbe is O(N).
- [ok] persistence, securetoken, changelog, observability, identity: nothing notable.
