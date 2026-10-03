//go:build offlineaudit

package bap

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"
)

type admissionCaptureStream struct {
	Join       SelectedAccountJoin
	Request    SelectedAccountRequest
	JoinFrame  int
	Host       *SelectedAccountJoinResult
	HostFrame  int
	Director   *auditInputFrame
	Global     *GlobalActivityState
	Membership map[string]any
	Sensors    []map[string]any
	Kinds      []SelectedAccountKind
}

func auditSelectionForIndex(index int16) (DirectorSelection, bool) {
	for _, selection := range []DirectorSelection{towerActivity, guardianActivity, cityArrivalActivity, restorationActivity, darkWithinActivity, warmindActivity, moonDarkBeyondActivity, venusIshtarActivity, marsExclusionZoneActivity, cosmodromePatrolActivity, devilsLairActivity} {
		definition, err := activityGlobalDefinition(selection)
		if err == nil && definition.ActivityIndex == index {
			return selection, true
		}
	}
	return DirectorSelection{}, false
}

func auditMembership(body []byte) map[string]any {
	membership, ok := decodeTowerMembership(body)
	if !ok {
		return map[string]any{"error": "invalid membership"}
	}
	players := []map[string]any{}
	for slot, group := range membership.Slots {
		if len(group.Identity) != 40 {
			continue
		}
		identity, err := ParseSelectedAccountJoinIdentity(group.Identity)
		if err != nil {
			return map[string]any{"error": err.Error()}
		}
		if identity.CharacterKey != 0 || identity.AccountKey != 0 {
			players = append(players, map[string]any{"slot": slot, "identity": identity})
		}
	}
	return map[string]any{"revision": membership.Revision, "groups": membership.Groups, "masks": membership.Counters, "players": players, "owner": membership.Owner}
}

// This corpus diagnostic labels direct initialization separately from actual
// dispatch. Reference global state selects a comparator; no reference state is
// imported into its DB, authority, clocks, roster, or mission model.
func TestOfflineDestinationAdmissionCorpus(t *testing.T) {
	list, err := os.ReadFile(os.Getenv("D1_ADMISSION_CORPUS"))
	if err != nil {
		t.Fatal(err)
	}
	out, err := os.Create(os.Getenv("D1_ADMISSION_CORPUS_OUTPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	encoder := json.NewEncoder(out)
	for _, path := range strings.Fields(string(list)) {
		file, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		scanner := bufio.NewScanner(file)
		scanner.Buffer(make([]byte, 65536), 16<<20)
		streams := map[int]*admissionCaptureStream{}
		connection := -1
		var director *auditInputFrame
		hash := sha256.New()
		for scanner.Scan() {
			hash.Write(scanner.Bytes())
			hash.Write([]byte{'\n'})
			var frame auditInputFrame
			if err := json.Unmarshal(scanner.Bytes(), &frame); err != nil {
				t.Fatal(err)
			}
			if frame.Kind == "bap_connection" {
				connection++
			}
			if frame.Kind != "bap_frame" {
				continue
			}
			conn := connection
			if frame.Connection != nil {
				conn = *frame.Connection
			}
			payload, err := hex.DecodeString(frame.PayloadHex)
			if err != nil {
				t.Fatal(err)
			}
			if frame.Direction == "client_to_server" && frame.ID == MsgDirectorActivityReq {
				req, err := ParseDirectorActivityRequest(payload)
				if err == nil && req.Subtype == DirectorActivitySubtypeDirectorSelection {
					copy := frame
					director = &copy
				}
			}
			if frame.Direction == "client_to_server" && frame.ID == MsgSelectedAccountReq && streams[conn] == nil {
				req, err := ParseSelectedAccountRequest(payload)
				if err != nil {
					t.Fatal(err)
				}
				if req.Kind != SAJoinRequest {
					continue
				}
				_, join, err := ParseSelectedAccountJoinRequest(payload)
				if err != nil {
					t.Fatal(err)
				}
				streams[conn] = &admissionCaptureStream{Join: join, Request: req, JoinFrame: frame.Order, Director: director}
			}
			stream := streams[conn]
			if stream == nil || frame.Direction != "server_to_client" || frame.ID != MsgSelectedAccountResp {
				continue
			}
			response, err := ParseSelectedAccountResponse(payload)
			if err != nil {
				t.Fatal(err)
			}
			if len(stream.Kinds) < 24 {
				stream.Kinds = append(stream.Kinds, response.RowKind)
			}
			switch response.RowKind {
			case 0x04:
				if stream.Host == nil {
					host, err := ParseSelectedAccountJoinResult(response.Body)
					if err != nil {
						t.Fatal(err)
					}
					stream.Host, stream.HostFrame = &host, frame.Order
				}
			case SAGlobalActivityState:
				if stream.Global == nil {
					global, err := ParseGlobalActivityState(response.Body)
					if err != nil {
						t.Fatal(err)
					}
					stream.Global = &global
				}
			case SAReplicateMembership:
				if stream.Membership == nil {
					stream.Membership = auditMembership(response.Body)
				}
			case SASensorAuthUpdate:
				if len(stream.Sensors) < 4 {
					stream.Sensors = append(stream.Sensors, map[string]any{"frame": frame.Order, "payload_hex": frame.PayloadHex, "stream": auditSensorStream(response.Body)})
				}
			}
		}
		if err := scanner.Err(); err != nil {
			t.Fatal(err)
		}
		file.Close()
		connections := make([]int, 0, len(streams))
		for connection := range streams {
			connections = append(connections, connection)
		}
		sort.Ints(connections)
		for _, connection := range connections {
			stream := streams[connection]
			row := map[string]any{"source": path, "sha256": fmt.Sprintf("%x", hash.Sum(nil)), "connection": connection, "join_frame": stream.JoinFrame, "join": stream.Join, "reference_host": stream.Host, "host_frame": stream.HostFrame, "reference_global": stream.Global, "reference_membership": stream.Membership, "reference_sensors": stream.Sensors, "reference_kinds": stream.Kinds}
			if stream.Director != nil {
				row["preceding_director_frame"] = stream.Director.Order
			}
			if stream.Global != nil {
				selection, supported := auditSelectionForIndex(stream.Global.ActiveActivityIndex)
				row["supported"] = supported
				if supported {
					definition, _ := activityGlobalDefinition(selection)
					role := SelectedAccountPrimaryStream
					if definition.WorldChecksum != definition.PrimaryChecksum && stream.Global.ResourceChecksum == definition.WorldChecksum {
						role = SelectedAccountCurrentWorldStream
					}
					row["inferred_role"] = role
					row["role_basis"] = "S01 primary/world resource checksum; current versus target-world role not distinguished here"
					row["selection"] = selection
					if stream.Director != nil {
						payload, _ := hex.DecodeString(stream.Director.PayloadHex)
						director, err := ParseDirectorActivityRequest(payload)
						row["preceding_director_matches"] = err == nil && directorSelectionMatches(director.SelectionRaw, selection)
					}
					s := &Session{role: "activity", resourceJoinRole: role}
					generated, err := s.admitSelectedAccountCore(context.Background(), stream.Request, selection)
					if err != nil {
						row["generation_error"] = err.Error()
					} else {
						row["generated_initial"] = auditSensorStream(generated[1].Body)
						row["generated_membership"] = auditMembership(generated[3].Body)
						published, err := s.publishSelectedAccountCore(stream.Request)
						if err != nil {
							row["publication_error"] = err.Error()
						} else {
							sensors := []map[string]any{}
							for _, response := range published {
								if response.RowKind == SASensorAuthUpdate {
									sensors = append(sensors, auditSensorStream(response.Body))
								}
							}
							row["generated_publication"] = sensors
						}
					}
				}
			}
			if err := encoder.Encode(row); err != nil {
				t.Fatal(err)
			}
		}
	}
}
