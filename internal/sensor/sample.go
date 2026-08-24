package sensor

import "time"

// cycleState tracks the sampling window boundaries of one device. current is
// the cycle receiving samples, completed is the latest completed cycle.
type cycleState struct {
	current     int
	completed   int
	completedAt time.Time
	rate        float64
}

// Sample records one raw reading into the current sampling cycle and persists
// it. When the previous cycle was completed, the first sample of the next
// period starts a new cycle.
func (m *Manager) Sample(deviceID string, value float64, at time.Time) (Reading, error) {
	m.mu.Lock()
	st, ok := m.cycles[deviceID]
	if !ok {
		m.mu.Unlock()
		return Reading{}, ErrNoSensor
	}
	if st.completed > 0 && st.completed == st.current {
		st.current++
	}
	m.seq[deviceID]++
	reading := Reading{
		DeviceID: deviceID,
		Cycle:    st.current,
		Seq:      m.seq[deviceID],
		Value:    value,
		At:       at,
	}
	m.mu.Unlock()

	if err := m.appendReading(reading); err != nil {
		return Reading{}, err
	}
	return reading, nil
}

func (m *Manager) appendReading(reading Reading) error {
	rows, err := m.store.LoadReadings(reading.DeviceID, reading.Cycle)
	if err != nil {
		return err
	}
	rows = append(rows, reading)
	return m.store.SaveReadings(reading.DeviceID, reading.Cycle, rows)
}

// Readings returns the persisted readings of one device cycle.
func (m *Manager) Readings(deviceID string, cycle int) ([]Reading, error) {
	return m.store.LoadReadings(deviceID, cycle)
}

// LastSeq returns the highest sequence number persisted for a device.
func (m *Manager) LastSeq(deviceID string) (int, error) {
	cycles, err := m.store.ListReadingCycles(deviceID)
	if err != nil {
		return 0, err
	}
	last := 0
	for _, cycle := range cycles {
		rows, err := m.store.LoadReadings(deviceID, cycle)
		if err != nil {
			return 0, err
		}
		for _, row := range rows {
			if row.Seq > last {
				last = row.Seq
			}
		}
	}
	return last, nil
}
