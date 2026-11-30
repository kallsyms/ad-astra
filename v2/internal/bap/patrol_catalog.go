package bap

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strconv"
)

type patrolSensor struct {
	Key     string `json:"key"`
	Variant int    `json:"variant"`
	Index   int    `json:"index"`
	Name    string `json:"name"`
}

func (s patrolSensor) sensor() StorySensorKey {
	key, err := strconv.ParseUint(s.Key, 16, 32)
	if err != nil {
		panic(err) // Embedded package catalog is validated at startup.
	}
	return StorySensorKey{uint32(key), s.Variant, s.Index}
}

func (s patrolSensor) reference() SensorReference {
	key := s.sensor()
	return SensorReference{key.Key, int8(key.Variant), int16(key.Index)}
}

func (s patrolSensor) command(state missionSensorState) storySensorCommand {
	return storySensorCommand{Role: 1, Registry: s.sensor().Key, Name: s.Name, Family: s.Variant, State: state}
}

type patrolScanDefinition struct {
	Object       patrolSensor `json:"object"`
	Filter       patrolSensor `json:"filter"`
	NavPoint     patrolSensor `json:"nav_point"`
	NavExclusion patrolSensor `json:"nav_exclusion"`
	Target       patrolSensor `json:"target"`
	Token        string       `json:"token"`
	Position     [3]float32   `json:"position"`
	MapBubble    int32        `json:"map_bubble"`
}

type patrolMissionDefinition struct {
	Name      string                `json:"name"`
	Title     string                `json:"title"`
	Objective patrolSensor          `json:"objective"`
	Scan      *patrolScanDefinition `json:"scan,omitempty"`
}

func (d *patrolMissionDefinition) required() int32 {
	if d.Scan != nil {
		return 1
	}
	return patrolCombatKills
}

type patrolDestinationDefinition struct {
	Meta      patrolSensor              `json:"meta"`
	Terminals []patrolTerminal          `json:"terminals"`
	Missions  []patrolMissionDefinition `json:"missions"`
}

//go:embed content/patrol_missions.json.gz
var patrolMissionJSON []byte

var patrolDestinations = func() map[string]*patrolDestinationDefinition {
	raw, err := gunzipContentBytes(patrolMissionJSON)
	if err != nil {
		panic(err)
	}
	var catalog struct {
		Destinations map[string]*patrolDestinationDefinition `json:"destinations"`
	}
	if err := json.Unmarshal(raw, &catalog); err != nil {
		panic(err)
	}
	for name, destination := range catalog.Destinations {
		if len(destination.Missions) == 0 || len(destination.Terminals) == 0 {
			panic(fmt.Sprintf("empty Patrol catalog %s", name))
		}
		for _, mission := range destination.Missions {
			mission.Objective.sensor()
			if mission.Scan != nil {
				for _, sensor := range []patrolSensor{mission.Scan.Object, mission.Scan.Filter, mission.Scan.NavPoint, mission.Scan.NavExclusion, mission.Scan.Target} {
					sensor.sensor()
				}
				if _, err := strconv.ParseUint(mission.Scan.Token, 16, 32); err != nil {
					panic(err)
				}
			}
		}
	}
	return catalog.Destinations
}()

func (a *activityInstance) patrolDestination() *patrolDestinationDefinition {
	definition, ok := a.activityDefinition()
	if !ok {
		return nil
	}
	return patrolDestinations[definition.Catalog]
}

// A stable distribution makes every selected mission available without claiming
// to reconstruct retail's offer lottery. Each three-beacon area offers all three.
func (d *patrolDestinationDefinition) missionAt(terminal patrolTerminal) *patrolMissionDefinition {
	return &d.Missions[terminal.Index%len(d.Missions)]
}
