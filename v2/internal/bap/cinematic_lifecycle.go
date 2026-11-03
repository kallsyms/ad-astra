package bap

import "fmt"

// These states belong to server policy, independently of the F6 wire revision.
type cinematicLifecycle uint8

const (
	cinematicIdle cinematicLifecycle = iota
	cinematicPlaying
	cinematicStopping
	cinematicRetired
)

// Explicit publication intent owns activation sampling and participant policy.
// A raw CinematicSensorState with no intent retains all supplied wire values.
type cinematicCommandIntent uint8

const (
	cinematicUnchanged cinematicCommandIntent = iota
	cinematicStart
	cinematicStop
	cinematicClear
)

func (phase cinematicLifecycle) commandIntent() cinematicCommandIntent {
	switch phase {
	case cinematicPlaying:
		return cinematicStart
	case cinematicStopping:
		return cinematicStop
	case cinematicRetired:
		return cinematicClear
	default:
		return cinematicUnchanged
	}
}

func (core *selectedAccountCore) setCinematicLifecycle(key StorySensorKey, phase cinematicLifecycle) {
	if core.cinematicLifecycle == nil {
		core.cinematicLifecycle = make(map[StorySensorKey]cinematicLifecycle)
	}
	core.cinematicLifecycle[key] = phase
}

// Preserve the established first-cycle1/2/3/4 bytes. If a subsequent command
// would reuse the received word, choose a different one. Only inequality is
// required by the inspected native consumer; this is not a monotonic counter.
func cinematicCommandRevision(previous, preferred CinematicRevision) CinematicRevision {
	if previous == preferred {
		return preferred ^ 1
	}
	return preferred
}

// Feedback is scoped to one authored movie on one admitted character. The
// destination skip protocol permits retirement without a started report;
// Guardian/City require that report. Publication receipts own what loads next.
type cinematicFeedback struct {
	Lifecycle  cinematicLifecycle
	Started    bool
	LastSerial *uint32
	Observed   bool // A current-command event, distinct from an inherited serial floor.
	Intent     cinematicCommandIntent
}

func applyCinematicIncident(movie *CinematicSensorState, feedback cinematicFeedback, owner uint64, key StorySensorKey, requireStarted bool, event uint16, in CinematicIncident) (cinematicFeedback, bool, bool) {
	if !in.ownedBy(owner) || key != (StorySensorKey{in.Sensor.Registry, int(in.Sensor.Family), int(in.Sensor.Index)}) {
		return feedback, false, false
	}
	if feedback.Lifecycle != cinematicPlaying && feedback.Lifecycle != cinematicStopping {
		return feedback, false, false
	}
	if feedback.LastSerial != nil && int32(in.Header.Serial-*feedback.LastSerial) <= 0 {
		return feedback, false, false
	}
	switch event {
	case IncidentCinematicStarted:
		feedback.Started = true
		feedback.Intent = cinematicUnchanged
	case IncidentCinematicEnded:
		if (requireStarted && !feedback.Started) || feedback.Lifecycle != cinematicPlaying {
			return feedback, false, false
		}
		movie.Revision = cinematicCommandRevision(movie.Revision, cinematicStopRevision)
		movie.Unknown08 = false
		movie.Unknown18 = []uint64{owner}
		feedback.Lifecycle = cinematicStopping
		feedback.Intent = cinematicStop
	case IncidentCinematicRetired:
		if requireStarted && !feedback.Started {
			return feedback, false, false
		}
		*movie = CinematicSensorState{Revision: cinematicCommandRevision(movie.Revision, cinematicClearRevision), Source: nullSensorReference(), Team: -1}
		feedback.Lifecycle = cinematicRetired
		feedback.Intent = cinematicClear
	default:
		return feedback, false, false
	}
	feedback.LastSerial = resourcePointer(in.Header.Serial)
	feedback.Observed = true
	return feedback, event != IncidentCinematicStarted, true
}

// Callers own one logical startup/movie command. An active lifecycle permits
// only that command's retry; a new command is created after retirement. A raw
// true wire flag does not establish either a local command or native readiness.
func startCinematic(movie *CinematicSensorState, lifecycle cinematicLifecycle, clock *uint32) error {
	switch lifecycle {
	case cinematicPlaying:
		if !movie.Unknown08 {
			return fmt.Errorf("active cinematic command lost its playback request")
		}
		return nil
	case cinematicIdle, cinematicRetired:
	default:
		return fmt.Errorf("cinematic start requires an inactive owned command")
	}
	if movie.Unknown08 {
		return fmt.Errorf("cinematic start requires an inactive owned command")
	}
	if clock != nil {
		if *clock > 0x7fffffff {
			return fmt.Errorf("cinematic clock exceeds signed range")
		}
		movie.Unknown00 = int32(*clock)
	}
	movie.Revision = cinematicCommandRevision(movie.Revision, cinematicStartRevision)
	movie.Unknown08 = true
	return nil
}
