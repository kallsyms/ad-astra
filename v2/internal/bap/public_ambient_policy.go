package bap

import (
	"encoding/json"
	"fmt"
	"strconv"
	"sync"
)

// This is a reviewed subset of ordinary group1 controllers, not a recovered
// retail scheduler. Its exact source identities prevent a new mission/event or
// alternate template with a similar name from inheriting ambient eligibility.
type publicAmbientSquadPolicy struct {
	Key                   string `json:"key"`
	Index                 int    `json:"index"`
	Name                  string `json:"name"`
	DefinitionTag         string `json:"definition_tag"`
	DefinitionSHA256      string `json:"definition_sha256"`
	ObjectiveConfigSHA256 string `json:"objective_config_sha256"`
	PolicyNameHash        string `json:"policy_name_hash"`
	CandidateSet          int8   `json:"candidate_set"`
}

type publicAmbientSceneKey struct {
	Catalog    string
	MapBubble  int32
	StateIndex int32
	StateHash  string
}

var publicAmbientPolicies = sync.OnceValues(func() (map[publicAmbientSceneKey]map[StorySensorKey]publicAmbientSquadPolicy, error) {
	data, err := readEmbeddedContentJSON(sensorCatalogFiles, "content/public_ambient_policy.json.gz")
	if err != nil {
		return nil, err
	}
	var file struct {
		FormatVersion int `json:"format_version"`
		Scenes        []struct {
			Catalog    string                     `json:"catalog"`
			MapBubble  int32                      `json:"map_bubble"`
			StateIndex int32                      `json:"state_index"`
			StateHash  string                     `json:"state_hash"`
			Squads     []publicAmbientSquadPolicy `json:"squads"`
		} `json:"scenes"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, err
	}
	if file.FormatVersion != 1 {
		return nil, fmt.Errorf("unsupported public ambient policy")
	}
	result := make(map[publicAmbientSceneKey]map[StorySensorKey]publicAmbientSquadPolicy)
	catalogs, err := publicEncounterCatalogs()
	if err != nil {
		return nil, err
	}
	for _, scene := range file.Scenes {
		key := publicAmbientSceneKey{scene.Catalog, scene.MapBubble, scene.StateIndex, scene.StateHash}
		if !hasPublicEncounters(scene.Catalog) || scene.MapBubble < 0 || scene.StateIndex < 0 || scene.StateIndex > 7 || scene.StateHash == "" || result[key] != nil {
			return nil, fmt.Errorf("invalid or duplicate public ambient scene: %+v", key)
		}
		policies := make(map[StorySensorKey]publicAmbientSquadPolicy)
		definition, err := destinationPackageScene(scene.Catalog, scene.MapBubble*8+scene.StateIndex)
		if err != nil || definition.StateHash != scene.StateHash {
			return nil, fmt.Errorf("reviewed public ambient scene is missing or changed: %+v: %v", key, err)
		}
		for _, policy := range scene.Squads {
			registry, err := strconv.ParseUint(policy.Key, 16, 32)
			if err != nil || policy.Index < 0 || policy.Name == "" || policy.CandidateSet != 0 ||
				len(policy.DefinitionSHA256) != 64 || len(policy.ObjectiveConfigSHA256) != 64 || policy.PolicyNameHash == "" {
				return nil, fmt.Errorf("invalid reviewed public ambient squad: %s", policy.Name)
			}
			sensor := StorySensorKey{uint32(registry), 1, policy.Index}
			if _, exists := policies[sensor]; exists {
				return nil, fmt.Errorf("duplicate reviewed public ambient squad: %s", policy.Name)
			}
			var matches []publicSquadDefinition
			for _, authored := range catalogs[scene.Catalog] {
				if authored.MapBubble != scene.MapBubble || authored.StateIndex != scene.StateIndex || authored.StateHash != scene.StateHash {
					continue
				}
				for _, squad := range authored.Squads {
					if squad.Key == policy.Key && squad.Index == policy.Index {
						matches = append(matches, squad)
					}
				}
			}
			if len(matches) != 1 {
				return nil, fmt.Errorf("reviewed public ambient squad is missing or ambiguous: %s", policy.Name)
			}
			if err := validateReviewedPublicAmbientPolicy(policy, matches[0]); err != nil {
				return nil, err
			}
			squad, err := definition.sensorNamed(policy.Key, policy.Name, 1)
			if err != nil || len(squad.ResourceGroups) != 1 || squad.ResourceGroups[0] != 1 {
				return nil, fmt.Errorf("reviewed public ambient squad is outside world scope: %s: %v", policy.Name, err)
			}
			objective := matches[0].AIObjective
			objectiveSensor, err := definition.sensorNamed(objective.Key, objective.Name, 3)
			if err != nil || len(objectiveSensor.ResourceGroups) != 1 || objectiveSensor.ResourceGroups[0] != 1 {
				return nil, fmt.Errorf("reviewed public ambient objective is outside world scope: %s: %v", policy.Name, err)
			}
			if _, err := publicSquadPolicyRow(matches[0], objectiveSensor); err != nil {
				return nil, err
			}
			policies[sensor] = policy
		}
		result[key] = policies
	}
	return result, nil
})

func reviewedPublicAmbientPolicy(catalog string, scene packageSceneDefinition, squad publicSquadDefinition) (*publicAmbientSquadPolicy, error) {
	policies, err := publicAmbientPolicies()
	if err != nil {
		return nil, err
	}
	registry, err := strconv.ParseUint(squad.Key, 16, 32)
	if err != nil {
		return nil, fmt.Errorf("invalid public squad registry: %s", squad.Name)
	}
	key := publicAmbientSceneKey{catalog, scene.MapBubble, scene.StateIndex, scene.StateHash}
	policy, eligible := policies[key][StorySensorKey{uint32(registry), 1, squad.Index}]
	if !eligible {
		return nil, nil
	}
	if err := validateReviewedPublicAmbientPolicy(policy, squad); err != nil {
		return nil, err
	}
	return &policy, nil
}

func validateReviewedPublicAmbientPolicy(policy publicAmbientSquadPolicy, squad publicSquadDefinition) error {
	objective := squad.AIObjective
	if squad.Name != policy.Name || squad.DefinitionTag != policy.DefinitionTag || squad.DefinitionSHA256 != policy.DefinitionSHA256 ||
		objective == nil || objective.ConfigSHA256 != policy.ObjectiveConfigSHA256 || len(objective.Policies) != 1 ||
		objective.Policies[0].NameHash != policy.PolicyNameHash {
		return fmt.Errorf("reviewed public ambient source changed: %s", squad.Name)
	}
	// CandidateSet is an explicit native selection, not a search across arrays.
	// Every reviewed category must have an ordinary set0 candidate; an absent
	// set0 never falls through to a mission/difficulty alternative.
	for _, category := range squad.Members {
		if len(category.Alternatives[policy.CandidateSet]) == 0 {
			return fmt.Errorf("reviewed public ambient candidate set is empty: %s", squad.Name)
		}
	}
	return nil
}
