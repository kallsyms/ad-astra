package bap

import (
	"bufio"
	"fmt"
	"os"
	"sync"
	"time"
)

const towerBubbleCaptureSource = "captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl"

// Entity serializers are not yet modeled. Keep the initial full scene for each
// destination; never replay the recording's membership,
// authority masks, service token, or envelope contexts as a transition script.
var towerBubbleSensors struct {
	sync.Once
	rows map[int]SelectedAccountResponse
	err  error
}

func towerBubbleSensorSnapshot(index int32, token [8]byte) ([]byte, error) {
	frame := 0
	switch index {
	case 24:
		// Reacquisition starts from the initial scene. The later return frame
		// 1410 includes retained recording state and can fail clean live returns.
		frame = 917
	case 16:
		frame = 1110
	default:
		return nil, fmt.Errorf("no captured Tower sensor snapshot for bubble %d", index)
	}
	towerBubbleSensors.Do(func() {
		towerBubbleSensors.rows = make(map[int]SelectedAccountResponse)
		path, err := resolveRepoRelativePath(towerBubbleCaptureSource)
		if err != nil {
			towerBubbleSensors.err = err
			return
		}
		f, err := os.Open(path)
		if err != nil {
			towerBubbleSensors.err = err
			return
		}
		defer f.Close()
		scanner := bufio.NewScanner(f)
		scanner.Buffer(make([]byte, 4096), 4<<20)
		for scanner.Scan() {
			row, err := parseFixtureFrame(scanner.Bytes())
			if err != nil {
				towerBubbleSensors.err = err
				return
			}
			if row.ID != int(MsgSelectedAccountResp) || (row.FrameOrder != 917 && row.FrameOrder != 1110) {
				continue
			}
			resp, err := ParseSelectedAccountResponse(row.Payload)
			if err != nil {
				towerBubbleSensors.err = err
				return
			}
			if resp.RowKind == SASensorAuthUpdate && len(resp.Body) > 9000 {
				towerBubbleSensors.rows[row.FrameOrder] = resp
			}
		}
		towerBubbleSensors.err = scanner.Err()
	})
	if towerBubbleSensors.err != nil {
		return nil, towerBubbleSensors.err
	}
	resp, ok := towerBubbleSensors.rows[frame]
	if !ok {
		return nil, fmt.Errorf("Tower sensor frame %d missing from %s", frame, towerBubbleCaptureSource)
	}
	return rewriteSelectedAccountTokenBytes(append([]byte(nil), resp.Body...), resp.ServiceToken[:], token[:]), nil
}

// 0x1d9440 reads an 8-bit replication epoch, an optional authority-map bit,
// then a 32-bit sensor sequence. These snapshots omit the optional map, so
// the sequence starts at bit 9. The entity stream following it stays opaque.
func (b *towerBubbleState) sensorResponse(token [8]byte, body []byte) SelectedAccountResponse {
	body = append([]byte(nil), body...)
	if len(body) >= 6 && body[1]&0x80 == 0 {
		body[0] = b.sensorEpoch
		b.advanceSensorClock(time.Now())
		b.sensorSequence++
		writeMSBUintBits(body, 9, 32, uint64(b.sensorSequence))
	}
	return b.response(token, SASensorAuthUpdate, body)
}

// Native Dark Within S05 frame429 ->1796 spans136.409seconds: the
// authoritative sequence is also a10Hz simulation clock. Sparse transport
// updates must not slow it to one tick per outgoing packet.
func (b *towerBubbleState) advanceSensorClock(now time.Time) {
	if b.sensorClockAt.IsZero() || now.Before(b.sensorClockAt) {
		return
	}
	ticks := uint64(now.Sub(b.sensorClockAt) / (100 * time.Millisecond))
	frame := uint64(b.sensorClockFrame) + ticks
	if frame < 0xffffffff && frame > uint64(b.sensorSequence) {
		b.sensorSequence = uint32(frame)
	}
}
