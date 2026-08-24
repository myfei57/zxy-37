package console

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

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

// NewServer wires every manager into the console server.
func NewServer(
	namespace *ns.Manager,
	lines *ns.Registry,
	devices *device.Manager,
	sensors *sensor.Manager,
	windows *feature.WindowManager,
	features *feature.Extractor,
	aggregator *feature.Aggregator,
	models *model.Manager,
	trendMgr *trend.Manager,
	filter *trend.Filter,
	alerts *alert.Engine,
	plans *plan.Advisor,
	quotaMgr *quota.Manager,
	auditRec *audit.Recorder,
	st *store.Store,
) *Server {
	return &Server{
		namespace:  namespace,
		lines:      lines,
		devices:    devices,
		sensors:    sensors,
		windows:    windows,
		features:   features,
		aggregator: aggregator,
		models:     models,
		trend:      trendMgr,
		filter:     filter,
		alerts:     alerts,
		plans:      plans,
		quota:      quotaMgr,
		audit:      auditRec,
		store:      st,
	}
}

// Router builds the chi router with every API and page route.
func (s *Server) Router() chi.Router {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/healthz", s.handleHealthz)
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/devices", http.StatusFound)
	})

	r.Get("/devices", s.handlePage("devices"))
	r.Get("/features", s.handlePage("features"))
	r.Get("/models", s.handlePage("models"))
	r.Get("/alerts", s.handlePage("alerts"))

	r.Route("/api", func(api chi.Router) {
		api.Get("/ns", s.handleNSList)
		api.Get("/devices", s.handleDevicesList)
		api.Get("/device", s.handleDeviceGet)
		api.Post("/devices", s.handleDeviceRegister)
		api.Post("/devices/recover", s.handleDeviceRecover)
		api.Post("/devices/calibrate", s.handleDeviceCalibrate)
		api.Post("/sensors/attach", s.handleSensorAttach)
		api.Post("/sensors/sample", s.handleSensorSample)
		api.Post("/sensors/cycle/complete", s.handleCycleComplete)
		api.Post("/sensors/rate", s.handleRateSwitch)
		api.Get("/sensors", func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, http.StatusOK, s.sensors.ListSensors())
		})
		api.Post("/features/extract", s.handleFeatureExtract)
		api.Get("/features", s.handleFeaturesList)
		api.Get("/features/preview", s.handleFeaturePreview)
		api.Get("/windows", s.handleWindowGet)
		api.Post("/models/publish", s.handleModelPublish)
		api.Get("/models", s.handleModelsList)
		api.Post("/models/retrain/start", s.handleRetrainStart)
		api.Post("/models/retrain/complete", s.handleRetrainComplete)
		api.Get("/trend", s.handleTrendGet)
		api.Post("/trend/refresh", s.handleTrendRefresh)
		api.Get("/alerts", s.handleAlertsList)
		api.Post("/alerts/evaluate", s.handleAlertEvaluate)
		api.Post("/alerts/resolve", s.handleAlertResolve)
		api.Post("/plans/advise", s.handlePlanAdvise)
		api.Get("/plans", s.handlePlansList)
		api.Get("/quota", s.handleQuotaGet)
		api.Post("/quota/rollover", s.handleQuotaRollover)
		api.Get("/audit", s.handleAuditList)
		api.Post("/refresh", s.handleRefreshPipeline)
	})
	return r
}

// refreshDevice runs the sampling-to-plan pipeline for one device and returns
// the combined result of every stage.
func (s *Server) refreshDevice(deviceID string) (map[string]any, error) {
	features, err := s.features.Extract(deviceID)
	if err != nil {
		return nil, err
	}
	vector := []float64{features.RMS, features.Peak}
	score, err := s.models.Score(vector)
	if err != nil {
		return nil, err
	}
	s.trend.Update(deviceID, trend.Score{
		DeviceID: deviceID,
		Value:    score.Value,
		Version:  score.Version,
		At:       time.Now().UTC(),
	})
	_ = s.audit.ScoreRecorded(deviceID, score.Version, score.Value)

	evaluation, err := s.alerts.Evaluate(deviceID, vector)
	if err != nil {
		return nil, err
	}
	if evaluation.Raised {
		_ = s.devices.MarkAlert(deviceID)
		_ = s.audit.AlarmRaised(deviceID, evaluation.RuleID)
	}

	advice, err := s.plans.Advise(deviceID)
	if err != nil {
		return nil, err
	}
	_ = s.audit.PlanCreated(deviceID)

	_, keep, err := s.trend.Refresh(deviceID)
	if err != nil {
		return nil, err
	}
	_ = s.audit.TrendRefresh(deviceID)

	return map[string]any{
		"features":   features,
		"score":      score,
		"evaluation": evaluation,
		"advice":     advice,
		"trend_kept": keep,
	}, nil
}

// RefreshDevice runs the sampling-to-plan pipeline and is exposed so the
// runtime entry can seed live content.
func (s *Server) RefreshDevice(deviceID string) (map[string]any, error) {
	return s.refreshDevice(deviceID)
}

// Start runs the HTTP server on the given address.
func (s *Server) Start(addr string) error {
	return http.ListenAndServe(addr, s.Router())
}
