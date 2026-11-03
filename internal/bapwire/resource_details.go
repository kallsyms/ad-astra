package bapwire

import "github.com/kallsyms/ad-astra/internal/bitstream"

// ResourceProfileLink is native 8080191c, resource1/class0. Preview builder
// 0046f7d0 resolves Key, then uses TargetKey at +8 for resource1/class1.
// The unrelated optional record at +0x10 remains absent.
type ResourceProfileLink struct {
	Key       *uint64
	TargetKey *uint64
}

func (s ResourceProfileLink) Marshal() []byte {
	var w bitstream.SchemaBitWriter
	optionalResourceScalar(&w, s.Key, 64, 0)
	optionalResourceScalar(&w, s.TargetKey, 64, 0)
	w.WriteBit(false)
	return w.Bytes()
}

// ResourceDetailsLink is native 808018dc. TargetKey selects class1 in resource6;
// the optional leading word has not been assigned an independent meaning.
type ResourceDetailsLink struct {
	Unknown00 *uint64
	TargetKey uint64
}

func (s ResourceDetailsLink) Marshal() []byte {
	var w bitstream.SchemaBitWriter
	optionalResourceScalar(&w, s.Unknown00, 64, 0)
	w.WriteUint(s.TargetKey, 64)
	return w.Bytes()
}

// ResourcePlayerDetails is native 8080188a. Its roster uses exactly the same
// schema as selected participation, but belongs to a separate resource namespace.
type ResourcePlayerDetails struct {
	Unknown00 *uint64
	Roster    *ParticipationRoster
}

func (s ResourcePlayerDetails) Marshal() ([]byte, error) {
	var w bitstream.SchemaBitWriter
	optionalResourceScalar(&w, s.Unknown00, 64, 0)
	w.WriteBit(s.Roster != nil)
	if s.Roster != nil {
		if err := s.Roster.WriteTo(&w); err != nil {
			return nil, err
		}
	}
	return w.Bytes(), nil
}
