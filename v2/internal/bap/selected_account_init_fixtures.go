package bap

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const selectedAccountInitFixturesEnv = "D1_V2_SELECTED_ACCOUNT_FIXTURES"

type selectedAccountInitFixtureSpec struct {
	name     string
	source   string
	conn     int
	context  uint32
	mode     string
	kind     *SelectedAccountKind
	ordinal  *int
	bodyLen  *int
	trailer  *[4]byte
	rowKinds map[SelectedAccountKind]bool
}

type selectedAccountConfiguredFixtures struct {
	prepend []SelectedAccountBurstFixture
	append  []SelectedAccountBurstFixture
	replace []SelectedAccountBurstFixture
	silent  bool
}

func (c selectedAccountConfiguredFixtures) any() bool {
	return c.silent || len(c.prepend) > 0 || len(c.append) > 0 || len(c.replace) > 0
}

func parseSelectedAccountInitFixtureSpecs(spec string) ([]selectedAccountInitFixtureSpec, error) {
	parts := strings.Split(spec, ";")
	out := make([]selectedAccountInitFixtureSpec, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		parsed, err := parseSelectedAccountInitFixtureSpec(part)
		if err != nil {
			return nil, err
		}
		out = append(out, parsed)
	}
	return out, nil
}

func parseSelectedAccountInitFixtureSpec(spec string) (selectedAccountInitFixtureSpec, error) {
	out := selectedAccountInitFixtureSpec{conn: 0, mode: "append"}
	for _, field := range strings.Split(spec, ",") {
		field = strings.TrimSpace(field)
		if field == "" {
			continue
		}
		key, value, ok := strings.Cut(field, "=")
		if !ok {
			return selectedAccountInitFixtureSpec{}, fmt.Errorf("selected-account fixture field %q missing '='", field)
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		switch key {
		case "name":
			out.name = value
		case "source":
			out.source = value
		case "conn", "conn_index", "conn-index":
			parsed, err := strconv.Atoi(value)
			if err != nil {
				return selectedAccountInitFixtureSpec{}, fmt.Errorf("%s: %w", key, err)
			}
			out.conn = parsed
		case "context":
			parsed, err := strconv.ParseUint(value, 0, 32)
			if err != nil {
				return selectedAccountInitFixtureSpec{}, fmt.Errorf("context: %w", err)
			}
			out.context = uint32(parsed)
		case "mode":
			mode := strings.ToLower(value)
			switch mode {
			case "append", "prepend", "replace", "silent":
				out.mode = mode
			default:
				return selectedAccountInitFixtureSpec{}, fmt.Errorf("unknown selected-account fixture mode %q", value)
			}
		case "kind", "request_kind", "request-kind":
			parsed, err := strconv.ParseUint(value, 0, 32)
			if err != nil {
				return selectedAccountInitFixtureSpec{}, fmt.Errorf("%s: %w", key, err)
			}
			kind := SelectedAccountKind(parsed)
			out.kind = &kind
		case "ordinal":
			parsed, err := strconv.Atoi(value)
			if err != nil {
				return selectedAccountInitFixtureSpec{}, fmt.Errorf("ordinal: %w", err)
			}
			out.ordinal = &parsed
		case "body_len", "body-len":
			parsed, err := strconv.Atoi(value)
			if err != nil {
				return selectedAccountInitFixtureSpec{}, fmt.Errorf("%s: %w", key, err)
			}
			out.bodyLen = &parsed
		case "trailer":
			parsed, err := strconv.ParseUint(value, 0, 32)
			if err != nil {
				return selectedAccountInitFixtureSpec{}, fmt.Errorf("trailer: %w", err)
			}
			var trailer [4]byte
			trailer[0] = byte(parsed >> 24)
			trailer[1] = byte(parsed >> 16)
			trailer[2] = byte(parsed >> 8)
			trailer[3] = byte(parsed)
			out.trailer = &trailer
		case "rows", "row_kinds", "row-kinds":
			rows, err := parseSelectedAccountInitFixtureRows(value)
			if err != nil {
				return selectedAccountInitFixtureSpec{}, err
			}
			out.rowKinds = rows
		default:
			return selectedAccountInitFixtureSpec{}, fmt.Errorf("unknown selected-account fixture field %q", key)
		}
	}
	return validateSelectedAccountInitFixtureSpec(out, spec)
}

func parseSelectedAccountInitFixtureRows(text string) (map[SelectedAccountKind]bool, error) {
	fields := strings.FieldsFunc(text, func(r rune) bool {
		return r == '+' || r == '|' || r == '/'
	})
	out := make(map[SelectedAccountKind]bool, len(fields))
	for _, field := range fields {
		field = strings.TrimSpace(field)
		if field == "" {
			continue
		}
		parsed, err := strconv.ParseUint(field, 0, 32)
		if err != nil {
			return nil, fmt.Errorf("rows: %w", err)
		}
		out[SelectedAccountKind(parsed)] = true
	}
	return out, nil
}

func validateSelectedAccountInitFixtureSpec(spec selectedAccountInitFixtureSpec, raw string) (selectedAccountInitFixtureSpec, error) {
	if spec.mode != "silent" && spec.source == "" {
		return selectedAccountInitFixtureSpec{}, fmt.Errorf("selected-account fixture %q missing source", raw)
	}
	if spec.mode != "silent" && spec.context == 0 {
		return selectedAccountInitFixtureSpec{}, fmt.Errorf("selected-account fixture %q missing context", raw)
	}
	if spec.conn < 0 {
		return selectedAccountInitFixtureSpec{}, fmt.Errorf("selected-account fixture %q has negative conn", raw)
	}
	if spec.name == "" {
		spec.name = fmt.Sprintf("configured-selected-account-%s-context-%d", filepath.Base(spec.source), spec.context)
	}
	return spec, nil
}

func configuredSelectedAccountFixturesForRequest(req SelectedAccountRequest, ordinal int, payload []byte) (selectedAccountConfiguredFixtures, error) {
	raw := strings.TrimSpace(os.Getenv(selectedAccountInitFixturesEnv))
	if raw == "" {
		return selectedAccountConfiguredFixtures{}, nil
	}
	specs, err := parseSelectedAccountInitFixtureSpecs(raw)
	if err != nil {
		return selectedAccountConfiguredFixtures{}, err
	}
	var out selectedAccountConfiguredFixtures
	for _, spec := range specs {
		if !selectedAccountInitFixtureSpecMatches(spec, req, ordinal) {
			continue
		}
		if spec.mode == "silent" {
			out.silent = true
			continue
		}
		fixture, err := loadSelectedAccountBurstFixture(selectedAccountBurstDef{
			name:    spec.name,
			source:  spec.source,
			conn:    spec.conn,
			context: spec.context,
		})
		if err != nil {
			return selectedAccountConfiguredFixtures{}, err
		}
		fixture.Responses = filterSelectedAccountResponses(fixture.Responses, spec.rowKinds)
		if len(fixture.Responses) == 0 {
			slog.Debug("v2 selected-account configured fixture produced no rows",
				"fixture", spec.name,
				"source", spec.source,
				"context", spec.context,
			)
			continue
		}
		switch spec.mode {
		case "prepend":
			out.prepend = append(out.prepend, fixture)
		case "replace":
			out.replace = append(out.replace, fixture)
		default:
			out.append = append(out.append, fixture)
		}
		_ = payload
	}
	return out, nil
}

func selectedAccountInitFixtureSpecMatches(spec selectedAccountInitFixtureSpec, req SelectedAccountRequest, ordinal int) bool {
	if spec.kind != nil && *spec.kind != req.Kind {
		return false
	}
	if spec.ordinal != nil && *spec.ordinal != ordinal {
		return false
	}
	if spec.bodyLen != nil && *spec.bodyLen != len(req.Body) {
		return false
	}
	if spec.trailer != nil && *spec.trailer != req.Trailer {
		return false
	}
	return true
}

func filterSelectedAccountResponses(responses []SelectedAccountResponse, rowKinds map[SelectedAccountKind]bool) []SelectedAccountResponse {
	if len(rowKinds) == 0 {
		out := make([]SelectedAccountResponse, len(responses))
		copy(out, responses)
		return out
	}
	out := make([]SelectedAccountResponse, 0, len(responses))
	for _, response := range responses {
		if rowKinds[response.RowKind] {
			out = append(out, response)
		}
	}
	return out
}

func selectedAccountConfiguredFixtureNames(fixtures ...[]SelectedAccountBurstFixture) []string {
	var out []string
	for _, group := range fixtures {
		for _, fixture := range group {
			out = append(out, fixture.Name)
		}
	}
	return out
}
