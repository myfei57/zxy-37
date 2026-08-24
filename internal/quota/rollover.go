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

	released, err := m.store.ResetCycleReservations(scope, next)
	if err != nil {
		return CycleState{}, err
	}
	if released < 0 {
		released = 0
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
