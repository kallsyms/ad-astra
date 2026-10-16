package game

import "testing"

// A failed handler rebinds a clean VM. If that rebind also fails, the next
// event must not be marked seen without any handler running; once the
// script binds again, the same event identity still applies.
func TestFailedRebindDoesNotConsumeLaterEvents(t *testing.T) {
	source := `(function(ctx) {
		ctx.on("fail", function() { throw new Error("handler failure"); });
		ctx.on("count", function() { ctx.state.count = (ctx.state.count || 0) + 1; });
	})`
	runtime, err := OpenDefinition(t.Context(), t.Name(), "owner", Definition{Activity: "rebind-test", Source: source}, nil)
	if err != nil {
		t.Fatal(err)
	}
	runtime.source = "(" // the rebind after the handler failure cannot compile
	if err := runtime.Dispatch(t.Context(), Event{ID: "fail", Type: "fail"}); err == nil {
		t.Fatal("handler failure was not reported")
	}
	if err := runtime.Dispatch(t.Context(), Event{ID: "count-1", Type: "count"}); err == nil {
		t.Fatal("event accepted without a bound script")
	}
	runtime.source = source
	if err := runtime.Dispatch(t.Context(), Event{ID: "count-1", Type: "count"}); err != nil {
		t.Fatal(err)
	}
	if count := runtime.Snapshot().State["count"]; count != float64(1) {
		t.Fatal("event was lost while the script was unbound", count)
	}
}
