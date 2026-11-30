package bap

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"
	"sync"
)

// Authored candidates identify possible members, never requested quantities.
// Mission catalogs retain only the registries used by their encounter policy.
//
//go:embed content/*_mission_candidates.json.gz
var missionCandidateFiles embed.FS

type missionCandidateScene struct {
	MapBubble  int32                   `json:"map_bubble"`
	StateIndex int32                   `json:"state_index"`
	StateHash  string                  `json:"state_hash"`
	Squads     []missionCandidateSquad `json:"squads"`
}

type missionCandidateSquad struct {
	Key     string              `json:"key"`
	Index   int                 `json:"index"`
	Name    string              `json:"name"`
	Members []publicSquadMember `json:"members"`
}

var loadMissionCandidates = sync.OnceValues(func() (map[string][]missionCandidateScene, error) {
	paths, err := fs.Glob(missionCandidateFiles, "content/*_mission_candidates.json.gz")
	if err != nil {
		return nil, err
	}
	result := make(map[string][]missionCandidateScene)
	for _, path := range paths {
		blob, err := readEmbeddedContentJSON(missionCandidateFiles, path)
		if err != nil {
			return nil, err
		}
		var catalog struct {
			FormatVersion int                     `json:"format_version"`
			Scenes        []missionCandidateScene `json:"scenes"`
		}
		if err := json.Unmarshal(blob, &catalog); err != nil {
			return nil, err
		}
		if catalog.FormatVersion != 1 {
			return nil, fmt.Errorf("unsupported mission candidate catalog %s", path)
		}
		name := strings.TrimSuffix(strings.TrimPrefix(path, "content/"), "_mission_candidates.json.gz")
		result[name] = catalog.Scenes
	}
	return result, nil
})

// The caller receives immutable authored categories. Resolve by exact admitted
// scene identity, then validate the controller against its independent roster.
func missionSquadMembers(catalog string, scene packageSceneDefinition, registry uint32, name string) ([]publicSquadMember, error) {
	key := fmt.Sprintf("%08x", registry)
	controller, err := scene.sensorNamed(key, name, 1)
	if err != nil {
		return nil, err
	}
	catalogs, err := loadMissionCandidates()
	if err != nil {
		return nil, err
	}
	var result []publicSquadMember
	for _, candidateScene := range catalogs[catalog] {
		if candidateScene.MapBubble != scene.MapBubble || candidateScene.StateIndex != scene.StateIndex || candidateScene.StateHash != scene.StateHash {
			continue
		}
		for _, squad := range candidateScene.Squads {
			if squad.Key != key || squad.Name != name {
				continue
			}
			if result != nil || squad.Index != controller.Index || len(squad.Members) == 0 || len(squad.Members) > 8 {
				return nil, fmt.Errorf("ambiguous or invalid mission candidate binding %s/%s", catalog, name)
			}
			result = squad.Members
		}
	}
	if result == nil {
		return nil, fmt.Errorf("missing mission candidates %s/%s/%s", catalog, scene.StateHash, name)
	}
	return result, nil
}
