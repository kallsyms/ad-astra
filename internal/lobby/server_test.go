package lobby

import (
	"encoding/binary"
	"testing"
)

func TestServerHeaderAckFrameCarriesParserPaddingByte(t *testing.T) {
	got := serverHeaderAck("")
	if len(got) != 26 {
		t.Fatalf("serverHeaderAck length = %d, want 26", len(got))
	}
	if binary.LittleEndian.Uint32(got[:4]) != 22 {
		t.Fatalf("frame length prefix = %d, want 22", binary.LittleEndian.Uint32(got[:4]))
	}
	if got[4] != 0xab {
		t.Fatalf("frame marker = %#x, want 0xab", got[4])
	}
	if got[5] != 0x81 {
		t.Fatalf("frame type = %#x, want 0x81", got[5])
	}
	if binary.LittleEndian.Uint32(got[6:10]) != 210 {
		t.Fatalf("selected protocol = %d, want 210", binary.LittleEndian.Uint32(got[6:10]))
	}
}

func TestServerHeaderAckRawDiagnosticMode(t *testing.T) {
	got := serverHeaderAck("raw")
	if len(got) != 20 {
		t.Fatalf("raw serverHeaderAck length = %d, want 20", len(got))
	}
	if binary.LittleEndian.Uint32(got[:4]) != 210 {
		t.Fatalf("raw selected protocol = %d, want 210", binary.LittleEndian.Uint32(got[:4]))
	}
}

func TestServerAuthDoneFrame(t *testing.T) {
	responseID := [8]byte{1, 2, 3, 4, 5, 6, 7, 8}
	got := serverAuthDone(responseID)
	if len(got) != 14 {
		t.Fatalf("serverAuthDone length = %d, want 14", len(got))
	}
	if binary.LittleEndian.Uint32(got[:4]) != 10 {
		t.Fatalf("frame length prefix = %d, want 10", binary.LittleEndian.Uint32(got[:4]))
	}
	if got[4] != 0xab || got[5] != 0x83 {
		t.Fatalf("frame header = %x, want ab83", got[4:6])
	}
	if string(got[6:]) != string(responseID[:]) {
		t.Fatalf("response id = %x, want %x", got[6:], responseID)
	}
}

func TestLobbyReadyPayload(t *testing.T) {
	got := lobbyReadyPayload(1)
	want := []byte{0x0a, 1, 0, 0, 0, 0, 0, 0, 0}
	if string(got) != string(want) {
		t.Fatalf("lobbyReadyPayload = %x, want %x", got, want)
	}
}

func TestTaskCompletionPayloadEmptyResultSet(t *testing.T) {
	got := taskCompletionPayload(1, 0)
	want := []byte{
		1, 0, 0, 0, 0, 0, 0, 0,
		0x08, 0, 0, 0, 0,
	}
	if string(got) != string(want) {
		t.Fatalf("taskCompletionPayload = %x, want %x", got, want)
	}
}

func TestTaskCompletionPayloadWithResultCount(t *testing.T) {
	got := taskCompletionPayload(2, 3)
	want := []byte{
		2, 0, 0, 0, 0, 0, 0, 0,
		0x08, 3, 0, 0, 0,
	}
	if string(got) != string(want) {
		t.Fatalf("taskCompletionPayload = %x, want %x", got, want)
	}
}

func TestTaskCompletionPayloadWithBody(t *testing.T) {
	got := taskCompletionPayloadWithBody(2, 0, []byte{0xaa, 0xbb})
	want := []byte{
		2, 0, 0, 0, 0, 0, 0, 0,
		0x08, 0, 0, 0, 0,
		0xaa, 0xbb,
	}
	if string(got) != string(want) {
		t.Fatalf("taskCompletionPayloadWithBody = %x, want %x", got, want)
	}
}

func TestHoldOpenServiceTask(t *testing.T) {
	if !holdOpenServiceTask(0x8a, 9, true, 0, -1) {
		t.Fatal("expected service 0x8a task 9 to be held open")
	}
	if holdOpenServiceTask(0x8a, 8, true, 0, -1) || holdOpenServiceTask(0x04, 9, true, 0, -1) {
		t.Fatal("only service 0x8a task 9 should be held open")
	}
	if holdOpenServiceTask(0x8a, 9, false, 0, -1) {
		t.Fatal("character-list hold flag should disable the hold-open behavior")
	}
	if holdOpenServiceTask(0x8a, 9, false, 0, 1) {
		t.Fatal("completion limit should allow the first character-list task through")
	}
	if !holdOpenServiceTask(0x8a, 9, false, 1, 1) {
		t.Fatal("completion limit should hold subsequent character-list tasks")
	}
}

func TestShouldLogHeldCharacterListTask(t *testing.T) {
	for _, count := range []int{1, 2, 3, 4, 5, 1000, 2000} {
		if !shouldLogHeldCharacterListTask(count) {
			t.Fatalf("count %d should be logged", count)
		}
	}
	for _, count := range []int{6, 999, 1001} {
		if shouldLogHeldCharacterListTask(count) {
			t.Fatalf("count %d should be suppressed", count)
		}
	}
}

func TestServiceTaskResultTask1(t *testing.T) {
	count, body := serviceTaskResult(0x8a, 1)
	if count != 1 {
		t.Fatalf("result count = %d, want 1", count)
	}
	want := []byte{
		0x08, 0, 0, 0, 0,
		0x13, 0x08, 8, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 1,
	}
	if string(body) != string(want) {
		t.Fatalf("serviceTaskResult body = %x, want %x", body, want)
	}
}

func TestServiceTaskResultDefaultEmpty(t *testing.T) {
	count, body := serviceTaskResult(0x8a, 9)
	if count != 0 || body != nil {
		t.Fatalf("serviceTaskResult = (%d, %x), want empty result set", count, body)
	}
}

func TestParsePostAuthRecords(t *testing.T) {
	got, err := ParsePostAuthRecords("3:0801000000, 0x05:0000000000000001")
	if err != nil {
		t.Fatalf("ParsePostAuthRecords err = %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("record count = %d, want 2", len(got))
	}
	if got[0].MessageType != 3 || string(got[0].Payload) != string([]byte{0x08, 1, 0, 0, 0}) {
		t.Fatalf("record 0 = %+v payload %x", got[0], got[0].Payload)
	}
	if got[1].MessageType != 5 || string(got[1].Payload) != string([]byte{0, 0, 0, 0, 0, 0, 0, 1}) {
		t.Fatalf("record 1 = %+v payload %x", got[1], got[1].Payload)
	}
}

func TestPostAuthPushPayloadModes(t *testing.T) {
	got, name, ok, err := postAuthPushPayload("event-ab-empty", "")
	if err != nil {
		t.Fatalf("postAuthPushPayload err = %v", err)
	}
	if !ok || name != "event-ab-empty" {
		t.Fatalf("postAuthPushPayload mode = %q ok %v", name, ok)
	}
	if want := []byte{0x08, 0xab, 0x00, 0x00, 0x00}; string(got) != string(want) {
		t.Fatalf("postAuthPushPayload = %x, want %x", got, want)
	}

	got, name, ok, err = postAuthPushPayload("", "08ab000000")
	if err != nil {
		t.Fatalf("postAuthPushPayload hex err = %v", err)
	}
	if !ok || name != "hex" {
		t.Fatalf("postAuthPushPayload hex mode = %q ok %v", name, ok)
	}
	if want := []byte{0x08, 0xab, 0, 0, 0}; string(got) != string(want) {
		t.Fatalf("postAuthPushPayload hex = %x, want %x", got, want)
	}

	got, name, ok, err = postAuthPushPayload("event-1e-zero", "")
	if err != nil {
		t.Fatalf("postAuthPushPayload event-1e-zero err = %v", err)
	}
	if !ok || name != "event-1e-zero" {
		t.Fatalf("postAuthPushPayload event-1e-zero mode = %q ok %v", name, ok)
	}
	if want := []byte{
		0x08, 0x1e, 0, 0, 0,
		0x0a, 0, 0, 0, 0, 0, 0, 0, 0,
		0x08, 0, 0, 0, 0,
		0x09, 0, 0, 0, 0, 0, 0, 0, 0,
	}; string(got) != string(want) {
		t.Fatalf("postAuthPushPayload event-1e-zero = %x, want %x", got, want)
	}
}
