package audit

import "fmt"

// SamplingCycle records the completion of one sampling cycle.
func (r *Recorder) SamplingCycle(deviceID string, cycle int) error {
	return r.Record("sampling_cycle", deviceID, fmt.Sprintf("采样周期 %d 完成", cycle))
}

// ScoreRecorded records one health score evaluation.
func (r *Recorder) ScoreRecorded(deviceID, version string, value float64) error {
	return r.Record("score", deviceID, fmt.Sprintf("模型 %s 评分 %.2f", version, value))
}

// AlarmRaised records a raised alarm.
func (r *Recorder) AlarmRaised(deviceID, ruleID string) error {
	return r.Record("alarm", deviceID, fmt.Sprintf("规则 %s 触发告警", ruleID))
}

// AlarmRecovered records that alarms of a device were resolved.
func (r *Recorder) AlarmRecovered(deviceID string) error {
	return r.Record("alarm_recover", deviceID, "告警恢复")
}

// Calibration records a device calibration.
func (r *Recorder) Calibration(deviceID string) error {
	return r.Record("calibration", deviceID, "设备校准完成")
}

// Recovery records a device recovery.
func (r *Recorder) Recovery(deviceID string) error {
	return r.Record("recovery", deviceID, "设备恢复上线")
}

// QuotaRollover records a quota cycle rollover.
func (r *Recorder) QuotaRollover(scope string) error {
	return r.Record("quota_rollover", "", fmt.Sprintf("配额周期滚动 %s", scope))
}

// ModelPublished records a model publish.
func (r *Recorder) ModelPublished(version string) error {
	return r.Record("model_publish", "", fmt.Sprintf("模型 %s 发布", version))
}

// TrendRefresh records a trend window refresh.
func (r *Recorder) TrendRefresh(deviceID string) error {
	return r.Record("trend_refresh", deviceID, "趋势窗口刷新")
}

// PlanCreated records a maintenance plan advice.
func (r *Recorder) PlanCreated(deviceID string) error {
	return r.Record("plan", deviceID, "维护计划建议生成")
}
