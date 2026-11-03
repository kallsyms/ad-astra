# Equipment and investment named-field list

This is a declaration list, not a gameplay pass. Exact AST IDs, source positions, claims and pending statuses are in `inventory.json`. Type aliases, constants, dormant and excluded fields remain in that machine-readable inventory.

## Struct fields

### internal/bapwire/generated.go

- `EquipItemRequest`: `ItemKey` (uint64), `Tail` (byte).
- `VaultTransferRequest`: `Operation` (uint16), `ItemKey` (uint64), `Tail` ([]byte).

### v2/internal/bap/api_inventory.go

- `*Session.pushAPIInventory.requested`: `CharacterID` (string).

### v2/internal/bap/character_progressions.go

- `loadCharacterProgressions.profile`: `Initial` ([][3]int32).

### v2/internal/bap/equipment_record.go

- `equipmentRecord`: `key` (uint64), `kind` (int), `arrangement` (int), `pattern` (int), `dyes` ([]db.ItemDye).

### v2/internal/bap/generated.go

- `CreateCharacterRequest`: `Class` (string), `Race` (string), `Gender` (string), `RawBody` ([]byte).
- `UseRewardPackageRequest`: `HasKey` (bool), `RawKind` (uint16), `Count` (int32), `PackageKey` (uint64), `Tail` ([]byte).

### v2/internal/bap/inventory_mutation.go

- `InventoryMutation`: `CharacterID` (string), `ParentKeyHex` (string), `OldRuntimeKeyHex` (string), `RuntimeKeyHex` (string), `RawBAPKind` (uint16), `Sequence` (uint32), `Marker` (string), `SelectedReferenceMode` (string).

### v2/internal/bap/item_received.go

- `ItemReceivedBundleInput`: `ParentKeyHex` (string), `Sequence` (uint32), `RuntimeKeyHex` (string), `RawBAPKind` (uint16), `Marker` (string), `SelectedReferenceMode` (string), `NextItemOrder` (uint32), `SelectedReferenceSlot` (*int).

### v2/internal/bap/item_state.go

- `RuntimeItemState`: `Key` (uint64), `Metadata` (uint64), `MetadataState` (uint8), `RawKind` (uint16), `Talents` (investment.TalentState), `MaterialVariant` (byte), `ObjectiveSelectors` ([8]int16), `Objectives` ([8]int32).

### v2/internal/bap/mission_rewards.go

- `missionRewardItem`: `State` (RuntimeItemState), `Quantity` (uint32), `Kind` (uint16).

### v2/internal/bap/quest_persistence.go

- `*Session.pushPersistedQuestProgress.request`: `CharacterID` (string).

### v2/internal/bap/quest_rewards.go

- `QuestVendorRequest`: `Sale` (int), `Event` (int), `Vendor` (int), `Action` (int).

### v2/internal/bap/quest_update.go

- `QuestKindDefinition`: `RawBAPKind` (uint16), `PublicHash` (uint32), `Name` (string), `TailSelector` (uint16), `SelectedSlot` (int).
- `QuestUpdateBundleInput`: `ParentKeyHex` (string), `Sequence` (uint32), `OldRuntimeKeyHex` (string), `RuntimeKeyHex` (string), `RawBAPKind` (uint16), `TailSelector` (uint16), `NextItemOrder` (uint32), `SelectedSlot` (int), `SelectedMeta` ([3]*int32), `IncludeSelectedReference` (bool).

### v2/internal/bap/resource_state.go

- `CharacterInvestmentState`: `Character` (db.Character), `Items` ([]db.Item), `References` ([]db.SelectedItemReference), `NextItemOrder` (uint32), `Progressions` ([]CharacterProgression), `History` ([]uint8), `NativeValues` ([]int32), `Appearance` (*bapwire.Appearance), `InitializeParticipation` (bool).
- `CharacterProgression`: `Values` ([3]int32), `DefinitionIndex` (int16).
- `AccountInvestmentState`: `Key` (uint64), `CharacterKeys` ([]uint64), `CharacterCapacity` (uint32), `SelectedCharacter` (uint64), `Preferences` ([]byte), `Items` ([]db.Item), `Currencies` ([]identity.Currency), `Offers` ([]uint8), `History` ([]uint8).
- `WorldCharacterState`: `Investment` (CharacterInvestmentState), `Talents` ([]db.ItemTalentState).

### v2/internal/bap/selected_reference.go

- `SelectedReferenceEntry`: `Slot` (int), `Kind` (*uint16), `Key` (*uint64), `Meta` ([3]*int32).

### v2/internal/bap/talent_upgrade.go

- `TalentNodeUpgradeRequest`: `ItemKey` (uint64), `NodeIndex` (int).

### v2/internal/bap/vendor_purchase.go

- `VendorPurchaseRequest`: `Sale` (int), `Vendor` (int), `HasTimestamp` (bool), `Timestamp` (uint64).

### v2/internal/db/account_weekly_awards.go

- `AccountWeeklyAward`: `PolicySlot` (string), `Limit` (int), `Currency` (uint32), `Quantity` (int), `Cap` (int), `Claimed` (bool), `ClaimIndex` (int), `Credited` (int).

### v2/internal/db/activity_awards.go

- `ActivityAward`: `QuestChanges` (*QuestVendorActionResult), `SubclassXP` (*SubclassXPAward), `Checkpoint` (*CheckpointMutation), `CompleteGuardianIntro` (bool), `ActivityHash` (uint32), `CompletedHistory` ([]int), `InstanceID` (string), `EventID` (string), `AccountID` (string), `CharacterID` (string), `DeferItemsUntilReturn` (bool), `EquipEmptyBucketsOnDelivery` (bool), `CompletedAtUnixMilli` (int64), `CompletionCommandID` (string), `Progressions` ([]ActivityProgressionAward), `Items` ([]GrantItemInput), `Stacks` ([]StackAward), `QueueStacksOnOverflow` (bool), `Weekly` ([]WeeklyAward), `AccountWeekly` ([]AccountWeeklyAward), `Discovery` (*DiscoveryAward), `Glimmer` (int).
- `DiscoveryAward`: `Slot` (int), `Group` ([]int), `Rewards` ([][]StackAward).
- `ActivityProgressionAward`: `Slot` (int), `Amount` (int32).
- `*Store.applyActivityAwardAttempt.instance`: `Owner` (string), `State` (map[string]any), `Activity` (string), `ActivityHash` (uint32), `Pending` ([]completionAwardCommand).

### v2/internal/db/api.go

- `APIMutation`: `CharacterID` (string), `ItemKey` (string), `Action` (string), `ItemHash` (uint32), `Amount` (int), `State` (bool), `ToVault` (bool), `ItemKeys` ([]string).

### v2/internal/db/bounties.go

- `RewardProgression`: `EntryCount` (int), `Slot` (int), `Values` ([3]int32).
- `BountyClaim`: `CharacterID` (string), `RuntimeKeyHex` (string), `Slot` (int), `NextItemOrder` (int), `Definition` (investment.BountyDefinition), `ClaimedAt` (string), `QuestChanges` (*QuestVendorActionResult), `SubclassXP` (*SubclassXPAward).

### v2/internal/db/equip_eligibility.go

- `EquipEligibility`: `Reason` (int), `RequiredLevel` (int), `message` (string).

### v2/internal/db/heroic_strike_awards.go

- `completionAwardCommand`: `ID` (string), `Type` (string), `Objective` (string), `Participant` (string), `Amount` (int32), `IssuedAtUnixMilli` (int64).

### v2/internal/db/import.go

- `ImportResult`: `CharacterID` (string), `ImportedItems` (int), `ImportedVaultItems` (int), `ImportedCurrencies` (int), `ImportedProgressions` (int), `ImportedActivities` (int), `ImportedQuestHistory` (int), `AccountAlreadyImported` (bool), `Skipped` ([]uint32), `Warnings` ([]string), `AlreadyImported` (bool).
- `BungieImportSource`: `MembershipType` (int), `MembershipID` (string), `CharacterID` (string).

### v2/internal/db/import_progressions.go

- `importProgressionsTx.source`: `Progressions` ([]json.RawMessage), `Level` (json.RawMessage).
- `importProgressionsTx.counter`: `Current` (*int32).
- `importProgressionsTx.activities`: `Available` ([]json.RawMessage).
- `importProgressionsTx.a`: `Hash` (uint32).
- `importProgressionsTx.advisors`: `Quests` (map[string]json.RawMessage).
- `importProgressionsTx.q`: `Hash` (uint32), `Completed` (bool).
- `*Store.ProgressionView.profile`: `Initial` ([][3]int32).

### v2/internal/db/import_references.go

- `rebuildCharacterReferencesTx.row`: `key` (string), `bucket` (string), `container` (string), `count` (int), `kind` (int).
- `rebuildCharacterReferencesTx.metadata`: `count` (sql.NullInt64), `order` (sql.NullInt64), `extra` (sql.NullInt64), `source` (string).

### v2/internal/db/import_talents.go

- `importTalents.constraint`: `modulus` (int), `value` (int).
- `ItemTalentState`: `RuntimeKeyHex` (string), `State` (investment.TalentState).

### v2/internal/db/item_dismantles.go

- `ItemDismantleRequest`: `AccountID` (string), `CharacterID` (string), `RequestID` (string), `ItemKey` (string), `RawKind` (uint16), `Count` (int32).
- `ItemDismantleResult`: `Inventory` (QuestVendorActionResult), `PolicyVersion` (string), `Glimmer` (int), `Marks` (int), `Materials` ([]StackAward).
- `itemDismantleDecision`: `Result` (ItemDismantleResult), `Rejection` (string).

### v2/internal/db/mission_quests.go

- `MissionQuestResult`: `InstanceID` (string), `EventID` (string), `AccountID` (string), `CharacterID` (string), `Activity` (string), `Outcome` (string), `Progress` (*QuestProgress), `Claim` (*QuestRewardClaim), `XP` (int32), `QuestChanges` (*QuestVendorActionResult).
- `*Store.applyMissionQuestProgressAttempt.instance`: `Owner` (string), `Activity` (string).
- `*Store.applyMissionQuestProgressAttempt.history`: `Completed` (bool).

### v2/internal/db/pending_stack_awards.go

- `*Store.DeliverPendingStackAwards.identity`: `instance` (string), `event` (string).

### v2/internal/db/progression_baseline.go

- `initializeMissingRewardProgressionTx.p`: `Initial` ([][3]int32), `CreatedBy` (string).

### v2/internal/db/quest_acquisition.go

- `QuestAcquisitionReceipt`: `CharacterID` (string), `PolicyID` (string), `QuestHash` (uint32), `StepHash` (uint32), `RawKind` (uint16), `RuntimeKeyHex` (string), `DefinitionVersion` (string), `AcquiredAt` (string), `NativeValuesUpdated` (bool).

### v2/internal/db/quest_activity_start.go

- `*Store.ApplyQuestActivityStart.func@18.literal@48`: `Character` (string), `Instance` (string), `Account` (string), `Activity` (string), `Hash` (uint32).

### v2/internal/db/quest_combat_facts.go

- `QuestCombatEvidence`: `Destination` (string), `CombatantHash` (uint32), `PayloadSHA256` (string), `SourceSerial` (int32), `SourceCharacter` (uint64), `LifetimeID` (string).
- `QuestCombatFactRequest`: `AccountID` (string), `CharacterID` (string), `InstanceID` (string), `Destination` (string), `EventID` (string), `CombatantHash` (uint32), `PayloadSHA256` (string), `SourceSerial` (int32), `SourceCharacter` (uint64), `LifetimeID` (string).
- `questCombatRequestFromEvent.source`: `ID` (string), `Type` (string), `Data` (map[string]json.RawMessage).
- `*Store.ApplyQuestCombatFact.func@239.event`: `ID` (string), `Type` (string), `Data` (map[string]json.RawMessage).
- `*Store.ApplyQuestCombatFact.func@239.snapshot`: `Owner` (string).

### v2/internal/db/quest_combat_migration.go

- `backfillQuestCombatOccurrencesTx.receipt`: `eventID` (string), `characterID` (string), `receiptJSON` (string), `requestJSON` (string).

### v2/internal/db/quest_eligibility.go

- `questPredicate`: `known` (bool), `matches` (bool).
- `questCompletedTx.history`: `Completed` (bool).
- `questProgressionRankTx.profile`: `Initial` ([][3]int32), `CreatedBy` (string).

### v2/internal/db/quest_facts.go

- `QuestFactRequest`: `AccountID` (string), `CharacterID` (string), `EventID` (string), `Kind` (string), `ItemKey` (string), `BountyKey` (string), `InstanceID` (string), `AwardEventID` (string), `ActivityHash` (uint32), `ItemHash` (uint32), `PriorStepHash` (uint32), `SubclassHash` (uint32), `VendorIndex` (int), `Event` (int), `Action` (int), `Sale` (int).
- `questFactEvidence`: `identity` (string), `activityKind` (string), `activityHash` (uint32), `itemHash` (uint32).
- `questActiveItem`: `key` (string), `kind` (uint16), `publicHash` (uint32).

### v2/internal/db/quest_loot.go

- `QuestLootAllocation`: `Slot` (int), `RawKind` (int), `Quantity` (int32), `Category` (int), `SourceSerial` (int32), `SourceCharacter` (uint64), `AllocationID` (int32).
- `QuestLootState`: `Counter` (int32), `Slots` ([]QuestLootAllocation).
- `QuestLootPickupRequest`: `AccountID` (string), `CharacterID` (string), `RequestID` (string), `InstanceID` (string), `LifetimeID` (string), `Category` (int), `SourceSerial` (int32), `SourceCharacter` (uint64), `AllocationID` (int32).
- `questLootBinding`: `Allocation` (QuestLootAllocation), `PolicyID` (string), `PolicyVersion` (string), `QuestKey` (string), `Definition` (investment.QuestDefinition), `DefinitionVersion` (string), `ObjectiveHash` (uint32), `SourceEventID` (string), `SourcePayloadHash` (string).

### v2/internal/db/quest_native_results.go

- `NativeActivityResultRequest`: `AccountID` (string), `CharacterID` (string), `InstanceID` (string), `EventID` (string), `ActivityHash` (uint32), `PayloadSHA256` (string).
- `preparedNativeQuest`: `Key` (string), `Definition` (investment.QuestDefinition), `DefinitionVersion` (string), `Objectives` ([]QuestObjectiveChange).

### v2/internal/db/quest_parent_conflicts.go

- `QuestParentConflict`: `ParentHash` (uint32), `Items` ([]QuestParentConflictItem).
- `QuestParentConflictItem`: `RuntimeKey` (string), `RawKind` (uint16).
- `questParentConflictError`: `parent` (uint32).

### v2/internal/db/quest_progress.go

- `QuestObjectiveChange`: `Hash` (uint32), `Value` (int32).
- `*QuestObjectiveChange.UnmarshalJSON.input`: `Hash` (*uint32), `Value` (*int32).
- `QuestProgressMutation`: `CharacterID` (string), `RuntimeKeyHex` (string), `EventID` (string), `Mode` (string), `Objectives` ([]QuestObjectiveChange), `ExpectedRevision` (*int64).
- `QuestProgress`: `CharacterID` (string), `RuntimeKeyHex` (string), `Definition` (investment.QuestDefinition), `Values` ([8]int32), `Revision` (int64), `UpdatedAt` (string), `DefinitionVersion` (string), `ObjectivesComplete` (bool).

### v2/internal/db/quest_purchases.go

- `QuestVendorPurchaseRequest`: `AccountID` (string), `CharacterID` (string), `RequestID` (string), `Vendor` (int), `Sale` (int), `HasTimestamp` (bool), `Timestamp` (uint64).
- `questPurchaseDecision`: `PolicyID` (string), `DefinitionVersion` (string), `CurrencyCosts` ([]QuestCurrencyCost), `Result` (QuestVendorActionResult), `Rejection` (string).

### v2/internal/db/quest_rewards.go

- `QuestCurrencyCost`: `Hash` (uint32), `Quantity` (int).
- `QuestRewardClaim`: `CompletedProgress` (QuestProgress), `CompletionRequest` (string), `CharacterID` (string), `RuntimeKeyHex` (string), `StepHash` (uint32), `ChoiceHash` (uint32), `SuccessorKey` (string), `GrantedItems` ([]string), `RetiredKeys` ([]string), `Marks` (int), `Glimmer` (int), `ClaimedAt` (string), `DefinitionVersion` (string), `Acquisitions` ([]QuestAcquisitionReceipt), `NativeValuesUpdated` (bool), `ProgressRequests` (map[string]string), `CurrencyCosts` ([]QuestCurrencyCost), `SubclassXP` (*SubclassXPAward).
- `claimQuestStepTx.history`: `Completed` (bool).
- `consumeQuestCostTx.stack`: `k` (string), `n` (int).

### v2/internal/db/quest_transitions.go

- `questCharacter`: `Class` (string), `Level` (int), `ProgressionJSON` (string).

### v2/internal/db/quest_vendor_actions.go

- `QuestVendorActionRequest`: `AccountID` (string), `CharacterID` (string), `RequestID` (string), `Vendor` (int), `Event` (int), `Action` (int), `Sale` (int).
- `QuestVendorActionResult`: `CharacterID` (string), `Outcome` (string), `RetiredKeys` ([]string), `GrantedKeys` ([]string), `Claim` (*QuestRewardClaim), `AcquiredKey` (string), `Claims` ([]QuestRewardClaim), `Acquisitions` ([]QuestAcquisitionReceipt), `NativeValuesUpdated` (bool), `LootUpdated` (bool).
- `QuestVendorActionEligibility`: `PolicyID` (string), `Kind` (string), `QuestHash` (uint32), `StepHash` (uint32), `RawKind` (uint16), `Vendor` (int), `Event` (int), `Action` (int), `Sale` (int), `Eligible` (bool), `Reason` (string).
- `questVendorDecision`: `Result` (QuestVendorActionResult), `Rejection` (string).
- `*Store.applyQuestVendorActionAttempt.candidate`: `transition` (*investment.QuestStepTransition), `acquisition` (*investment.QuestAcquisitionPolicy), `binding` (investment.QuestVendorBinding).

### v2/internal/db/reference_order.go

- `initializeReferenceOrdersTx.missingOrder`: `character` (string), `key` (string).
- `initializeReferenceOrdersTx.receipt`: `Next` (int), `Items` ([]GrantItemInput).

### v2/internal/db/relic_activity_rewards.go

- `applyRelicActivityRewardTx.literal@79`: `ids` ([]uint16), `required` (bool).

### v2/internal/db/relic_drops.go

- `applyDvalinDropTx.literal@51`: `RawKind` (uint16), `RuntimeKey` (string).

### v2/internal/db/relic_turn_ins.go

- `relicTurnInReceipt`: `RawKind` (uint16), `Result` (QuestVendorActionResult), `ClaimedAtUnixMilli` (int64), `AvailableAtUnixMilli` (int64).

### v2/internal/db/relic_warsats.go

- `RelicWarsatCompletionRequest`: `AccountID` (string), `CharacterID` (string), `InstanceID` (string), `EventID` (string), `Planet` (string), `CompletedAtUnixMilli` (int64).

### v2/internal/db/stack_awards.go

- `StackAward`: `ItemHash` (uint32), `Quantity` (int), `PowerLevel` (int).
- `grantStacksTx.stack`: `key` (string), `count` (int).

### v2/internal/db/store.go

- `ItemDye`: `Channel` (int), `Color` (int).
- `Item`: `Dyes` ([]ItemDye), `ID` (string), `OwnerAccountID` (string), `CharacterID` (string), `RuntimeKeyHex` (string), `PublicHash` (int64), `RawBAPKind` (int), `Name` (string), `Bucket` (string), `Container` (string), `PowerLevel` (int), `StackCount` (int), `Locked` (bool), `CreatedAt` (string), `UpdatedAt` (string).
- `ItemPlug`: `ID` (int64), `ItemID` (string), `Socket` (int), `PlugHash` (int64), `Enabled` (bool), `CreatedAt` (string), `UpdatedAt` (string).
- `SelectedItemReference`: `CharacterID` (string), `RuntimeKeyHex` (string), `RawBAPKind` (int), `Slot` (int), `NextItemOrder` (int), `Meta0` (*int), `ItemOrder` (*int), `Meta2` (*int), `Source` (string), `CreatedAt` (string), `UpdatedAt` (string).
- `GrantItemInput`: `RuntimeKeyIsPreview` (bool), `OwnerAccountID` (string), `CharacterID` (string), `RuntimeKeyHex` (string), `PublicHash` (int64), `RawBAPKind` (int), `Name` (string), `Bucket` (string), `Container` (string), `PowerLevel` (int), `StackCount` (int), `Locked` (bool), `Plugs` ([]GrantPlugInput), `SelectedRef` (*SelectedItemReferenceInput).
- `GrantPlugInput`: `Socket` (int), `PlugHash` (int64), `Enabled` (bool).
- `SelectedItemReferenceInput`: `CharacterID` (string), `RuntimeKeyHex` (string), `RawBAPKind` (int), `Slot` (int), `NextItemOrder` (int), `Meta0` (*int), `ItemOrder` (*int), `Meta2` (*int), `Source` (string).
- `starterLoadoutTemplate`: `RawBAPKind` (int), `PublicHash` (int64), `Name` (string), `Bucket` (string), `Container` (string), `PowerLevel` (int).
- `showcaseSeedItem`: `runtimeKeyHex` (string), `publicHash` (int64), `rawBAPKind` (int), `name` (string), `bucket` (string), `selectedSlot` (int), `itemOrder` (int).

### v2/internal/db/strike_quest_credit.go

- `StrikeQuestReceipt`: `InstanceID` (string), `CommandID` (string), `Credit` (string), `CharacterID` (string), `RuntimeKeys` ([]string), `RetiredKeys` ([]string), `GrantedKeys` ([]string), `Claims` ([]QuestRewardClaim), `NativeValuesUpdated` (bool).

### v2/internal/db/subclass_xp.go

- `SubclassXPAward`: `ItemKey` (string), `Amount` (int32), `Before` ([3]int32), `After` ([3]int32), `DefinitionVersion` (string).
- `awardEquippedSubclassXPTx.equipped`: `raw` (string), `id` (string), `key` (string), `kind` (uint16), `hash` (uint32).

### v2/internal/db/talent_upgrades.go

- `TalentNodeUpgradeRequest`: `AccountID` (string), `CharacterID` (string), `RequestID` (string), `ItemKey` (string), `NodeIndex` (int), `SwitchOnly` (bool).
- `talentUpgradeDecision`: `DefinitionVersion` (string), `Result` (QuestVendorActionResult), `Rejection` (string).

### v2/internal/db/vendor_purchases.go

- `VendorPurchase`: `CharacterID` (string), `Vendor` (int), `Sale` (int), `HasTimestamp` (bool), `Timestamp` (uint64), `ConsumedKey` (string), `GrantedKey` (string), `GrantedKind` (uint16).

### v2/internal/db/warmind_sparrow.go

- `*Store.grantWarmindSparrowAttempt.instance`: `Owner` (string), `Activity` (string).

### v2/internal/db/weekly_awards.go

- `WeeklyAward`: `PolicySlot` (string), `Stacks` ([]StackAward), `Progressions` ([]ActivityProgressionAward), `Claimed` (bool).

### v2/internal/debugapi/requests.go

- `equipItemRequest`: `CharacterID` (string), `RuntimeKeyHex` (string), `Bucket` (string).
- `moveItemRequest`: `RuntimeKeyHex` (string), `Container` (string).
- `bountyRemovalRequest`: `Action` (string), `CharacterID` (string), `RuntimeKeyHex` (string).

### v2/internal/debugapi/server.go

- `itemReceivedRequest`: `CharacterID` (string), `OwnerAccountID` (string), `RuntimeKeyHex` (string), `PublicHash` (int64), `RawBAPKind` (debugUint16Param), `CompactItemKind` (debugUint16Param), `Name` (string), `Bucket` (string), `Container` (string), `PowerLevel` (int), `Quantity` (int), `StackCount` (int), `Locked` (bool), `Plugs` ([]db.GrantPlugInput), `Marker` (string), `Sequence` (debugUint32Param), `SelectedReferenceMode` (string), `NextItemOrder` (debugUint32Param), `SelectedSlot` (*int), `SessionID` (string), `DryRun` (bool), `DispatchConstructedInventory` (bool).
- `characterUnlockFlagRequest`: `Action` (string), `CharacterID` (string), `SourceSlot` (*int), `PublicHash` (debugUint32Param), `RuntimeID` (debugUint16Param), `Value` (*int), `DryRun` (bool).
- `unlockFlagDefinitionView`: `SourceSlot` (int), `PublicHash` (uint32), `PublicHashHex` (string), `RuntimeID` (uint16), `RuntimeIDHex` (string), `Name` (*string), `Annotation` (string), `UsageCount` (int), `Usages` ([]investment.UnlockFlagUsage).
- `characterUnlockFlagView`: `SourceSlot` (int), `PublicHash` (uint32), `PublicHashHex` (string), `RuntimeID` (uint16), `RuntimeIDHex` (string), `Name` (*string), `Annotation` (string), `UsageCount` (int), `Usages` ([]investment.UnlockFlagUsage), `Effective` (uint8), `HasOverride` (bool), `Override` (*uint8).
- `questProgressionRequest`: `CharacterID` (string), `Quest` (string), `Marker` (string), `Step` (string), `Sequence` (debugUint32Param), `SkipCompanionState` (bool), `SessionID` (string), `DryRun` (bool).
- `questDebugRequest`: `Action` (string), `CharacterID` (string), `OwnerAccountID` (string), `RuntimeKeyHex` (string), `NewRuntimeKeyHex` (string), `Quest` (string), `PublicHash` (debugUint32Param), `RawBAPKind` (debugUint16Param), `CompactItemKind` (debugUint16Param), `WireID` (debugUint16Param), `TailSelector` (debugUint16Param), `Name` (string), `NextItemOrder` (debugUint32Param), `SelectedSlot` (*int), `Meta0` (*int), `ItemOrder` (*int), `Meta2` (*int), `Sequence` (debugUint32Param), `SessionID` (string), `DryRun` (bool), `Dispatch` (*bool).
- `debugUint16Param`: `Value` (uint16), `Set` (bool).
- `debugUint32Param`: `Value` (uint32), `Set` (bool).
- `questDebugDefinition`: `RawBAPKind` (int), `RawBAPKindHex` (string), `PublicHash` (uint32), `PublicHashHex` (string), `Name` (string), `TailSelector` (uint16), `TailSelectorHex` (string), `SelectedSlot` (int).
- `questDebugRecord`: `CharacterID` (string), `RuntimeKeyHex` (string), `PublicHash` (int64), `PublicHashHex` (string), `RawBAPKind` (int), `RawBAPKindHex` (string), `Name` (string), `Bucket` (string), `Container` (string), `SelectedSlot` (*int), `NextItemOrder` (*int), `SelectedReference` (*db.SelectedItemReference), `Definition` (*questDebugDefinition).
- `preparedQuestDebugMutation`: `Action` (string), `Character` (db.Character), `ParentKeyHex` (string), `Sequence` (uint32), `Dispatch` (bool), `ItemInput` (*db.GrantItemInput), `SelectedRefInput` (*db.SelectedItemReferenceInput), `OldRuntimeKeyHex` (string), `Existing` (*questDebugRecord), `BundleInput` (bap.QuestUpdateBundleInput), `StateMutations` ([]any).

### v2/internal/destinyapi/projection.go

- `*Server.inventory.bucket`: `Items` ([]any), `Hash` (uint32).

### v2/internal/destinyapi/server.go

- `Server`: `Metrics` (*observability.Metrics), `APIOrigin` (string), `Store` (*db.Store), `Auth` (Authenticator), `Identity` (identity.Client), `Sandbox` (bool), `Registry` (*bap.Registry).
- `*Server.mutate.in`: `MembershipType` (int), `CharacterID` (string), `ItemID` (string), `ItemIDs` ([]string), `ItemReferenceHash` (uint32), `StackSize` (int), `TransferToVault` (bool), `State` (bool).
- `*Server.importCharacter.in`: `Token` (string), `MembershipType` (int), `MembershipID` (string), `CharacterID` (string), `RPCNIssuer` (string), `RPCNUserID` (string).

### v2/internal/identity/client.go

- `Snapshot`: `Inventory` (Inventory), `Progression` (json.RawMessage).
- `Inventory`: `Buckets` (map[string][]Bucket), `Currencies` ([]Currency).
- `Bucket`: `Hash` (uint32), `Items` ([]Item).
- `Dye`: `ChannelHash` (uint32), `DyeHash` (uint32).
- `Item`: `Dyes` ([]Dye), `Nodes` ([]TalentNode), `Objectives` ([]ItemObjective), `TalentGridHash` (uint32), `Progression` (*Progression), `ItemLevel` (int), `QualityLevel` (int), `EquipRequiredLevel` (int), `Hash` (uint32), `ID` (string), `Equipped` (bool), `Stack` (int), `Locked` (bool), `State` (int), `PrimaryStat` (*struct { 	Value int `json:"value"` }), `Raw` (json.RawMessage).
- `Item.PrimaryStat`: `Value` (int).
- `TalentNode`: `Hash` (uint32), `Step` (int), `Activated` (bool), `State` (int), `Hidden` (bool).
- `ItemObjective`: `Hash` (uint32), `Progress` (*int32), `Complete` (bool).
- `Progression`: `Hash` (uint32), `Current` (int32), `Daily` (int32), `Weekly` (int32).
- `AccountSnapshot`: `Inventory` (Inventory), `Vault` ([]Bucket), `Raw` (json.RawMessage), `Advisors` (json.RawMessage), `Triumphs` (json.RawMessage).
- `Currency`: `Hash` (uint32), `Value` (int64).

### v2/internal/investment/account_history.go

- `parseDemoAccountHistory.seeds`: `History` (string).

### v2/internal/investment/account_offers.go

- `parseDemoAccountOffers.seeds`: `Offers` (string).

### v2/internal/investment/activity_checkpoints.go

- `ActivityCheckpointPolicy`: `Activity` (string), `HistorySlots` ([]int), `Weekly` (bool).

### v2/internal/investment/activity_completion_flags.go

- `activityCompletionFlags.func@11.catalog`: `Mappings` (anonymous struct; see AST source).
- `activityCompletionFlags.func@11.catalog.Mappings`: `ActivityHash` (uint32), `CompletionFlagHash` (uint32).

### v2/internal/investment/api_items.go

- `APIItemDefinition`: `Hash` (uint32), `Name` (string), `Icon` (string), `TypeName` (string), `BucketHash` (uint32), `ClassType` (int), `Equippable` (bool), `NonTransferable` (bool), `MaxStack` (int), `TierType` (int), `ItemType` (int), `ItemSubType` (int), `TalentGridHash` (uint32), `ObjectiveHashes` ([]uint32), `QuestlineHash` (uint32), `RawKind` (uint16), `Visual` (*ItemVisualDefinition).
- `ItemVisualDefinition`: `DefaultDyes` ([]DefinitionDye), `LockedDyes` ([]DefinitionDye), `CustomDyes` ([]DefinitionDye), `WeaponPattern` (int), `ArtArrangement` (int), `Arrangements` ([]ItemArtArrangement).
- `DefinitionDye`: `ChannelHash` (uint32), `DyeHash` (uint32).
- `ItemArtArrangement`: `ClassHash` (uint32), `Index` (int).
- `apiItems.func@68.v`: `Items` ([]APIItemDefinition).

### v2/internal/investment/bounties.go

- `BountyReward`: `Hash` (uint32), `Amount` (int32), `ProgressionSlot` (int).
- `BountyDefinition`: `RawKind` (uint16), `HistoryIndex` (int), `Rewards` ([]BountyReward).

### v2/internal/investment/bounty_rewards.go

- `PackageReward`: `RawKind` (uint16), `Hash` (uint32), `Amount` (int32).
- `BountyRewardDeclaration`: `RawKind` (uint16), `PublicHash` (uint32), `Name` (string), `DefinitionTag` (uint32), `RowSHA256` (string), `Rewards` ([]PackageReward).
- `loadBountyRewardDefinitions.catalog`: `Schema` (string), `Bounties` ([]BountyRewardDeclaration).

### v2/internal/investment/character_history.go

- `StoredCharacterHistory.profile`: `History` ([]uint8).

### v2/internal/investment/collectible_rewards.go

- `CollectibleRewardItem`: `Name` (string), `Hash` (uint32), `RawKind` (uint16), `Quantity` (int).
- `goldChestRewardCatalog.func@20.catalog`: `Worlds` (map[string][][3]CollectibleRewardItem).

### v2/internal/investment/crotas_end_rewards.go

- `CrotaRewardCredit`: `Slot` (string), `Items` ([]CollectibleRewardItem).
- `crotaClassRewards`: `Gauntlets` (uint16), `Chest` (uint16), `Boots` (uint16), `ClassItem` (uint16), `Helmet` (uint16).

### v2/internal/investment/cryptarch.go

- `CryptarchSale`: `Vendor` (int), `Sale` (int), `CostKind` (uint16), `RewardProxyKind` (uint16).
- `cryptarchPolicyData`: `Sales` ([]CryptarchSale), `Pool` ([]cryptarchPoolItem).
- `cryptarchPoolItem`: `Kind` (uint16), `Hash` (uint32).

### v2/internal/investment/customization.go

- `customizationCatalog`: `Faces` (map[uint32]int), `Channels` (map[uint32]int), `Colors` (map[uint32]int), `ColorHashes` ([]uint32), `FaceHashes` ([]uint32).
- `customization.func@16.raw`: `Colors` ([]uint32), `Channels` ([]uint32), `Faces` ([]uint32).

### v2/internal/investment/demo_inventory.go

- `DemoInventorySeed`: `GrimoireScore` (int), `Source` (string), `PayloadSHA256` (string), `Appearance` (string), `UnlockFlags` (map[int]uint8), `Progressions` ([][3]int32), `History` ([]uint8), `Items` ([]DemoInventoryItem).
- `DemoInventoryItem`: `Key` (string), `Kind` (uint16), `Bucket` (string), `Equipped` (bool), `Slot` (int), `Count` (int), `Order` (int), `Talents` (TalentState), `Objectives` ([8]int32).

### v2/internal/investment/import_buckets.go

- `InventoryBucketLayout`: `Hash` (uint32), `Index` (int), `Start` (int), `Capacity` (int), `Shared` (bool).
- `importBuckets.func@18.c`: `Buckets` ([]InventoryBucketLayout).
- `VaultBucket`: `Hash` (uint32), `Name` (string).

### v2/internal/investment/inventory_unlocks.go

- `inventoryUnlockCatalog`: `Gates` (anonymous struct; see AST source).
- `inventoryUnlockCatalog.Gates`: `BucketHash` (uint32), `RuntimeFlag` (uint16).

### v2/internal/investment/item_dismantle.go

- `WeaponDismantleReward`: `Version` (string), `Glimmer` (int), `Marks` (int), `Items` ([]QuestRewardItem).
- `weaponDismantlePermission`: `RawKind` (uint16), `Hash` (uint32).
- `weaponDismantleExoticXP`: `RawKind` (uint16), `GridHash` (uint32), `GridIndex` (int), `ProgressionIndex` (int), `MinimumGridRank` (int), `MinimumXP` (int32).
- `weaponDismantleCatalog.func@51`: `permissions` (map[uint16]weaponDismantlePermission), `exoticXP` (map[uint16]weaponDismantleExoticXP).
- `weaponDismantleCatalog.func@51.catalog`: `FormatVersion` (int), `Permissions` ([]weaponDismantlePermission), `ExoticXP` ([]weaponDismantleExoticXP).
- `weaponDismantleCatalog.func@51.literal@88`: `permissions` (map[uint16]weaponDismantlePermission), `exoticXP` (map[uint16]weaponDismantleExoticXP).

### v2/internal/investment/mission_quest_policy.go

- `MissionQuestObjective`: `RawKind` (uint16), `ObjectiveHash` (uint32).

### v2/internal/investment/native_values.go

- `CharacterNativeValues.p`: `Values` ([]int32).
- `parseDemoNativeValues.seeds`: `Values` ([]int32).

### v2/internal/investment/progressions.go

- `ProgressionDefinition`: `Hash` (uint32), `Slot` (int), `Runtime` (int), `Name` (string), `Repeat` (bool), `Steps` ([]int64).
- `progressionDefinitions.func@26.c`: `Progressions` ([]ProgressionDefinition).

### v2/internal/investment/quest_chains.go

- `questChainEntry`: `Step` (QuestChainStep), `Parent` (uint32), `Story` (*StoryQuestStep).

### v2/internal/investment/quest_loot.go

- `QuestLootDropPolicy`: `ID` (string), `DefinitionVersion` (string), `CombatBindings` ([]QuestCombatBinding), `RawKind` (uint16), `ObjectiveHash` (uint32), `Item` (QuestRewardItem), `DropRule` (string), `PickupRule` (string), `Basis` (string), `Sources` ([]string).

### v2/internal/investment/quest_native_sources.go

- `QuestNativeSourceDefinition`: `RuntimeID` (uint16), `Scope` (string), `SourceSlot` (int), `PublicHash` (uint32).
- `questNativeSources.func@20`: `Flags` (map[uint16]QuestNativeSourceDefinition), `Scalars` (map[uint16]QuestNativeSourceDefinition).
- `questNativeSources.func@20.catalog`: `Version` (int), `SourceSHA256` (string), `Flags` ([]QuestNativeSourceDefinition), `Scalars` ([]QuestNativeSourceDefinition).
- `questNativeSources.func@20.literal@50`: `Flags` (map[uint16]QuestNativeSourceDefinition), `Scalars` (map[uint16]QuestNativeSourceDefinition).

### v2/internal/investment/quest_objective_events.go

- `QuestObjectiveEventBinding`: `RawKind` (uint16), `ObjectiveHash` (uint32), `EventKind` (string), `Threshold` (int32), `ActivityKind` (string), `ActivityHash` (uint32), `ItemHash` (uint32), `PriorStepHash` (uint32), `VendorIndex` (int), `SubclassHash` (uint32), `VendorBindings` ([]QuestVendorBinding), `Sources` ([]string).
- `questObjectiveEventBindings.func@29.catalog`: `Version` (int), `Bindings` ([]QuestObjectiveEventBinding).

### v2/internal/investment/quest_objectives.go

- `QuestObjective`: `Hash` (uint32), `Target` (int32), `Selector` (int16).
- `QuestDefinition`: `RawKind` (uint16), `PublicHash` (uint32), `Name` (string), `Objectives` ([]QuestObjective).
- `questDefinitions.func@25.catalog`: `Quests` ([]QuestDefinition).

### v2/internal/investment/quest_progression_flags.go

- `questProgressionFlags.func@11.catalog`: `SourceSHA256` (string), `Progressions` (anonymous struct; see AST source).
- `questProgressionFlags.func@11.catalog.Progressions`: `Hash` (uint32), `Rules` (anonymous struct; see AST source).
- `questProgressionFlags.func@11.catalog.Progressions.Rules`: `RuntimeID` (uint16), `MinRank` (int).

### v2/internal/investment/quest_progression_policy.go

- `QuestStepTransition`: `RawKind` (uint16), `StepHash` (uint32), `QuestHash` (uint32), `SuccessorHash` (uint32), `Eligibility` (QuestEligibility), `Trigger` (QuestTransitionTrigger), `DefinitionVersion` (string), `VendorBindings` ([]QuestVendorBinding), `CompletionFlags` ([]uint16), `NativeValues` ([]QuestNativeValue), `NativeFlags` ([]QuestNativeFlag), `Acquisitions` ([]string), `Reward` (*QuestRewardPolicy), `Sources` ([]string).
- `QuestNativeValue`: `RuntimeID` (uint16), `SourceSlot` (int), `Value` (int32), `Comparison` (string).
- `QuestNativeFlag`: `RuntimeID` (uint16), `Scope` (string), `SourceSlot` (int), `Value` (uint8).
- `QuestHistoryRequirement`: `RuntimeID` (uint16), `Value` (uint8).
- `QuestProgressionRequirement`: `Hash` (uint32), `MinRank` (int).
- `QuestTalentRequirement`: `GridHash` (uint32), `NodeIndex` (int), `MinAcquiredStep` (int).
- `QuestTalentAvailabilityRequirement`: `GridHash` (uint32), `NodeIndex` (int).
- `QuestEligibility`: `UnresolvedRuntimeFlags` ([]uint16), `NotBeforeUnixSeconds` (int64), `Progressions` ([]QuestProgressionRequirement), `Talents` ([]QuestTalentRequirement), `AvailableTalents` ([]QuestTalentAvailabilityRequirement), `MinLevel` (int), `Class` (*Class), `CompletedSteps` ([]uint32), `CompletedQuests` ([]uint32), `NativeValues` ([]QuestNativeValue), `NativeFlags` ([]QuestNativeFlag), `History` ([]QuestHistoryRequirement), `AllOf` ([]QuestEligibility), `Not` (*QuestEligibility), `AnyOf` ([]QuestEligibility).
- `QuestActivityBinding`: `Kind` (string), `ActivityHash` (uint32).
- `QuestCombatBinding`: `Destination` (string), `ActivityBindings` ([]QuestActivityBinding), `CombatantHashes` ([]uint32).
- `QuestAcquisitionPolicy`: `Basis` (string), `CombatBindings` ([]QuestCombatBinding), `ConditionTriggered` (bool), `ActivityBindings` ([]QuestActivityBinding), `ID` (string), `QuestHash` (uint32), `StartKind` (uint16), `DefinitionVersion` (string), `VendorBindings` ([]QuestVendorBinding), `Eligibility` (QuestEligibility), `CompletionFlags` ([]uint16), `NativeValues` ([]QuestNativeValue), `NativeFlags` ([]QuestNativeFlag), `Reacquire` (QuestReacquirePolicy), `Sources` ([]string).
- `QuestStepStage`: `RawKind` (uint16), `NativeValue` (QuestNativeValue).
- `questProgressionCatalog`: `Stages` ([]QuestStepStage), `Version` (int), `Chains` ([]QuestChain), `Transitions` ([]QuestStepTransition), `Acquisitions` ([]QuestAcquisitionPolicy), `Purchases` ([]QuestVendorPurchasePolicy), `LootDrops` ([]QuestLootDropPolicy).

### v2/internal/investment/quest_purchases.go

- `QuestPurchaseObjective`: `RawKind` (uint16), `ObjectiveHash` (uint32).
- `QuestVendorPurchasePolicy`: `ID` (string), `VendorIndex` (int), `SaleIndex` (int), `DefinitionVersion` (string), `Eligibility` (QuestEligibility), `Item` (QuestRewardItem), `Objectives` ([]QuestPurchaseObjective), `Sources` ([]string).

### v2/internal/investment/relic_activity_rewards.go

- `RelicActivityReward`: `ActivityKind` (string), `ActivityHash` (uint32), `RequiredItem` (uint16), `ConsumeItem` (bool), `RequiredFlags` ([]uint16), `BlockedFlags` ([]uint16), `ExcludedItems` ([]uint16), `AwardKind` (uint16), `CompletionFlag` (uint16).

### v2/internal/investment/relic_talents.go

- `RelicTalentPolicy`: `RawKind` (uint16), `GridHash` (uint32), `SourceTag` (string), `SourceSHA256` (string), `Nodes` ([]RelicTalentNodePolicy).
- `RelicTalentNodePolicy`: `Index` (int), `ExclusiveNodes` ([]int), `RequiredNodes` ([]int), `HistoryFlags` ([]uint16), `SuccessorKind` (uint16).
- `relicTalentPolicies.func@32.catalog`: `Version` (int), `Policies` ([]RelicTalentPolicy).

### v2/internal/investment/relic_turn_ins.go

- `RelicTurnInPolicy`: `RawKind` (uint16), `Event` (int), `Sale` (int), `CompletionFlag` (uint16), `GunsmithReputation` (int32), `WaitForDailyReset` (bool).

### v2/internal/investment/reward_policies.go

- `MissionRewardPolicy`: `QuestObjective` (*MissionQuestObjective), `Kind` (string), `ActivityHash` (uint32), `Name` (string), `XP` (int32), `Basis` (string), `Sources` ([]string).
- `QuestRewardItem`: `RequiredLevel` (*int), `QualityLevel` (*int), `ItemLevel` (int), `Hash` (uint32), `RawKind` (uint16), `Quantity` (int), `Costs` ([]QuestRewardItem).
- `QuestRewardPolicy`: `Basis` (string), `SaleItemHash` (uint32), `SaleRawKind` (uint16), `VendorBindings` ([]QuestVendorBinding), `StepHash` (uint32), `RawKind` (uint16), `QuestHash` (uint32), `Name` (string), `VendorTurnIn` (bool), `VendorHash` (uint32), `Glimmer` (int), `Marks` (int), `Items` ([]QuestRewardItem), `Choices` ([]QuestRewardItem), `Sources` ([]string).
- `QuestChainStep`: `PublicHash` (uint32), `Name` (string), `RawKind` (uint16), `SuccessorHash` (uint32).
- `QuestChain`: `PublicHash` (uint32), `Steps` ([]QuestChainStep).
- `rewardPolicies.func@59`: `Activities` ([]MissionRewardPolicy), `Steps` ([]QuestRewardPolicy), `Chains` ([]QuestChain).
- `rewardPolicies.func@59.c`: `Activities` ([]MissionRewardPolicy), `Steps` ([]QuestRewardPolicy), `Chains` ([]QuestChain).
- `QuestVendorBinding`: `Eligibility` (*QuestEligibility), `VendorIndex` (int), `EventIndex` (int), `ActionIndex` (int), `SaleIndex` (int), `ChoiceHash` (uint32), `CompletionFlag` (uint16), `PackageTag` (uint32), `PackageSHA256` (string).

### v2/internal/investment/story_rewards.go

- `StoryRewardItem`: `Hash` (uint32), `RawKind` (uint16), `Name` (string), `Class` (Class), `ItemType` (int), `BucketHash` (uint32), `TierType` (int).
- `StoryRewardDeclaration`: `Item` (StoryRewardItem), `DeclaredValue` (int32).
- `StoryPackageSource`: `DefinitionTag` (uint32), `SHA256` (string).
- `StoryQuestStep`: `Item` (StoryRewardItem), `SuccessorHash` (uint32), `Declarations` ([]StoryRewardDeclaration), `Package` (StoryPackageSource).
- `StoryQuestChain`: `Item` (StoryRewardItem), `Package` (StoryPackageSource), `Steps` ([]StoryQuestStep).
- `StoryActivityRewards`: `Hash` (uint32), `Name` (string), `Level` (int), `CompletionFlagHash` (uint32), `Declarations` ([]StoryRewardDeclaration).
- `StoryRewardCost`: `Item` (StoryRewardItem), `Quantity` (int32).
- `StoryVendorOffer`: `SourceSaleIndex` (int), `Item` (StoryRewardItem), `Quantity` (int32), `RequiredLevel` (int), `CreationLevel` (int), `SeedOverride` (uint32), `Costs` ([]StoryRewardCost).
- `StoryVendorRewardGroup`: `VendorHash` (uint32), `VendorName` (string), `CategoryHash` (uint32), `SourceCategoryIndex` (int), `TokenHash` (uint32), `Hidden` (bool), `Offers` ([]StoryVendorOffer).
- `DocumentedStoryReward`: `QuestHash` (uint32), `Item` (StoryRewardItem), `Quantity` (int32), `Status` (string), `Sources` ([]string), `Note` (string).
- `StoryRewardCatalog`: `ReferenceSHA256` (string), `DocumentedChainRewards` ([]DocumentedStoryReward), `Version` (int), `ManifestSHA256` (string), `KindTableSHA256` (string), `Scope` (string), `Chains` ([]StoryQuestChain), `Activities` ([]StoryActivityRewards), `VendorGroups` ([]StoryVendorRewardGroup).

### v2/internal/investment/strike_quest_policy.go

- `StrikeQuestCredit`: `Activity` (string), `ActivityHashes` ([]uint32), `RawKind` (uint16), `Objectives` ([]uint32), `RequiresCompletion` (bool).

### v2/internal/investment/talent_upgrades.go

- `TalentNodeUpgradePolicy`: `GridHash` (uint32), `NodeIndex` (int), `NativeStep` (int), `XPIndex` (int), `MinimumXP` (int32), `RequiredNodes` ([]int), `RequiredNodeSetHash` (uint32), `RequiredAnyNodes` ([]int), `DefinitionVersion` (string), `Sources` ([]string).
- `talentNodeUpgradePolicies.func@32.catalog`: `Version` (int), `Policies` ([]TalentNodeUpgradePolicy).

### v2/internal/investment/talents.go

- `TalentStep`: `InitiallyUnlocked` (bool), `Step` (int), `Property` (int), `PropertyCount` (int), `Abilities` ([][2]int), `PassivePerks` ([]int16), `AbilityPatterns` ([]int8).
- `TalentNode`: `Hash` (uint32), `Variable` (int), `StepCount` (int), `Steps` ([]TalentStep).
- `TalentGrid`: `Hash` (uint32), `Index` (int), `Progression` (int), `ProgressionHash` (uint32), `Limits` ([]int), `Nodes` ([]TalentNode).
- `TalentState`: `ItemLevel` (int), `RequiredLevel` (int), `QualityLevel` (int), `Grid` (int), `Progression` (int), `XP` ([3]int32), `Nodes` ([36]byte), `Rolls` ([8]byte), `Abilities` ([5][3]int8).
- `talentGrids.func@49.doc`: `Grids` ([]TalentGrid).

### v2/internal/investment/unlock_flags.go

- `UnlockFlagUsage`: `Kind` (string), `Description` (string), `Evidence` (string).
- `unlockFlagCatalogEntry`: `Name` (string), `Usages` ([]UnlockFlagUsage).
- `UnlockFlagDefinition`: `SourceSlot` (int), `PublicHash` (uint32), `RuntimeID` (uint16), `Name` (string), `Annotation` (string), `Usages` ([]UnlockFlagUsage).
- `unlockFlagRegistryEntry`: `PublicHash` (uint32), `RuntimeID` (uint16).

### v2/internal/investment/weapon_stats.go

- `NativeStat`: `Index` (int8), `Value` (int32).
- `weaponStats.func@21.doc`: `Weapons` (anonymous struct; see AST source).
- `weaponStats.func@21.doc.Weapons`: `RawKind` (uint16), `Stats` ([]NativeStat).

## Individual enum values

Each value below has an independent pending runtime result. Raw catalog codes retain their raw label when no source-qualified name exists.

- `EquipFailureReason`: `Unequippable=1`, `UniqueRestricted=2`, `FailedUnlock=4`, `FailedLevel=8`, `NotOnCharacter=16`, `NotLoaded=32`.
- `InventoryAction`: `DepositWeapon=39554`, `DepositArmor=39561`, `WithdrawArmor=39574`, `WithdrawWeapon=39576`.
- `APIMutation.Action`: `EquipItem="EquipItem"`, `EquipItems="EquipItems"`, `TransferItem="TransferItem"`, `SetLockState="SetLockState"`, `SetQuestTrackedState="SetQuestTrackedState"`.
- `Container`: `inventory="inventory"`, `backpack="backpack"`, `equipped="equipped"`, `vault="vault"`, `postmaster="postmaster"`, `lost_items="lost_items"`.
- `ItemLocation`: `Unknown=0`, `Inventory=1`, `Vault=2`, `Vendor=3`, `Postmaster=4`.
- `ItemState`: `Locked=1`, `Tracked=2`.
- `TierType`: `Unknown=0`, `Basic=1`, `Common=2`, `Uncommon=3`, `Rare=4`, `Legendary=5`, `Exotic=6`.
- `itemType`: `raw_0=0`, `raw_1=1`, `raw_2=2`, `raw_3=3`, `raw_4=4`, `raw_5=5`, `raw_6=6`, `raw_7=7`, `raw_8=8`, `raw_9=9`, `raw_10=10`, `raw_11=11`, `raw_12=12`, `raw_14=14`.
- `itemSubType`: `raw_0=0`, `raw_1=1`, `raw_2=2`, `raw_3=3`, `raw_4=4`, `raw_5=5`, `raw_6=6`, `raw_7=7`, `raw_8=8`, `raw_9=9`, `raw_10=10`, `raw_11=11`, `raw_12=12`, `raw_13=13`, `raw_14=14`, `raw_15=15`, `raw_16=16`, `raw_17=17`, `raw_18=18`, `raw_19=19`.
- `ClassType.itemEligibility`: `Titan=0`, `Hunter=1`, `Warlock=2`, `Any=3`.
- `BucketHash`: `primary=1498876634`, `special=2465295065`, `heavy=953998645`, `helmet=3448274439`, `gauntlets=3551918588`, `chest=14239492`, `legs=20886954`, `class_item=1585787867`, `subclass=3284755031`, `ghost=4023194814`, `artifact=434908299`, `shader=2973005342`, `emblem=4274335291`, `ship=284967655`, `vehicle=2025709351`, `horn=3796357825`, `emote=3054419239`, `material=3865314626`, `consumable=1469714392`, `quest=1801258597`, `bounty=2197472680`, `mission=375726501`, `temporary=2422292810`.
- `BucketAlias`: `materials="material"`, `consumables="consumable"`, `class_ability="subclass"`.
- `EquippedSlot`: `subclass=0`, `helmet=1`, `gauntlets=2`, `chest=3`, `legs=4`, `class_item=5`, `primary=6`, `special=7`, `heavy=8`, `ship=9`, `vehicle=10`, `ghost=11`, `emblem=12`, `shader=13`, `emote=14`, `horn=15`.
- `VaultBucket`: `weapons=4046403665`, `armor=3003523923`, `general=138197802`.
- `NativeStat.Index`: `Light=0`, `Attack=11`, `raw_12=12`, `raw_13=13`, `raw_14=14`, `raw_15=15`, `raw_16=16`, `raw_17=17`, `raw_18=18`, `raw_20=20`, `raw_21=21`, `raw_22=22`, `raw_23=23`, `raw_26=26`, `raw_27=27`, `raw_28=28`, `raw_32=32`, `raw_33=33`, `raw_34=34`, `raw_35=35`.
- `QuestTransitionTrigger`: `Automatic="automatic"`, `Vendor="vendor"`.
- `QuestReacquirePolicy`: `Never="never"`, `Abandoned="abandoned"`.
- `QuestNativeFlag.Scope`: `character_history="character_history"`, `account_history="account_history"`, `account_offer="account_offer"`.
- `QuestNativeValue.Comparison`: `empty_equal_alias=""`, `equal="equal"`, `not-equal="not-equal"`, `less="less"`, `less-or-equal="less-or-equal"`, `greater="greater"`, `greater-or-equal="greater-or-equal"`.
- `QuestObjectiveEventBinding.EventKind`: `character-level="character-level"`, `item-equipped="item-equipped"`, `bounty-claimed="bounty-claimed"`, `vendor-visited="vendor-visited"`, `activity-completed="activity-completed"`, `patrol-completed="patrol-completed"`.
- `NativeHistoryValue`: `raw_0=0`, `raw_1=1`, `raw_2=2`, `raw_3=3`.
- `LegacyUnlockOverride`: `raw_0=0`, `raw_1=1`, `raw_2=2`, `raw_3=3`, `raw_4=4`, `raw_5=5`, `raw_6=6`, `raw_7=7`.

## Counts

1597 declarations across 111 files; 1234 individually named struct fields; 170 supplemental enum values. All current-run visual results remain not started.
