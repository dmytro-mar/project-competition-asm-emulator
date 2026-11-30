package machine

import "time"

// Longer gaps (a backgrounded tab, a paused debugger) would otherwise be replayed as one huge burst.
const MaxAdvance = 100 * time.Millisecond

// A zero-cycle instruction would never consume credit, letting Advance loop forever.
func (m *Machine) cost(word uint32) uint64 {
	return max(m.ISA.Cycles(word), 1)
}

// Advance runs as many cycles as ClockHz allows in elapsed. Credit is kept in cycle-nanoseconds
// so fractions of a cycle carry over between calls, and a multi-cycle instruction that overshoots
// leaves a debt that the next call pays off.
func (m *Machine) Advance(elapsed time.Duration) (uint64, error) {
	// Credit is dropped while waiting for a key, so the time spent waiting is not replayed as a burst.
	if m.ClockHz == 0 || m.Halted || m.Console.Waiting() {
		m.credit = 0
		return 0, nil
	}

	elapsed = min(elapsed, MaxAdvance)
	m.credit += int64(m.ClockHz) * elapsed.Nanoseconds()

	start := m.Cycles
	for m.credit >= int64(time.Second) {
		// Time stays paused at a breakpoint, like while waiting for a key.
		if m.stopsHere() {
			m.credit = 0
			break
		}

		before := m.Cycles
		err := m.Step()
		m.credit -= int64(m.Cycles-before) * int64(time.Second)

		if err != nil || m.Halted || m.Console.Waiting() {
			m.credit = 0
			return m.Cycles - start, err
		}
	}

	return m.Cycles - start, nil
}
