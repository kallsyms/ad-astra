//go:build d1labtravel

package bap

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type AuthoredTravelRequest struct {
	Session  string `json:"session"`
	Activity string `json:"activity"`
	Group    string `json:"group"`
}

type authoredTravelStatus struct {
	Session     string                      `json:"session"`
	Activity    string                      `json:"activity"`
	Phase       string                      `json:"phase"`
	Revision    int64                       `json:"revision"`
	Current     int32                       `json:"current"`
	CurrentHash string                      `json:"current_hash"`
	GoalPhase   int8                        `json:"goal_phase"`
	GoalHash    string                      `json:"goal_hash"`
	SceneReady  bool                        `json:"scene_ready"`
	LoadPending bool                        `json:"load_pending"`
	Observation uint64                      `json:"observation_occurrence,omitempty"`
	Groups      []authoredTravelDestination `json:"groups"`
}

type authoredTravelDestination struct {
	Group string `json:"group"`
	Area  string `json:"area"`
}

func (r *Registry) AuthoredTravelStatus() []authoredTravelStatus {
	out := make([]authoredTravelStatus, 0)
	for _, s := range r.sessionsForRole("activity") {
		if s.authenticatedAccountID == "" || s.activityBuild() != bapwire.ClientBuildOrbis56578 {
			continue
		}
		if activity := s.missionInstance(); activity != nil {
			if status, ok := activity.authoredTravelStatus(s); ok {
				out = append(out, status)
			}
		}
	}
	return out
}

func (a *activityInstance) authoredTravelStatus(s *Session) (authoredTravelStatus, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.sockets[0] != s || a.retired || s.closed.Load() || a.game == nil {
		return authoredTravelStatus{}, false
	}
	solo := len(a.missionParticipants()) == 1
	snapshot := a.game.Snapshot()
	s.mu.Lock()
	defer s.mu.Unlock()
	core, current := s.selectedCore, s.restorationWire().current
	if core == nil || core.PeerWithdrawn || current == nil {
		return authoredTravelStatus{}, false
	}
	phase, _ := snapshot.State["phase"].(string)
	groups := make([]authoredTravelDestination, 0)
	if solo && a.authoredTravelSettled(s, snapshot) {
		for _, group := range labTravelGroups(a.selection, core.Catalog, current.Index, snapshot.State) {
			groups = append(groups, authoredTravelDestination{Group: fmt.Sprintf("%08x", group.hash), Area: group.area})
		}
	}
	return authoredTravelStatus{
		Session: s.id, Activity: a.instanceID(), Phase: phase, Revision: int64(snapshot.Revision),
		Current: current.Index, CurrentHash: fmt.Sprintf("%08x", current.Hash),
		GoalPhase: core.Load.GoalPhase, GoalHash: fmt.Sprintf("%08x", core.Load.Goal.Hash),
		SceneReady: core.ClientSceneInitialized, LoadPending: core.Publication.loadPending(),
		Observation: core.currentAuthoredTravelOccurrence(), Groups: groups,
	}, true
}

func (r *Registry) RequestAuthoredTravel(req AuthoredTravelRequest) error {
	r.mu.RLock()
	s := r.sessions[req.Session]
	r.mu.RUnlock()
	if s == nil || s.role != "activity" || s.authenticatedAccountID == "" || s.activityBuild() != bapwire.ClientBuildOrbis56578 {
		return fmt.Errorf("no authenticated Orbis activity session matches the request")
	}
	activity := s.missionInstance()
	if activity == nil || activity.instanceID() != req.Activity {
		return fmt.Errorf("the activity instance has changed")
	}
	return activity.requestAuthoredTravel(s, req.Group)
}

func (a *activityInstance) requestAuthoredTravel(s *Session, group string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.sockets[0] != s || a.retired || s.closed.Load() || a.game == nil ||
		len(a.missionParticipants()) != 1 {
		return fmt.Errorf("authored travel requires the current solo activity owner")
	}
	snapshot := a.game.Snapshot()
	s.mu.Lock()
	if !a.authoredTravelSettled(s, snapshot) {
		s.mu.Unlock()
		return fmt.Errorf("the current activity owner must be alive and settled")
	}
	current := *s.restorationWire().current
	core := s.selectedCore
	source := &authoredTravelLoadSource{session: s, core: core, generation: s.resourceJoinGeneration, current: current}
	groups := labTravelGroups(a.selection, core.Catalog, current.Index, snapshot.State)
	s.mu.Unlock()
	for _, destination := range groups {
		if fmt.Sprintf("%08x", destination.hash) != group {
			continue
		}
		ctx, cancel := context.WithTimeout(s.lifetime, 5*time.Second)
		defer cancel()
		return a.projectMissionLoadContinuation(ctx, "lab-authored-travel/"+uuid.NewString(), &missionLoadContinuation{
			target: WorldLoadReference{Unknown00: 2, Index: current.Index, Hash: destination.hash}, authoredTravelSource: source,
		})
	}
	return fmt.Errorf("group %q is unavailable on slice %d in the current activity phase", group, current.Index)
}

// The caller holds the activity and session locks.
func (a *activityInstance) authoredTravelSettled(s *Session, snapshot game.Snapshot) bool {
	core, wire := s.selectedCore, s.restorationWire()
	// C15 Requested can advertise a neighboring preload while Current and
	// membership remain settled. The Wretched bridge capture does so before
	// both successful loads. The pending publication and handoff still gate
	// travel when either side is actually changing the current scene.
	return s.selectedCoreOwned && core != nil && core.Selection == a.selection &&
		!core.MissionPublishing && !core.Publication.leaving && core.Load.Epoch == wire.sensorEpoch &&
		missionInteractionPlayerReady(core, wire) && !wire.handoff && wire.pendingDestinationScene == nil &&
		!a.checkpointLife.dead && a.checkpoint.pending == nil && len(a.storyPending) == 0 &&
		len(snapshot.Pending) == 0 && snapshot.State["interrupted"] != true && snapshot.State["completed"] != true
}
