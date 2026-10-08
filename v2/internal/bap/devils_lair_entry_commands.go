package bap

import "fmt"

// Lair entry policy names the authored controllers whose defaults differ from
// a neutral constructor. Population is activated separately by mission commands.
func devilsLairEntryCommands(state string) ([]storySensorCommand, error) {
	switch state {
	case "16ef45fe":
		// Independent July27/July29 Rocketyard first-entry scenes enable both
		// authored route placements; later owned state supersedes this default.
		return []storySensorCommand{
			{Role: 1, Registry: 0x3c3ec728, Name: "phase00.pt_rocketyard_to_blast01", Family: 29, State: TriggerInitialState{Enabled: true}},
			{Role: 1, Registry: 0x3c3ec728, Name: "phase00.obj_s1_phase00_m1._player_trigger", Family: 29, State: TriggerInitialState{Enabled: true}},
		}, nil
	case "aa58dac2":
		commands := []storySensorCommand{
			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_trash01_hive01",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x4c63792c,
						Family:   3,
						Index:    20,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_trash01_hive02",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x4c63792c,
						Family:   3,
						Index:    20,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_trash01_hive03",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x4c63792c,
						Family:   3,
						Index:    20,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_trash01_fallen01",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x4c63792c,
						Family:   3,
						Index:    20,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_playfight_hive01",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x4c63792c,
						Family:   3,
						Index:    23,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_playfight_hive02",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x4c63792c,
						Family:   3,
						Index:    23,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_playfight_fallen01",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x4c63792c,
						Family:   3,
						Index:    23,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
						0,
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_playfight_fallen02",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x4c63792c,
						Family:   3,
						Index:    23,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen01a",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x4c63792c,
						Family:   3,
						Index:    22,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen01b",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x4c63792c,
						Family:   3,
						Index:    22,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen01c",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x4c63792c,
						Family:   3,
						Index:    22,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
						0,
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen01d",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x4c63792c,
						Family:   3,
						Index:    22,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
						0,
						0,
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen01e",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x4c63792c,
						Family:   3,
						Index:    22,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
						0,
						0,
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen02a",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x4c63792c,
						Family:   3,
						Index:    22,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen02b",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x4c63792c,
						Family:   3,
						Index:    22,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
						0,
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen02c",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x4c63792c,
						Family:   3,
						Index:    22,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
						0,
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen02d",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x4c63792c,
						Family:   3,
						Index:    22,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen02e",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x4c63792c,
						Family:   3,
						Index:    22,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen03a",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x4c63792c,
						Family:   3,
						Index:    22,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen03b",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x4c63792c,
						Family:   3,
						Index:    22,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen03c",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x4c63792c,
						Family:   3,
						Index:    22,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
						0,
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_suppressors01",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x4c63792c,
						Family:   3,
						Index:    22,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_suppressors02",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x4c63792c,
						Family:   3,
						Index:    22,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_suppressors03",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x4c63792c,
						Family:   3,
						Index:    22,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_suppressors04",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x4c63792c,
						Family:   3,
						Index:    22,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_suppressors05",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x4c63792c,
						Family:   3,
						Index:    22,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_hive01",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x4c63792c,
						Family:   3,
						Index:    22,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_hive02",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x4c63792c,
						Family:   3,
						Index:    22,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_hive03",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x4c63792c,
						Family:   3,
						Index:    22,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_hive04",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x4c63792c,
						Family:   3,
						Index:    22,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_trash02_fallen01",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x4c63792c,
						Family:   3,
						Index:    21,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
						0,
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_trash02_fallen02",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x4c63792c,
						Family:   3,
						Index:    21,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
						0,
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_trash02_fallen03",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x4c63792c,
						Family:   3,
						Index:    21,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb01",
				Family:   4,
				State: ObjectInitialState{
					Generation: 1,
					Enabled:    true,
					Arguments:  []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb02",
				Family:   4,
				State: ObjectInitialState{
					Generation: 1,
					Enabled:    true,
					Arguments:  []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb03",
				Family:   4,
				State: ObjectInitialState{
					Generation: 1,
					Enabled:    true,
					Arguments:  []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_pusher01",
				Family:   4,
				State: ObjectInitialState{
					Generation: 1,
					Enabled:    true,
					Arguments:  []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_nutblock0101",
				Family:   4,
				State: ObjectInitialState{
					Generation: 1,
					Enabled:    true,
					Arguments:  []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_nutblock0102",
				Family:   4,
				State: ObjectInitialState{
					Generation: 1,
					Enabled:    true,
					Arguments:  []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_nutblock0201",
				Family:   4,
				State: ObjectInitialState{
					Generation: 1,
					Enabled:    true,
					Arguments:  []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_nutblock0202",
				Family:   4,
				State: ObjectInitialState{
					Generation: 1,
					Enabled:    true,
					Arguments:  []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_nutblock0203",
				Family:   4,
				State: ObjectInitialState{
					Generation: 1,
					Enabled:    true,
					Arguments:  []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_nutblock0301",
				Family:   4,
				State: ObjectInitialState{
					Generation: 1,
					Enabled:    true,
					Arguments:  []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_nutblock0302",
				Family:   4,
				State: ObjectInitialState{
					Generation: 1,
					Enabled:    true,
					Arguments:  []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_behavior0101",
				Family:   4,
				State: ObjectInitialState{
					Generation: 1,
					Enabled:    true,
					Arguments:  []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_behavior0102",
				Family:   4,
				State: ObjectInitialState{
					Generation: 1,
					Enabled:    true,
					Arguments:  []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_behavior0201",
				Family:   4,
				State: ObjectInitialState{
					Generation: 1,
					Enabled:    true,
					Arguments:  []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_behavior0202",
				Family:   4,
				State: ObjectInitialState{
					Generation: 1,
					Enabled:    true,
					Arguments:  []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_behavior0203",
				Family:   4,
				State: ObjectInitialState{
					Generation: 1,
					Enabled:    true,
					Arguments:  []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_behavior0301",
				Family:   4,
				State: ObjectInitialState{
					Generation: 1,
					Enabled:    true,
					Arguments:  []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_behavior0302",
				Family:   4,
				State: ObjectInitialState{
					Generation: 1,
					Enabled:    true,
					Arguments:  []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_ghost_scan_cage_orb",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{
						{
							Fields: &ObjectArgumentFields{
								Channel0Target: 1.0,
							},
						},
					},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_ghost_scan_cage_cyln",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{
						{
							Fields: &ObjectArgumentFields{
								Channel0Target: 1.0,
							},
						},
					},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sp_placement_array._object",
				Family:   4,
				State: ObjectInitialState{
					Generation: 1,
					Enabled:    true,
					Arguments: []ObjectInitialArgument{
						{
							Filter: &ObjectFilterArgument{
								Field0: 1,
								Reference: resourcePointer(StorySensorKey{
									Key:     0x4c63792c,
									Variant: 33,
									Index:   67,
								}),
							},
						},
						{
							Fields: &ObjectArgumentFields{
								Channel0Target: 1.0,
							},
						},
					},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sp_placement_array._object_filter",
				Family:   33,
				State: ObjectFilterState{
					Predicates: []ObjectFilterPredicate{
						HashFilterPredicate{
							Hash: 0x1c450a3d,
						},
					},
				},
			},
		}
		// These scenario-registry placements are local to Refinery. Both
		// independent July27/July29 entry snapshots enable them, including
		// the actual trash/playfight and later Blast-approach input gates.
		for _, name := range []string{
			"phase01.pt_wake_trash01",
			"phase01.pt_wake_playfight01",
			"phase01.pt_refinery_central01",
			"phase01.pt_play_s01_xx45",
			"phase01.obj_s1_phase01_m1._player_trigger",
			"phase03.obj_s1_phase03_m1._player_trigger",
		} {
			commands = append(commands, storySensorCommand{
				Role: 1, Registry: 0x3c3ec728, Name: name, Family: 29,
				State: TriggerInitialState{Enabled: true},
			})
		}
		return commands, nil
	case "e54193d4":
		return []storySensorCommand{
			{
				Role:     1,
				Registry: 0x634863c2,
				Name:     "sq_dropship_tank",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(nullSensorReference()),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000000)),
					Unknown68:           resourcePointer(int32(0)),
					ObjectiveAttachment: resourcePointer(int32(0)),
				},
			},

			{
				Role:     1,
				Registry: 0x634863c2,
				Name:     "sq_tank",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(nullSensorReference()),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000000)),
					Unknown68:           resourcePointer(int32(0)),
					ObjectiveAttachment: resourcePointer(int32(0)),
				},
			},

			{
				Role:     1,
				Registry: 0x634863c2,
				Name:     "skiff_passenger",
				Family:   37,
				State: PassengerSensorState{
					Actor: nullSensorReference(),
				},
			},

			{
				Role:     1,
				Registry: 0x634863c2,
				Name:     "sq_fallen_left01",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x634863c2,
						Family:   3,
						Index:    1,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
						0,
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x634863c2,
				Name:     "sq_fallen_left02",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x634863c2,
						Family:   3,
						Index:    1,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x634863c2,
				Name:     "sq_fallen_right01",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x634863c2,
						Family:   3,
						Index:    1,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
						0,
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x634863c2,
				Name:     "sq_fallen_right02",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x634863c2,
						Family:   3,
						Index:    1,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
						0,
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x634863c2,
				Name:     "sq_fallen_mid01",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x634863c2,
						Family:   3,
						Index:    1,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						1,
						2,
						1,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(8)),
					ObjectiveAttachment: resourcePointer(int32(6)),
					Unknown75:           2,
				},
			},

			{
				Role:     1,
				Registry: 0x634863c2,
				Name:     "sq_fallen_mid02",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x634863c2,
						Family:   3,
						Index:    1,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						2,
						2,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(7)),
					ObjectiveAttachment: resourcePointer(int32(5)),
					Unknown75:           2,
				},
			},

			{
				Role:     1,
				Registry: 0x634863c2,
				Name:     "sq_fallen_mid03",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x634863c2,
						Family:   3,
						Index:    1,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						1,
						2,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(10)),
					ObjectiveAttachment: resourcePointer(int32(7)),
					Unknown75:           2,
				},
			},

			{
				Role:     1,
				Registry: 0x634863c2,
				Name:     "sq_fallen_mid04",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x634863c2,
						Family:   3,
						Index:    1,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						1,
						1,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(11)),
					ObjectiveAttachment: resourcePointer(int32(8)),
					Unknown75:           2,
				},
			},

			{
				Role:     1,
				Registry: 0x634863c2,
				Name:     "sq_fallen_mid05",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x634863c2,
						Family:   3,
						Index:    1,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						1,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(12)),
					ObjectiveAttachment: resourcePointer(int32(9)),
					Unknown75:           2,
				},
			},

			{
				Role:     1,
				Registry: 0x634863c2,
				Name:     "sq_fallen_rear01",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x634863c2,
						Family:   3,
						Index:    1,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
						0,
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x634863c2,
				Name:     "sq_fallen_door01",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x634863c2,
						Family:   3,
						Index:    1,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x634863c2,
				Name:     "sq_fallen_shanks01",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x634863c2,
						Family:   3,
						Index:    2,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x634863c2,
				Name:     "sq_fallen_shanks02",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x634863c2,
						Family:   3,
						Index:    2,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x634863c2,
				Name:     "sq_fallen_anticheese01",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x634863c2,
						Family:   3,
						Index:    1,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
						0,
					}),
					Unknown60:           resourcePointer(uint32(0x00000001)),
					Unknown68:           resourcePointer(int32(-1)),
					ObjectiveAttachment: resourcePointer(int32(-1)),
				},
			},

			{
				Role:     1,
				Registry: 0x3c3ec728,
				Name:     "phase04.pt_play_s01_x100_s01_x110",
				Family:   29,
				State: TriggerInitialState{
					Enabled: true,
				},
			},

			{
				Role:     1,
				Registry: 0x3c3ec728,
				Name:     "phase04.o_cosmo_strike01_door01",
				Family:   4,
				State: ObjectInitialState{
					Generation: 1,
					Enabled:    true,
					Arguments: []ObjectInitialArgument{
						{
							Fields: &ObjectArgumentFields{
								Channel0Target:   1.0,
								Channel2Revision: 1,
							},
						},
					},
				},
			},
		}, nil
	default:
		return nil, fmt.Errorf("unsupported strike entry state %q", state)
	}
}
