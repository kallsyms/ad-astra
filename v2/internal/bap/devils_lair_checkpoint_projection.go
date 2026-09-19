package bap

// Called under a.mu while draining the checkpoint's retry command. The pending
// delivery owns this generated player snapshot, so a retry cannot accidentally
// project newer admission data or the capture's previous character level.
func (c *devilsCheckpointSession) projectRetryPlayer(body []byte) ([]byte, error) {
	p := c.pending
	if p == nil || !p.wireDone || p.resumePlayer == nil {
		return body, nil
	}
	for _, action := range p.plan.Actions {
		if action.Retry != nil {
			return devilsCheckpointProjectPlayer(body, *p.resumePlayer)
		}
	}
	return body, nil
}
