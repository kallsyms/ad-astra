package bap

const (
	selectedAccountPeerRecordLen = 60
	patrolPlainsActivityIndex    = int16(92)
)

func allZeroBytes(data []byte) bool {
	for _, b := range data {
		if b != 0 {
			return false
		}
	}
	return true
}
