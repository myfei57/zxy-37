package plan

import "time"

// Advice is one persisted maintenance recommendation.
type Advice struct {
	ID       string    `json:"id"`
	DeviceID string    `json:"device_id"`
	Urgency  string    `json:"urgency"`
	Action   string    `json:"action"`
	Score    float64   `json:"score"`
	At       time.Time `json:"at"`
}

// History returns every persisted advice of a device.
func (a *Advisor) History(deviceID string) []Advice {
	if a.store == nil {
		return nil
	}
	rows, err := a.store.LoadPlans(deviceID)
	if err != nil {
		return nil
	}
	out := make([]Advice, 0, len(rows))
	for _, row := range rows {
		out = append(out, Advice{
			ID:       row.ID,
			DeviceID: row.DeviceID,
			Urgency:  row.Urgency,
			Action:   row.Action,
			Score:    row.Score,
			At:       row.CreatedAt,
		})
	}
	return out
}
