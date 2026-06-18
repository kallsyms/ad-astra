package bap

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
)

const directorStatusMutationEnv = "D1_V2_DIRECTOR_STATUS_MUTATION"

func applyConfiguredDirectorStatusMutation(fixtureName string, payload []byte) ([]byte, error) {
	spec := strings.TrimSpace(os.Getenv(directorStatusMutationEnv))
	if spec == "" {
		return payload, nil
	}
	return applyDirectorStatusMutationSpec(fixtureName, spec, payload)
}

func applyDirectorStatusMutationSpec(fixtureName string, spec string, payload []byte) ([]byte, error) {
	out := append([]byte(nil), payload...)
	for _, op := range strings.Split(spec, ";") {
		op = strings.TrimSpace(op)
		if op == "" {
			continue
		}
		switch op {
		case "body-from-cosmodrome":
			replacement, err := directorSelectionStatusFromFixture(DirectorFixtureCosmodromeInitialSubtype4, out)
			if err != nil {
				return nil, err
			}
			out = replacement
			slog.Debug("v2 director status mutation applied",
				"fixture", fixtureName,
				"op", op,
				"replacement_fixture", DirectorFixtureCosmodromeInitialSubtype4,
				"len", len(out),
			)
		case "selection-list-field2-to-field1":
			count, err := directorSelectionListField2ToField1(out)
			if err != nil {
				return nil, err
			}
			slog.Debug("v2 director status mutation applied",
				"fixture", fixtureName,
				"op", op,
				"count", count,
			)
		default:
			return nil, fmt.Errorf("unknown director status mutation %q", op)
		}
	}
	return out, nil
}

func directorSelectionStatusFromFixture(name string, livePayload []byte) ([]byte, error) {
	tokenRaw, ok := protoRawVarintField(livePayload, 2, 0x10)
	if !ok {
		return nil, fmt.Errorf("live director status missing token field")
	}
	fixture, ok, err := LoadDirectorActivityStatusFixture(name)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("director/activity fixture %q unavailable", name)
	}
	out, ok := RewriteDirectorActivityStatusToken(fixture.Payload, tokenRaw)
	if !ok {
		return nil, fmt.Errorf("director/activity fixture %q token rewrite failed", name)
	}
	return out, nil
}

func directorSelectionListField2ToField1(payload []byte) (int, error) {
	if len(payload) < 2 || payload[0] != 0x00 || payload[1] != 0xc8 {
		return 0, fmt.Errorf("director status payload missing 0x00c8 status")
	}
	field4Start, field4End, ok := findProtoBytesField(payload, 2, 4)
	if !ok {
		return 0, fmt.Errorf("director status payload missing selection field 4")
	}
	selection := payload[field4Start:field4End]
	listStart, listEnd, ok := findProtoBytesField(selection, 0, 2)
	if !ok {
		return 0, fmt.Errorf("director selection missing candidate-list field 2")
	}
	list := selection[listStart:listEnd]
	count := 0
	for pos := 0; pos < len(list); {
		tagOff := pos
		tag, next, ok := readProtoVarintAt(list, pos)
		if !ok {
			return 0, fmt.Errorf("candidate-list malformed tag at offset 0x%x", pos)
		}
		pos = next
		field := int(tag >> 3)
		wireType := int(tag & 7)
		valueStart := pos
		switch wireType {
		case 0:
			_, pos, ok = readProtoVarintAt(list, pos)
			if !ok {
				return 0, fmt.Errorf("candidate-list malformed varint at offset 0x%x", valueStart)
			}
		case 1:
			pos += 8
		case 2:
			length, valueNext, ok := readProtoVarintAt(list, pos)
			if !ok {
				return 0, fmt.Errorf("candidate-list malformed length at offset 0x%x", valueStart)
			}
			pos = valueNext + int(length)
		case 5:
			pos += 4
		default:
			return 0, fmt.Errorf("candidate-list unsupported wire type %d at offset 0x%x", wireType, tagOff)
		}
		if pos > len(list) {
			return 0, fmt.Errorf("candidate-list field at offset 0x%x overflows list", tagOff)
		}
		if field == 2 && wireType == 2 && tag == 0x12 {
			payload[field4Start+listStart+tagOff] = 0x0a
			count++
		}
	}
	return count, nil
}

func findProtoBytesField(payload []byte, offset int, fieldNumber int) (int, int, bool) {
	for pos := offset; pos < len(payload); {
		tag, next, ok := readProtoVarintAt(payload, pos)
		if !ok {
			return 0, 0, false
		}
		pos = next
		field := int(tag >> 3)
		wireType := int(tag & 7)
		valueStart := pos
		switch wireType {
		case 0:
			_, pos, ok = readProtoVarintAt(payload, pos)
			if !ok {
				return 0, 0, false
			}
		case 1:
			pos += 8
		case 2:
			length, lengthEnd, ok := readProtoVarintAt(payload, pos)
			if !ok {
				return 0, 0, false
			}
			start := lengthEnd
			end := start + int(length)
			if end > len(payload) {
				return 0, 0, false
			}
			if field == fieldNumber {
				return start, end, true
			}
			pos = end
		case 5:
			pos += 4
		default:
			return 0, 0, false
		}
		if pos < valueStart || pos > len(payload) {
			return 0, 0, false
		}
	}
	return 0, 0, false
}

func readProtoVarintAt(data []byte, pos int) (uint64, int, bool) {
	var value uint64
	for shift := uint(0); pos < len(data) && shift < 64; shift += 7 {
		b := data[pos]
		pos++
		value |= uint64(b&0x7f) << shift
		if b < 0x80 {
			return value, pos, true
		}
	}
	return 0, pos, false
}
