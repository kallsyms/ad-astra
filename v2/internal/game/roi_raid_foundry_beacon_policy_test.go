package game

import (
	"compress/gzip"
	"encoding/json"
	"math"
	"os"
	"reflect"
	"strconv"
	"testing"

	"github.com/dop251/goja"
)

func foundryBeaconPositions(t *testing.T) map[int][3]float64 {
	t.Helper()
	file, err := os.Open("../../../progress_logs/ps4-port/roi-raid-encounter-source.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	zip, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer zip.Close()
	var source struct {
		Controllers []struct {
			Key            string
			Index, Variant int
			Placements     []struct{ Position [3]float64 }
		}
	}
	if err := json.NewDecoder(zip).Decode(&source); err != nil {
		t.Fatal(err)
	}
	positions := make(map[int][3]float64)
	for _, placement := range source.Controllers {
		if placement.Key != "9248431d" || placement.Variant != 4 || placement.Index < 0 || placement.Index > 42 {
			continue
		}
		if _, duplicate := positions[placement.Index]; len(placement.Placements) != 1 || duplicate {
			t.Fatalf("ambiguous installed beacon or spinner %d", placement.Index)
		}
		positions[placement.Index] = placement.Placements[0].Position
	}
	if len(positions) != 43 {
		t.Fatalf("expected 40 real beacons and three spinner anchors, got %d", len(positions))
	}
	return positions
}

func foundryBeaconPolicyModule(t *testing.T) (*goja.Runtime, *goja.Object) {
	t.Helper()
	source, err := LoadScript("roi_raid_foundry_beacon_policy.js")
	if err != nil {
		t.Fatal(err)
	}
	vm := goja.New()
	module, err := vm.RunString("(function(module) {\n" + source +
		"\nmodule.exports.sourcePositions = spinners.concat(positions);\nreturn module.exports;\n})({})")
	if err != nil {
		t.Fatal(err)
	}
	return vm, module.ToObject(vm)
}

func openingBeaconIndices(t *testing.T, vm *goja.Runtime, policy *goja.Object, seed, epoch int) []int {
	t.Helper()
	opening, ok := goja.AssertFunction(policy.Get("opening"))
	if !ok {
		t.Fatal("missing seed-to-layout routine")
	}
	value, err := opening(goja.Undefined(), vm.ToValue(seed), vm.ToValue(epoch))
	if err != nil {
		t.Fatal(err)
	}
	var indices []int
	if err := vm.ExportTo(value, &indices); err != nil {
		t.Fatal(err)
	}
	return indices
}

func TestROIRaidFoundrySeededBeaconsRetainLocalCircuitsAndElevation(t *testing.T) {
	positions := foundryBeaconPositions(t)
	vm, module := foundryBeaconPolicyModule(t)
	var policyPositions [][3]float64
	if err := vm.ExportTo(module.Get("sourcePositions"), &policyPositions); err != nil || len(policyPositions) != len(positions) {
		t.Fatal("missing planner coordinates for installed sources", len(policyPositions), err)
	}
	for index, point := range policyPositions {
		native := positions[index]
		for axis, component := range point {
			if math.Abs(component-native[axis]) > 0.0051 {
				t.Fatalf("planner changed installed source %d axis %d from %.4f to %.4f", index, axis, native[axis], component)
			}
		}
	}
	var first []int
	var changed, elevatedRoof, foundEast, foundSouth bool
	for seed := range 48 {
		for epoch := 1; epoch <= 3; epoch++ {
			layout := openingBeaconIndices(t, vm, module, seed, epoch)
			if len(layout) != 9 || !reflect.DeepEqual(layout, openingBeaconIndices(t, vm, module, seed, epoch)) {
				t.Fatalf("unstable or wrong-sized offer at seed %d epoch %d, got %v", seed, epoch, layout)
			}
			if first == nil {
				first = layout
			}
			changed = changed || !reflect.DeepEqual(first, layout)
			seen := make(map[int]bool)
			var sides [3]int
			var raised [3]bool
			for _, index := range layout {
				point, installed := positions[index]
				if !installed || index < 3 || seen[index] {
					t.Fatalf("invalid or duplicate installed beacon %d in %v", index, layout)
				}
				seen[index] = true
				distance := func(station int) float64 {
					side := positions[station]
					return math.Hypot(math.Hypot(point[0]-side[0], point[1]-side[1]), 1.5*(point[2]-side[2]))
				}
				nearest := 0
				for station := 1; station < len(sides); station++ {
					if distance(station) < distance(nearest) {
						nearest = station
					}
				}
				sides[nearest]++
				raised[nearest] = raised[nearest] || (point[2] >= 8 && point[2] < 18)
				elevatedRoof = elevatedRoof || point[2] >= 18
			}
			for station, choices := range sides {
				if choices < 2 || !raised[station] {
					t.Fatalf("source neighborhood %d lacks choice or elevation in %v", station, layout)
				}
			}
			// The right route has a native timed use. The bottom route is
			// supported by the installed walking screen.
			usesEast := seen[5] && seen[17] && seen[34] && seen[18]
			usesSouth := seen[40] && seen[31] && seen[41] && seen[39]
			if !usesEast && !usesSouth {
				t.Fatalf("seeded layout disconnected both local collecting circuits %v", layout)
			}
			foundEast, foundSouth = foundEast || usesEast, foundSouth || usesSouth
		}
	}
	if !changed || !foundEast || !foundSouth || !elevatedRoof {
		t.Fatal("seeds lacked variation, both compact circuits, or optional roof choices")
	}
}

func TestROIRaidFoundryBeaconReplacementStaysLocalAndRespectsAvailability(t *testing.T) {
	vm, policy := foundryBeaconPolicyModule(t)
	positions := foundryBeaconPositions(t)
	replace, ok := goja.AssertFunction(policy.Get("replacement"))
	if !ok {
		t.Fatal("missing refill planner")
	}
	choose := func(original, anchor, seed int, unavailable map[int]bool) int {
		blocked := vm.NewObject()
		for index := range unavailable {
			if err := blocked.Set(strconv.Itoa(index), true); err != nil {
				t.Fatal(err)
			}
		}
		value, err := replace(goja.Undefined(), vm.ToValue(seed), vm.ToValue(2), vm.ToValue(original), blocked, vm.ToValue(anchor))
		if err != nil {
			t.Fatal(err)
		}
		if goja.IsNull(value) {
			return 0
		}
		return int(value.ToInteger())
	}
	for seed := range 24 {
		initial := openingBeaconIndices(t, vm, policy, seed, 2)
		unavailable := make(map[int]bool)
		for _, index := range initial {
			unavailable[index] = true
		}
		for _, original := range initial {
			successor := choose(original, original, seed, unavailable)
			if successor < 3 || successor == original || unavailable[successor] {
				t.Fatalf("retirement of %d selected shared or absent target %d, layout %v", original, successor, initial)
			}
			from, to := positions[original], positions[successor]
			dz := math.Abs(to[2] - from[2])
			xy := math.Hypot(to[0]-from[0], to[1]-from[1])
			if xy < 5.99 || math.Hypot(xy, 1.5*dz) > 42.02 || dz > 6.51 {
				t.Fatalf("origin %d and successor %d exceed the localized refill bounds", original, successor)
			}
			// The durable reducer only releases the previous site after the
			// replacement genuinely retires and the site cools down.
			delete(unavailable, original)
			if next := choose(successor, original, seed, unavailable); next != original {
				t.Fatalf("retired successor %d could not reoffer released pad %d, got %d", successor, original, next)
			}
			unavailable[original] = true
		}
	}
	all := make(map[int]bool)
	for index := 3; index <= 42; index++ {
		all[index] = true
	}
	if next := choose(6, 6, 0, all); next != 0 {
		t.Fatalf("no available site produced replacement %d", next)
	}
}
