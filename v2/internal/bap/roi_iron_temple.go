package bap

import (
	"context"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

const roiIronTempleCatalog = "orbis56578_roi_iron_temple"

var roiIronTempleSelection = DirectorSelection{ActivityHash: 2319702946, ActivityType: directorActivityTypeSocial}

// Installed normal node 398 selects social_observatory. Node 383 selects the
// Efrideet movie despite its public "Iron Temple" display name. Entry slice 8
// joins the social common registry and authored resident controllers; native
// insertion/NPC interaction parity remains a separate gameplay boundary.
func roiIronTempleActivityDefinition() activityDefinition {
	return activityDefinition{
		Build: bapwire.ClientBuildOrbis56578, Scenario: "social_observatory",
		Kind: "iron-temple", Catalog: roiIronTempleCatalog, WorldCatalog: roiIronTempleCatalog,
		Destination: "observatory_iron", StoryProtocol: true,
		MissionGroupCapacity:     6, // Installed DestinyActivityDefinition.maxParty.
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true,
		Adapter: &activityAdapter{
			Social:          &socialDestinationPolicy{PrepareAdmission: prepareROIIronTempleQuestAdmission},
			InitializeScene: initializeROIIronTempleScene,
			Input: func(ctx context.Context, activity *activityInstance, session *Session, request SelectedAccountRequest) error {
				return activity.roiIronTempleQuestInput(ctx, session, request)
			},
			ReconcileScene: func(ctx context.Context, activity *activityInstance, session *Session) error {
				return activity.reconcileROIIronTempleQuest(ctx, session)
			},
		},
		Global: ActivityGlobalDefinition{
			ActivityIndex: 398, ActivityIdentifier: "social_observatory", BubbleCount: 2,
			InitialInsertion: 8, InitialSpawnHash: EmptyDefinitionHash,
			PrimaryChecksum: 0x19d6751c, WorldChecksum: 0xf656dbb7,
			InitialVariables: []ActivityVariable{activityBoolean(activityVariableAllowIdleControllers, true)},
		},
	}
}
