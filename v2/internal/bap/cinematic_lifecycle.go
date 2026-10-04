package bap

import "fmt"

// Feedback is scoped to one authored movie on one admitted character. The
// destination skip protocol permits retirement without a started report;
// Guardian/City require that report. Publication receipts own what loads next.
type cinematicFeedback struct {
	Started    bool
	LastSerial *uint32
}

func applyCinematicIncident(movie *CinematicSensorState, feedback cinematicFeedback, owner uint64, key StorySensorKey, requireStarted bool, event uint16, in CinematicIncident) (cinematicFeedback, bool, bool) {
	if !in.ownedBy(owner) || key != (StorySensorKey{in.Sensor.Registry, int(in.Sensor.Family), int(in.Sensor.Index)}) {
		return feedback, false, false
	}
	if movie.Phase != CinematicPlaying && movie.Phase != CinematicStopping {
		return feedback, false, false
	}
	if feedback.LastSerial != nil && int32(in.Header.Serial-*feedback.LastSerial) <= 0 {
		return feedback, false, false
	}
	switch event {
	case IncidentCinematicStarted:
		feedback.Started = true
	case IncidentCinematicEnded:
		if (requireStarted && !feedback.Started) || movie.Phase != CinematicPlaying {
			return feedback, false, false
		}
		movie.Phase = CinematicStopping
		movie.Unknown08 = false
		movie.Unknown18 = []uint64{owner}
	case IncidentCinematicRetired:
		if requireStarted && !feedback.Started {
			return feedback, false, false
		}
		*movie = CinematicSensorState{Phase: CinematicRetired, Source: nullSensorReference(), Team: -1}
	default:
		return feedback, false, false
	}
	feedback.LastSerial = resourcePointer(in.Header.Serial)
	return feedback, event != IncidentCinematicStarted, true
}

func startCinematic(movie *CinematicSensorState, clock *uint32) error {
	if clock != nil {
		if *clock > 0x7fffffff {
			return fmt.Errorf("cinematic clock exceeds signed range")
		}
		movie.Unknown00 = int32(*clock)
	}
	movie.Phase = CinematicPlaying
	movie.Unknown08 = true
	return nil
}
