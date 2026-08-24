// Package console exposes the HTTP API and the embedded control pages.
package console

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"predmain/internal/alert"
	"predmain/internal/audit"
	"predmain/internal/device"
	"predmain/internal/feature"
	"predmain/internal/model"
	"predmain/internal/ns"
	"predmain/internal/plan"
	"predmain/internal/quota"
	"predmain/internal/sensor"
	"predmain/internal/store"
	"predmain/internal/trend"
)

// Server wires every manager behind the HTTP layer.
type Server struct {
	namespace  *ns.Manager
	lines      *ns.Registry
	devices    *device.Manager
	sensors    *sensor.Manager
	windows    *feature.WindowManager
	features   *feature.Extractor
	aggregator *feature.Aggregator
	models     *model.Manager
	trend      *trend.Manager
	filter     *trend.Filter
	alerts     *alert.Engine
	plans      *plan.Advisor
	quota      *quota.Manager
	audit      *audit.Recorder
	store      *store.Store
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func queryString(r *http.Request, key string) string {
	return r.URL.Query().Get(key)
}

func queryInt(r *http.Request, key string, fallback int) int {
	value, err := strconv.Atoi(r.URL.Query().Get(key))
	if err != nil {
		return fallback
	}
	return value
}

func (s *Server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "predmain"})
}

func (s *Server) handleNSList(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"lines":     s.lines.ListLines(),
		"workshops": s.lines.ListWorkshops(),
	})
}

func (s *Server) handleDevicesList(w http.ResponseWriter, r *http.Request) {
	lineID := queryString(r, "line")
	if lineID == "" {
		writeJSON(w, http.StatusOK, s.devices.List())
		return
	}
	writeJSON(w, http.StatusOK, s.devices.ListByLine(lineID))
}

func (s *Server) handleDeviceGet(w http.ResponseWriter, r *http.Request) {
	id := queryString(r, "id")
	dev, err := s.devices.Get(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, dev)
}

func (s *Server) handleDeviceRegister(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Name   string `json:"name"`
		LineID string `json:"line_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	dev, err := s.devices.Register(payload.Name, payload.LineID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, dev)
}

func (s *Server) handleDeviceRecover(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		DeviceID string `json:"device_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.devices.Recover(payload.DeviceID); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	_ = s.audit.Recovery(payload.DeviceID)
	writeJSON(w, http.StatusOK, map[string]string{"status": "recovered"})
}

func (s *Server) handleDeviceCalibrate(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		DeviceID string `json:"device_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.devices.Calibrate(payload.DeviceID); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	_ = s.audit.Calibration(payload.DeviceID)
	writeJSON(w, http.StatusOK, map[string]string{"status": "calibrated"})
}

func (s *Server) handleSensorAttach(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		DeviceID string  `json:"device_id"`
		Rate     float64 `json:"rate"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	sensor, err := s.sensors.Attach(payload.DeviceID, payload.Rate)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	_ = s.devices.SetSensor(payload.DeviceID, sensor.ID)
	writeJSON(w, http.StatusCreated, sensor)
}

func (s *Server) handleSensorSample(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		DeviceID string  `json:"device_id"`
		Value    float64 `json:"value"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	reading, err := s.sensors.Sample(payload.DeviceID, payload.Value, time.Now().UTC())
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, reading)
}

func (s *Server) handleCycleComplete(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		DeviceID string `json:"device_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	info, err := s.sensors.CompleteCycle(payload.DeviceID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	_ = s.audit.SamplingCycle(payload.DeviceID, info.Number)
	writeJSON(w, http.StatusOK, info)
}

func (s *Server) handleRateSwitch(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		DeviceID string  `json:"device_id"`
		Rate     float64 `json:"rate"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.sensors.SwitchRate(payload.DeviceID, payload.Rate); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "rate_switched"})
}

func (s *Server) handleFeatureExtract(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		DeviceID string `json:"device_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	features, err := s.features.Extract(payload.DeviceID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, features)
}

func (s *Server) handleFeaturesList(w http.ResponseWriter, r *http.Request) {
	deviceID := queryString(r, "device")
	rows, err := s.store.LoadFeatures(deviceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, rows)
}

func (s *Server) handleFeaturePreview(w http.ResponseWriter, r *http.Request) {
	deviceID := queryString(r, "device")
	raw, err := s.aggregator.RawSeries(deviceID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"device":   deviceID,
		"raw":      raw,
		"filtered": s.filter.RemoveSpikes(raw),
	})
}

func (s *Server) handleWindowGet(w http.ResponseWriter, r *http.Request) {
	deviceID := queryString(r, "device")
	if err := s.windows.Sync(deviceID); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	state, err := s.windows.Window(deviceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"device":    deviceID,
		"cycle":     state.Cycle,
		"boundary":  state.Boundary,
		"rate":      state.Rate,
		"readings":  len(state.Readings),
		"watermark": s.windows.Watermark(deviceID),
	})
}

func (s *Server) handleModelPublish(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Version      string    `json:"version"`
		Coefficients []float64 `json:"coefficients"`
		Bias         float64   `json:"bias"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	mod, err := s.models.Publish(payload.Version, payload.Coefficients, payload.Bias)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	_ = s.audit.ModelPublished(mod.Version)
	writeJSON(w, http.StatusCreated, mod)
}

func (s *Server) handleModelsList(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"models":       s.models.ListModels(),
		"active":       s.models.ActiveVersion(),
		"alert_status": s.alerts.Status(),
	})
}

func (s *Server) handleRetrainStart(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Version      string    `json:"version"`
		Coefficients []float64 `json:"coefficients"`
		Bias         float64   `json:"bias"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	run, err := s.models.StartRetrain(payload.Version, payload.Coefficients, payload.Bias)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusAccepted, run)
}

func (s *Server) handleRetrainComplete(w http.ResponseWriter, r *http.Request) {
	run := s.models.Training()
	if run == nil {
		writeError(w, http.StatusNotFound, "no training run in progress")
		return
	}
	if err := s.models.CompleteRetrain(run); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, run)
}

func (s *Server) handleTrendGet(w http.ResponseWriter, r *http.Request) {
	deviceID := queryString(r, "device")
	current, hasCurrent := s.trend.Current(deviceID)
	snapshot, hasSnapshot := s.trend.Snapshot(deviceID)
	baseline, hasBaseline := s.trend.BaselineStats(deviceID)
	writeJSON(w, http.StatusOK, map[string]any{
		"device":   deviceID,
		"current":  ifHas(current, hasCurrent),
		"snapshot": ifHas(snapshot, hasSnapshot),
		"baseline": ifHas(baseline, hasBaseline),
		"history":  s.trend.History(deviceID),
		"points":   s.trend.Points(deviceID),
	})
}

func (s *Server) handleTrendRefresh(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		DeviceID string `json:"device_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	point, keep, err := s.trend.Refresh(payload.DeviceID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	_ = s.audit.TrendRefresh(payload.DeviceID)
	writeJSON(w, http.StatusOK, map[string]any{"point": point, "kept": keep})
}

func (s *Server) handleAlertsList(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"alerts":     s.alerts.Alerts(),
		"rules":      s.alerts.Rules(),
		"suppressed": s.alerts.Suppressor().Snapshot(queryString(r, "device")),
		"levels":     s.alerts.Escalator().Level(queryString(r, "device")),
	})
}

func (s *Server) handleAlertEvaluate(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		DeviceID string    `json:"device_id"`
		Features []float64 `json:"features"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	evaluation, err := s.alerts.Evaluate(payload.DeviceID, payload.Features)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if evaluation.Raised {
		_ = s.audit.AlarmRaised(payload.DeviceID, evaluation.RuleID)
	}
	writeJSON(w, http.StatusOK, evaluation)
}

func (s *Server) handleAlertResolve(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		DeviceID string `json:"device_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	s.alerts.Resolve(payload.DeviceID)
	_ = s.audit.AlarmRecovered(payload.DeviceID)
	writeJSON(w, http.StatusOK, map[string]string{"status": "resolved"})
}

func (s *Server) handlePlanAdvise(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		DeviceID string `json:"device_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	advice, err := s.plans.Advise(payload.DeviceID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	_ = s.audit.PlanCreated(payload.DeviceID)
	writeJSON(w, http.StatusOK, advice)
}

func (s *Server) handlePlansList(w http.ResponseWriter, r *http.Request) {
	deviceID := queryString(r, "device")
	writeJSON(w, http.StatusOK, map[string]any{
		"history":  s.plans.History(deviceID),
		"schedule": s.plans.Schedule(deviceID, queryInt(r, "horizon", 30)),
	})
}

func (s *Server) handleQuotaGet(w http.ResponseWriter, r *http.Request) {
	scope := queryString(r, "scope")
	if scope == "" {
		scopes := s.lines.Scopes()
		states := make([]quota.CycleState, 0, len(scopes))
		for _, item := range scopes {
			state, err := s.quota.State(item)
			if err == nil {
				states = append(states, state)
			}
		}
		writeJSON(w, http.StatusOK, states)
		return
	}
	state, err := s.quota.State(scope)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, state)
}

func (s *Server) handleQuotaRollover(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Scope string `json:"scope"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	state, err := s.quota.Rollover(payload.Scope)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	_ = s.audit.QuotaRollover(payload.Scope)
	writeJSON(w, http.StatusOK, state)
}

func (s *Server) handleAuditList(w http.ResponseWriter, r *http.Request) {
	deviceID := queryString(r, "device")
	if deviceID == "" {
		writeJSON(w, http.StatusOK, s.audit.Recent(queryInt(r, "limit", 200)))
		return
	}
	writeJSON(w, http.StatusOK, s.audit.ByDevice(deviceID))
}

func (s *Server) handleRefreshPipeline(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		DeviceID string `json:"device_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	result, err := s.refreshDevice(payload.DeviceID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func ifHas[T any](value T, ok bool) any {
	if !ok {
		return nil
	}
	return value
}
