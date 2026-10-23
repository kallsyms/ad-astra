package bap

import "fmt"

// MusicSensorState is Family11/schema80803116: the mandatory80805cf5 vector
// contains a two-bit count and at most three mandatory32-bit words80805c64.
// These are authored music arguments, not a lifecycle enum, marker or clock.
// Native00c8ead4 reads the configured argument slots regardless of the incoming
// count. Empty vectors therefore cannot stop playback reliably; callers supply
// every configured word, with explicit zero masks for a stop.
type MusicSensorState struct {
	Arguments []uint32
}

func (s MusicSensorState) record(reset bool) (initialSensorRecord, error) {
	if len(s.Arguments) == 0 || len(s.Arguments) > 3 {
		return initialSensorRecord{}, fmt.Errorf("music requires one to three explicit arguments")
	}
	var w SchemaBitWriter
	w.WriteBit(reset)
	w.WriteBit(true)
	w.WriteUint(uint64(len(s.Arguments)), 2)
	for _, argument := range s.Arguments {
		w.WriteUint(uint64(argument), 32)
	}
	return initialSensorRecord{w.Bytes(), w.BitLen()}, nil
}
