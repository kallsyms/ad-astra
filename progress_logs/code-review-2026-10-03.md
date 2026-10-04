1. Bugs and security

- Anyone with the client constants can decrypt any BAP session. The token and MAC keys are fixed (internal/bapwire/token_keys.go) and are sent to the client in SignOn. Each session's BAP key is then sealed under those same keys with a fixed IV, "d1-local-bap-iv" (bap/server.go:894-911, local_session.go). In insecure mode the session key itself is also a constant.
- RPCN tickets can be replayed. rpcnauth/ticket.go doesn't track tickets as single-use, and they stay valid for 15 minutes. Demonware auth doesn't require TLS, unlike SignOn (http/server.go:182). So a sniffed ticket could get a Demonware session as that user, or be pasted into accountservice linkRPCN to claim a victim's account that isn't linked yet.
- The STUN session map grows forever (DoS). In stun/server.go:545-597, every unauthenticated bdDTLS Init does a P-224 keygen and adds a map entry. Entries are only marked retired, never deleted, and the tag search scans the whole map on every insert.
- One player's state can disconnect another player. These loops return an error when a session other than the requester's has no selected character, and the requester's connection then drops:
  - bap/bounties.go:248: all sessions on the server, every account.
  - bap/guardian.go:138: other sessions on the same account.
  - bap/public_peers.go:31-46: the peer whose name matched.

  Each loop also costs one DB query per session.
- The sandbox bypasses equip rules. If the sandbox is enabled, destinyapi/sandbox.go passes equip_item/move_item through to db.EquipItem/MoveItem. Those skip the class, level and exotic checks, and accept any container value.
- Metrics are wrong. Any activity counts as "cosmodrome", including moon, mars and venus (bap/metrics.go:35). The activity-name list doesn't match the real kind names, so warmind, guardian, city, moon and others land in "unknown".
- "First account" fallbacks pick the wrong account. With an unscoped store (insecure mode, more than one account), these silently use the alphabetically first account: ListAccounts()[0] (bap/roster.go:193, generated_responses.go), SelectedAccount with LIMIT 1, createCharacterTx, and issueLocalLogin.
- A captured retail key is a silent fallback. defaultAccountParentKey = 0x4000000007bad13f (bap/projector.go:16) is used when the DB lookup fails. It's also the schema default for accounts.parent_key_hex.
- Small bugs:
  - AppendDemonwareSockAddr uses net.IPv4(127,0,0,1) without .To4(), so it writes 16 address bytes (internal/stunwire/wire.go:468).
  - Session.clientIDs/serverIDs grow without limit for the life of a session.
  - activityServiceLeases are never removed and keep *Session alive.
  - associatedMain scans every session on almost every request.
- Deploy risk. game/runtime.go refuses to open a saved mission whose script hash changed. Any JS edit, including mission_common.js, which is prepended to every script, strands missions that are in progress. Reload() exists for this but nothing calls it.

2. Workarounds from dynamic testing whose root cause is unknown

- Combat, XP and objective credit are guessed from incident event tags and payload lengths. This is mission_stats.go classifyMissionCombat (tags 606/1484/1893, length 168 or 176–220, plus a special case for the "Devils' Lair J" fall death). The same applies to respawn (len==76), wizard kills, Ghost interactions and the near-duplicate in bounties.go.
  - The root cause is partly in hand already: readMSBUintBits(payload,32,3)==2 and (payload,35,64) are just the subject kind and key of SensorIncidentHeader, which readIncidentHeader already decodes. What's missing is decoding each event's payload schema.
- Message ordering copied from capture timing:
  - Resource push waits for the second ack gate (ackGateSeen >= 2).
  - Director 0x20/0x0068 replies are deferred until message 0x12.
  - writeMessages coalesces each batch into one TCP write because the client "rejects partial bursts". TCP gives no such guarantee, so the real precondition is still unknown (bap/server.go:679, 1227-1350).
- The Devils' Lair checkpoint advance() encodes trial traces. It special-cases what runs "M", "Refinery L", "P" and "Z" happened to send, and copies unknownCountdownOffset=630720000 from a capture. The Extra/Goal phase semantics are still unknown, and it only works solo.
- Guardian scene: it sends an extra status during C06 traffic to avoid the "baboon" error seen in runs Z/AA, and cue timings are replayed from capture frames 1083–1194.
- Other capture- or trial-driven values:
  - Warmind's four link flags come from capture frames 55863/55865.
  - HistoryInitialRestoration=673 was found in RPCS3 trials.
  - The Sepiks demand count was tuned from "trial AA".
  - The Blast and Hangar door "empirical candidates" are still unverified.

3. Leftovers from test runs

- The captured key 60000019d4579372 is special-cased in bap/guardian.go:119 ("upgrade previous local demo grd also rewrites it in place, based on the capture's slot layout.
- The seed identity is a captured account, hard-coded in three places in db/store.go: local-account/User_1, 200000000ef35ec8, token 0000f1376a2dc728.
- Capture and run names are still in the code:
  - DestinationProjectionMode values like venus_20260728_mission, moon_p0_p2.
  - Effect names warmind_*_release_9/10/11 and dark_lunar_47..55.
  - *-replay metric names.
  - Captured request payloads in generated.go, compared byte-for-byte only to produce log labels.
- The DB keeps capture and prototype provenance: migrations key off titan-light8, fixture_runtime_key_aliases and bap-0x01f5.

4. Hard-coded byte streams that should be structs

- packets.go: Director status, launch gate {0x2a,0x00} and the config 0x13 response are hand-built protobuf. TokenRaw echoes the client's raw varint bytes.
- announcements.go uses {0x00,0xc8,0x20,0x00}.
- character_change.go hand-builds a 9-byte body; AccountCharacterLinks already encodes it.
- tower_shared_state.go:489, 700-728 and tower_recovery.go (the raw 0xa0 claim byte).
- Bit-patching after serialization: data[0] |= 0x80, writeMSBUintBits(body,41,…), and exact-size asserts (414, 199 and 341 bits; len == 106).
- mission_rewards.go copies 1238 bits out of a pre-serialized item row.
- About 11k lines of machine-transcribed command tables (*_effect_commands.go, *_scene_commands.go), with no generator checked in and fields named Field0..Field8.

5. Duplicated implementations

- Bit helpers exist in both internal/bitstream and projector.go, plus readOpaqueBits, copySchemaBits and bubbleReader. encodeProtoVarint duplicates wire.Encoder.
- The sensor-record list writer is re-implemented about 12 times, although marshalOrderedSensorRecords alrea
- Paired implementations of the same thing:
  - Two encoders for the same schemas (SensorInitialState vs the *SensorState types).
  - Two command types (guardianSensorCommand vs storySensorCommand).
  - Two parsers for schema 80800c56.
  - Devils' Lair late phases written twice (a byte version and a typed version).
- Three copies of the cinematic state machine (guardian, city, destination startup).
- XP tables disagree: guardian_combat.go has 658=10 where cosmodrome_combat_xp.go has 658=20. Devils' Lair u
- The per-activity definition is split across about 8 switch statements/tables: activityGlobalDefinition, activityResourceDefinition, destinationCatalog, completionPolicy, generatedStoryKind, handleDirector, MissionRewardByKind and SupportedMissionQuestObjective. The script selection in bap/activity.go repeats game.BuiltinDefinition.
- Other duplicates:
  - "Initial progressions + ListRewardProgressions" is repeated in at least 4 files.
  - pushCharacterInventory and pushConstructedCharacterInventory are near-duplicates.
  - equipment_sync and pushAPIInventory have diverged: equipment_sync omits talents.
  - Quest chains live in two catalogs.
  - The db account history and offers code is duplicated.
  - 12 places call req.Marshal()[21:] where req.Body would do.

6. Dead or incomplete code

- 88 functions are used only by tests. One is risky: Registry.DispatchDebugEvent broadcasts to every account.
- Dead or unread pieces:
  - The non-retail SignOn branch.
  - 30 IV derivations and 8 HMAC derivations in stunwire, of which only one of each is used.
  - The resource.go wrapper types.
  - The hard-coded quest table in quest_update.go, used only by debugapi.
  - The containers table and activity_sessions runtime columns, which are written but never read.
  - The generated response flag, which is set in 10 places and never read.
- Incomplete features:
  - Rahool decryption always fails.
  - Strikes other than Devils' Lair are rejected.
  - Devils' Lair checkpoints only work solo.
  - 8 of the 12 activity globals have no source.
  - peerprofile only implements startup-carrier retirement.
  - Warmind wave 2 waits for wave 1 to fully clear, as a "conservative" stand-in until the retail overlap rule is known.
  - Checkpoint and respawn only resume observation; they don't roll anything back.

Suggested order:
1. Session key derivation and RPCN replay.
2. The STUN map limit and the cross-session error propagation.
3. Decode incident payloads properly; that removes most of section 2's guesses at once.
4. Merge the activity definition tables and the duplicate encoders.
5. Delete the dead code and the capture-era leftovers.

I haven't changed any code. I can turn the full list into a shareable page if that's useful.
