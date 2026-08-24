package quota

import "strconv"

// Rollover starts a new quota cycle: the previous cycle's reservations are
// released through the store so the effective capacity is restored to the
// full limit instead of shrinking every week.
func (m *Manager) Rollover(scope string) (CycleState, error) {
	m.mu.Lock()
	next := nextCycle(m.cycles[scope])
	m.cycles[scope] = next
	m.mu.Unlock()

	// Release every active reservation carried over from the previous cycle
	// so the next cycle starts with the full limit available. Without this
	// call the old cycle's bookings keep counting against capacity and the
	// usable space shrinks further every week.
	if _, err := m.store.ResetCycleReservations(scope, next); err != nil {
		return CycleState{}, err
	}
	return m.State(scope)
}

func nextCycle(current string) string {
	if current == "" {
		return "C1"
	}
	if len(current) > 1 && current[0] == 'C' {
		if number, err := strconv.Atoi(current[1:]); err == nil {
			return "C" + strconv.Itoa(number+1)
		}
	}
	return "C1"
}
