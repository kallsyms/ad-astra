package bap

// Bootstrap replay may retain an equal sequence; transition batches allocate
// a fresh sequence even when the captured sequence equals the live watermark.
// These are existing caller policies, not a claim about retail retransmission.
type sensorSequencePolicy uint8

const (
	retainEqualSensorSequence sensorSequencePolicy = iota
	advanceEqualSensorSequence
)

// rebaseSensorSequence copies only a changed body. The caller owns when the
// returned sequence becomes its live watermark (preparation or final send).
func rebaseSensorSequence(response SelectedAccountResponse, current uint32, policy sensorSequencePolicy) (SelectedAccountResponse, uint32, bool) {
	body := response.Body
	if response.RowKind != SASensorAuthUpdate || len(body) < 6 || body[1]&0x80 != 0 {
		return response, current, false
	}
	sequence := uint32(readMSBUintBits(body, 9, 32))
	if sequence < current || sequence == current && policy == advanceEqualSensorSequence {
		sequence = current + 1
		response.Body = append([]byte(nil), body...)
		writeMSBUintBits(response.Body, 9, 32, uint64(sequence))
		return response, sequence, true
	}
	return response, sequence, false
}
