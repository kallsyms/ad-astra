package bap

// A freshly authenticated ambient service can describe the group's private
// Current while preloading its own public Requested. Native Will frame1125
// reports exactly this after reset, but the ownership split is ordinary
// activity policy: primary-hosted private areas are not the new public host.
// Missing public/private metadata retains the existing source-first routing.
// Once retained, the target belongs to this admitted manager. Later full
// context reports cannot turn it into another scene's manager.
func (core *selectedAccountCore) initialPublicAuxiliaryTarget(authority worldAuthority) *worldReference {
	definition := activityDefinitions[core.Selection]
	if core.AuxiliaryTarget != nil || core.Role != SelectedAccountCurrentWorldStream || !definition.PrimaryHostsPrivateAreas ||
		definition.WorldCatalog != core.Catalog || authority.Current == nil || authority.Current.Index < 0 ||
		authority.Requested == nil || authority.Requested.Index < 0 || authority.Requested.Peer == nil {
		return nil
	}
	current, requested := authority.Current, authority.Requested
	if current.Peer != nil && current.Peer.Owner == core.Join.ServiceToken {
		return nil // An explicit current owner remains a source admission.
	}
	peer := requested.Peer
	if peer.Role < 1 || peer.Role > 2 || peer.Owner != 0 && peer.Owner != core.Join.ServiceToken {
		return nil
	}
	currentScene, err := destinationPackageScene(definition.Catalog, current.Index)
	if err != nil || currentScene.Public == nil || *currentScene.Public {
		return nil
	}
	targetScene, err := destinationPackageScene(definition.Catalog, requested.Index)
	if err != nil || targetScene.Public == nil || !*targetScene.Public {
		return nil
	}
	return requested
}

// The group's private Current is checkpoint context, not this public service's
// simulation source. Both the exact group reference and the primary's authored
// private-area policy are required; a same-index foreign reference is not proof.
func (core *selectedAccountCore) privateCheckpointContext(current bubbleReference, context *worldReference, primaryToken uint64) bool {
	definition := activityDefinitions[core.Selection]
	if !definition.PrimaryHostsPrivateAreas || definition.WorldCatalog != core.Catalog ||
		context == nil || context.bubbleReference != current ||
		context.Peer != nil && context.Peer.Owner != 0 && context.Peer.Owner != primaryToken {
		return false
	}
	scene, err := destinationPackageScene(definition.Catalog, current.Index)
	return err == nil && scene.Public != nil && !*scene.Public
}

func (core *selectedAccountCore) checkpointPublicScene(current bubbleReference, primaryToken uint64) *bubbleReference {
	group, admitted := core.localMembershipGroup()
	if !admitted || core.AuxiliaryTarget == nil || core.AuxiliaryScene == nil ||
		core.AuxiliaryTarget.Index != core.AuxiliaryScene.Index || core.AuxiliaryTarget.Index == current.Index ||
		core.Membership.Slots[group].Authority == nil ||
		!core.privateCheckpointContext(current, core.Membership.Slots[group].Authority.Current, primaryToken) {
		return nil
	}
	definition := activityDefinitions[core.Selection]
	scene, err := destinationPackageScene(definition.Catalog, core.AuxiliaryTarget.Index)
	if err != nil || scene.Public == nil || !*scene.Public {
		return nil
	}
	// The admission fences the public scene index. Ordinary owned Current can
	// change its spawn/reference tuple; retain the latest validated scene here.
	return resourcePointer(core.AuxiliaryScene.bubbleReference)
}
