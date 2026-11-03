package bap

import "fmt"

// Named story commands target authored controllers. Live state supplies identities,
// clocks, generations, spawn seeds, statistics and rewards.
func devilsLairEffectCommands(effect string) ([]storySensorCommand, error) {
	if commands, handled, err := ordinaryStrikePresentationCommands("devils-lair", effect); handled {
		return commands, err
	}
	switch effect {
	case "encounter.activate/devils_lair_music_walker_start":
		// cue2 owns only the common Wwise music activity State. It does not
		// start a separate track. The earned live-Walker boundary is policy.
		return []storySensorCommand{primarySequenceCommand(0xc65adeef, "cue2", 0, 1)}, nil
	case "encounter.activate/devils_lair_music_walker_stop":
		return []storySensorCommand{primarySequenceCommand(0xc65adeef, "cue2", SequenceStoppedMarker, 1)}, nil
	case "encounter.activate/devils_lair_music_sepiks_start":
		// The primary event plays the authored68s opening and152s looping
		// playlist. Argument bit1 selects its explicit normal Switch branch.
		return []storySensorCommand{primarySequenceCommand(0xc65adeef, "cue3", 0, 1)}, nil
	case "encounter.activate/devils_lair_music_sepiks_stop":
		// Its secondary event owns the exit selection and30s delayed Stop;
		// the server publishes the stop boundary without fitting that delay.
		return []storySensorCommand{primarySequenceCommand(0xc65adeef, "cue3", SequenceStoppedMarker, 1)}, nil
	case "encounter.activate/devils_lair_refinery_music_2":
		return []storySensorCommand{primarySequenceCommand(0xc65adeef, "cue1", 0, 2)}, nil
	case "encounter.activate/devils_lair_refinery_music_4":
		return []storySensorCommand{primarySequenceCommand(0xc65adeef, "cue1", 0, 4)}, nil
	case "encounter.activate/devils_lair_refinery_alarm_stop":
		// July27 8395 reports no live cage entity before its retirement was
		// published. Only matching disabled-lifetime feedback at8399 precedes
		// this spatial stop at8400. Preserve alarm-before-music ordering here;
		// the separate8402 laser feedback and delay before native8412 remain
		// unresolved. Committed departure also uses this bounded cleanup.
		return []storySensorCommand{{
			Role: 1, Registry: 0xc65adeef, Name: "m02_alarm", Family: 5,
			State: SequenceSensorState{
				Marker: SequenceStoppedMarker, Arguments: []uint32{},
				Source: SensorReference{Registry: 0x3c3ec728, Family: 44, Index: 55},
			},
		}, primarySequenceCommand(0xc65adeef, "cue1", SequenceStoppedMarker, 4)}, nil
	case "activity.player-ready/devils-lair":
		return []storySensorCommand{
			{
				Role:     1,
				Registry: storyCommonRegistry,
				Name:     "lifetime",
				Family:   16,
				State:    devilsLairLifetime(ActivityLifetimePhase(3), 0, 0x45bc13ae, 20),
			},

			{
				Role:         1,
				Registry:     storyCommonRegistry,
				Name:         "players[0]",
				Family:       12,
				PlayerTokens: resourcePointer([]uint32{}),
			},

			{
				Role:     1,
				Registry: 0x3c3ec728,
				Name:     "phase00.obj_s1_phase00_m1._player_objective",
				Family:   32,
				State: PlayerObjectiveState{
					Phase: 1,
				},
			},

			primarySequenceCommand(0xc65adeef, "music_intro01", 0, 0),

			{
				Role:     1,
				Registry: storyCommonRegistry,
				Name:     "hard_wipe_globals",
				Family:   34,
				State: HardWipeState{
					Unknown01: true,
					Timer:     inactiveActivityTimer(),
				},
			},
		}, nil
	case "objective.activate/devils_lair_reach_refinery":
		return []storySensorCommand{
			{
				Role:     1,
				Registry: 0x3c3ec728,
				Name:     "phase00.obj_s1_phase00_m1._player_objective",
				Family:   32,
				State: PlayerObjectiveState{
					Phase: 1,
				},
			},

			primarySequenceCommand(0xc65adeef, "music_intro01", 0, 0),

			{
				Role:     1,
				Registry: storyCommonRegistry,
				Name:     "lifetime",
				Family:   16,
				State:    devilsLairLifetime(ActivityLifetimePhase(3), 0, 0x45bc13ae, 20),
			},

			{
				Role:         1,
				Registry:     storyCommonRegistry,
				Name:         "players[0]",
				Family:       12,
				PlayerTokens: resourcePointer([]uint32{}),
			},

			{
				Role:     1,
				Registry: 0x3c3ec728,
				Name:     "phase00.obj_s1_phase00_m1._player_objective",
				Family:   32,
				State: PlayerObjectiveState{
					Phase: 3,
					Waypoints: &[10]ObjectiveWaypoint{
						{
							Kind:      1,
							Source:    nullSensorReference(),
							MapBubble: 20,
							Position: [3]float32{
								169.5912322998047,
								-281.90362548828125,
								14.78969955444336,
							},
							Target: SensorReference{
								Registry: 0x3c3ec728,
								Family:   44,
								Index:    52,
							},
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
					},
				},
			},

			{
				Role:     1,
				Registry: 0x3c3ec728,
				Name:     "phase00.obj_s1_phase00_m1._player_trigger",
				Family:   29,
				State: TriggerInitialState{
					Enabled: true,
				},
			},
		}, nil
	case "encounter.activate/devils_lair_refinery_trash":
		return []storySensorCommand{
			primarySequenceCommand(0xc65adeef, "s01_xx40", 0),

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_trash01_hive01",
				Family:   1,
				State: SquadSensorState{
					DesiredMemberCounts: resourcePointer([]int16{
						2,
					}),
					Unknown68:           resourcePointer(int32(3)),
					ObjectiveAttachment: resourcePointer(int32(0)),
					Unknown75:           2,
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_trash01_hive02",
				Family:   1,
				State: SquadSensorState{
					DesiredMemberCounts: resourcePointer([]int16{
						2,
					}),
					Unknown68:           resourcePointer(int32(4)),
					ObjectiveAttachment: resourcePointer(int32(1)),
					Unknown75:           2,
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_trash01_hive03",
				Family:   1,
				State: SquadSensorState{
					DesiredMemberCounts: resourcePointer([]int16{
						1,
						1,
					}),
					Unknown68:           resourcePointer(int32(5)),
					ObjectiveAttachment: resourcePointer(int32(2)),
					Unknown75:           2,
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_trash01_fallen01",
				Family:   1,
				State: SquadSensorState{
					DesiredMemberCounts: resourcePointer([]int16{
						2,
						1,
					}),
					Unknown68:           resourcePointer(int32(9)),
					ObjectiveAttachment: resourcePointer(int32(6)),
					Unknown75:           2,
				},
				Restart: true,
			},
		}, nil
	case "encounter.activate/devils_lair_refinery_playfight":
		return []storySensorCommand{
			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_playfight_hive01",
				Family:   1,
				State: SquadSensorState{
					DesiredMemberCounts: resourcePointer([]int16{
						3,
						1,
					}),
					Unknown68:           resourcePointer(int32(1)),
					ObjectiveAttachment: resourcePointer(int32(0)),
					Unknown75:           2,
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_playfight_hive02",
				Family:   1,
				State: SquadSensorState{
					DesiredMemberCounts: resourcePointer([]int16{
						1,
						2,
					}),
					Unknown68:           resourcePointer(int32(2)),
					ObjectiveAttachment: resourcePointer(int32(1)),
					Unknown75:           2,
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_playfight_fallen01",
				Family:   1,
				State: SquadSensorState{
					DesiredMemberCounts: resourcePointer([]int16{
						2,
						1,
						2,
					}),
					Unknown68:           resourcePointer(int32(3)),
					ObjectiveAttachment: resourcePointer(int32(2)),
					Unknown75:           2,
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_playfight_fallen02",
				Family:   1,
				State: SquadSensorState{
					DesiredMemberCounts: resourcePointer([]int16{
						2,
					}),
					Unknown68:           resourcePointer(int32(4)),
					ObjectiveAttachment: resourcePointer(int32(3)),
					Unknown75:           2,
				},
				Restart: true,
			},
		}, nil
	case "objective.activate/devils_lair_barrier":
		return []storySensorCommand{
			{
				Role:     1,
				Registry: 0x3c3ec728,
				Name:     "phase02.obj_s1_phase02_m1._player_objective",
				Family:   32,
				State: PlayerObjectiveState{
					Phase: 2,
				},
			},

			{
				Role:     1,
				Registry: storyCommonRegistry,
				Name:     "lifetime",
				Family:   16,
				State:    devilsLairLifetime(ActivityLifetimePhase(3), 2, 0x45bc13ac, 19),
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb01",
				Family:   4,
				State: ObjectInitialState{
					Enabled:   true,
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb02",
				Family:   4,
				State: ObjectInitialState{
					Enabled:   true,
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb03",
				Family:   4,
				State: ObjectInitialState{
					Enabled:   true,
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x3c3ec728,
				Name:     "phase01.obj_s1_phase01_m2._player_objective",
				Family:   32,
				State: PlayerObjectiveState{
					Waypoints: &[10]ObjectiveWaypoint{
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
					},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb01",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb02",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb03",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_pusher01",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x3c3ec728,
				Name:     "phase02.obj_s1_phase02_m1._player_objective",
				Family:   32,
				State: PlayerObjectiveState{
					Phase: 3,
					Waypoints: &[10]ObjectiveWaypoint{
						{
							Kind:      9,
							Source:    nullSensorReference(),
							MapBubble: 19,
							Position: [3]float32{
								27.889902114868164,
								-133.41993713378906,
								7.227749347686768,
							},
							Target: SensorReference{
								Registry: 0x3c3ec728,
								Family:   61,
								Index:    88,
							},
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
					},
				},
			},

			{
				Role:     1,
				Registry: storyCommonRegistry,
				Name:     "players[0]",
				Family:   12,
				PlayerTokens: resourcePointer([]uint32{
					0x1c450a3d,
				}),
			},
		}, nil
	case "objective.activate/devils_lair_defend_barrier":
		return []storySensorCommand{
			{
				Role:     1,
				Registry: 0x3c3ec728,
				Name:     "phase02.po_repel_fallen01",
				Family:   32,
				State: PlayerObjectiveState{
					Phase: 3,
					Waypoints: &[10]ObjectiveWaypoint{
						{
							Kind:      8,
							Source:    nullSensorReference(),
							MapBubble: 19,
							Position: [3]float32{
								28.980728149414062,
								-132.450927734375,
								9.499259948730469,
							},
							Target: SensorReference{
								Registry: 0x3c3ec728,
								Family:   44,
								Index:    55,
							},
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
					},
				},
			},

			{
				Role:     1,
				Registry: 0x3c3ec728,
				Name:     "phase02.obj_s1_phase02_m1._player_objective",
				Family:   32,
				State: PlayerObjectiveState{
					Waypoints: &[10]ObjectiveWaypoint{
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
					},
				},
			},

			primarySequenceCommand(0xc65adeef, "cue1", 0, 1),

			{
				Role:         1,
				Registry:     storyCommonRegistry,
				Name:         "players[0]",
				Family:       12,
				PlayerTokens: resourcePointer([]uint32{}),
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sp_placement_array._object",
				Family:   4,
				State: ObjectInitialState{
					Enabled: true,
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
								Channel0Target:   1.0,
								Channel2Revision: 1,
								Channel2Target:   0.10000000149011612,
							},
						},
					},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_ghost_scan_cage_orb",
				Family:   4,
				State: ObjectInitialState{
					Enabled: true,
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
					Enabled: true,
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
				Registry: 0x3c3ec728,
				Name:     "phase02.po_repel_fallen01",
				Family:   32,
				State: PlayerObjectiveState{
					OmitPhase: true,
					Required:  resourcePointer(int32(3)),
				},
			},

			primarySequenceCommand(0xc65adeef, "s01_xx50", 0),
		}, nil
	case "encounter.activate/devils_lair_refinery_1a":
		return []storySensorCommand{
			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen01a",
				Family:   1,
				State: SquadSensorState{
					DesiredMemberCounts: resourcePointer([]int16{
						5,
						0,
					}),
					Unknown68:           resourcePointer(int32(6)),
					ObjectiveAttachment: resourcePointer(int32(4)),
					Unknown75:           2,
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen01b",
				Family:   1,
				State: SquadSensorState{
					DesiredMemberCounts: resourcePointer([]int16{
						5,
						0,
					}),
					Unknown68:           resourcePointer(int32(4)),
					ObjectiveAttachment: resourcePointer(int32(2)),
					Unknown75:           2,
				},
				Restart: true,
			},
		}, nil
	case "encounter.activate/devils_lair_refinery_1b":
		return []storySensorCommand{
			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen01c",
				Family:   1,
				State: SquadSensorState{
					DesiredMemberCounts: resourcePointer([]int16{
						2,
						3,
						0,
					}),
					Unknown68:           resourcePointer(int32(7)),
					ObjectiveAttachment: resourcePointer(int32(5)),
					Unknown75:           2,
				},
				Restart: true,
			},
		}, nil
	case "encounter.activate/devils_lair_refinery_1c":
		return []storySensorCommand{
			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen01d",
				Family:   1,
				State: SquadSensorState{
					Unknown68:           resourcePointer(int32(2)),
					ObjectiveAttachment: resourcePointer(int32(0)),
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen01d__shank01",
				Family:   2,
				State: ActorSensorState{
					Enabled: true,
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen01d__shank03",
				Family:   2,
				State: ActorSensorState{
					Enabled: true,
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen01e",
				Family:   1,
				State: SquadSensorState{
					Unknown68:           resourcePointer(int32(3)),
					ObjectiveAttachment: resourcePointer(int32(1)),
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen01e__shank02",
				Family:   2,
				State: ActorSensorState{
					Enabled: true,
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen01e__shank04",
				Family:   2,
				State: ActorSensorState{
					Enabled: true,
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen01d__shank02",
				Family:   2,
				State: ActorSensorState{
					Enabled: true,
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen01d__shank04",
				Family:   2,
				State: ActorSensorState{
					Enabled: true,
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen01e__shank01",
				Family:   2,
				State: ActorSensorState{
					Enabled: true,
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen01e__shank03",
				Family:   2,
				State: ActorSensorState{
					Enabled: true,
				},
				Restart: true,
			},
		}, nil
	case "objective.complete/devils_lair_refinery_wave_1":
		return []storySensorCommand{
			{
				Role:     1,
				Registry: 0x3c3ec728,
				Name:     "phase02.po_repel_fallen01",
				Family:   32,
				State: PlayerObjectiveState{
					OmitPhase: true,
					Completed: resourcePointer(int32(1)),
				},
			},

			primarySequenceCommand(0xc65adeef, "s01_xx60", 0),

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb01",
				Family:   4,
				Restart:  true, // Earned native retirement advances the object lifetime.
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_nutblock0101",
				Family:   4,
				Restart:  true, // Earned native retirement advances the object lifetime.
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_nutblock0102",
				Family:   4,
				Restart:  true, // Earned native retirement advances the object lifetime.
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_behavior0101",
				Family:   4,
				Restart:  true, // Earned native retirement advances the object lifetime.
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_behavior0102",
				Family:   4,
				Restart:  true, // Earned native retirement advances the object lifetime.
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},
		}, nil
	case "encounter.activate/devils_lair_refinery_2a":
		return []storySensorCommand{
			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen02b",
				Family:   1,
				State: SquadSensorState{
					DesiredMemberCounts: resourcePointer([]int16{
						1,
						3,
						0,
					}),
					Unknown68:           resourcePointer(int32(9)),
					ObjectiveAttachment: resourcePointer(int32(8)),
					Unknown75:           2,
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen02c",
				Family:   1,
				State: SquadSensorState{
					DesiredMemberCounts: resourcePointer([]int16{
						1,
						3,
						0,
					}),
					Unknown68:           resourcePointer(int32(10)),
					ObjectiveAttachment: resourcePointer(int32(7)),
					Unknown75:           2,
				},
				Restart: true,
			},
		}, nil
	case "encounter.activate/devils_lair_refinery_2b":
		return []storySensorCommand{
			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen02d",
				Family:   1,
				State: SquadSensorState{
					DesiredMemberCounts: resourcePointer([]int16{
						1,
						3,
					}),
					Unknown68:           resourcePointer(int32(11)),
					ObjectiveAttachment: resourcePointer(int32(10)),
					Unknown75:           2,
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen02e",
				Family:   1,
				State: SquadSensorState{
					DesiredMemberCounts: resourcePointer([]int16{
						1,
						3,
					}),
					Unknown68:           resourcePointer(int32(12)),
					ObjectiveAttachment: resourcePointer(int32(9)),
					Unknown75:           2,
				},
				Restart: true,
			},
		}, nil
	case "objective.complete/devils_lair_refinery_wave_2":
		return []storySensorCommand{
			{
				Role:     1,
				Registry: 0x3c3ec728,
				Name:     "phase02.po_repel_fallen01",
				Family:   32,
				State: PlayerObjectiveState{
					OmitPhase: true,
					Completed: resourcePointer(int32(2)),
				},
			},

			primarySequenceCommand(0xc65adeef, "s01_xx80", 0),

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb02",
				Family:   4,
				Restart:  true, // Earned native retirement advances the object lifetime.
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_nutblock0201",
				Family:   4,
				Restart:  true, // Earned native retirement advances the object lifetime.
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_nutblock0202",
				Family:   4,
				Restart:  true, // Earned native retirement advances the object lifetime.
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_nutblock0203",
				Family:   4,
				Restart:  true, // Earned native retirement advances the object lifetime.
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_behavior0201",
				Family:   4,
				Restart:  true, // Earned native retirement advances the object lifetime.
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_behavior0202",
				Family:   4,
				Restart:  true, // Earned native retirement advances the object lifetime.
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_behavior0203",
				Family:   4,
				Restart:  true, // Earned native retirement advances the object lifetime.
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},
		}, nil
	case "encounter.activate/devils_lair_refinery_3a":
		return []storySensorCommand{
			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_hive01",
				Family:   1,
				State: SquadSensorState{
					DesiredMemberCounts: resourcePointer([]int16{
						4,
					}),
					Unknown68:           resourcePointer(int32(16)),
					ObjectiveAttachment: resourcePointer(int32(14)),
					Unknown75:           2,
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_hive02",
				Family:   1,
				State: SquadSensorState{
					DesiredMemberCounts: resourcePointer([]int16{
						1,
						2,
					}),
					Unknown68:           resourcePointer(int32(17)),
					ObjectiveAttachment: resourcePointer(int32(15)),
					Unknown75:           2,
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen03a",
				Family:   1,
				State: SquadSensorState{
					DesiredMemberCounts: resourcePointer([]int16{
						2,
						1,
					}),
					Unknown68:           resourcePointer(int32(13)),
					ObjectiveAttachment: resourcePointer(int32(11)),
					Unknown75:           2,
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen03b",
				Family:   1,
				State: SquadSensorState{
					DesiredMemberCounts: resourcePointer([]int16{
						2,
						1,
					}),
					Unknown68:           resourcePointer(int32(14)),
					ObjectiveAttachment: resourcePointer(int32(12)),
					Unknown75:           2,
				},
				Restart: true,
			},
		}, nil
	case "encounter.activate/devils_lair_refinery_3b":
		return []storySensorCommand{
			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_hive03",
				Family:   1,
				State: SquadSensorState{
					DesiredMemberCounts: resourcePointer([]int16{
						2,
					}),
					Unknown68:           resourcePointer(int32(18)),
					ObjectiveAttachment: resourcePointer(int32(16)),
					Unknown75:           2,
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_hive04",
				Family:   1,
				State: SquadSensorState{
					DesiredMemberCounts: resourcePointer([]int16{
						2,
						2,
					}),
					Unknown68:           resourcePointer(int32(19)),
					ObjectiveAttachment: resourcePointer(int32(17)),
					Unknown75:           2,
				},
				Restart: true,
			},
		}, nil
	case "encounter.activate/devils_lair_refinery_3c":
		return []storySensorCommand{
			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen01d__shank01",
				Family:   2,
				State: ActorSensorState{
					Enabled: true,
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen01d__shank03",
				Family:   2,
				State: ActorSensorState{
					Enabled: true,
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen01e__shank01",
				Family:   2,
				State: ActorSensorState{
					Enabled: true,
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen01e__shank03",
				Family:   2,
				State: ActorSensorState{
					Enabled: true,
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen01d__shank02",
				Family:   2,
				State: ActorSensorState{
					Enabled: true,
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen01d__shank04",
				Family:   2,
				State: ActorSensorState{
					Enabled: true,
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen01e__shank02",
				Family:   2,
				State: ActorSensorState{
					Enabled: true,
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen01e__shank04",
				Family:   2,
				State: ActorSensorState{
					Enabled: true,
				},
				Restart: true,
			},
		}, nil
	case "encounter.activate/devils_lair_refinery_3d":
		return []storySensorCommand{
			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen02d",
				Family:   1,
				State: SquadSensorState{
					DesiredMemberCounts: resourcePointer([]int16{
						2,
						6,
					}),
					Unknown68:           resourcePointer(int32(11)),
					ObjectiveAttachment: resourcePointer(int32(10)),
					Unknown75:           2,
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen02e",
				Family:   1,
				State: SquadSensorState{
					DesiredMemberCounts: resourcePointer([]int16{
						2,
						6,
					}),
					Unknown75: 2,
				},
				Restart: true,
			},
		}, nil
	case "encounter.activate/devils_lair_refinery_3e":
		return []storySensorCommand{
			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen03a",
				Family:   1,
				State: SquadSensorState{
					DesiredMemberCounts: resourcePointer([]int16{
						4,
						2,
					}),
					Unknown75: 2,
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen03b",
				Family:   1,
				State: SquadSensorState{
					DesiredMemberCounts: resourcePointer([]int16{
						4,
						2,
					}),
					Unknown75: 2,
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen03c",
				Family:   1,
				State: SquadSensorState{
					DesiredMemberCounts: resourcePointer([]int16{
						0,
						2,
						2,
					}),
					Unknown68:           resourcePointer(int32(15)),
					ObjectiveAttachment: resourcePointer(int32(13)),
					Unknown75:           2,
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_objective_fallen03c__captain_major",
				Family:   2,
				State: ActorSensorState{
					Unknown05: 2,
					Enabled:   true,
				},
				Restart: true,
			},
		}, nil
	case "objective.complete/devils_lair_refinery_wave_3":
		return []storySensorCommand{
			{
				Role:     1,
				Registry: 0x3c3ec728,
				Name:     "phase02.po_repel_fallen01",
				Family:   32,
				State: PlayerObjectiveState{
					OmitPhase: true,
					Completed: resourcePointer(int32(3)),
				},
			},

			primarySequenceCommand(0xc65adeef, "s01_xx90", 0),

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_ghost_scan_cage_orb",
				Family:   4,
				State: ObjectInitialState{
					Enabled: true,
					Arguments: []ObjectInitialArgument{
						{
							Fields: &ObjectArgumentFields{
								Channel0Target:   1.0,
								Channel2Revision: 1,
								Channel2Target:   1.0,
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
					Enabled: true,
					Arguments: []ObjectInitialArgument{
						{
							Fields: &ObjectArgumentFields{
								Channel0Target:   1.0,
								Channel2Revision: 1,
								Channel2Target:   1.0,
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
					Enabled: true,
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
								Channel0Target:   1.0,
								Channel2Revision: 2,
								Channel2Target:   1.0,
							},
						},
					},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_ghost_scan_cage_orb",
				Family:   4,
				Restart:  true, // Native8397 retires the managed entity in generation2.
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{
						{
							Fields: &ObjectArgumentFields{
								Channel0Target:   1.0,
								Channel2Revision: 1,
								Channel2Target:   1.0,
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
				Restart:  true, // Paired retirement uses this object's own new lifetime.
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{
						{
							Fields: &ObjectArgumentFields{
								Channel0Target:   1.0,
								Channel2Revision: 1,
								Channel2Target:   1.0,
							},
						},
					},
				},
			},

			{
				Role:     1,
				Registry: 0x3c3ec728,
				Name:     "phase02.po_repel_fallen01",
				Family:   32,
				State: PlayerObjectiveState{
					OmitPhase: true,
					Waypoints: &[10]ObjectiveWaypoint{
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
					},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb01",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb02",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb03",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_nutblock0101",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_nutblock0102",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_nutblock0201",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_nutblock0202",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_nutblock0203",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_nutblock0301",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_nutblock0302",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_behavior0101",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_behavior0102",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_behavior0201",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_behavior0202",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_behavior0203",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_behavior0301",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_behavior0302",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},
		}, nil
	case "objective.activate/devils_lair_reach_blast":
		return []storySensorCommand{
			{
				Role:     1,
				Registry: 0x3c3ec728,
				Name:     "phase03.obj_s1_phase03_m1._player_objective",
				Family:   32,
				State: PlayerObjectiveState{
					Phase: 2,
				},
			},

			{
				Role:     1,
				Registry: storyCommonRegistry,
				Name:     "lifetime",
				Family:   16,
				State:    devilsLairLifetime(ActivityLifetimePhase(3), 3, 0x45bc13ad, 19),
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_trash02_fallen01",
				Family:   1,
				State: SquadSensorState{
					DesiredMemberCounts: resourcePointer([]int16{
						1,
						1,
						1,
					}),
					Unknown68:           resourcePointer(int32(2)),
					ObjectiveAttachment: resourcePointer(int32(0)),
					Unknown75:           2,
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_trash02_fallen02",
				Family:   1,
				State: SquadSensorState{
					DesiredMemberCounts: resourcePointer([]int16{
						1,
						1,
						1,
					}),
					Unknown68:           resourcePointer(int32(3)),
					ObjectiveAttachment: resourcePointer(int32(1)),
					Unknown75:           2,
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "sq_trash02_fallen03",
				Family:   1,
				State: SquadSensorState{
					DesiredMemberCounts: resourcePointer([]int16{
						1,
					}),
					Unknown68:           resourcePointer(int32(4)),
					ObjectiveAttachment: resourcePointer(int32(2)),
					Unknown75:           2,
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x3c3ec728,
				Name:     "phase02.po_repel_fallen01",
				Family:   32,
				State: PlayerObjectiveState{
					Completed: resourcePointer(int32(0)),
					Required:  resourcePointer(int32(0)),
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_nutblock0101",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_nutblock0102",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_nutblock0201",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_nutblock0202",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_nutblock0203",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_nutblock0301",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_nutblock0302",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_behavior0101",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_behavior0102",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_behavior0201",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_behavior0202",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_behavior0203",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_behavior0301",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x4c63792c,
				Name:     "o_laserweb_behavior0302",
				Family:   4,
				State: ObjectInitialState{
					Arguments: []ObjectInitialArgument{},
				},
			},

			{
				Role:     1,
				Registry: 0x3c3ec728,
				Name:     "phase03.obj_s1_phase03_m1._player_objective",
				Family:   32,
				State: PlayerObjectiveState{
					Phase: 3,
					Waypoints: &[10]ObjectiveWaypoint{
						{
							Kind:      1,
							Source:    nullSensorReference(),
							MapBubble: 19,
							Position: [3]float32{
								60.171974182128906,
								-187.7069091796875,
								8.058015823364258,
							},
							Target: SensorReference{
								Registry: 0x3c3ec728,
								Family:   44,
								Index:    86,
							},
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
					},
				},
			},

			{
				Role:     1,
				Registry: 0x3c3ec728,
				Name:     "phase03.obj_s1_phase03_m1._player_trigger",
				Family:   29,
				State: TriggerInitialState{
					Enabled: true,
				},
			},
		}, nil
	case "objective.activate/devils_lair_walker":
		return []storySensorCommand{
			{
				Role:     1,
				Registry: 0x3c3ec728,
				Name:     "phase04.obj_s1_phase04_m1._player_objective",
				Family:   32,
				State: PlayerObjectiveState{
					Phase: 2,
				},
			},

			{
				Role:     1,
				Registry: storyCommonRegistry,
				Name:     "lifetime",
				Family:   16,
				State:    devilsLairLifetime(ActivityLifetimePhase(3), 4, 0x45bc13aa, 2),
			},

			{
				Role:     1,
				Registry: 0x3c3ec728,
				Name:     "phase03.obj_s1_phase03_m1._player_objective",
				Family:   32,
				State: PlayerObjectiveState{
					Waypoints: &[10]ObjectiveWaypoint{
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
					},
				},
			},

			{
				Role:     1,
				Registry: 0x3c3ec728,
				Name:     "phase04.obj_s1_phase04_m1._player_objective",
				Family:   32,
				State: PlayerObjectiveState{
					Phase: 3,
					Waypoints: &[10]ObjectiveWaypoint{
						{
							Kind:      10,
							Source:    nullSensorReference(),
							MapBubble: 2,
							Position: [3]float32{
								52.660926818847656,
								-330.5848388671875,
								6.228412628173828,
							},
							Target: SensorReference{
								Registry: 0x3c3ec728,
								Family:   44,
								Index:    91,
							},
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
					},
				},
			},
		}, nil
	case "encounter.activate/devils_lair_walker":
		return []storySensorCommand{
			primarySequenceCommand(0xc65adeef, "s01_x100", 0),

			{
				Role:     1,
				Registry: 0x634863c2,
				Name:     "sq_tank",
				Family:   1,
				State: SquadSensorState{
					AIObjective: resourcePointer(SensorReference{
						Registry: 0x634863c2,
						Family:   3,
					}),
					DesiredMemberCounts: resourcePointer([]int16{
						0,
					}),
					Unknown60: resourcePointer(uint32(0x00000001)),
					Unknown68: resourcePointer(int32(1)),
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x634863c2,
				Name:     "sq_dropship_tank__dropship",
				Family:   2,
				State: ActorSensorState{
					Enabled: true,
					Commands: &ActorCommandChanges{
						Entries: []*ActorCommand{
							&ActorCommand{
								Key: ActorReferenceCommand{
									Schema: 0x80800547,
									Reference: SensorReference{
										Registry: 0x634863c2,
										Family:   56,
										Index:    74,
									},
								},
								Value: ActorEmptyValue{
									Schema: 0x808007b3,
								},
							},
							&ActorCommand{
								Key: ActorPerformanceCommand{
									Unknown00: 0x07ebf354,
									Unknown04: 0x4482a76d,
									Unknown08: EmptyDefinitionHash,
									Reference: nullSensorReference(),
									Unknown14: -1,
								},
								Value: ActorEmptyValue{
									Schema: 0x808007b3,
								},
							},
							&ActorCommand{
								Key: ActorReferenceCommand{
									Schema: 0x8080040b,
									Reference: SensorReference{
										Registry: 0x634863c2,
										Family:   56,
										Index:    74,
									},
									Unknown08: 1,
								},
								Value: ActorEmptyValue{
									Schema: 0x808007b3,
								},
							},
							&ActorCommand{
								Key: ActorReferenceCommand{
									Schema: 0x8080040b,
									Reference: SensorReference{
										Registry: 0x634863c2,
										Family:   56,
										Index:    74,
									},
									Unknown08: 2,
									Unknown0C: true,
								},
								Value: ActorEmptyValue{
									Schema: 0x808007b3,
								},
							},
						},
					},
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x634863c2,
				Name:     "sq_tank__tank",
				Family:   2,
				State: ActorSensorState{
					Enabled: true,
				},
				Restart: true,
			},

			{
				Role:     1,
				Registry: 0x634863c2,
				Name:     "skiff_passenger",
				Family:   37,
				State: PassengerSensorState{
					Actor: SensorReference{
						Registry: 0x634863c2,
						Family:   2,
						Index:    4,
					},
				},
			},

			{
				Role:     1,
				Registry: 0x3c3ec728,
				Name:     "phase04.obj_s1_phase04_m1._player_objective",
				Family:   32,
				State: PlayerObjectiveState{
					OmitPhase: true,
					Waypoints: &[10]ObjectiveWaypoint{
						{
							Kind:      10,
							Source:    nullSensorReference(),
							MapBubble: 2,
							Position: [3]float32{
								42.929744720458984,
								-349.92462158203125,
								7.642899513244629,
							},
							Target: SensorReference{
								Registry: 0x634863c2,
								Family:   1,
								Index:    3,
							},
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
						{
							Source:    nullSensorReference(),
							MapBubble: -1,
							Position: [3]float32{
								0.0,
								0.0,
								0.0,
							},
							Target: nullSensorReference(),
						},
					},
				},
			},
		}, nil
	case "encounter.activate/devils_lair_walker_route_0":
		return []storySensorCommand{
			{
				Role:     1,
				Registry: 0x634863c2,
				Name:     "sq_dropship_tank__dropship",
				Family:   2,
				State: ActorSensorState{
					Enabled: true,
					Route: &ActorRouteState{
						Unknown08: []uint32{},
						Reference: SensorReference{
							Registry: 0x634863c2,
							Family:   56,
							Index:    74,
						},
						Arguments: []ActorRouteArgument{},
					},
				},
			},
		}, nil
	case "encounter.activate/devils_lair_walker_route_1":
		return []storySensorCommand{
			{
				Role:     1,
				Registry: 0x634863c2,
				Name:     "sq_dropship_tank__dropship",
				Family:   2,
				State: ActorSensorState{
					Enabled: true,
					Route: &ActorRouteState{
						Unknown08: []uint32{},
						Reference: SensorReference{
							Registry: 0x634863c2,
							Family:   56,
							Index:    74,
						},
						ParameterIndex: 1,
						Arguments:      []ActorRouteArgument{},
					},
				},
			},
		}, nil
	case "encounter.activate/devils_lair_walker_release":
		return []storySensorCommand{
			{
				Role:     1,
				Registry: 0x634863c2,
				Name:     "sq_dropship_tank__dropship",
				Family:   2,
				State: ActorSensorState{
					Enabled: true,
					Route: &ActorRouteState{
						Unknown08: []uint32{},
						Reference: SensorReference{
							Registry: 0x634863c2,
							Family:   56,
							Index:    74,
						},
						ParameterIndex: 2,
						Arguments:      []ActorRouteArgument{},
					},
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
		}, nil
	case "encounter.activate/devils_lair_walker_depart":
		return []storySensorCommand{
			{
				Role:     1,
				Registry: 0x634863c2,
				Name:     "sq_dropship_tank__dropship",
				Family:   2,
				State: ActorSensorState{
					Enabled: true,
					Commands: &ActorCommandChanges{
						Entries: []*ActorCommand{
							&ActorCommand{
								Key: ActorReferenceCommand{
									Schema: 0x8080040b,
									Reference: SensorReference{
										Registry: 0x634863c2,
										Family:   56,
										Index:    75,
									},
								},
								Value: ActorEmptyValue{
									Schema: 0x808007b3,
								},
							},
							&ActorCommand{
								Key: ActorReferenceCommand{
									Schema: 0x80800661,
									Reference: SensorReference{
										Registry: 0x634863c2,
										Family:   56,
										Index:    75,
									},
								},
								Value: ActorEmptyValue{
									Schema: 0x808007b3,
								},
							},
							&ActorCommand{
								Key: ActorReferenceCommand{
									Schema: 0x8080040b,
									Reference: SensorReference{
										Registry: 0x634863c2,
										Family:   56,
										Index:    75,
									},
									Unknown08: 1,
								},
								Value: ActorEmptyValue{
									Schema: 0x808007b3,
								},
							},
							&ActorCommand{
								Key: ActorPerformanceCommand{
									Unknown00: 0x07ebf354,
									Unknown04: 0x7d0d39a9,
									Unknown08: EmptyDefinitionHash,
									Reference: nullSensorReference(),
									Unknown14: -1,
								},
								Value: ActorEmptyValue{
									Schema: 0x808007b3,
								},
							},
						},
					},
				},
			},
		}, nil
	case "encounter.activate/devils_lair_walker_depart_0":
		return []storySensorCommand{
			{
				Role:     1,
				Registry: 0x634863c2,
				Name:     "sq_dropship_tank__dropship",
				Family:   2,
				State: ActorSensorState{
					Enabled: true,
					Route: &ActorRouteState{
						Unknown08: []uint32{},
						Reference: SensorReference{
							Registry: 0x634863c2,
							Family:   56,
							Index:    75,
						},
						Arguments: []ActorRouteArgument{},
					},
				},
			},
		}, nil
	case "encounter.activate/devils_lair_walker_depart_1":
		return []storySensorCommand{
			{
				Role:     1,
				Registry: 0x634863c2,
				Name:     "sq_dropship_tank__dropship",
				Family:   2,
				State: ActorSensorState{
					Enabled: true,
					Route: &ActorRouteState{
						Unknown08: []uint32{},
						Reference: SensorReference{
							Registry: 0x634863c2,
							Family:   56,
							Index:    75,
						},
						ParameterIndex: 1,
						Arguments:      []ActorRouteArgument{},
					},
				},
			},
		}, nil
	case "encounter.activate/devils_lair_walker_support":
		return []storySensorCommand{
			{
				Role:     1,
				Registry: 0x634863c2,
				Name:     "sq_tank__tank",
				Family:   2,
				State: ActorSensorState{
					Enabled: true,
					Passengers: &ActorPassengerState{
						Squads: []SensorReference{
							SensorReference{
								Registry: 0x634863c2,
								Family:   1,
								Index:    18,
							},
							SensorReference{
								Registry: 0x634863c2,
								Family:   1,
								Index:    19,
							},
						},
					},
				},
			},

			{
				Role:     1,
				Registry: 0x634863c2,
				Name:     "sq_fallen_shanks01",
				Family:   1,
				State: SquadSensorState{
					DesiredMemberCounts: resourcePointer([]int16{
						2,
					}),
					Unknown68:           resourcePointer(int32(3)),
					ObjectiveAttachment: resourcePointer(int32(1)),
					Unknown75:           3,
				},
			},

			{
				Role:     1,
				Registry: 0x634863c2,
				Name:     "sq_fallen_shanks02",
				Family:   1,
				State: SquadSensorState{
					DesiredMemberCounts: resourcePointer([]int16{
						2,
					}),
					Unknown68:           resourcePointer(int32(2)),
					ObjectiveAttachment: resourcePointer(int32(0)),
					Unknown75:           3,
				},
			},
		}, nil
	default:
		return nil, fmt.Errorf("unknown strike effect %q", effect)
	}
}
