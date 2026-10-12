package bap

// Scoped slots in scenario80d54fdb pair each of these floor volumes with a
// holder and filter. All eight holder definitions bind status entity80d57713;
// the authored status implementation remains client-owned. The server chooses
// when the associated living blight sustains that sector.
type blightedChaliceMiasmaSector struct {
	ID, Side                 string
	FilterIndex, VolumeIndex int16
	FilterName               string
}

var blightedChaliceMiasmaSectors = []blightedChaliceMiasmaSector{
	{ID: "blight-left", Side: "left", FilterIndex: 101, VolumeIndex: 171},
	{ID: "blight-center", Side: "center", FilterIndex: 100, VolumeIndex: 173},
	{ID: "blight-right", Side: "right", FilterIndex: 99, VolumeIndex: 172},
}

// These exact volume/filter/holder slots are authored. Source lifetimes and
// the shared reactor-floor policy are explicit server reconstruction; see
// notes/blighted-chalice-status-policy.md and its independent raw fixture.
var blightedChalicePassageSectors = []blightedChaliceMiasmaSector{
	{ID: "blight-door", Side: "door", FilterIndex: 98, VolumeIndex: 176, FilterName: "pf_miasma.ofi_blight_floor_status_door"},
	{ID: "blight-reactor", Side: "reactor", FilterIndex: 102, VolumeIndex: 174, FilterName: "pf_miasma.ofi_blight_floor_status_reactor"},
	{ID: "blight-reactor-hall", Side: "reactor_hall", FilterIndex: 103, VolumeIndex: 175, FilterName: "pf_miasma.ofi_blight_floor_status_reactor_hall"},
	{ID: "blight-reactor-tunnel", Side: "reactor_tunnel", FilterIndex: 104, VolumeIndex: 170, FilterName: "pf_miasma.ofi_blight_floor_status_reactor_tunnel"},
	{ID: "blight-outer-tunnel", Side: "outer_tunnel", FilterIndex: 105, VolumeIndex: 177, FilterName: "pf_miasma.ofi_blight_floor_status_outer_tunnel"},
}

const blightedChaliceShadowTouchedIdentifier uint32 = 0xd1cbdbbd

func (sector blightedChaliceMiasmaSector) filterName() string {
	if sector.FilterName != "" {
		return sector.FilterName
	}
	return "pf_miasma.ofi_blight_floor_status_vol_" + sector.Side
}

func blightedChaliceMiasmaFilters() []storySensorCommand {
	var commands []storySensorCommand
	sectors := append(append([]blightedChaliceMiasmaSector{}, blightedChaliceMiasmaSectors...), blightedChalicePassageSectors...)
	for _, sector := range sectors {
		commands = append(commands, storySensorCommand{Role: 1, Registry: blightedChaliceShrine,
			Name: sector.filterName(), Family: 33,
			State: ObjectFilterState{Predicates: []ObjectFilterPredicate{
				PlayerFilterPredicate{Operation: ObjectFilterInclude},
				VolumeFilterPredicate{Operation: ObjectFilterExclude, Inside: false,
					Volume: SensorReference{blightedChaliceShrine, 58, sector.VolumeIndex}},
			}}})
	}
	// Player-effect filtering tests the embedded8080255d identifier. Exclude
	// attached ShadowTouched, then let80d57714 run its native3.7s wait before
	// restoration. Adding the independent regen-delay countdown as another
	// exclusion would introduce an unsupported additional wait.
	commands = append(commands, storySensorCommand{Role: 1, Registry: blightedChaliceShrine,
		Name: "pf_miasma.ofi_out_of_miasma", Family: 33,
		State: ObjectFilterState{Predicates: []ObjectFilterPredicate{
			PlayerFilterPredicate{Operation: ObjectFilterInclude},
			PlayerEffectFilterPredicate{Operation: ObjectFilterExclude, Identifier: blightedChaliceShadowTouchedIdentifier},
		}}})
	return commands
}

func blightedChaliceMiasmaHolder(sector blightedChaliceMiasmaSector, enabled bool) storySensorCommand {
	filter := nullSensorReference()
	if enabled {
		filter = SensorReference{blightedChaliceShrine, 33, sector.FilterIndex}
	}
	return storySensorCommand{Role: 1, Registry: blightedChaliceShrine,
		Name:   "pf_miasma.ho_blight_floor_status_vol_" + sector.Side,
		Family: 24, State: HolderSensorState{Filter: filter}}
}

func blightedChaliceFloorCommands(side string, enabled bool) []storySensorCommand {
	return []storySensorCommand{
		blightedChaliceObject(blightedChaliceShrine, "pf_miasma.o_blight_floor_"+side, enabled, false),
		blightedChaliceObject(blightedChaliceShrine, "pf_miasma.o_blight_floor_"+side+"_fence", enabled, false),
	}
}

func blightedChaliceRegenerationCommand(enabled bool) storySensorCommand {
	filter := nullSensorReference()
	if enabled {
		filter = SensorReference{blightedChaliceShrine, 33, 106}
	}
	return storySensorCommand{Role: 1, Registry: blightedChaliceShrine,
		Name: "pf_miasma.ho_regenerate", Family: 24, State: HolderSensorState{Filter: filter}}
}

func blightedChalicePassageCommands(snapshot map[string]any, enabled bool) []storySensorCommand {
	cleared, _ := snapshot["clearedBlights"].(map[string]any)
	sourceAlive := func(id string) bool { return enabled && cleared[id] != true }
	reactor, tunnel := sourceAlive("blight-reactor"), sourceAlive("blight-reactor-tunnel")
	var commands []storySensorCommand
	for _, sector := range blightedChalicePassageSectors {
		active := sourceAlive(sector.ID)
		if sector.Side == "reactor_hall" {
			active = reactor || tunnel
		}
		commands = append(commands, blightedChaliceMiasmaHolder(sector, active))
	}
	// The packages author one reactor floor/fence pair for three passage
	// volumes. Clearing either reactor source cannot remove the other source's
	// floor or the connecting hall; both sources must have been destroyed.
	for _, floor := range []struct {
		side    string
		enabled bool
	}{
		{"door", sourceAlive("blight-door")},
		{"outer_tunnel", sourceAlive("blight-outer-tunnel")},
		{"reactor", reactor || tunnel},
	} {
		commands = append(commands, blightedChaliceFloorCommands(floor.side, floor.enabled)...)
	}
	return commands
}

func blightedChaliceMiasmaCommands(id string, enabled bool) []storySensorCommand {
	for _, sector := range blightedChaliceMiasmaSectors {
		if sector.ID != id {
			continue
		}
		return append(blightedChaliceFloorCommands(sector.Side, enabled), blightedChaliceMiasmaHolder(sector, enabled))
	}
	return nil
}
