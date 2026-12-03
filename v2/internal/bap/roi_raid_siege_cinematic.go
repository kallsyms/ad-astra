package bap

import (
	"context"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type roiRaidSiegeCinematicDrain struct{ running bool }

func roiRaidSiegeCinematics() []missionCinematicDefinition {
	return []missionCinematicDefinition{{
		Name: "siege-intro", Registry: roiRaidSiegeRegistry,
		SensorName: "war_rig_intro_cinematic._cinematic",
		Scene:      WorldLoadReference{Unknown00: 1, Index: 23 << 3, Hash: EmptyDefinitionHash},
		// The shared movie lifecycle records each owned native retirement.
		// Only the aggregate below may advance the shared raid phase.
		RetiredEvent: "roi.siege.intro.participant-retired", PhaseIndex: 4, PhaseHash: 0xb2edd9f8,
		Admission: &ActivityAdmissionLayout{Registry: roiRaidCommonRegistry, PlayerSlots: 16,
			FirstPlayer: 4, Timer: 2, Lifetime: 3, ExperienceIndex: -1},
	}}
}

func (activity *activityInstance) roiRaidSiegeCinematicPostDelivery(ctx context.Context) error {
	if activity.game == nil || activity.projectingCommands || activity.retired {
		return nil
	}
	snapshot := activity.game.Snapshot()
	epoch, valid := snapshot.State["sceneEpoch"].(float64)
	if !valid || epoch < 1 || epoch > 1<<53-1 || epoch != float64(int64(epoch)) ||
		snapshot.State["phase"] != "horizon-cinematic" || snapshot.State["started"] != true ||
		snapshot.State["interrupted"] == true || snapshot.State["completed"] == true || len(snapshot.Pending) != 0 {
		return nil
	}
	drain := getActivityExtension[roiRaidSiegeCinematicDrain](&activity.extensions)
	if drain != nil && drain.running {
		return nil
	}
	if drain == nil {
		drain = &roiRaidSiegeCinematicDrain{}
		setActivityExtension(&activity.extensions, drain)
	}
	drain.running = true
	defer func() { drain.running = false }()
	participants := activity.missionParticipants()
	if len(participants) == 0 {
		return nil
	}
	var command string
	var serial uint32
	for _, member := range participants {
		movie := member.cinematic
		if movie == nil || movie.definition.Name != "siege-intro" || !movie.completed || !movie.playing ||
			movie.feedback.Lifecycle != cinematicRetired || movie.delivered == nil || movie.feedback.LastSerial == nil ||
			*movie.delivered != *movie.feedback.LastSerial || len(member.storyPending) != 0 ||
			movie.key != (StorySensorKey{roiRaidSiegeRegistry, 6, 96}) {
			return nil
		}
		if command != "" && command != movie.commandID {
			return nil
		}
		command, serial = movie.commandID, max(serial, *movie.delivered)
		session := member.sockets[0]
		if session == nil || session.closed.Load() || !member.missionCinematicSceneReady(session, movie, movie.definition.Scene) {
			return nil
		}
	}
	if err := activity.game.Dispatch(ctx, game.Event{
		ID: fmt.Sprintf("roi/siege/intro/%v/%s", epoch, command), Type: "roi.siege.intro.retired",
		Data: map[string]any{"epoch": epoch, "source": "siege-intro-retirement", "generation": epoch,
			"sequence": uint64(serial) + 1, "nativeRetired": true, "atUnixMilli": time.Now().UnixMilli()},
	}); err != nil {
		return err
	}
	return activity.drain(ctx)
}
