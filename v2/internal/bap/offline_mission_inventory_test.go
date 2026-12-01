package bap

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

var cachedOfflineMissionInventory = sync.OnceValues(OfflineMissionInventory)

func TestOfflineMissionInventoryCoversServingRegistry(t *testing.T) {
	t.Parallel()
	inventory, err := cachedOfflineMissionInventory()
	if err != nil {
		t.Fatal(err)
	}
	covered := map[DirectorSelection]string{}
	ps3MainKinds := map[string]bool{}
	strikes := 0
	for _, entry := range inventory {
		if entry.Definition.Source == "" || entry.ID == "" || len(entry.Unresolved) == 0 || len(entry.PolicySHA256) != 64 {
			t.Fatalf("incomplete entry: %s", entry.ID)
		}
		for _, alias := range entry.Aliases {
			if old, exists := covered[alias.Selection]; exists {
				t.Fatalf("selection shared by %s and %s", old, entry.ID)
			}
			covered[alias.Selection] = entry.ID
			definition := activityDefinitions[alias.Selection]
			if definition.Global.ActivityIndex != alias.Node || definition.Kind != entry.Kind || definition.Build != alias.RequiredBuild {
				t.Fatalf("identity mismatch: %+v", alias)
			}
			if alias.RequiredBuild != bapwire.ClientBuildPS3 {
				continue
			}
			if entry.Scope == "main_story" {
				ps3MainKinds[entry.Kind] = true
			}
			if _, ok := installedStrikeActivities[alias.Node]; ok {
				strikes++
			}
		}
	}
	for selection, definition := range activityDefinitions {
		_, implemented := definition.gameDefinition()
		_, present := covered[selection]
		if implemented != present {
			t.Fatalf("coverage mismatch %s %08x", definition.Kind, selection.ActivityHash)
		}
	}
	if strikes != len(installedStrikeActivities) {
		t.Fatalf("installed supported strike selections: %d/%d", strikes, len(installedStrikeActivities))
	}
	// The PS3 campaign roster has 35 ordinary replay missions, plus the separately
	// scoped Guardian tutorial; special Sleeper missions do not fill this count.
	if len(ps3MainKinds) != 35 || ps3MainKinds["first-firewall"] || ps3MainKinds["shadow-call"] {
		t.Fatalf("PS3 campaign scope: %d, %v", len(ps3MainKinds), ps3MainKinds)
	}
}

func TestOfflineMissionInventoryPreservesVariantAndServiceScope(t *testing.T) {
	t.Parallel()
	inventory, err := cachedOfflineMissionInventory()
	if err != nil {
		t.Fatal(err)
	}
	var saberPolicies int
	var publicAnchor, privatePickup bool
	for _, entry := range inventory {
		if entry.Kind == "fallen-saber" {
			saberPolicies++
		}
		for _, scene := range entry.Scenes {
			for _, binding := range scene.Bindings {
				if binding.Index < 0 || binding.Registry == "" || binding.Catalog == "" {
					t.Fatalf("unresolved bound key: %+v", binding)
				}
				if entry.Kind == "dark-beyond" && binding.ID == "anchor-scan" {
					publicAnchor = binding.Role == 2 && binding.Catalog == "moon_world" && binding.InteractionToken != ""
				}
				if entry.Kind == "worlds-grave" && binding.PickupToken != "" && binding.ReportRole == 1 {
					privatePickup = true
				}
			}
		}
	}
	if saberPolicies != 2 || !publicAnchor || !privatePickup {
		t.Fatalf("variant/service distinctions: saber=%d anchor=%t privatePickup=%t", saberPolicies, publicAnchor, privatePickup)
	}
}

func TestOfflineMissionInventoryExplicitlyMarksLegacyGapsAndExclusions(t *testing.T) {
	t.Parallel()
	inventory, err := cachedOfflineMissionInventory()
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range inventory {
		if entry.Kind != "devils-lair" && entry.Kind != "restoration" {
			continue
		}
		if entry.Adapter.AuthoredBindings || len(entry.Sources) == 0 || !strings.Contains(strings.Join(entry.Unresolved, " "), "Custom binding rows") {
			t.Fatalf("hidden legacy extraction gap: %s", entry.ID)
		}
		data, err := json.Marshal(entry)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), `"Source"`) || strings.Contains(string(data), `"Definition"`) {
			t.Fatal("raw executable definition serialized")
		}
	}
	excluded := OfflineMissionExcludedActivities()
	if !slices.Contains(excluded, "tower:5ec025c8:df283afb:1") {
		t.Fatalf("excluded social destination missing: %v", excluded)
	}
}

func TestOfflineMissionInventoryIncludesKnownCustomOrdinaryInputs(t *testing.T) {
	t.Parallel()
	inventory, err := cachedOfflineMissionInventory()
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range inventory {
		if entry.Scope == "main_story" || entry.Scope == "main_story_tutorial" {
			if len(entry.Scenes) == 0 || entry.BindingExtraction == "unresolved_custom_adapter" {
				t.Fatalf("ordinary mission left without input inventory: %s", entry.Kind)
			}
		}
		if entry.Kind != "warmind" && entry.Kind != "guardian-intro" && entry.Kind != "dark-within" && entry.Kind != "devils-lair" {
			continue
		}
		keys := map[StorySensorKey]bool{}
		for _, scene := range entry.Scenes {
			for _, binding := range scene.Bindings {
				var registry uint32
				if _, err := fmt.Sscanf(binding.Registry, "%x", &registry); err != nil {
					t.Fatal(err)
				}
				keys[StorySensorKey{registry, binding.Family, binding.Index}] = true
			}
		}
		switch entry.Kind {
		case "warmind":
			if !keys[StorySensorKey{0x85639451, 1, 30}] || !keys[StorySensorKey{0x85639451, 1, 42}] || !keys[StorySensorKey{0x85639451, 4, 48}] {
				t.Fatal("Warmind lost defense/array inputs")
			}
			if keys[StorySensorKey{0x85639451, 1, 34}] || keys[StorySensorKey{0x85639451, 1, 36}] || keys[StorySensorKey{0x85639451, 1, 44}] {
				t.Fatal("optional/tier2 Warmind cohorts became ordinary prerequisites")
			}
		case "guardian-intro":
			for index := 8; index <= 12; index++ {
				if !keys[StorySensorKey{0x062dd95d, 1, index}] {
					t.Fatalf("Guardian lost final group%d", index)
				}
			}
			if !keys[StorySensorKey{0x992bb471, 29, 35}] || !keys[StorySensorKey{0xfc0e45a3, 4, 0}] {
				t.Fatal("Guardian lost weapon/ghost inputs")
			}
		case "dark-within":
			if !keys[StorySensorKey{0xff4a0c1a, 29, 13}] || !keys[StorySensorKey{0x41d61614, 29, 55}] || !keys[StorySensorKey{0x41d61614, 4, 46}] {
				t.Fatal("Dark Within lost route/interaction inputs")
			}
			if keys[StorySensorKey{0x41d61614, 29, 56}] {
				t.Fatal("Dark Within accepted outside trigger range")
			}
		case "devils-lair":
			if !keys[StorySensorKey{0x634863c2, 37, 21}] || !keys[StorySensorKey{0x634863c2, 2, 4}] || !keys[StorySensorKey{0xfe8501fa, 2, 4}] {
				t.Fatal("Devils' Lair lost separate passenger/Walker/Sepiks observations")
			}
		}
	}
}

func TestOfflineMissionInventoryIsDeterministicAndReadOnly(t *testing.T) {
	t.Parallel()
	first, err := OfflineMissionInventory()
	if err != nil {
		t.Fatal(err)
	}
	second, err := OfflineMissionInventory()
	if err != nil {
		t.Fatal(err)
	}
	left, err := json.Marshal(first)
	if err != nil {
		t.Fatal(err)
	}
	right, err := json.Marshal(second)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(left, right) {
		t.Fatal("inventory depends on registry map traversal order")
	}
	for _, entry := range first {
		for _, scene := range entry.Scenes {
			if scene.Public != nil {
				*scene.Public = !*scene.Public
			}
			for _, binding := range scene.Bindings {
				if binding.AuthSchema != nil {
					*binding.AuthSchema = "mutated-offline-copy"
				}
				if binding.SenseSchema != nil {
					*binding.SenseSchema = "mutated-offline-copy"
				}
				if binding.CaptureFilter != nil {
					binding.CaptureFilter.Key = 0
				}
			}
		}
	}
	third, err := OfflineMissionInventory()
	if err != nil {
		t.Fatal(err)
	}
	unchanged, err := json.Marshal(third)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(left, unchanged) {
		t.Fatal("caller mutation changed serving declaration metadata")
	}
	for _, entry := range second {
		for _, scene := range entry.Scenes {
			for _, binding := range scene.Bindings {
				if len(binding.ResourceGroups) == 0 {
					continue
				}
				data, err := json.Marshal(binding)
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Contains(data, []byte(`"resource_groups":[`)) {
					t.Fatal("resource group IDs serialized as opaque bytes")
				}
				return
			}
		}
	}
	t.Fatal("no resource group scope found")
}
