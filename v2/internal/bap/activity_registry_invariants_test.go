package bap

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func sortedActivitySelections() []DirectorSelection {
	selections := make([]DirectorSelection, 0, len(activityDefinitions))
	for selection := range activityDefinitions {
		selections = append(selections, selection)
	}
	sort.Slice(selections, func(i, j int) bool {
		if selections[i].ActivityHash != selections[j].ActivityHash {
			return selections[i].ActivityHash < selections[j].ActivityHash
		}
		return selections[i].ActivityType < selections[j].ActivityType
	})
	return selections
}

func catalogProvenanceChecksums(catalog string) (primary, world uint32, ok bool, err error) {
	blob, err := readEmbeddedContentJSON(sensorCatalogFiles, "content/"+catalog+"_sensor_catalog.json.gz")
	if err != nil {
		return 0, 0, false, err
	}
	var parsed struct {
		Provenance struct {
			PrimaryChecksum string `json:"primary_checksum"`
			WorldChecksum   string `json:"world_checksum"`
		} `json:"provenance"`
	}
	if err := json.Unmarshal(blob, &parsed); err != nil {
		return 0, 0, false, err
	}
	if parsed.Provenance.PrimaryChecksum == "" || parsed.Provenance.WorldChecksum == "" {
		return 0, 0, false, nil
	}
	p, err := strconv.ParseUint(parsed.Provenance.PrimaryChecksum, 16, 32)
	if err != nil {
		return 0, 0, false, fmt.Errorf("%s primary_checksum %q: %w", catalog, parsed.Provenance.PrimaryChecksum, err)
	}
	w, err := strconv.ParseUint(parsed.Provenance.WorldChecksum, 16, 32)
	if err != nil {
		return 0, 0, false, fmt.Errorf("%s world_checksum %q: %w", catalog, parsed.Provenance.WorldChecksum, err)
	}
	return uint32(p), uint32(w), true, nil
}

func TestActivityRegistryCatalogsAndChecksums(t *testing.T) {
	t.Parallel()
	selections := sortedActivitySelections()
	if len(selections) == 0 {
		t.Fatal("activityDefinitions is empty")
	}

	type provenanceResult struct {
		primary, world uint32
		ok             bool
	}
	provenanceCache := make(map[string]provenanceResult)
	checkedCatalogs := make(map[string]bool)

	for _, selection := range selections {
		definition := activityDefinitions[selection]
		if definition.Kind == "" {
			t.Errorf("selection %+v has empty Kind", selection)
		}
		for _, catalog := range []string{definition.Catalog, definition.WorldCatalog} {
			if catalog == "" || checkedCatalogs[catalog] {
				continue
			}
			checkedCatalogs[catalog] = true
			scenes, err := loadPackageSceneCatalog(catalog)
			if err != nil {
				t.Errorf("catalog %q failed to load: %v", catalog, err)
				continue
			}
			if len(scenes) == 0 {
				t.Errorf("catalog %q resolved to zero scenes", catalog)
			}
		}

		if definition.Catalog != "" {
			prov, cached := provenanceCache[definition.Catalog]
			if !cached {
				p, w, ok, err := catalogProvenanceChecksums(definition.Catalog)
				if err != nil {
					t.Errorf("catalog %q provenance error: %v", definition.Catalog, err)
				}
				prov = provenanceResult{primary: p, world: w, ok: ok}
				provenanceCache[definition.Catalog] = prov
			}
			if prov.ok {
				for _, stream := range []struct {
					role SelectedAccountStreamRole
					want uint32
				}{
					{SelectedAccountPrimaryStream, prov.primary},
					{SelectedAccountCurrentWorldStream, prov.world},
				} {
					state, err := definition.Global.State(ActivityGlobalInputs{
						Role:         stream.role,
						InstanceTime: time.Unix(1, 0),
					})
					if err != nil {
						t.Errorf("%s (%+v) role %d Global.State error: %v", definition.Kind, selection, stream.role, err)
						continue
					}
					if state.ResourceChecksum != stream.want {
						t.Errorf("%s (%+v) catalog %q role %d checksum = %08x, want %08x",
							definition.Kind, selection, definition.Catalog, stream.role, state.ResourceChecksum, stream.want)
					}
				}
			}
		}
	}
}

func TestActivityRegistryGameDefinitionsCompileAndOpen(t *testing.T) {
	t.Parallel()
	seen := make(map[string]bool)
	for _, selection := range sortedActivitySelections() {
		definition := activityDefinitions[selection]
		if definition.Adapter == nil || definition.Adapter.Definition == nil {
			continue
		}
		gameDef, ok := definition.gameDefinition()
		if !ok {
			t.Errorf("%s (%+v): adapter has Definition func but gameDefinition() returned false", definition.Kind, selection)
			continue
		}
		dedupKey := fmt.Sprintf("%s/%s/%s", definition.Kind, gameDef.Activity, definition.Catalog)
		if seen[dedupKey] {
			continue
		}
		seen[dedupKey] = true

		t.Run(dedupKey, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			instance, err := game.OpenDefinition(ctx, "invariant-"+dedupKey, "owner-1", gameDef, nil)
			if err != nil {
				t.Fatalf("OpenDefinition failed for %s: %v", dedupKey, err)
			}
			snapshot := instance.Snapshot()
			if snapshot.Activity == "" {
				t.Fatalf("opened instance for %s has empty Activity", dedupKey)
			}
		})
	}
}

func TestActivityRegistryScenesInitializeAndEncode(t *testing.T) {
	t.Parallel()
	seen := make(map[string]bool)
	for _, selection := range sortedActivitySelections() {
		definition := activityDefinitions[selection]
		if definition.Catalog == "" {
			continue
		}
		dedupKey := fmt.Sprintf("%s/%s", definition.Kind, definition.Catalog)
		if seen[dedupKey] {
			continue
		}
		seen[dedupKey] = true

		t.Run(dedupKey, func(t *testing.T) {
			t.Parallel()
			adapter := definition.Adapter
			var sceneIndices []int32
			if adapter != nil && adapter.inventorySpec != nil {
				if _, err := adapter.inventorySpec.resolve(); err != nil {
					t.Fatalf("%s inventorySpec.resolve(): %v", dedupKey, err)
				}
				for _, sc := range adapter.inventorySpec.Scenes {
					sceneIndices = append(sceneIndices, sc.Index)
				}
			}
			if len(sceneIndices) == 0 {
				sceneIndices = []int32{definition.Global.InitialInsertion}
			}

			for _, idx := range sceneIndices {
				scene, err := destinationPackageScene(definition.Catalog, idx)
				if err != nil {
					t.Fatalf("%s scene %d: %v", dedupKey, idx, err)
				}
				core := &selectedAccountCore{
					Catalog:    definition.Catalog,
					Selection:  selection,
					Definition: definition.Global,
					Role:       SelectedAccountPrimaryStream,
				}
				if adapter != nil && adapter.InitializeScene != nil {
					if err := adapter.InitializeScene(core, scene); err != nil {
						t.Fatalf("%s InitializeScene(%d): %v", dedupKey, idx, err)
					}
				}
				body, err := core.destinationSensorSnapshot(idx, true)
				if err != nil {
					t.Fatalf("%s destinationSensorSnapshot(%d): %v", dedupKey, idx, err)
				}
				stream, err := parseSensorInitializationRecords(body)
				if err != nil {
					t.Fatalf("%s parseSensorInitializationRecords(%d): %v", dedupKey, idx, err)
				}
				if len(stream.Records) == 0 {
					t.Fatalf("%s scene %d emitted zero sensor records", dedupKey, idx)
				}
			}
		})
	}
}

func TestActivityRegistryRejectsDuplicateMainStorySelection(t *testing.T) {
	t.Parallel()
	definitions := builtinActivityDefinitions()
	definitions[moonDarkBeyondActivity] = activityDefinition{Kind: "existing-policy"}
	if err := registerMainStoryActivities(definitions); err == nil || definitions[moonDarkBeyondActivity].Kind != "existing-policy" {
		t.Fatalf("registerMainStoryActivities silently replaced an existing activity: %v", err)
	}
}
