package bap

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// FrameTracer writes plaintext BAP frames in the decrypted capture JSONL shape
// used by tools/diff_bap_*.py. It is diagnostic-only and safe to share across
// the main and activity BAP listeners.
type FrameTracer struct {
	mu        sync.Mutex
	file      *os.File
	dir       string
	connFiles map[int]*os.File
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

type traceEvent struct {
	Kind      string         `json:"kind"`
	Event     string         `json:"event"`
	SessionID string         `json:"session_id,omitempty"`
	ConnIndex int            `json:"conn_index,omitempty"`
	FrameTS   float64        `json:"frame_ts"`
	Attrs     map[string]any `json:"attrs,omitempty"`
}

func NewFrameTracer(path string) (*FrameTracer, error) {
	if path == "" {
		return nil, nil
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return nil, err
	}
	return &FrameTracer{file: file, dir: filepath.Dir(path), connFiles: make(map[int]*os.File)}, nil
}

func (t *FrameTracer) Close() error {
	if t == nil {
		return nil
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.file == nil {
		return nil
	}
	var firstErr error
	for index, file := range t.connFiles {
		if err := file.Close(); err != nil && firstErr == nil {
			firstErr = fmt.Errorf("close connection trace %d: %w", index, err)
		}
	}
	if err := t.file.Close(); err != nil && firstErr == nil {
		firstErr = err
	}
	t.file = nil
	clear(t.connFiles)
	return firstErr
}

func (t *FrameTracer) RecordConnection(client, server string) int {
	if t == nil {
		return -1
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.file == nil {
		return -1
	}
	index := t.nextConn
	t.nextConn++
	record := traceConnection{
		Kind:   "bap_connection",
		Client: client,
		Server: server,
	}
	t.writeLocked(t.file, record)
	if t.dir != "" {
		path := filepath.Join(t.dir, fmt.Sprintf("connection-%03d.bap.jsonl", index))
		file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
		if err == nil {
			t.connFiles[index] = file
			t.writeLocked(file, record)
		} else {
			t.writeLocked(t.file, traceEvent{
				Kind:    "trace_error",
				Event:   "open_connection_trace",
				FrameTS: float64(time.Now().UnixNano()) / 1e9,
				Attrs: map[string]any{
					"conn_index": index,
					"path":       path,
					"err":        err.Error(),
				},
			})
		}
	}
	return index
}

func (t *FrameTracer) RecordFrame(connIndex int, direction string, frameKind int, msgID uint16, context uint32, payload []byte) {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.file == nil {
		return
	}
	order := t.nextOrder
	t.nextOrder++
	record := traceFrame{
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
	}
	t.writeLocked(t.file, record)
	if connFile := t.connFiles[connIndex]; connFile != nil {
		t.writeLocked(connFile, record)
	}
}

func (t *FrameTracer) RecordEvent(kind string, event string, sessionID string, connIndex int, attrs map[string]any) {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.file == nil {
		return
	}
	record := traceEvent{
		Kind:      kind,
		Event:     event,
		SessionID: sessionID,
		ConnIndex: connIndex,
		FrameTS:   float64(time.Now().UnixNano()) / 1e9,
		Attrs:     attrs,
	}
	t.writeLocked(t.file, record)
	if connFile := t.connFiles[connIndex]; connFile != nil {
		t.writeLocked(connFile, record)
	}
}

func (t *FrameTracer) writeLocked(file *os.File, record any) {
	data, err := json.Marshal(record)
	if err != nil {
		_, _ = fmt.Fprintf(file, `{"kind":"trace_error","err":%q}`+"\n", err.Error())
		return
	}
	_, _ = file.Write(append(data, '\n'))
}

// RetireConnection releases the live handle without discarding its diagnostic
// file. Later asynchronous events can still be recorded in the aggregate trace.
func (t *FrameTracer) RetireConnection(index int) error {
	if t == nil {
		return nil
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	file := t.connFiles[index]
	delete(t.connFiles, index)
	if file == nil {
		return nil
	}
	return file.Close()
}
