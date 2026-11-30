package bap

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"sync"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

type collectibleScope struct {
	MapBubble  int32 `json:"map_bubble"`
	StateIndex int32 `json:"state_index"`
}

func collectibleInScene(scopes []collectibleScope, index int32) bool {
	for _, scope := range scopes {
		if scope.MapBubble*8+scope.StateIndex == index {
			return true
		}
	}
	return false
}

type collectiblePlacement struct {
	Template string     `json:"template"`
	Position [3]float32 `json:"position"`
}

type collectibleDiscovery struct {
	collectiblePlacement
	Scopes []collectibleScope `json:"scopes"`
}

type collectibleController struct {
	Scopes     []collectibleScope     `json:"scopes"`
	Key        string                 `json:"key"`
	Index      int                    `json:"index"`
	Name       string                 `json:"name"`
	Candidates []collectiblePlacement `json:"candidates"`
	Sensor     StorySensorKey         `json:"-"`
}

type collectibleDefinition struct {
	Target        string `json:"target"`
	DiscoveryFlag string `json:"discovery_flag"`
	TargetHash    uint32 `json:"-"`
	HistorySlot   int    `json:"-"`
}

type collectibleCatalog struct {
	FormatVersion int                              `json:"format_version"`
	Controllers   []collectibleController          `json:"controllers"`
	Discoveries   []collectibleDiscovery           `json:"discoveries"`
	Templates     map[string]collectibleDefinition `json:"templates"`
}

var collectibleCatalogs = sync.OnceValues(func() (map[string]collectibleCatalog, error) {
	catalogs := map[string]collectibleCatalog{}
	// Population and collectible reconstruction have independent coverage.
	// Registering a world's ambient squads does not invent its harvest policy.
	for _, name := range []string{"patrol_world", "moon_world", "venus_world", "mars_world"} {
		data, err := readEmbeddedContentJSON(sensorCatalogFiles, "content/"+name+"_collectibles.json.gz")
		if err != nil {
			return nil, err
		}
		var catalog collectibleCatalog
		if err = json.Unmarshal(data, &catalog); err != nil {
			return nil, err
		}
		if catalog.FormatVersion != 1 {
			return nil, fmt.Errorf("unsupported collectible catalog")
		}
		for key, definition := range catalog.Templates {
			target, err := strconv.ParseUint(definition.Target, 16, 32)
			if err != nil || target == 0 || target == EmptyDefinitionHash {
				return nil, fmt.Errorf("invalid collectible target")
			}
			definition.TargetHash, definition.HistorySlot = uint32(target), -1
			if definition.DiscoveryFlag != "" {
				flag, err := strconv.ParseUint(definition.DiscoveryFlag, 16, 32)
				registered, ok := investment.DefinitionByPublicHash(uint32(flag))
				if err != nil || !ok {
					return nil, fmt.Errorf("unknown collectible discovery flag")
				}
				definition.HistorySlot = registered.SourceSlot
			}
			catalog.Templates[key] = definition
		}
		validatePlacement := func(placement collectiblePlacement) error {
			if _, ok := catalog.Templates[placement.Template]; !ok {
				return fmt.Errorf("unknown collectible template")
			}
			for _, value := range placement.Position {
				if math.IsInf(float64(value), 0) || math.IsNaN(float64(value)) {
					return fmt.Errorf("invalid collectible placement")
				}
			}
			return nil
		}
		for i := range catalog.Controllers {
			controller := &catalog.Controllers[i]
			key, err := strconv.ParseUint(controller.Key, 16, 32)
			if err != nil || controller.Index < 0 || controller.Index > math.MaxInt16 || len(controller.Candidates) == 0 || len(controller.Scopes) == 0 {
				return nil, fmt.Errorf("invalid collectible controller")
			}
			controller.Sensor = StorySensorKey{uint32(key), 4, controller.Index}
			for _, candidate := range controller.Candidates {
				if err := validatePlacement(candidate); err != nil {
					return nil, err
				}
			}
		}
		for _, discovery := range catalog.Discoveries {
			if err := validatePlacement(discovery.collectiblePlacement); err != nil {
				return nil, err
			}
			if catalog.Templates[discovery.Template].HistorySlot < 0 || len(discovery.Scopes) == 0 {
				return nil, fmt.Errorf("discovery lacks history or authored scope")
			}
		}
		catalogs[name] = catalog
	}
	return catalogs, nil
})
