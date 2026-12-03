package bap

import (
	"fmt"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

// Apply build-specific authority layouts before framing the records. The sensor
// manager counts exact bits and can discard a whole scene on one malformed row.
func orbisSensorAuthority(body []byte) ([]byte, error) {
	return orbisSensorAuthorityWithPlayerWords(body, nil)
}

func orbisSensorAuthorityWithPlayerWords(body []byte, words map[uint64]int32) ([]byte, error) {
	r := newBubbleReader(body)
	header := readSensorHeader(r)
	if r.err != nil {
		return nil, r.err
	}
	records, err := readSensorRecords(r, body)
	if err != nil {
		return nil, err
	}
	var changed bool
	for i := range records {
		record := &records[i]
		switch record.Key.Variant {
		case 4:
			// In 808007d9 the native generation at +0 is followed by a
			// signed word at +4, then the created flag at +8. Omitted
			// authority retains the existing state, including its generation.
			if record.Bits < 2 || bitAt(record.Data, 1) == 0 {
				continue
			}
			const afterGeneration = 2 + 32
			if record.Bits < afterGeneration {
				return nil, fmt.Errorf("truncated object authority for %+v", record.Key)
			}
			var w SchemaBitWriter
			copySchemaBits(&w, record.Data, 0, afterGeneration)
			const orbisObjectUnknown04 int32 = 0
			w.WriteUint(uint64(uint32(orbisObjectUnknown04)^0x80000000), 32)
			copySchemaBits(&w, record.Data, afterGeneration, record.Bits)
			record.initialSensorRecord = initialSensorRecord{Data: w.Bytes(), Bits: w.BitLen()}
		case 12:
			if record.Bits == 0 {
				continue
			}
			player, err := parsePlayerSensorRecord(record.initialSensorRecord)
			if err != nil {
				return nil, err
			}
			// Native004098e0 compares this word with the admitted player's
			// signed +0x738 assignment before it can publish Started. Keep
			// the unassigned baseline until that player has actually reported
			// its value; reply plans retain their own immutable snapshot.
			word := int32(-1)
			if player.Authority != nil {
				if observed, ok := words[player.Authority.CharacterKey]; ok {
					if observed < -128 || observed > 127 {
						return nil, fmt.Errorf("native player assignment exceeds its signed-byte producer")
					}
					word = observed
				}
			}
			if player.Authority != nil {
				player.Authority.OrbisUnknown28 = word
			}
			if player.Sense != nil && player.Sense.State != nil {
				player.Sense.State.OrbisUnknown28 = word
			}
			record.initialSensorRecord, err = player.marshalForBuild(bapwire.ClientBuildOrbis56578)
			if err != nil {
				return nil, err
			}
		case 15:
			if record.Bits <= 2 {
				continue
			}
			board, reset, err := parseActivityScoreboard(record.initialSensorRecord)
			if err != nil {
				return nil, err
			}
			record.initialSensorRecord, err = board.marshalForBuild(reset, bapwire.ClientBuildOrbis56578)
			if err != nil {
				return nil, err
			}
		default:
			continue
		}
		changed = true
	}
	if !changed {
		return body, nil
	}
	// The transport can contain ordered, repeated delta records.
	var w SchemaBitWriter
	header.write(&w)
	for _, record := range records {
		record.write(&w)
	}
	w.WriteBit(false)
	return w.Bytes(), nil
}

// Mission state uses the shared player layout. Remove the build-specific word
// only at positions established by a complete native decode of the input batch.
func orbisSenseForMission(body []byte) ([]byte, error) {
	normalized, _, err := orbisSenseForMissionWithSource(body)
	return normalized, err
}

func orbisSenseForMissionWithSource(body []byte) ([]byte, StorySenseUpdate, error) {
	update, err := decodeStorySenseForBuild(body, bapwire.ClientBuildOrbis56578)
	if err != nil {
		return nil, StorySenseUpdate{}, err
	}
	cursor := 0
	var w SchemaBitWriter
	for _, record := range update.Records {
		if record.PlayerState == nil {
			continue
		}
		copySchemaBits(&w, body, cursor, record.orbisPlayerWordBit)
		cursor = record.orbisPlayerWordBit + 32
	}
	if cursor == 0 {
		return body, update, nil
	}
	copySchemaBits(&w, body, cursor, len(body)*8)
	return w.Bytes(), update, nil
}
