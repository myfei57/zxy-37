package feature

import (
	"math"
	"time"
)

// Point is the window aggregate consumed by the trend pipeline.
type Point struct {
	DeviceID   string
	Window     int
	Mean       float64
	Peak       float64
	SpikeCount int
	At         time.Time
}

// Aggregator computes window aggregates from raw reading series.
type Aggregator struct {
	windows *WindowManager
}

// NewAggregator creates a window aggregator.
func NewAggregator(windows *WindowManager) *Aggregator {
	return &Aggregator{windows: windows}
}

// Aggregate computes the aggregate of the current device window over the raw
// series, so transient shocks remain visible in the peak and spike count.
func (a *Aggregator) Aggregate(deviceID string) (Point, error) {
	values, err := a.RawSeries(deviceID)
	if err != nil {
		return Point{}, err
	}
	return a.AggregateSeries(deviceID, values)
}

// RawSeries returns the raw values of the current device window after the
// calibration watermark.
func (a *Aggregator) RawSeries(deviceID string) ([]float64, error) {
	if err := a.windows.Sync(deviceID); err != nil {
		return nil, err
	}
	state, err := a.windows.Window(deviceID)
	if err != nil {
		return nil, err
	}
	watermark := a.windows.Watermark(deviceID)
	values := make([]float64, 0, len(state.Readings))
	for _, reading := range state.Readings {
		if reading.Seq <= watermark {
			continue
		}
		values = append(values, reading.Value)
	}
	return values, nil
}

// AggregateSeries computes the aggregate of an explicit value series.
func (a *Aggregator) AggregateSeries(deviceID string, values []float64) (Point, error) {
	if len(values) == 0 {
		return Point{DeviceID: deviceID}, nil
	}
	sum := 0.0
	peak := 0.0
	for _, v := range values {
		sum += v
		if v > peak {
			peak = v
		}
	}
	mean := sum / float64(len(values))
	state, _ := a.windows.Window(deviceID)
	return Point{
		DeviceID:   deviceID,
		Window:     state.Cycle,
		Mean:       mean,
		Peak:       peak,
		SpikeCount: countSpikes(values, mean),
		At:         time.Now().UTC(),
	}, nil
}

// countSpikes marks values that deviate from the window mean by a large
// factor as transient shocks.
func countSpikes(values []float64, mean float64) int {
	if mean == 0 {
		return 0
	}
	spikes := 0
	for _, v := range values {
		if math.Abs(v-mean) > mean*3 {
			spikes++
		}
	}
	return spikes
}
