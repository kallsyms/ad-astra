package bap

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"sync"
)

// This compact metadata preserves the block-verified configured arity and
// choice bits. Trigger policy and bank/media interpretation belong to missions.
//
//go:embed content/music_controllers.json.gz
var musicControllerJSON []byte

type musicControllerDefinition struct {
	Catalog         string
	Registry        string
	Family          int
	Index           int
	Name            string
	AuthoritySchema string `json:"authority_schema"`
	Parameters      []struct {
		Index        int
		DeclaredMask uint32 `json:"declared_mask"`
		Choices      []struct {
			Index   int
			MaskBit uint32 `json:"mask_bit"`
		}
	}
}

var musicControllerDefinitions = sync.OnceValues(func() ([]musicControllerDefinition, error) {
	raw, err := gunzipContentBytes(musicControllerJSON)
	if err != nil {
		return nil, err
	}
	var source struct {
		Controllers []musicControllerDefinition
	}
	if err := json.Unmarshal(raw, &source); err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, controller := range source.Controllers {
		identity := controller.Registry + "/" + controller.Name
		if controller.Catalog == "" || controller.Name == "" || controller.Family != 11 || controller.Index < 0 ||
			controller.AuthoritySchema != "80803116" || len(controller.Parameters) == 0 || len(controller.Parameters) > 3 || seen[identity] {
			return nil, fmt.Errorf("invalid or duplicate authored music controller %s", identity)
		}
		if _, err := strconv.ParseUint(controller.Registry, 16, 32); err != nil {
			return nil, fmt.Errorf("invalid music registry: %w", err)
		}
		seen[identity] = true
		for index, parameter := range controller.Parameters {
			if parameter.Index != index || len(parameter.Choices) == 0 || len(parameter.Choices) > 32 {
				return nil, fmt.Errorf("invalid configured music parameter %s/%d", identity, index)
			}
			var mask uint32
			for choiceIndex, choice := range parameter.Choices {
				if choice.Index != choiceIndex || choice.MaskBit != uint32(1)<<choiceIndex {
					return nil, fmt.Errorf("invalid configured music choice %s/%d/%d", identity, index, choiceIndex)
				}
				mask |= choice.MaskBit
			}
			if parameter.DeclaredMask != mask {
				return nil, fmt.Errorf("music declared mask disagrees with authored choices %s/%d", identity, index)
			}
		}
	}
	return source.Controllers, nil
})

func musicControllerFor(registry uint32, name string) (musicControllerDefinition, error) {
	controllers, err := musicControllerDefinitions()
	if err != nil {
		return musicControllerDefinition{}, err
	}
	registryName := fmt.Sprintf("%08x", registry)
	for _, controller := range controllers {
		if controller.Registry == registryName && controller.Name == name {
			return controller, nil
		}
	}
	return musicControllerDefinition{}, fmt.Errorf("music controller lacks configured argument evidence: %s/%s", registryName, name)
}

func validateMusicDefinition(source musicControllerDefinition, definition SensorInitialDefinition) error {
	if definition.Key != source.Registry || definition.Name != source.Name || definition.Variant != 11 || definition.Index != source.Index ||
		definition.AuthSchema == nil || *definition.AuthSchema != source.AuthoritySchema || definition.SenseSchema != nil ||
		!sensorResourceScopeAllows(definition, SelectedAccountPrimaryStream) {
		return fmt.Errorf("music controller %s/%s lacks its exact primary authority source", source.Registry, source.Name)
	}
	return nil
}

// primaryMusicCommand publishes the complete configured allowed-choice vector.
// A bit permits an authored choice; native eligibility and highest admitted bit
// select its row. Zero masks release playback. Empty vectors are rejected:
// native00c8ead4 reads configured slots regardless of the transmitted count.
// Same-descriptor row changes retain the native playing handle. There is no
// sequence marker or server playback clock to generate or restore.
func primaryMusicCommand(registry uint32, name string, arguments ...uint32) (storySensorCommand, error) {
	source, err := musicControllerFor(registry, name)
	if err != nil {
		return storySensorCommand{}, err
	}
	if len(arguments) != len(source.Parameters) {
		return storySensorCommand{}, fmt.Errorf("music %08x/%s requires exactly %d arguments", registry, name, len(source.Parameters))
	}
	for index, argument := range arguments {
		if argument & ^source.Parameters[index].DeclaredMask != 0 {
			return storySensorCommand{}, fmt.Errorf("music %08x/%s argument%d permits undeclared choices", registry, name, index)
		}
	}
	scenes, err := loadPackageSceneCatalog(source.Catalog)
	if err != nil {
		return storySensorCommand{}, err
	}
	for _, scene := range scenes {
		definition, err := scene.sensorNamed(source.Registry, source.Name, 11)
		if err != nil {
			continue
		}
		if err := validateMusicDefinition(source, definition); err != nil {
			return storySensorCommand{}, err
		}
		return primarySensorCommand(registry, name, 11, MusicSensorState{Arguments: slices.Clone(arguments)}), nil
	}
	return storySensorCommand{}, fmt.Errorf("music controller %08x/%s is not registered in %s", registry, name, source.Catalog)
}

// stoppedMusicInitialCommands opts only named, independently qualified music
// controllers into explicit zero constructors. Later scene entry preserves their
// current authority through the ordinary initializeMissionScene ownership path.
func stoppedMusicInitialCommands(scene packageSceneDefinition, registry uint32, names ...string) ([]storySensorCommand, error) {
	var commands []storySensorCommand
	seen := map[string]bool{}
	for _, name := range names {
		if name == "" || seen[name] {
			return nil, fmt.Errorf("invalid or duplicate stopped music name %q", name)
		}
		seen[name] = true
		source, err := musicControllerFor(registry, name)
		if err != nil {
			return nil, err
		}
		definition, err := scene.sensorNamed(source.Registry, name, 11)
		if err != nil {
			return nil, err
		}
		if err := validateMusicDefinition(source, definition); err != nil {
			return nil, err
		}
		command, err := primaryMusicCommand(registry, name, make([]uint32, len(source.Parameters))...)
		if err != nil {
			return nil, err
		}
		commands = append(commands, command)
	}
	return commands, nil
}
