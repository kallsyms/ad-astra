package bap

import "fmt"

const roiTombReactorRegistry uint32 = 0x5ea85051

type roiTombReactorCell struct {
	id, pickup, holder, receptacle, interaction, filter string
	filterIndex                                         int
}

var roiTombReactorCells = []roiTombReactorCell{
	{id: "reactor-cell-one", pickup: "carry1_object", holder: "terminal1_holder_object",
		receptacle: "terminal1_receptacle_object", interaction: "terminal1_interact_object", filter: "carry1_holder_filter", filterIndex: 44},
	{id: "reactor-cell-two", pickup: "carry2_object", holder: "terminal2_holder_object",
		receptacle: "terminal2_receptacle_object", interaction: "terminal2_interact_object", filter: "carry2_holder_filter", filterIndex: 45},
}

func roiTombReactorDeposited(state map[string]any, id string) bool {
	earned, _ := state["earnedStages"].(map[string]any)
	proofs, _ := state["stageProofs"].(map[string]any)
	return earned["reset-reactor"] == true || proofs["carry-deposit/"+id+"-deposit"] == true
}

func roiTombReactorCarries() []authoredStrikeCarryBinding {
	var bindings []authoredStrikeCarryBinding
	for _, cell := range roiTombReactorCells {
		bindings = append(bindings, authoredStrikeCarryBinding{
			ID: cell.id, Scene: "slice-136", Registry: roiTombReactorRegistry, Object: cell.pickup,
			HolderFilter: cell.filter, Interaction: cell.interaction,
			Active: func(state map[string]any) bool {
				return state["phase"] == "reset-reactor" && !roiTombReactorDeposited(state, cell.id)
			},
			Consumed: func(state map[string]any) bool { return roiTombReactorDeposited(state, cell.id) },
		})
	}
	return bindings
}

func roiTombReactorWitnesses() []roiCampaignWitness {
	var witnesses []roiCampaignWitness
	for _, cell := range roiTombReactorCells {
		witnesses = append(witnesses,
			roiCampaignWitness{ID: cell.id, Type: "carry", Registry: roiTombReactorRegistry, Name: cell.pickup, Family: 4},
			roiCampaignWitness{ID: cell.id + "-deposit", Type: "carry-deposit", Registry: roiTombReactorRegistry, Name: cell.interaction, Family: 4})
	}
	return witnesses
}

func roiTombReactorInitial(scene packageSceneDefinition) ([]storySensorCommand, error) {
	if scene.MapBubble != 17 || scene.StateIndex != 0 {
		return nil, nil
	}
	return roiTombReactorObjectCommands(scene, nil, false)
}

func roiTombReactorCommands(stage *roiCampaignStage, state map[string]any, index int32) ([]storySensorCommand, error) {
	if index != 136 {
		return nil, nil
	}
	scene, err := destinationPackageScene("orbis56578_roi_the_iron_tomb", index)
	if err != nil {
		return nil, err
	}
	active := stage != nil && stage.ID == "reset-reactor" && state["completed"] != true && state["interrupted"] != true
	return roiTombReactorObjectCommands(scene, state, active)
}

func roiTombReactorObjectCommands(scene packageSceneDefinition, state map[string]any, active bool) ([]storySensorCommand, error) {
	var commands []storySensorCommand
	for _, cell := range roiTombReactorCells {
		enabled := active && !roiTombReactorDeposited(state, cell.id)
		for _, name := range []string{cell.holder, cell.pickup, cell.receptacle} {
			if _, err := scene.sensorNamed(fmt.Sprintf("%08x", roiTombReactorRegistry), name, 4); err != nil {
				return nil, err
			}
			object := ObjectInitialState{Enabled: enabled}
			if name == cell.pickup {
				object.Arguments = []ObjectInitialArgument{{ReportBoundEntity: true}}
			}
			commands = append(commands, storySensorCommand{Role: 1, Registry: roiTombReactorRegistry, Name: name, Family: 4, State: object})
		}
		filter := StorySensorKey{roiTombReactorRegistry, 33, cell.filterIndex}
		definition, err := scene.sensorNamed(fmt.Sprintf("%08x", roiTombReactorRegistry), cell.filter, 33)
		if err != nil {
			return nil, err
		}
		key, err := definition.sensorKey()
		if err != nil || key != filter {
			return nil, fmt.Errorf("reactor cell %s holder filter identity mismatch", cell.id)
		}
		interaction := initialFilteredInteraction(filter)
		interaction.Enabled = false // Only a current requested carry parent authorizes a deposit.
		interaction.Arguments[0].Filter.Field2 = 1
		commands = append(commands,
			storySensorCommand{Role: 1, Registry: roiTombReactorRegistry, Name: cell.filter, Family: 33, State: ObjectFilterState{}},
			storySensorCommand{Role: 1, Registry: roiTombReactorRegistry, Name: cell.interaction, Family: 4, State: interaction})
	}
	return commands, nil
}
