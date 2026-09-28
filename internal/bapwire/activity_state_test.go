package bapwire

import "testing"

func TestActivityStateRejectsWrongNativeShape(t *testing.T) {
	direct := (ActivityStateIPv4{ActivityStateCommon: ActivityStateCommon{Report: ActivityStateReport{PeerKeyLength: 36}}}).Marshal()
	mode16 := (ActivityStateMode16{ActivityStateCommon: ActivityStateCommon{Report: ActivityStateReport{PeerKeyLength: 36}}}).Marshal()
	for _, bad := range [][]byte{nil, direct[:115], append(append([]byte(nil), direct...), 0), mode16} {
		if _, err := ParseActivityStateIPv4(bad); err == nil {
			t.Fatal("accepted wrong mode-4 shape")
		}
	}
	for _, bad := range [][]byte{nil, mode16[:127], append(append([]byte(nil), mode16...), 0), direct} {
		if _, err := ParseActivityStateMode16(bad); err == nil {
			t.Fatal("accepted wrong mode-16 shape")
		}
	}
	direct[25] = 35
	if _, err := ParseActivityStateIPv4(direct); err == nil {
		t.Fatal("accepted wrong native peer-key size")
	}
}
