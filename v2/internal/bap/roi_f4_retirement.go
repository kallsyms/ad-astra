package bap

import (
	"crypto/sha256"
	"fmt"
	"reflect"
)

type roiF4RetirementSample struct {
	name       string
	generation int32
	sequence   uint32
	live       bool
	bound      bool
}

// Wretched Eye and the source-matched Plaguelands generators share the
// requested F4 lifetime export. Callers first qualify their own activity,
// scene, player life and exact source controller.
func (activity *activityInstance) roiF4PublishedRetirementSample(session *Session, core *selectedAccountCore, record StorySenseRecord, index int) (roiF4RetirementSample, bool) {
	key := record.Sensor
	// The committed packet index permits a living report followed by a
	// terminal report in the same C06. A stored old sense is not a witness.
	if _, fresh := core.freshObjectSenses[committedObjectSenseKey{key, record.Sequence, index}]; !fresh {
		return roiF4RetirementSample{}, false
	}
	demand, published := activity.publishedStrikeCaptureAuthority(session, core, key).(ObjectInitialState)
	observed, present := record.ObjectState()
	if !published || !present || !demand.Enabled || demand.Generation <= 0 || observed.Generation != demand.Generation ||
		!reflect.DeepEqual(core.MissionAuthority[key], demand) || len(demand.Arguments) != 1 || !demand.Arguments[0].ReportBoundEntity {
		return roiF4RetirementSample{}, false
	}
	_, bound := observed.BoundEntity()
	return roiF4RetirementSample{
		generation: demand.Generation,
		sequence:   record.Sequence,
		live:       observed.HasLiveEntity,
		bound:      bound,
	}, true
}

func (activity *activityInstance) roiF4RetirementSource(session *Session, core *selectedAccountCore, epoch byte) string {
	death := sha256.Sum256([]byte(activity.checkpointLife.deathID))
	return fmt.Sprintf("%x/%016x/%016x/%x/%02x/%x", core.combatAdmissionIdentity,
		core.Join.Identity.CharacterKey, session.resourceJoinGeneration, core.PhaseScenes.occurrence, epoch, death)
}
