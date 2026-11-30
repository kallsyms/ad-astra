package bap

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

func TestTowerMembershipRetailRoundTrip(t *testing.T) {
	t.Parallel()
	f, err := os.Open("../../../captures/ps3/analysis/20260913-multiplayer/tower-admission.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	scan := bufio.NewScanner(f)
	scan.Buffer(make([]byte, 4096), 1<<20)
	count := 0
	for scan.Scan() {
		var row struct {
			ID    int    `json:"id"`
			Hex   string `json:"payload_hex"`
			Order int    `json:"frame_order"`
		}
		if err := json.Unmarshal(scan.Bytes(), &row); err != nil {
			t.Fatal(err)
		}
		if row.ID != 9 {
			continue
		}
		b, err := hex.DecodeString(row.Hex)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := ParseSelectedAccountResponse(b)
		if err != nil {
			t.Fatal(err)
		}
		if resp.RowKind != SAReplicateMembership {
			continue
		}
		m, ok := decodeTowerMembership(resp.Body)
		if !ok {
			t.Fatalf("decode frame %d len %d", row.Order, len(resp.Body))
		}
		if !bytes.Equal(resp.Body, m.marshal()) {
			t.Fatalf("round trip frame %d", row.Order)
		}
		count++
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
	if count < 10 {
		t.Fatalf("only %d memberships", count)
	}
}

func TestTowerReservationRetailIdentity(t *testing.T) {
	t.Parallel()
	f, err := os.Open("../../../captures/ps3/analysis/20260913-multiplayer/peer-reservation.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	scan := bufio.NewScanner(f)
	scan.Buffer(nil, 1<<20)
	var identities [][]byte
	var membership towerMembership
	for scan.Scan() {
		var r struct {
			ID  int    `json:"id"`
			Hex string `json:"payload_hex"`
		}
		if err := json.Unmarshal(scan.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
		b, err := hex.DecodeString(r.Hex)
		if err != nil {
			t.Fatal(err)
		}
		if r.ID == 8 {
			req, err := ParseSelectedAccountRequest(b)
			if err != nil {
				t.Fatal(err)
			}
			if req.Kind != SARequestPeerReservation {
				continue
			}
			_, data, _ := selectedAccountSchemaBody(req)
			seq, ids, ok := decodeTowerReservations(data)
			if !ok || seq != 1 {
				t.Fatal("reservation decoding", seq, ok)
			}
			identities = ids
		} else if r.ID == 9 {
			resp, err := ParseSelectedAccountResponse(b)
			if err != nil {
				t.Fatal(err)
			}
			if resp.RowKind != SAReplicateMembership {
				continue
			}
			var ok bool
			membership, ok = decodeTowerMembership(resp.Body)
			if !ok {
				t.Fatal("membership decoding")
			}
		}
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
	if len(identities) != 1 || !bytes.Equal(identities[0], membership.Slots[1].Identity) {
		t.Fatal("retail did not mirror reserved identity")
	}
	if membership.Counters[1] == nil || *membership.Counters[1] != 3 {
		t.Fatal("missing slot reservation bit")
	}
	for _, bad := range [][]byte{nil, {0, 0, 0, 1, 0}, {0, 0, 0, 1, 0xff}, identities[0]} {
		if _, _, ok := decodeTowerReservations(bad); ok {
			t.Fatal("accepted malformed reservation")
		}
	}
}

func TestTowerEntityPoolDisjointAndAtomic(t *testing.T) {
	t.Parallel()
	a := &towerInstance{}
	first, err := a.allocateEntities(nil, [3]int{351, 0, 0})
	if err != nil {
		t.Fatal(err)
	}
	second, err := a.allocateEntities(nil, [3]int{100, 0, 0})
	if err != nil {
		t.Fatal(err)
	}
	third, err := a.allocateEntities(nil, [3]int{251, 0, 0})
	if err != nil {
		t.Fatal(err)
	}
	for i := range first {
		if first[i]&second[i] != 0 || first[i]&third[i] != 0 || second[i]&third[i] != 0 {
			t.Fatal("clients share an entity ID")
		}
	}
	before := a.allocated
	if _, err := a.allocateEntities(nil, [3]int{4096, 1, 1}); err == nil {
		t.Fatal("overallocated")
	}
	if a.allocated != before {
		t.Fatal("failed allocation partially changed the pool")
	}
	if _, err := a.allocateEntities(nil, [3]int{0, 4096, 4096}); err != nil {
		t.Fatal(err)
	}
}

func TestTowerMembershipRetailDisconnectReason(t *testing.T) {
	t.Parallel()
	// captures/ps3/traffic/20260609-154432, frame 2819: slot 2 is
	// terminated with native reason 6 (biased wire value 7).
	body, _ := hex.DecodeString("8000031900000003805c00000000000000")
	m, ok := decodeTowerMembership(body)
	if !ok || m.Slots[2].DisconnectReason == nil || *m.Slots[2].DisconnectReason != towerDisconnectRemoved {
		t.Fatal("missing retail peer termination")
	}
	if !bytes.Equal(body, m.marshal()) {
		t.Fatal("termination changed on encoding")
	}
	// Reusing a terminated reservation must explicitly clear the old reason.
	identity := make([]byte, 40)
	identity[0] = 1
	m.Slots[1].DisconnectReason = m.Slots[2].DisconnectReason
	delta, err := reserveTowerPeers(m, 0, [][]byte{identity})
	if err != nil {
		t.Fatal(err)
	}
	mergeTowerMembership(&m, delta)
	if m.Slots[1].DisconnectReason == nil || *m.Slots[1].DisconnectReason != towerDisconnectNone {
		t.Fatal("new reservation retained termination reason")
	}
}
