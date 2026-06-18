package bap

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
)

const initResourceFixturesEnv = "D1_V2_INIT_RESOURCE_FIXTURES"

type initResourceFixtureSpec struct {
	phase            string
	names            []string
	context          *uint32
	preserveSequence bool
}

func parseInitResourceFixtureSpecs(spec string) ([]initResourceFixtureSpec, error) {
	parts := strings.Split(spec, ";")
	out := make([]initResourceFixtureSpec, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		parsed, err := parseInitResourceFixtureSpec(part)
		if err != nil {
			return nil, err
		}
		out = append(out, parsed)
	}
	return out, nil
}

func parseInitResourceFixtureSpec(spec string) (initResourceFixtureSpec, error) {
	out := initResourceFixtureSpec{preserveSequence: true}
	if phase, names, ok := strings.Cut(spec, ":"); ok && !strings.Contains(phase, "=") {
		out.phase = normalizeInitResourceFixturePhase(phase)
		out.names = parseInitResourceFixtureNames(names)
		return validateInitResourceFixtureSpec(out, spec)
	}
	for _, field := range strings.Split(spec, ",") {
		field = strings.TrimSpace(field)
		if field == "" {
			continue
		}
		key, value, ok := strings.Cut(field, "=")
		if !ok {
			return initResourceFixtureSpec{}, fmt.Errorf("init resource fixture field %q missing '='", field)
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		switch key {
		case "phase":
			out.phase = normalizeInitResourceFixturePhase(value)
		case "name":
			out.names = append(out.names, strings.TrimSpace(value))
		case "names":
			out.names = append(out.names, parseInitResourceFixtureNames(value)...)
		case "context":
			parsed, err := strconv.ParseUint(value, 0, 32)
			if err != nil {
				return initResourceFixtureSpec{}, fmt.Errorf("context: %w", err)
			}
			context := uint32(parsed)
			out.context = &context
		case "preserve_sequence", "preserve-sequence":
			parsed, err := strconv.ParseBool(value)
			if err != nil {
				return initResourceFixtureSpec{}, fmt.Errorf("%s: %w", key, err)
			}
			out.preserveSequence = parsed
		default:
			return initResourceFixtureSpec{}, fmt.Errorf("unknown init resource fixture field %q", key)
		}
	}
	return validateInitResourceFixtureSpec(out, spec)
}

func validateInitResourceFixtureSpec(spec initResourceFixtureSpec, raw string) (initResourceFixtureSpec, error) {
	if spec.phase == "" {
		return initResourceFixtureSpec{}, fmt.Errorf("init resource fixture %q missing phase", raw)
	}
	names := spec.names[:0]
	for _, name := range spec.names {
		name = strings.TrimSpace(name)
		if name != "" {
			names = append(names, name)
		}
	}
	spec.names = names
	if len(spec.names) == 0 {
		return initResourceFixtureSpec{}, fmt.Errorf("init resource fixture %q missing name(s)", raw)
	}
	return spec, nil
}

func parseInitResourceFixtureNames(text string) []string {
	fields := strings.FieldsFunc(text, func(r rune) bool {
		return r == '+' || r == '|' || r == '/'
	})
	out := make([]string, 0, len(fields))
	for _, field := range fields {
		if field = strings.TrimSpace(field); field != "" {
			out = append(out, field)
		}
	}
	return out
}

func normalizeInitResourceFixturePhase(phase string) string {
	switch strings.ToLower(strings.TrimSpace(phase)) {
	case "select", "after-select", "post-select", "selected-character":
		return "after-select"
	case "02be-first", "after-02be-first", "post-02be-first":
		return "after-02be-first"
	case "ack", "ack-gate", "after-ack", "after-ack-gate":
		return "after-ack-gate"
	case "before-director", "pre-director", "before-director-0068", "pre-director-0068", "before-0068", "pre-0068":
		return "before-director"
	case "director", "director-0068", "after-director", "after-0068":
		return "director"
	case "post-director", "post-director-02be", "after-post-director-02be":
		return "post-director-02be"
	default:
		return strings.ToLower(strings.TrimSpace(phase))
	}
}

func initResourceFixtureSpecsForPhase(phase string) ([]initResourceFixtureSpec, error) {
	spec := strings.TrimSpace(os.Getenv(initResourceFixturesEnv))
	if spec == "" {
		return nil, nil
	}
	specs, err := parseInitResourceFixtureSpecs(spec)
	if err != nil {
		return nil, err
	}
	phase = normalizeInitResourceFixturePhase(phase)
	out := make([]initResourceFixtureSpec, 0, len(specs))
	for _, spec := range specs {
		if spec.phase == phase {
			out = append(out, spec)
		}
	}
	return out, nil
}

func (s *Session) sendConfiguredInitResourceFixtures(ctx context.Context, phase string) error {
	messages, err := s.configuredInitResourceFixtureMessages(ctx, phase)
	if err != nil {
		return err
	}
	return s.enqueueBatch(ctx, messages)
}

func (s *Session) configuredInitResourceFixtureMessages(ctx context.Context, phase string) ([]outboundMessage, error) {
	specs, err := initResourceFixtureSpecsForPhase(phase)
	if err != nil {
		return nil, err
	}
	messages := make([]outboundMessage, 0)
	for _, spec := range specs {
		for _, name := range spec.names {
			fixture, ok, err := LoadNamedResourceFixture(name)
			if err != nil {
				return nil, err
			}
			if !ok {
				return nil, fmt.Errorf("init resource fixture %q unavailable", name)
			}
			list := fixture.List.Clone()
			if err := applyConfiguredResourceMutations(fixture.Name, &list); err != nil {
				return nil, err
			}
			if !spec.preserveSequence {
				for i := range list.Parents {
					parent := &list.Parents[i]
					parent.Sequence = s.nextResourceSeqForParent(ctx, parent.Type, parent.Key, parent.Sequence)
				}
			}
			payload, err := list.MarshalPayload()
			if err != nil {
				return nil, err
			}
			context := fixture.Context
			if spec.context != nil {
				context = *spec.context
			}
			slog.Debug("v2 init resource fixture queued",
				"session_id", s.id,
				"phase", normalizeInitResourceFixturePhase(phase),
				"fixture", fixture.Name,
				"context", context,
				"preserve_sequence", spec.preserveSequence,
			)
			messages = append(messages, outboundEncryptedMessage(MsgResourceList, context, payload))
		}
	}
	return messages, nil
}
