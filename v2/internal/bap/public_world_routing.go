package bap

// ownsRoutedWorldSensor separates event transport from sensor authority. The
// world host reports player-volume incidents for mission resources replicated
// on the associated primary. It may only route into that same admitted map and
// selection; the mission registry never becomes an ambient authority binding.
// Caller holds activity.mu after validating the source's service lease.
func (a *activityInstance) ownsRoutedWorldSensor(source *Session, key StorySensorKey, character uint64) bool {
	if a.retired || source == nil || source.closed.Load() || a.sockets[0] == nil {
		return false
	}
	source.mu.Lock()
	core, role, generation := source.selectedCore, source.restorationSocket, source.resourceJoinGeneration
	current := source.towerBubble.current
	if core == nil || !core.Published || core.PlayerCharacterKey != character || current == nil || current.Index < 0 || role < 1 || role > len(a.sockets) || a.sockets[role-1] != source {
		source.mu.Unlock()
		return false
	}
	sourceMap := current.Index >> 3
	if core.PublicWorld != nil {
		core.PublicWorld.mu.Lock()
		owns := core.PublicWorld.Owners[current.Index].matches(source, core)
		core.PublicWorld.mu.Unlock()
		if !owns {
			source.mu.Unlock()
			return false
		}
	}
	source.mu.Unlock()
	owner := a.sockets[0]
	owner.mu.Lock()
	defer owner.mu.Unlock()
	primary := owner.selectedCore
	if primary == nil || !primary.Published || primary.Role != SelectedAccountPrimaryStream || primary.PlayerCharacterKey != character || owner.resourceJoinGeneration != generation || owner.closed.Load() || owner.towerBubble.current == nil || owner.towerBubble.current.Index>>3 != sourceMap {
		return false
	}
	scene, err := destinationPackageScene(primary.Catalog, owner.towerBubble.current.Index)
	if err != nil {
		return false
	}
	for _, def := range scene.Sensors {
		candidate, err := def.sensorKey()
		if err == nil && candidate == key && sensorResourceScopeAllows(def, SelectedAccountPrimaryStream) {
			return true
		}
	}
	return false
}
