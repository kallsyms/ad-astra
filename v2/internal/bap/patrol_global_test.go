package bap

import (
	"bytes"
	"testing"
)

func TestPatrolMothyardsGlobalMatchesPatrolIdentity(t *testing.T) {
	f := loadSelectedAccountBurstFixtureForTest(t, "mothyards-host-state")
	var source []byte
	for _, r := range f.Responses {
		if r.RowKind == SAGlobalActivityState {
			source = r.Body
		}
	}
	before := append([]byte(nil), source...)
	got, err := patrolMothyardsGlobal(source, true)
	if err != nil {
		t.Fatal(err)
	}
	if !isCapturedPatrolDeltasGlobalActivityState(got) {
		t.Fatal("projected host does not match the independently captured Patrol descriptor layout and identity")
	}
	if !bytes.Equal(source, before) || readMSBUintBits(got, patrolCarrierWorldserverTimeBit, 64) != readMSBUintBits(source, patrolCarrierWorldserverTimeBit, 64) {
		t.Fatal("projection mutated source or clock")
	}
	prepared, err := patrolMothyardsGlobal(source, false)
	if err != nil {
		t.Fatal(err)
	}
	if readMSBUintBits(prepared, globalActivityInsertionPointBit, 10) != readMSBUintBits(source, globalActivityInsertionPointBit, 10) {
		t.Fatal("preparation changed insertion before crossing")
	}
	if _, err := patrolMothyardsGlobal(source[:100], true); err == nil {
		t.Fatal("accepted truncated descriptor")
	}
}
