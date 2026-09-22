package bap

import "github.com/kallsyms/ad-astra/internal/bapwire"

// June 16 frame 79684: Eris squad, Eververse vendor actor, and Tower clock.
func xanderPreSelectorBody() ([]byte, error) {
	return marshalVendorSensorUpdate(13437, []sensorStateRecord{
		{Key: StorySensorKey{0x8cc31436, 1, 47}, Sense: &bapwire.SchemaRecord{Schema: 0x80800357, Fields: bapwire.SchemaFields{
			4: {Scalar: 0x1},
			6: {Scalar: 0x1},
			7: {Scalar: 0x1},
			8: {Scalar: 0x1},
			9: {Scalar: 0x1},
		}}, UnknownSensePrefix: 5, SenseSequence: 63},
		{Key: StorySensorKey{0x8cc31436, 2, 38}, Sense: &bapwire.SchemaRecord{Schema: 0x808005d9, Fields: bapwire.SchemaFields{
			3: {Fields: bapwire.SchemaFields{
				2: {Scalar: 0x20b},
			}},
			6:  {Scalar: 0x1},
			11: {Scalar: 0x1},
		}}, UnknownSensePrefix: 5, SenseSequence: 525},
		{Key: StorySensorKey{0x40aebf90, 15, 0}, Authority: &bapwire.SchemaRecord{Schema: 0x808008d0, Fields: bapwire.SchemaFields{
			5: {Fields: bapwire.SchemaFields{
				0: {Scalar: 0x8000347e},
			}},
		}}},
	})
}
