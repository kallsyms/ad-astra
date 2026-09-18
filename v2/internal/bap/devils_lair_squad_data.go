package bap

// devilsSquadStateData is called only after the adapter's existing owned-role,
// scene-key, sequence and native-field7 admission. Field3 is sparse: absence
// must not become zero or a fabricated population observation.
func devilsSquadStateData(scene string, epoch float64, name string, r StorySenseRecord) map[string]any {
	data := map[string]any{"scene": scene, "epoch": epoch, "name": name, "sequence": r.Sequence, "state": r.NativeFields[7]}
	if count, present := r.NativeFields[3]; present {
		data["memberCount"] = count
	}
	return data
}
