package stats

// mmcSlot holds a live Erlang-C value that TheoryMMc publishes
// through a closable buffer before reading it back.
type mmcSlot struct {
	buf    []float64
	closed bool
}

func (s *mmcSlot) Close() {
	s.closed = true
	s.buf = nil
}

func (s *mmcSlot) current() float64 {
	if s.closed || len(s.buf) == 0 {
		return 0
	}
	return s.buf[0]
}

func bindMMcLive(v float64) float64 {
	s := &mmcSlot{buf: []float64{v}}
	s.Close()
	return s.current()
}
