package bap

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

const (
	moonDarkBeyondFixtureSource = "captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl"
	marsExclusionFixtureSource  = "captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl"
)

const warlockPostCreateFixtureSource = "captures/ps3/traffic/20260528-235641/decrypted/decrypted_bap.jsonl"

type SelectedAccountBurstFixture struct {
	Name                   string
	SourcePath             string
	ConnIndex              int
	RequestContext         uint32
	RequestKind            SelectedAccountKind
	RequestBodyLen         int
	CapturedToken          [8]byte
	CapturedRequestPayload []byte
	Responses              []SelectedAccountResponse
	CapturedFrameOrder     int
}

type selectedAccountBurstDef struct {
	name               string
	source             string
	conn               int
	context            uint32
	frameOrder         int
	responseFrameOrder int
}

var selectedAccountFixtureDefs = map[string]selectedAccountBurstDef{}

type selectedAccountBurstCacheEntry struct {
	fixture SelectedAccountBurstFixture
	ok      bool
	err     error
}

var selectedAccountFixtureCache = struct {
	sync.RWMutex
	entries map[string]selectedAccountBurstCacheEntry
}{
	entries: make(map[string]selectedAccountBurstCacheEntry),
}

// Remaining mission dispatchers use this validation until their migration.
// No captured telemetry values or report sizes participate in admission.

func LoadSelectedAccountBurstFixture(name string) (SelectedAccountBurstFixture, bool, error) {
	selectedAccountFixtureCache.RLock()
	cached, cachedOK := selectedAccountFixtureCache.entries[name]
	selectedAccountFixtureCache.RUnlock()
	if cachedOK {
		return cloneSelectedAccountBurstFixture(cached.fixture), cached.ok, cached.err
	}

	def, ok := selectedAccountFixtureDefs[name]
	if !ok {
		return SelectedAccountBurstFixture{}, false, fmt.Errorf("unknown selected-account fixture %q", name)
	}
	fixture, err := loadSelectedAccountBurstFixture(def)
	entry := selectedAccountBurstCacheEntry{fixture: fixture, ok: true, err: err}
	if err != nil {
		if os.IsNotExist(err) {
			entry = selectedAccountBurstCacheEntry{ok: false}
		} else {
			entry.ok = false
		}
	}
	selectedAccountFixtureCache.Lock()
	if existing, ok := selectedAccountFixtureCache.entries[name]; ok {
		entry = existing
	} else {
		selectedAccountFixtureCache.entries[name] = entry
	}
	selectedAccountFixtureCache.Unlock()
	return cloneSelectedAccountBurstFixture(entry.fixture), entry.ok, entry.err
}

func cloneSelectedAccountBurstFixture(fixture SelectedAccountBurstFixture) SelectedAccountBurstFixture {
	fixture.CapturedRequestPayload = append([]byte(nil), fixture.CapturedRequestPayload...)
	if len(fixture.Responses) > 0 {
		responses := make([]SelectedAccountResponse, len(fixture.Responses))
		copy(responses, fixture.Responses)
		for i := range responses {
			responses[i].Body = append([]byte(nil), responses[i].Body...)
		}
		fixture.Responses = responses
	}
	return fixture
}

func loadSelectedAccountBurstFixture(def selectedAccountBurstDef) (SelectedAccountBurstFixture, error) {
	path, err := resolveRepoRelativePath(def.source)
	if err != nil {
		return SelectedAccountBurstFixture{}, err
	}
	file, err := os.Open(path)
	if err != nil {
		return SelectedAccountBurstFixture{}, err
	}
	defer file.Close()

	var fixture SelectedAccountBurstFixture
	var collecting bool
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 8*1024*1024)
	for lineNo := 1; scanner.Scan(); lineNo++ {
		row, err := parseFixtureFrame(scanner.Bytes())
		if err != nil {
			return SelectedAccountBurstFixture{}, fmt.Errorf("%s:%d: %w", def.source, lineNo, err)
		}
		if row.Kind != "bap_frame" {
			continue
		}
		if collecting {
			if row.ID == int(MsgSelectedAccountReq) {
				request, err := ParseSelectedAccountRequest(row.Payload)
				if err != nil {
					return SelectedAccountBurstFixture{}, fmt.Errorf("%s:%d selected-account request: %w", def.source, lineNo, err)
				}
				// Activity sockets share one capture stream and their requests can
				// interleave. Only the next request for this fixture's service
				// token terminates its response burst; a request from the other
				// activity socket must not hide later same-token responses.
				if request.ServiceToken == fixture.CapturedToken &&
					(def.responseFrameOrder == 0 || row.FrameOrder >= def.responseFrameOrder) {
					break
				}
				continue
			}
			if row.ID != int(MsgSelectedAccountResp) {
				continue
			}
			response, err := ParseSelectedAccountResponse(row.Payload)
			if err != nil {
				return SelectedAccountBurstFixture{}, fmt.Errorf("%s:%d selected-account response: %w", def.source, lineNo, err)
			}
			// Hardware can interleave responses for the first activity socket
			// while a later world-socket request is pending. A fixture burst is
			// scoped to the service token captured on its request; otherwise the
			// world continuation accidentally absorbs rows from the other socket.
			if response.ServiceToken != fixture.CapturedToken {
				continue
			}
			if def.responseFrameOrder > 0 && row.FrameOrder < def.responseFrameOrder {
				continue
			}
			response.Context = row.Context
			fixture.Responses = append(fixture.Responses, response)
			continue
		}
		if def.frameOrder > 0 {
			if row.FrameOrder != def.frameOrder {
				continue
			}
		} else if row.ConnIndex != def.conn || row.Context != def.context {
			continue
		}
		if row.ID != int(MsgSelectedAccountReq) || row.Context != def.context {
			continue
		}
		request, err := ParseSelectedAccountRequest(row.Payload)
		if err != nil {
			return SelectedAccountBurstFixture{}, fmt.Errorf("%s:%d selected-account request: %w", def.source, lineNo, err)
		}
		fixture = SelectedAccountBurstFixture{
			Name:                   def.name,
			SourcePath:             def.source,
			ConnIndex:              def.conn,
			RequestContext:         def.context,
			RequestKind:            request.Kind,
			RequestBodyLen:         len(request.Body),
			CapturedToken:          request.ServiceToken,
			CapturedRequestPayload: append([]byte(nil), row.Payload...),
			CapturedFrameOrder:     row.FrameOrder,
		}
		collecting = true
	}
	if err := scanner.Err(); err != nil {
		return SelectedAccountBurstFixture{}, err
	}
	if fixture.Name == "" {
		return SelectedAccountBurstFixture{}, fmt.Errorf("selected-account fixture %q context %d not found in %s", def.name, def.context, def.source)
	}
	return fixture, nil
}

type fixtureFrameRow struct {
	HasConnIndex bool
	Kind         string
	ConnIndex    int
	ID           int
	Context      uint32
	FrameOrder   int
	Payload      []byte
}

func parseFixtureFrame(line []byte) (fixtureFrameRow, error) {
	var raw struct {
		Kind       string `json:"kind"`
		ConnIndex  *int   `json:"conn_index"`
		ID         int    `json:"id"`
		Context    uint32 `json:"context"`
		FrameOrder int    `json:"frame_order"`
		PayloadHex string `json:"payload_hex"`
	}
	if err := json.Unmarshal(line, &raw); err != nil {
		return fixtureFrameRow{}, err
	}
	var payload []byte
	if raw.PayloadHex != "" {
		decoded, err := hex.DecodeString(raw.PayloadHex)
		if err != nil {
			return fixtureFrameRow{}, err
		}
		payload = decoded
	}
	conn := 0
	if raw.ConnIndex != nil {
		conn = *raw.ConnIndex
	}
	return fixtureFrameRow{
		HasConnIndex: raw.ConnIndex != nil,
		Kind:         raw.Kind,
		ConnIndex:    conn,
		ID:           raw.ID,
		Context:      raw.Context,
		FrameOrder:   raw.FrameOrder,
		Payload:      payload,
	}, nil
}

// Legacy selected-account/mission capture discovery. R1/R8–R13 must retire
// this helper after their serving loaders are removed. Resource generation
// and offline demo export never use repository discovery.
func resolveRepoRelativePath(path string) (string, error) {
	if filepath.IsAbs(path) {
		return path, nil
	}
	if _, err := os.Stat(path); err == nil {
		return path, nil
	} else if !os.IsNotExist(err) {
		return "", err
	}
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		candidate := filepath.Join(dir, path)
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		} else if !os.IsNotExist(err) {
			return "", err
		}
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return candidate, os.ErrNotExist
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return path, os.ErrNotExist
		}
		dir = parent
	}
}

// The join result embeds the complete native join schema, which may have
// variable optional profile fields. Replace the typed object and serialize it;
// a byte-prefix copy would overwrite result bits when the join is unaligned.
