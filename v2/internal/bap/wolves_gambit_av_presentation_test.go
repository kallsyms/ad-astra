package bap

func (trial *wolvesAVTrial) player() {
	trial.t.Helper()
	session := trial.serving.sessions[1]
	trial.sequence++
	request := startupPlayerSensorRequest(trial.t, SelectedAccountRequest{ServiceToken: session.serviceToken},
		session.selectedCore.primaryPlayerSensorKey(), session.restorationWire().current.Index/8,
		trial.sequence+10_000, true, true)
	trial.c06(request.Body, session)
}
