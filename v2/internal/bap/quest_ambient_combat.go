package bap

import (
	"context"
	"encoding/binary"
	"fmt"
)

// Public ambient managers can have no authored mission socket. Their current
// authenticated service still reports personal kills. Observe that service
// without assigning simulation authority or putting it in activity.sockets.
// Caller holds the activity mutex, after the normal selected-account handler
// authenticated the C03 lease. Repeat its current generation and main join here.
func (a *activityInstance) ambientQuestKillInput(ctx context.Context, main, source *Session, request SelectedAccountRequest) error {
	if request.Kind != SAIncident || a.game != nil || a.retired || main == nil || source == nil ||
		source.server == nil || source.server.Store == nil || source.associatedMain() != main || main.missionInstance() != a {
		return nil
	}
	main.mu.Lock()
	lease, found := main.activityServiceLeases[source.id]
	current := found && lease.Session == source && lease.Role == SelectedAccountCurrentWorldStream &&
		lease.Generation == main.resourceActivity.Generation && main.resourceActivity.Selection == a.selection
	main.mu.Unlock()
	if !current {
		return nil
	}
	source.mu.Lock()
	core := source.selectedCore
	current = source.resourceServiceOwned && source.resourceJoinRole == SelectedAccountCurrentWorldStream &&
		source.resourceJoinGeneration == lease.Generation && source.activity == nil && source.restorationSocket == 0 &&
		core != nil && source.serviceToken == lease.Token && core.Join.ServiceToken == binary.BigEndian.Uint64(lease.Token[:])
	var generation uint64
	var admission [32]byte
	if current {
		generation, admission = source.resourceJoinGeneration, core.combatAdmissionIdentity
	}
	source.mu.Unlock()
	if !current {
		return nil
	}
	incident, err := DecodeStoryIncident(request.Body)
	if err != nil {
		return nil
	}
	evidence := a.questCombatServiceEvidence(source, request, incident, true)
	if evidence == nil {
		return nil
	}
	_, serial, _ := classifyMissionCombat(incident)
	identity := fmt.Sprintf("combat/ambient/%016x/%x/kill/%s", generation, admission, serial)
	return a.commitUnscriptedQuestKill(ctx, source, evidence, identity)
}
