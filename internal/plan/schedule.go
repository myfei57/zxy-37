package plan

import "sort"

// PlannedAction is one maintenance task planned for a device.
type PlannedAction struct {
	DeviceID  string `json:"device_id"`
	Priority  int    `json:"priority"`
	DueInDays int    `json:"due_in_days"`
	Action    string `json:"action"`
}

// Schedule plans maintenance actions for the next horizon days based on the
// recent trend scores.
func (a *Advisor) Schedule(deviceID string, horizonDays int) []PlannedAction {
	if horizonDays <= 0 {
		horizonDays = 30
	}
	scores := a.trends.Recent(deviceID, 10)
	if len(scores) == 0 {
		return []PlannedAction{{
			DeviceID:  deviceID,
			Priority:  5,
			DueInDays: horizonDays,
			Action:    "建立趋势基线后重新排程",
		}}
	}
	latest := scores[len(scores)-1].Value
	actions := []PlannedAction{
		{
			DeviceID:  deviceID,
			Priority:  priorityFor(latest),
			DueInDays: dueInDays(latest),
			Action:    ActionFor(latest),
		},
	}
	sort.Slice(actions, func(i, j int) bool {
		return actions[i].Priority < actions[j].Priority
	})
	return actions
}

func priorityFor(score float64) int {
	switch {
	case score < 30:
		return 1
	case score < 60:
		return 2
	default:
		return 5
	}
}

func dueInDays(score float64) int {
	switch {
	case score < 30:
		return 0
	case score < 60:
		return 14
	default:
		return 30
	}
}
