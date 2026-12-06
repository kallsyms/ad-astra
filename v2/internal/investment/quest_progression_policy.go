package investment

import (
	_ "embed"
	"fmt"
	"sort"
	"sync"
)

// QuestTransitionTrigger separates objective completion from an explicit native
// vendor action. Display text and zero-valued reward declarations are not grants.
type QuestTransitionTrigger string

const (
	QuestTransitionAutomatic QuestTransitionTrigger = "automatic"
	QuestTransitionVendor    QuestTransitionTrigger = "vendor"
)

type QuestStepTransition struct {
	RawKind           uint16                 `json:"rawKind"`
	StepHash          uint32                 `json:"stepHash"`
	QuestHash         uint32                 `json:"questHash"`
	SuccessorHash     uint32                 `json:"successorHash"`
	Eligibility       QuestEligibility       `json:"eligibility,omitempty"`
	Trigger           QuestTransitionTrigger `json:"trigger"`
	DefinitionVersion string                 `json:"definitionVersion"`
	VendorBindings    []QuestVendorBinding   `json:"vendorBindings,omitempty"`
	CompletionFlags   []uint16               `json:"completionFlags,omitempty"`
	NativeValues      []QuestNativeValue     `json:"nativeValues,omitempty"`
	NativeFlags       []QuestNativeFlag      `json:"nativeFlags,omitempty"`
	Acquisitions      []string               `json:"acquisitions,omitempty"`
	Reward            *QuestRewardPolicy     `json:"reward,omitempty"`
	Sources           []string               `json:"sources,omitempty"`
}

// History requirements name native runtime definitions, never public hashes or
// source slots. Values are exact native values; activity history 3 and unlock 7
// are distinct facts.
// QuestNativeFlag retains the installed source scope of a native action.
// Runtime IDs do not imply selected-character history.
type QuestNativeValue struct {
	RuntimeID  uint16 `json:"runtimeID"`
	SourceSlot int    `json:"sourceSlot"`
	Value      int32  `json:"value"`
	Comparison string `json:"comparison,omitempty"`
}

type QuestNativeFlag struct {
	RuntimeID  uint16 `json:"runtimeID"`
	Scope      string `json:"scope"`
	SourceSlot int    `json:"sourceSlot"`
	Value      uint8  `json:"value"`
}

type QuestHistoryRequirement struct {
	RuntimeID uint16 `json:"runtimeID"`
	Value     uint8  `json:"value"`
}

// These are understood eligibility facts, not a speculative native bytecode VM.
// AllOf requirements are conjunctive. A nonempty AnyOf needs one matching branch.
type QuestProgressionRequirement struct {
	Hash    uint32 `json:"hash"`
	MinRank int    `json:"minRank"`
}

// MinAcquiredStep uses the native TalentState.Nodes encoding: one means the
// first native step is acquired. Merely owning a subclass is insufficient.
type QuestTalentRequirement struct {
	GridHash        uint32 `json:"gridHash"`
	NodeIndex       int    `json:"nodeIndex"`
	MinAcquiredStep int    `json:"minAcquiredStep"`
}

// Availability is earned item XP for a qualified free node, independently of
// whether the player has performed the native purchase. Hardware grants the
// legacy Path before that purchase; this predicate never acquires the talent.
type QuestTalentAvailabilityRequirement struct {
	GridHash  uint32 `json:"gridHash"`
	NodeIndex int    `json:"nodeIndex"`
}

type QuestEligibility struct {
	UnresolvedRuntimeFlags []uint16                             `json:"unresolvedRuntimeFlags,omitempty"`
	NotBeforeUnixSeconds   int64                                `json:"notBeforeUnixSeconds,omitempty"`
	Progressions           []QuestProgressionRequirement        `json:"progressions,omitempty"`
	Talents                []QuestTalentRequirement             `json:"talents,omitempty"`
	AvailableTalents       []QuestTalentAvailabilityRequirement `json:"availableTalents,omitempty"`
	MinLevel               int                                  `json:"minLevel,omitempty"`
	Class                  *Class                               `json:"class,omitempty"`
	CompletedSteps         []uint32                             `json:"completedSteps,omitempty"`
	CompletedQuests        []uint32                             `json:"completedQuests,omitempty"`
	NativeValues           []QuestNativeValue                   `json:"nativeValues,omitempty"`
	NativeFlags            []QuestNativeFlag                    `json:"nativeFlags,omitempty"`
	History                []QuestHistoryRequirement            `json:"history,omitempty"`
	AllOf                  []QuestEligibility                   `json:"allOf,omitempty"`
	Not                    *QuestEligibility                    `json:"not,omitempty"`
	AnyOf                  []QuestEligibility                   `json:"anyOf,omitempty"`
}

type QuestReacquirePolicy string

const (
	QuestReacquireNever     QuestReacquirePolicy = "never"
	QuestReacquireAbandoned QuestReacquirePolicy = "abandoned"
)

// Acquisition is authorized only by an exact installed native vendor tuple or
// an explicitly named trusted server policy. Repeatable acquisition additionally
// requires a persisted request identity from the native transport.
type QuestActivityBinding struct {
	Kind         string `json:"kind"`
	ActivityHash uint32 `json:"activityHash"`
}

// A personal kill must match both a source-qualified victim identity and an
// independently declared activity in the destination. Destination alone is
// not authority for a caller to classify an arbitrary persisted instance.
type QuestCombatBinding struct {
	Destination      string                 `json:"destination"`
	ActivityBindings []QuestActivityBinding `json:"activityBindings"`
	CombatantHashes  []uint32               `json:"combatantHashes"`
}

type QuestAcquisitionPolicy struct {
	Basis              string                 `json:"basis,omitempty"`
	CombatBindings     []QuestCombatBinding   `json:"combatBindings,omitempty"`
	ConditionTriggered bool                   `json:"conditionTriggered,omitempty"`
	ActivityBindings   []QuestActivityBinding `json:"activityBindings,omitempty"`
	ID                 string                 `json:"id"`
	QuestHash          uint32                 `json:"questHash"`
	StartKind          uint16                 `json:"startKind"`
	DefinitionVersion  string                 `json:"definitionVersion"`
	VendorBindings     []QuestVendorBinding   `json:"vendorBindings,omitempty"`
	Eligibility        QuestEligibility       `json:"eligibility"`
	CompletionFlags    []uint16               `json:"completionFlags,omitempty"`
	NativeValues       []QuestNativeValue     `json:"nativeValues,omitempty"`
	NativeFlags        []QuestNativeFlag      `json:"nativeFlags,omitempty"`
	Reacquire          QuestReacquirePolicy   `json:"reacquire"`
	Sources            []string               `json:"sources,omitempty"`
}

type QuestStepStage struct {
	RawKind     uint16           `json:"rawKind"`
	NativeValue QuestNativeValue `json:"nativeValue"`
}

type questProgressionCatalog struct {
	Stages       []QuestStepStage            `json:"stages"`
	Version      int                         `json:"version"`
	Chains       []QuestChain                `json:"chains"`
	Transitions  []QuestStepTransition       `json:"transitions"`
	Acquisitions []QuestAcquisitionPolicy    `json:"acquisitions"`
	Purchases    []QuestVendorPurchasePolicy `json:"purchases"`
	LootDrops    []QuestLootDropPolicy       `json:"lootDrops"`
}

//go:embed quest_progression_policies.json.gz
var questProgressionPolicyGzip []byte

var loadQuestProgressionPolicies = sync.OnceValue(func() questProgressionCatalog {
	catalog := decodeEmbeddedGzipJSON[questProgressionCatalog](questProgressionPolicyGzip)
	if catalog.Version != 1 {
		panic("unsupported quest progression catalog version")
	}
	for _, stage := range catalog.Stages {
		validateQuestNativeValues([]QuestNativeValue{stage.NativeValue})
	}
	seen := make(map[uint16]bool)
	for _, policy := range catalog.Transitions {
		definition, ok := APIItemByHash(policy.StepHash)
		if !ok || definition.RawKind != policy.RawKind || definition.QuestlineHash != policy.QuestHash || policy.DefinitionVersion == "" || seen[policy.RawKind] {
			panic(fmt.Sprintf("invalid quest transition identity %04x", policy.RawKind))
		}
		seen[policy.RawKind] = true
		validateQuestEligibility(policy.Eligibility, 0)
		if policy.Trigger != QuestTransitionAutomatic && policy.Trigger != QuestTransitionVendor {
			panic("invalid quest transition trigger")
		}
		if policy.Trigger == QuestTransitionVendor && len(policy.VendorBindings) == 0 {
			panic("vendor quest transition has no installed binding")
		}
		if policy.SuccessorHash != 0 {
			next, exists := APIItemByHash(policy.SuccessorHash)
			if !exists || next.QuestlineHash != policy.QuestHash || next.Hash == policy.StepHash {
				panic("invalid quest transition successor")
			}
		}
		if policy.Reward != nil && (policy.Reward.RawKind != policy.RawKind || policy.Reward.StepHash != policy.StepHash || policy.Reward.QuestHash != policy.QuestHash) {
			panic("quest transition reward identity mismatch")
		}
		validateQuestVendorBindings(policy.VendorBindings)
		validateQuestNativeFlags(policy.NativeFlags)
		validateQuestNativeValues(policy.NativeValues)
	}
	ids := make(map[string]bool)
	for _, policy := range catalog.Acquisitions {
		definition, ok := APIItemByRawKind(policy.StartKind)
		if !ok || definition.QuestlineHash != policy.QuestHash || policy.ID == "" || policy.DefinitionVersion == "" || ids[policy.ID] {
			panic("invalid quest acquisition identity")
		}
		ids[policy.ID] = true
		for _, binding := range policy.ActivityBindings {
			if binding.Kind == "" && binding.ActivityHash == 0 {
				panic("unbounded quest activity acquisition")
			}
		}
		validateQuestCombatBindings(policy.CombatBindings)
		if policy.Reacquire != QuestReacquireNever && policy.Reacquire != QuestReacquireAbandoned {
			panic("invalid quest reacquisition policy")
		}
		validateQuestEligibility(policy.Eligibility, 0)
		validateQuestVendorBindings(policy.VendorBindings)
		validateQuestNativeFlags(policy.NativeFlags)
		validateQuestNativeValues(policy.NativeValues)
	}
	for _, transition := range catalog.Transitions {
		for _, id := range transition.Acquisitions {
			if !ids[id] {
				panic("quest transition references unknown acquisition")
			}
		}
	}
	validateQuestProgressionChains(catalog)
	validateQuestVendorPurchasePolicies(catalog.Purchases)
	validateQuestLootDropPolicies(catalog.LootDrops)
	return catalog
})

func validateQuestEligibility(eligibility QuestEligibility, depth int) {
	if eligibility.NotBeforeUnixSeconds < 0 {
		panic("invalid quest scheduled prerequisite")
	}
	if depth > 8 || eligibility.MinLevel < 0 || eligibility.MinLevel > 40 || (eligibility.Class != nil && *eligibility.Class > ClassWarlock) {
		panic("invalid quest eligibility")
	}
	for _, flag := range eligibility.UnresolvedRuntimeFlags {
		if flag == 0 || flag >= 8192 {
			panic("invalid unresolved native prerequisite identity")
		}
	}
	for _, hash := range eligibility.CompletedSteps {
		definition, ok := APIItemByHash(hash)
		if !ok || definition.QuestlineHash == 0 {
			panic("unknown quest step prerequisite")
		}
	}
	for _, hash := range eligibility.CompletedQuests {
		if _, ok := APIItemByHash(hash); !ok {
			panic("unknown quest parent prerequisite")
		}
	}
	for _, requirement := range eligibility.History {
		if requirement.RuntimeID == 0 || requirement.Value == 0 {
			panic("invalid quest history prerequisite")
		}
	}
	for _, requirement := range eligibility.Progressions {
		if _, ok := ProgressionByHash(requirement.Hash); !ok || requirement.MinRank < 0 {
			panic("invalid quest progression requirement")
		}
	}
	for _, requirement := range eligibility.Talents {
		grid, known := TalentGridByHash(requirement.GridHash)
		if !known || requirement.NodeIndex < 0 || requirement.NodeIndex >= len(grid.Nodes) ||
			requirement.MinAcquiredStep < 1 || requirement.MinAcquiredStep > grid.Nodes[requirement.NodeIndex].StepCount {
			panic("invalid quest acquired-talent requirement")
		}
	}
	for _, requirement := range eligibility.AvailableTalents {
		if _, known := TalentNodeUpgradePolicyByGridNode(requirement.GridHash, requirement.NodeIndex); !known {
			panic("quest talent availability has no source-qualified node policy")
		}
	}
	validateQuestNativeFlags(eligibility.NativeFlags)
	validateQuestNativeValues(eligibility.NativeValues)
	if eligibility.Not != nil {
		validateQuestEligibility(*eligibility.Not, depth+1)
	}
	for _, group := range append(append([]QuestEligibility(nil), eligibility.AllOf...), eligibility.AnyOf...) {
		validateQuestEligibility(group, depth+1)
	}
}

func validateQuestNativeValues(values []QuestNativeValue) {
	for _, value := range values {
		switch value.Comparison {
		case "", "equal", "not-equal", "less", "less-or-equal", "greater", "greater-or-equal":
		default:
			panic("invalid quest scalar comparison")
		}
		definition, known := QuestNativeScalarDefinitionByRuntimeID(value.RuntimeID)
		if !known || definition.Scope != "character_values" || definition.SourceSlot != value.SourceSlot || value.SourceSlot < 0 || value.SourceSlot >= 1024 {
			panic("quest native scalar source identity mismatch")
		}
	}
}

func validateQuestNativeFlags(flags []QuestNativeFlag) {
	for _, flag := range flags {
		source, known := QuestNativeFlagDefinitionByRuntimeID(flag.RuntimeID)
		if !known || source.Scope != flag.Scope || source.SourceSlot != flag.SourceSlot {
			panic("quest native flag source identity mismatch")
		}
		capacity := 0
		switch flag.Scope {
		case "character_history":
			capacity = UnlockFlagCount
			definition, ok := DefinitionByRuntimeID(flag.RuntimeID)
			if !ok || definition.SourceSlot != flag.SourceSlot {
				panic("quest character flag identity mismatch")
			}
		case "account_history":
			capacity = AccountHistoryEntryCount
		case "account_offer":
			capacity = 256 // Source-slot capacity of the shared quest rule catalog.
		default:
			panic("unknown quest native flag source")
		}
		if flag.SourceSlot < 0 || flag.SourceSlot >= capacity || flag.Value > 3 {
			panic("invalid quest native flag")
		}
	}
}

func validateQuestVendorBindings(bindings []QuestVendorBinding) {
	seen := make(map[[4]int]bool)
	for _, binding := range bindings {
		key := [4]int{binding.VendorIndex, binding.EventIndex, binding.ActionIndex, binding.SaleIndex}
		if binding.VendorIndex < 0 || binding.EventIndex < 0 || binding.ActionIndex < 0 || binding.SaleIndex < -1 || binding.PackageTag == 0 || len(binding.PackageSHA256) != 64 || seen[key] {
			panic("invalid installed quest vendor binding")
		}
		seen[key] = true
		if binding.Eligibility != nil {
			validateQuestEligibility(*binding.Eligibility, 0)
		}
	}
}

func validateQuestCombatBindings(bindings []QuestCombatBinding) {
	for _, binding := range bindings {
		if binding.Destination == "" || len(binding.ActivityBindings) == 0 || len(binding.CombatantHashes) == 0 {
			panic("unbounded quest combat source")
		}
		for _, activity := range binding.ActivityBindings {
			if activity.Kind == "" && activity.ActivityHash == 0 {
				panic("quest combat source has no owned activity identity")
			}
		}
		seen := make(map[uint32]bool)
		for _, hash := range binding.CombatantHashes {
			if hash == 0 || seen[hash] {
				panic("invalid quest combat victim identity")
			}
			seen[hash] = true
		}
	}
}

func cloneQuestCombatBindings(bindings []QuestCombatBinding) []QuestCombatBinding {
	out := append([]QuestCombatBinding(nil), bindings...)
	for index := range out {
		out[index].ActivityBindings = append([]QuestActivityBinding(nil), out[index].ActivityBindings...)
		out[index].CombatantHashes = append([]uint32(nil), out[index].CombatantHashes...)
	}
	return out
}

type questTransitionLookup struct {
	all         []QuestStepTransition
	byKind      map[uint16]int
	byQuestHash map[uint32][]int
}

var loadQuestTransitionIndex = sync.OnceValue(func() questTransitionLookup {
	policies := loadQuestProgressionPolicies()
	rewards := loadRewardPolicies()
	byKind := make(map[uint16]QuestStepTransition, len(policies.Transitions)+len(rewards.Steps))
	for _, policy := range policies.Transitions {
		byKind[policy.RawKind] = policy
	}
	for _, policy := range roiCampaignTransitions() {
		if _, exists := byKind[policy.RawKind]; exists {
			panic("Rise of Iron canonical quest kind collides with legacy content")
		}
		byKind[policy.RawKind] = policy
	}
	// Preserve the previously supported reward policies while the finite source
	// inventory is expanded. This does not infer automatic progression for an
	// otherwise unclassified quest step.
	for _, reward := range rewards.Steps {
		if _, exists := byKind[reward.RawKind]; exists {
			continue
		}
		step, parent, ok := QuestChainStepByKind(reward.RawKind)
		if !ok {
			continue
		}
		trigger := QuestTransitionAutomatic
		if reward.VendorTurnIn {
			trigger = QuestTransitionVendor
		}
		rewardCopy := cloneQuestRewardPolicy(reward)
		byKind[reward.RawKind] = QuestStepTransition{
			RawKind:           reward.RawKind,
			StepHash:          step.PublicHash,
			QuestHash:         parent,
			SuccessorHash:     step.SuccessorHash,
			Trigger:           trigger,
			DefinitionVersion: "reward-policies-v1",
			VendorBindings:    cloneQuestVendorBindings(reward.VendorBindings),
			Reward:            &rewardCopy,
			Sources:           append([]string(nil), reward.Sources...),
		}
	}
	all := make([]QuestStepTransition, 0, len(byKind))
	for _, policy := range byKind {
		all = append(all, policy)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].RawKind < all[j].RawKind })
	indexByKind := make(map[uint16]int, len(all))
	byQuestHash := make(map[uint32][]int)
	for i, policy := range all {
		indexByKind[policy.RawKind] = i
		byQuestHash[policy.QuestHash] = append(byQuestHash[policy.QuestHash], i)
	}
	return questTransitionLookup{all: all, byKind: indexByKind, byQuestHash: byQuestHash}
})

var loadQuestStagesByKind = sync.OnceValue(func() map[uint16]QuestNativeValue {
	policies := loadQuestProgressionPolicies()
	out := make(map[uint16]QuestNativeValue, len(policies.Stages))
	for _, stage := range policies.Stages {
		if _, exists := out[stage.RawKind]; !exists {
			out[stage.RawKind] = stage.NativeValue
		}
	}
	return out
})

var loadQuestAcquisitionsByID = sync.OnceValue(func() map[string]int {
	policies := loadQuestProgressionPolicies()
	out := make(map[string]int, len(policies.Acquisitions))
	for i, policy := range policies.Acquisitions {
		out[policy.ID] = i
	}
	return out
})

// QuestStageByKind is the installed ordered stage for a newly owned step.
// It does not initialize an absent imported native scalar baseline.
func QuestStageByKind(kind uint16) (QuestNativeValue, bool) {
	stage, ok := loadQuestStagesByKind()[kind]
	return stage, ok
}

func QuestStepTransitionByKind(kind uint16) (QuestStepTransition, bool) {
	index := loadQuestTransitionIndex()
	idx, ok := index.byKind[kind]
	if !ok {
		return QuestStepTransition{}, false
	}
	return cloneQuestStepTransition(index.all[idx]), true
}

func QuestStepTransitions() []QuestStepTransition {
	index := loadQuestTransitionIndex()
	out := make([]QuestStepTransition, len(index.all))
	for i, policy := range index.all {
		out[i] = cloneQuestStepTransition(policy)
	}
	return out
}

func QuestStepTransitionsByQuestHash(questHash uint32) []QuestStepTransition {
	index := loadQuestTransitionIndex()
	indices := index.byQuestHash[questHash]
	if len(indices) == 0 {
		return nil
	}
	out := make([]QuestStepTransition, len(indices))
	for i, idx := range indices {
		out[i] = cloneQuestStepTransition(index.all[idx])
	}
	return out
}

func QuestAcquisitions() []QuestAcquisitionPolicy {
	policies := loadQuestProgressionPolicies()
	out := make([]QuestAcquisitionPolicy, len(policies.Acquisitions))
	for i, policy := range policies.Acquisitions {
		out[i] = cloneQuestAcquisitionPolicy(policy)
	}
	out = append(out, roiCampaignAcquisition())
	return out
}

func QuestAcquisitionByID(id string) (QuestAcquisitionPolicy, bool) {
	if id == roiCampaignAcquisitionID {
		return roiCampaignAcquisition(), true
	}
	idx, ok := loadQuestAcquisitionsByID()[id]
	if !ok {
		return QuestAcquisitionPolicy{}, false
	}
	return cloneQuestAcquisitionPolicy(loadQuestProgressionPolicies().Acquisitions[idx]), true
}

func QuestAcquisitionsByVendorEvent(vendor, event, action, sale int) []QuestAcquisitionPolicy {
	var out []QuestAcquisitionPolicy
	for _, policy := range loadQuestProgressionPolicies().Acquisitions {
		for _, binding := range policy.VendorBindings {
			if binding.VendorIndex == vendor && binding.EventIndex == event && binding.ActionIndex == action && binding.SaleIndex == sale {
				out = append(out, cloneQuestAcquisitionPolicy(policy))
				break
			}
		}
	}
	return out
}

// Contextual mission XP remains attached to its existing trusted completion
// binding. A generic counter update must not consume that transition first.
func QuestStepRequiresMissionCompletion(kind uint16) bool {
	if _, known := ROICampaignActivityObjective(kind); known {
		return true
	}
	for _, policy := range loadRewardPolicies().Activities {
		if policy.QuestObjective != nil && policy.QuestObjective.RawKind == kind {
			return true
		}
	}
	return false
}

func cloneQuestStepTransition(policy QuestStepTransition) QuestStepTransition {
	policy.Eligibility = cloneQuestEligibility(policy.Eligibility)
	policy.VendorBindings = cloneQuestVendorBindings(policy.VendorBindings)
	policy.CompletionFlags = append([]uint16(nil), policy.CompletionFlags...)
	policy.NativeFlags = append([]QuestNativeFlag(nil), policy.NativeFlags...)
	policy.NativeValues = append([]QuestNativeValue(nil), policy.NativeValues...)
	policy.Acquisitions = append([]string(nil), policy.Acquisitions...)
	policy.Sources = append([]string(nil), policy.Sources...)
	if policy.Reward != nil {
		reward := cloneQuestRewardPolicy(*policy.Reward)
		policy.Reward = &reward
	}
	return policy
}

func cloneQuestAcquisitionPolicy(policy QuestAcquisitionPolicy) QuestAcquisitionPolicy {
	policy.CombatBindings = cloneQuestCombatBindings(policy.CombatBindings)
	policy.ActivityBindings = append([]QuestActivityBinding(nil), policy.ActivityBindings...)
	policy.VendorBindings = cloneQuestVendorBindings(policy.VendorBindings)
	policy.CompletionFlags = append([]uint16(nil), policy.CompletionFlags...)
	policy.NativeFlags = append([]QuestNativeFlag(nil), policy.NativeFlags...)
	policy.NativeValues = append([]QuestNativeValue(nil), policy.NativeValues...)
	policy.Sources = append([]string(nil), policy.Sources...)
	policy.Eligibility = cloneQuestEligibility(policy.Eligibility)
	return policy
}

func cloneQuestEligibility(eligibility QuestEligibility) QuestEligibility {
	eligibility.UnresolvedRuntimeFlags = append([]uint16(nil), eligibility.UnresolvedRuntimeFlags...)
	if eligibility.Class != nil {
		class := *eligibility.Class
		eligibility.Class = &class
	}
	eligibility.CompletedSteps = append([]uint32(nil), eligibility.CompletedSteps...)
	eligibility.CompletedQuests = append([]uint32(nil), eligibility.CompletedQuests...)
	eligibility.History = append([]QuestHistoryRequirement(nil), eligibility.History...)
	eligibility.NativeFlags = append([]QuestNativeFlag(nil), eligibility.NativeFlags...)
	eligibility.NativeValues = append([]QuestNativeValue(nil), eligibility.NativeValues...)
	eligibility.Progressions = append([]QuestProgressionRequirement(nil), eligibility.Progressions...)
	eligibility.Talents = append([]QuestTalentRequirement(nil), eligibility.Talents...)
	eligibility.AvailableTalents = append([]QuestTalentAvailabilityRequirement(nil), eligibility.AvailableTalents...)
	eligibility.AllOf = append([]QuestEligibility(nil), eligibility.AllOf...)
	for i := range eligibility.AllOf {
		eligibility.AllOf[i] = cloneQuestEligibility(eligibility.AllOf[i])
	}
	if eligibility.Not != nil {
		n := cloneQuestEligibility(*eligibility.Not)
		eligibility.Not = &n
	}
	eligibility.AnyOf = append([]QuestEligibility(nil), eligibility.AnyOf...)
	for i := range eligibility.AnyOf {
		eligibility.AnyOf[i] = cloneQuestEligibility(eligibility.AnyOf[i])
	}
	return eligibility
}
