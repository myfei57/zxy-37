package feature

import (
	"errors"
	"math"
	"sync"
	"time"

	"github.com/google/uuid"

	"predmain/internal/store"
)

// QuotaGate reserves feature quota before a batch is accepted.
type QuotaGate interface {
	ReserveFeature(deviceID string, amount int) error
}

// Features is one extracted feature batch of a device window.
type Features struct {
	DeviceID    string    `json:"device_id"`
	Window      int       `json:"window"`
	RMS         float64   `json:"rms"`
	Peak        float64   `json:"peak"`
	SampleRate  float64   `json:"sample_rate"`
	Count       int       `json:"count"`
	SpanSeconds float64   `json:"span_seconds"`
	Normalized  bool      `json:"normalized"`
	At          time.Time `json:"at"`
}

// Extractor computes feature batches from device windows.
type Extractor struct {
	windows    *WindowManager
	normalizer *Normalizer
	quota      QuotaGate
	store      *store.Store
	mu         sync.Mutex
}

// NewExtractor creates a feature extractor.
func NewExtractor(windows *WindowManager, normalizer *Normalizer, quota QuotaGate, st *store.Store) *Extractor {
	return &Extractor{
		windows:    windows,
		normalizer: normalizer,
		quota:      quota,
		store:      st,
	}
}

// Extract computes the feature batch of the current sampling cycle.
func (e *Extractor) Extract(deviceID string) (Features, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.windows.Sync(deviceID); err != nil {
		return Features{}, err
	}
	state, err := e.windows.Window(deviceID)
	if err != nil {
		return Features{}, err
	}
	watermark := e.windows.Watermark(deviceID)
	values := make([]float64, 0, len(state.Readings))
	for _, reading := range state.Readings {
		if reading.Seq <= watermark {
			continue
		}
		values = append(values, reading.Value)
	}
	if len(values) == 0 {
		return Features{}, errors.New("feature: empty window")
	}
	if e.quota != nil {
		if err := e.quota.ReserveFeature(deviceID, len(values)); err != nil {
			return Features{}, err
		}
	}
	rms := computeRMS(values)
	peak := computePeak(values)
	_, ok := e.normalizer.Normalize(deviceID, values)
	features := Features{
		DeviceID:    deviceID,
		Window:      state.Cycle,
		RMS:         rms,
		Peak:        peak,
		SampleRate:  state.Rate,
		Count:       len(values),
		SpanSeconds: float64(len(values)) / state.Rate,
		Normalized:  ok,
		At:          time.Now().UTC(),
	}
	e.normalizer.Observe(deviceID, values)
	if e.store != nil {
		rec := store.FeatureRecord{
			ID:         uuid.NewString(),
			DeviceID:   deviceID,
			Window:     state.Cycle,
			RMS:        rms,
			Peak:       peak,
			SampleRate: state.Rate,
			Count:      len(values),
			Normalized: ok,
			At:         features.At,
		}
		if err := e.store.SaveFeature(rec); err != nil {
			return Features{}, err
		}
	}
	return features, nil
}

func computeRMS(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range values {
		sum += v * v
	}
	return math.Sqrt(sum / float64(len(values)))
}

func computePeak(values []float64) float64 {
	peak := 0.0
	for _, v := range values {
		if v > peak {
			peak = v
		}
	}
	return peak
}
