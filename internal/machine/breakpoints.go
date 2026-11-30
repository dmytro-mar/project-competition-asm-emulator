package machine

// Continue marks the instruction at the PC to run even if it has a breakpoint, so resuming after a
// stop moves on instead of stopping at the same place again. A machine that has not run yet stops
// at a breakpoint on its first instruction, like a debugger started with one on the entry point.
func (m *Machine) Continue() {
	m.passBreakpoint = m.AtBreakpoint || m.Steps > 0
	m.AtBreakpoint = false
}

// stopsHere is checked by Run and Advance before each instruction; Step never stops, so a
// breakpoint can always be stepped over.
func (m *Machine) stopsHere() bool {
	if m.passBreakpoint || !m.Breakpoints[m.PC] {
		return false
	}

	m.AtBreakpoint = true

	return true
}
