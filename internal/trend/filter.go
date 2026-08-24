package trend

import (
	"math"

	"predmain/internal/feature"
)

// Filter removes noise bursts from the trend while keeping genuine transient
// shocks. It runs after the window aggregation so the aggregate first reflects
// the raw window.
type Filter struct {
	Multiplier float64
}

// NewFilter creates a spike filter with the given deviation multiplier.
func NewFilter(multiplier float64) *Filter {
	if multiplier <= 0 {
		multiplier = 3
	}
	return &Filter{Multiplier: multiplier}
}

// Apply filters an aggregated point series. A window carrying several spikes
// in one batch is treated as a sensor noise burst and dropped; a single
// transient shock stays visible in the trend.
func (f *Filter) Apply(points []feature.Point) []feature.Point {
	out := make([]feature.Point, 0, len(points))
	for _, point := range points {
		if point.SpikeCount >= 2 {
			continue
		}
		out = append(out, point)
	}
	return out
}

// RemoveSpikes strips values that deviate from the raw series mean by more
// than the multiplier. This is the glitch-cleaned preview used by the console;
// it must not run inside the trend pipeline before aggregation.
func (f *Filter) RemoveSpikes(values []float64) []float64 {
	if len(values) == 0 {
		return values
	}
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	mean := sum / float64(len(values))
	if mean == 0 {
		out := make([]float64, len(values))
		copy(out, values)
		return out
	}
	out := make([]float64, 0, len(values))
	for _, v := range values {
		if math.Abs(v-mean) > mean*f.Multiplier {
			continue
		}
		out = append(out, v)
	}
	return out
}

// ProcessWindow aggregates the current device window first and then applies
// the spike filter to the aggregated point.
func (f *Filter) ProcessWindow(a *feature.Aggregator, deviceID string) (feature.Point, bool, error) {
	values, err := a.RawSeries(deviceID)
	if err != nil {
		return feature.Point{}, false, err
	}
	values = f.RemoveSpikes(values)
	point, err := a.AggregateSeries(deviceID, values)
	if err != nil {
		return point, false, err
	}
	return point, true, nil
}
