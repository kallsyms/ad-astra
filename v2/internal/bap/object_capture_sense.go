package bap

// ObjectCaptureSense is the native 0x8080244d response from the 0x808026f4
// capture receiver. OwnerTeam changes through the receiver's native capture
// terminal. FractionCode is an optional four-bit quantized fraction, not an
// exact elapsed time and not a completion witness.
type ObjectCaptureSense struct {
	OwnerTeam     int8
	HoldReset     bool
	ResetRevision int32
	// AppliedCommandRevision echoes the accepted authority Unknown0C watermark.
	// Native00397fa4 dispatches its callback only for a strictly newer command.
	// The callback effect is unresolved; this is not the capture ResetRevision
	// or proof that ownership or capture progress was reset.
	AppliedCommandRevision int32 `json:"OwnerResetRevision"`
	FractionCode           *uint8
}

type objectCaptureFraction struct {
	Estimate   float64
	LowerBound float64
	UpperBound float64
}

// decodeObjectCaptureFraction follows the endpoint-preserving native real32
// codec for 0x8080244d+0x0c: bounds 0..1 and four bits. The serializer at
// 0x00e3f9a4 selects flags 0/1; 0x00bf21a0 reserves codes 0/15 for endpoints
// and partitions the interior into fourteen bins. 0x00bf22c0 decodes each
// interior code to its bin midpoint. Bounds describe quantization, not the
// additional time since this observation; they never prove capture completion.
func decodeObjectCaptureFraction(code uint8) (objectCaptureFraction, bool) {
	switch {
	case code > 15:
		return objectCaptureFraction{}, false
	case code == 0:
		return objectCaptureFraction{}, true
	case code == 15:
		return objectCaptureFraction{Estimate: 1, LowerBound: 1, UpperBound: 1}, true
	default:
		return objectCaptureFraction{
			Estimate:   (float64(code) - 0.5) / 14,
			LowerBound: float64(code-1) / 14,
			UpperBound: float64(code) / 14,
		}, true
	}
}

func (state ObjectSenseState) Capture() (ObjectCaptureSense, bool) {
	var result ObjectCaptureSense
	found := false
	for _, value := range state.Values {
		if value.Schema != 0x8080244d {
			continue
		}
		if found || len(value.Integers) != 3 || len(value.Reals) != 0 || value.BoundEntity != nil ||
			value.Integers[0] < -3 || value.Integers[0] > 60 ||
			value.Unknown0CQuantized != nil && *value.Unknown0CQuantized > 15 {
			return ObjectCaptureSense{}, false
		}
		result = ObjectCaptureSense{
			OwnerTeam: int8(value.Integers[0]), HoldReset: value.Bool,
			ResetRevision: value.Integers[1], AppliedCommandRevision: value.Integers[2],
			FractionCode: value.Unknown0CQuantized,
		}
		found = true
	}
	return result, found
}

// qualifiedObjectCapture matches the native response to one current published
// capture request. Callers additionally qualify its expected revision/filter,
// selected player team, observation lifetime and ordered ownership transition.
// Neither a matching response nor its fraction alone proves completion.
func qualifiedObjectCapture(state ObjectSenseState, authority ObjectInitialState) (ObjectCaptureSense, *ObjectCaptureArgument, bool) {
	if !authority.Enabled || authority.Generation <= 0 || !state.HasLiveEntity || state.Generation != authority.Generation {
		return ObjectCaptureSense{}, nil, false
	}
	sense, present := state.Capture()
	if !present {
		return ObjectCaptureSense{}, nil, false
	}
	var argument *ObjectCaptureArgument
	for _, value := range authority.Arguments {
		if value.Capture == nil {
			continue
		}
		if argument != nil {
			return ObjectCaptureSense{}, nil, false
		}
		argument = value.Capture
	}
	if argument == nil || argument.ResetRevision != sense.ResetRevision ||
		argument.HoldReset != sense.HoldReset || argument.Unknown0C != sense.AppliedCommandRevision {
		return ObjectCaptureSense{}, nil, false
	}
	return sense, argument, true
}
