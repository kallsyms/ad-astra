package bap

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

const generatedResponseMutationEnv = "D1_V2_GENERATED_RESPONSE_MUTATIONS"

type generatedResponseMutation struct {
	token        *uint16
	ordinal      int
	ordinalSet   bool
	op           string
	offset       int
	length       int
	value        uint64
	sourcePath   string
	sourceFrame  int
	sourceOffset *int
}

func applyConfiguredGeneratedResponseMutations(token uint16, ordinal int, payload *[]byte) error {
	spec := strings.TrimSpace(os.Getenv(generatedResponseMutationEnv))
	if spec == "" {
		return nil
	}
	mutations, err := parseGeneratedResponseMutations(spec)
	if err != nil {
		return err
	}
	for _, mutation := range mutations {
		if mutation.token != nil && *mutation.token != token {
			continue
		}
		if mutation.ordinalSet && mutation.ordinal != ordinal {
			continue
		}
		switch mutation.op {
		case "body-from-capture":
			body, err := generatedResponseMutationSourceBody(mutation)
			if err != nil {
				return err
			}
			*payload = body
		case "range-from-capture":
			body, err := generatedResponseMutationSourceBody(mutation)
			if err != nil {
				return err
			}
			sourceOffset := mutation.offset
			if mutation.sourceOffset != nil {
				sourceOffset = *mutation.sourceOffset
			}
			if mutation.offset < 0 || mutation.offset+mutation.length > len(*payload) {
				return fmt.Errorf("generated range destination offset=%d len=%d exceeds payload length %d", mutation.offset, mutation.length, len(*payload))
			}
			if sourceOffset < 0 || sourceOffset+mutation.length > len(body) {
				return fmt.Errorf("generated range source offset=%d len=%d exceeds source payload length %d", sourceOffset, mutation.length, len(body))
			}
			copy((*payload)[mutation.offset:mutation.offset+mutation.length], body[sourceOffset:sourceOffset+mutation.length])
		case "byte-or", "byte-xor", "byte-set", "bit-set", "bit-clear", "bit-xor", "bit-write":
			if err := applyResourceMutation(*payload, resourceMutation{
				op:     mutation.op,
				offset: mutation.offset,
				length: mutation.length,
				value:  mutation.value,
			}); err != nil {
				return err
			}
		default:
			return fmt.Errorf("unknown generated response mutation op %q", mutation.op)
		}
	}
	return nil
}

func parseGeneratedResponseMutations(spec string) ([]generatedResponseMutation, error) {
	parts := strings.Split(spec, ";")
	out := make([]generatedResponseMutation, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		mutation, err := parseGeneratedResponseMutation(part)
		if err != nil {
			return nil, err
		}
		out = append(out, mutation)
	}
	return out, nil
}

func parseGeneratedResponseMutation(spec string) (generatedResponseMutation, error) {
	mutation := generatedResponseMutation{length: 1}
	for _, field := range strings.Split(spec, ",") {
		field = strings.TrimSpace(field)
		if field == "" {
			continue
		}
		key, value, ok := strings.Cut(field, "=")
		if !ok {
			return generatedResponseMutation{}, fmt.Errorf("generated mutation field %q missing '='", field)
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		switch key {
		case "token":
			parsed, err := parseMutationUint32(value)
			if err != nil {
				return generatedResponseMutation{}, fmt.Errorf("token: %w", err)
			}
			if parsed > 0xffff {
				return generatedResponseMutation{}, fmt.Errorf("token 0x%x exceeds u16", parsed)
			}
			token := uint16(parsed)
			mutation.token = &token
		case "ordinal":
			parsed, err := parseMutationInt(value)
			if err != nil {
				return generatedResponseMutation{}, fmt.Errorf("ordinal: %w", err)
			}
			if parsed <= 0 {
				return generatedResponseMutation{}, fmt.Errorf("ordinal must be positive")
			}
			mutation.ordinal = parsed
			mutation.ordinalSet = true
		case "op":
			mutation.op = value
		case "offset", "bit":
			parsed, err := parseMutationInt(value)
			if err != nil {
				return generatedResponseMutation{}, fmt.Errorf("%s: %w", key, err)
			}
			mutation.offset = parsed
		case "len", "width":
			parsed, err := parseMutationInt(value)
			if err != nil {
				return generatedResponseMutation{}, fmt.Errorf("%s: %w", key, err)
			}
			mutation.length = parsed
		case "value":
			parsed, err := parseMutationUint64(value)
			if err != nil {
				return generatedResponseMutation{}, fmt.Errorf("value: %w", err)
			}
			mutation.value = parsed
		case "source", "source_path", "source-path":
			mutation.sourcePath = value
		case "source_frame", "source-frame":
			parsed, err := parseMutationInt(value)
			if err != nil {
				return generatedResponseMutation{}, fmt.Errorf("%s: %w", key, err)
			}
			mutation.sourceFrame = parsed
		case "source_offset", "source-offset":
			parsed, err := parseMutationInt(value)
			if err != nil {
				return generatedResponseMutation{}, fmt.Errorf("%s: %w", key, err)
			}
			mutation.sourceOffset = &parsed
		default:
			return generatedResponseMutation{}, fmt.Errorf("unknown generated mutation field %q", key)
		}
	}
	if mutation.op == "" {
		return generatedResponseMutation{}, fmt.Errorf("generated response mutation %q missing op", spec)
	}
	if mutation.length <= 0 {
		return generatedResponseMutation{}, fmt.Errorf("generated response mutation length must be positive")
	}
	return mutation, nil
}

func generatedResponseMutationSourceBody(mutation generatedResponseMutation) ([]byte, error) {
	if strings.TrimSpace(mutation.sourcePath) == "" {
		return nil, fmt.Errorf("generated response mutation missing source")
	}
	if mutation.sourceFrame <= 0 {
		return nil, fmt.Errorf("generated response mutation missing source_frame")
	}
	path, err := resolveRepoRelativePath(mutation.sourcePath)
	if err != nil {
		return nil, err
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 8*1024*1024)
	for lineNo := 1; scanner.Scan(); lineNo++ {
		var row struct {
			Kind       string `json:"kind"`
			Direction  string `json:"direction"`
			ID         int    `json:"id"`
			FrameOrder int    `json:"frame_order"`
			PayloadHex string `json:"payload_hex"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &row); err != nil {
			return nil, fmt.Errorf("%s:%d: %w", mutation.sourcePath, lineNo, err)
		}
		if row.Kind != "bap_frame" || row.Direction != "server_to_client" || row.ID != int(MsgGeneratedResponse) || row.FrameOrder != mutation.sourceFrame {
			continue
		}
		payload, err := hex.DecodeString(row.PayloadHex)
		if err != nil {
			return nil, fmt.Errorf("%s:%d payload: %w", mutation.sourcePath, lineNo, err)
		}
		if mutation.token != nil {
			token, ok := generatedResponseToken(payload)
			if !ok || token != *mutation.token {
				return nil, fmt.Errorf("generated source frame token mismatch: got 0x%04x ok=%v want 0x%04x", token, ok, *mutation.token)
			}
		}
		return payload, nil
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", mutation.sourcePath, err)
	}
	return nil, fmt.Errorf("generated response source frame_order=%d not found in %s", mutation.sourceFrame, mutation.sourcePath)
}

func generatedResponseToken(payload []byte) (uint16, bool) {
	if len(payload) < 4 || payload[0] != 0 || payload[1] != 0xc8 {
		return 0, false
	}
	return uint16(payload[2])<<8 | uint16(payload[3]), true
}
