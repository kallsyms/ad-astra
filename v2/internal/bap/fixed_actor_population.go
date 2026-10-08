package bap

// fixedActorSquadState routes an authored family2 actor through its parent
// squad without requesting a second dynamic copy of its template. Native
// July27 Walker authority and the Sepiks duplicate-boss trial independently
// establish that fixed actor activation and dynamic quota are separate.
func fixedActorSquadState(objective SensorReference, selector, attachment int32) SquadSensorState {
	return SquadSensorState{
		AIObjective: &objective, DesiredMemberCounts: resourcePointer([]int16{0}),
		Unknown68: &selector, ObjectiveAttachment: &attachment,
	}
}
