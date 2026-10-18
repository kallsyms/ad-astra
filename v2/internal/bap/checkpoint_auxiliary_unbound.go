package bap

// Bound sockets use their attached activity. An independently admitted
// current-world manager may instead locate its owning main's activity to prove
// a same-source reset. This lookup never attaches a socket or grants mission
// authority; the Queen9 fixture separately tests owned and contextual sources.
func (s *Session) checkpointAuxiliaryActivity() *activityInstance {
	if a := s.missionInstance(); a != nil {
		return a
	}
	if main := s.associatedMain(); main != nil {
		return main.missionInstance()
	}
	return nil
}

// Caller holds the source session and activity locks. These are the source's
// committed admission facts, independent of the now-dead primary's F12/loading
// state. In particular, neither source epoch nor member flags are equated to
// another manager's epoch/flags.
func (s *Session) unboundCheckpointAuxiliary(core *selectedAccountCore, a *activityInstance, primary *selectedAccountCore) bool {
	if s.activity != nil || s.restorationSocket != 0 || !s.selectedCoreOwned || primary == nil || a.checkpoint.state == nil ||
		primary != a.checkpoint.admissionCore || s.resourceJoinGeneration != a.checkpoint.admissionGeneration {
		return false
	}
	definition := activityDefinitions[a.selection]
	wire := s.restorationWire()
	reference, committed := core.auxiliarySceneReference(nil)
	return definition.WorldCatalog != "" && primary.Catalog == definition.Catalog && core.Catalog == definition.WorldCatalog &&
		core.Join.Identity.AccountKey == primary.Join.Identity.AccountKey && core.Join.Identity.CharacterKey == primary.Join.Identity.CharacterKey &&
		core.ClientSceneInitialized && core.PendingMissionSceneLoad == nil && core.Load.GoalPhase == 0 && !core.Publication.loadPending() &&
		committed && reference != nil && reference.bubbleReference == a.checkpoint.state.current.bubbleReference &&
		core.AuxiliaryScene != nil && core.AuxiliaryScene.bubbleReference == a.checkpoint.state.current.bubbleReference &&
		wire.current != nil && *wire.current == core.AuxiliaryScene.bubbleReference && wire.active && wire.pendingScene == nil &&
		(!wire.handoff || wire.purgeReceived)
}

func (p checkpointAuxiliaryReload) ownsSocket(a *activityInstance, s *Session) bool {
	return p.socket == 0 || p.socket >= 2 && p.socket <= len(a.sockets) && a.sockets[p.socket-1] == s
}

func (p checkpointAuxiliaryReload) primaryCoreWorldCatalog() string {
	return activityDefinitions[p.selection].WorldCatalog
}
