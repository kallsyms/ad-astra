package bap

// Native point modules bind a named F44 to a map and a world position.
// Travel objectives can display a point in the outgoing map while the
// progression trigger watches for arrival in the next map.
func roiCampaignNavPoint(registry uint32, index int16, mapBubble int32, position [3]float32) *ObjectiveWaypoint {
	return &ObjectiveWaypoint{
		Kind: 8, Source: nullSensorReference(), MapBubble: mapBubble, Position: position,
		Target: SensorReference{Registry: registry, Family: 44, Index: index},
	}
}
