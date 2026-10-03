package bap

import "fmt"

// encodeDevilsLairSepiksActorFilter encodes the one-actor selector observed in
// Guardian frame1069 (filter124 -> actor95). The schema is80800750 ->808042e0
// ->808043f9: four-bit count, one optional dynamic8080091d value, raw enum1,
// and an808004b1 sensor reference. No filter semantics beyond that exact
// native shape are inferred. Sepiks actor4 is an authored-name reconstruction.
func encodeDevilsLairSepiksActorFilter(def SensorInitialDefinition, reset bool, actor StorySensorKey) ([]byte, int, error) {
	if def.Variant != 33 || def.AuthSchema == nil || *def.AuthSchema != "80800750" || def.SenseSchema != nil {
		return nil, 0, fmt.Errorf("unsupported Sepiks actor filter schema")
	}
	if actor.Variant != 2 || actor.Index < 0 || actor.Index > 32767 || actor.Key == 0x811c9dc5 {
		return nil, 0, fmt.Errorf("invalid Sepiks actor filter reference")
	}
	state := ObjectFilterState{Predicates: []ObjectFilterPredicate{ActorFilterPredicate{Actor: SensorReference{actor.Key, int8(actor.Variant), int16(actor.Index)}}}}
	record, err := missionCommandRecord(state, reset)
	return record.Data, record.Bits, err
}
