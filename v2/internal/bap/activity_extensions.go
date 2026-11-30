package bap

import "reflect"

// activityExtensions holds typed per-activity state without adding bespoke
// mission fields to shared runtime or admission structs.
//
// Callers synchronize access under the owning struct's lock:
//   - selectedAccountCore.extensions is protected by Session.mu (and never
//     copied across replacement cores, so each fresh admission starts empty).
//   - activityInstance.extensions is protected by activityInstance.mu.
type activityExtensions struct {
	values map[reflect.Type]any
}

func getActivityExtension[T any](e *activityExtensions) *T {
	if e == nil || e.values == nil {
		return nil
	}
	v, ok := e.values[reflect.TypeFor[T]()]
	if !ok {
		return nil
	}
	typed, _ := v.(*T)
	return typed
}

func setActivityExtension[T any](e *activityExtensions, value *T) {
	if e == nil {
		return
	}
	key := reflect.TypeFor[T]()
	if value == nil {
		delete(e.values, key)
		return
	}
	if e.values == nil {
		e.values = make(map[reflect.Type]any)
	}
	e.values[key] = value
}

func clearActivityExtension[T any](e *activityExtensions) {
	if e == nil || e.values == nil {
		return
	}
	delete(e.values, reflect.TypeFor[T]())
}
