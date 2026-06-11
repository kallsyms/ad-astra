package bap

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
)

// FrameTracer writes plaintext BAP frames in the decrypted capture JSONL shape
// used by tools/diff_bap_*.py. It is diagnostic-only and safe to share across
// the main and activity BAP listeners.
type FrameTracer struct {
	mu        sync.Mutex
	file      *os.File
	nextConn  int
	nextOrder int64
}

type traceConnection struct {
	Kind   string `json:"kind"`
	Client string `json:"client"`
	Server string `json:"server"`
}

type traceFrame struct {
	Kind        string  `json:"kind"`
	Direction   string  `json:"direction"`
	FrameKind   int     `json:"frame_kind"`
	ID          int     `json:"id"`
	Context     uint32  `json:"context"`
	PayloadHex  string  `json:"payload_hex"`
	FrameTS     float64 `json:"frame_ts"`
	FrameOrder  int64   `json:"frame_order"`
	ConnIndex   int     `json:"conn_index"`
	FrameOffset int64   `json:"frame_offset"`
}

func NewFrameTracer(path string) (*FrameTracer, error) {
	if path == "" {
		return nil, nil
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return nil, err
	}
	return &FrameTracer{file: file}, nil
}

func (t *FrameTracer) Close() error {
	if t == nil || t.file == nil {
		return nil
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.file.Close()
}

func (t *FrameTracer) RecordConnection(client, server string) int {
	if t == nil || t.file == nil {
		return -1
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	index := t.nextConn
	t.nextConn++
	t.writeLocked(traceConnection{
		Kind:   "bap_connection",
		Client: client,
		Server: server,
	})
	return index
}

func (t *FrameTracer) RecordFrame(connIndex int, direction string, frameKind int, msgID uint16, context uint32, payload []byte) {
	if t == nil || t.file == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	order := t.nextOrder
	t.nextOrder++
	t.writeLocked(traceFrame{
		Kind:        "bap_frame",
		Direction:   direction,
		FrameKind:   frameKind,
		ID:          int(msgID),
		Context:     context,
		PayloadHex:  hex.EncodeToString(payload),
		FrameTS:     float64(time.Now().UnixNano()) / 1e9,
		FrameOrder:  order,
		ConnIndex:   connIndex,
		FrameOffset: order,
	})
}

func (t *FrameTracer) writeLocked(record any) {
	data, err := json.Marshal(record)
	if err != nil {
		_, _ = fmt.Fprintf(t.file, `{"kind":"trace_error","err":%q}`+"\n", err.Error())
		return
	}
	_, _ = t.file.Write(append(data, '\n'))
}
