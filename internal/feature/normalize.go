package feature

import (
	"math"
	"sync"
)

// NormStats is a running mean/variance accumulator for one device.
type NormStats struct {
	Mean  float64
	M2    float64
	Count float64
}

// Normalizer keeps per-device normalization statistics.
type Normalizer struct {
	stats map[string]*NormStats
	mu    sync.Mutex
}

// NewNormalizer creates an empty normalizer.
func NewNormalizer() *Normalizer {
	return &Normalizer{stats: make(map[string]*NormStats)}
}

// Observe folds a feature batch into the running statistics.
func (n *Normalizer) Observe(deviceID string, values []float64) {
	n.mu.Lock()
	defer n.mu.Unlock()
	st := n.stats[deviceID]
	if st == nil {
		st = &NormStats{}
		n.stats[deviceID] = st
	}
	for _, value := range values {
		st.Count++
		delta := value - st.Mean
		st.Mean += delta / st.Count
		st.M2 += delta * (value - st.Mean)
	}
}

// Normalize maps the values to z-scores. ok reports whether a usable standard
// deviation existed; otherwise the raw values are returned unchanged.
func (n *Normalizer) Normalize(deviceID string, values []float64) ([]float64, bool) {
	n.mu.Lock()
	defer n.mu.Unlock()
	st := n.stats[deviceID]
	if st == nil || st.Count < 2 {
		out := make([]float64, len(values))
		copy(out, values)
		return out, false
	}
	std := math.Sqrt(st.M2 / (st.Count - 1))
	if std == 0 {
		out := make([]float64, len(values))
		copy(out, values)
		return out, false
	}
	out := make([]float64, len(values))
	for i, value := range values {
		out[i] = (value - st.Mean) / std
	}
	return out, true
}
