package sim

// reportHold retains the last published queueing-theory report body
// for CLI callers that reuse the live slot.
type reportHold struct {
	val string
	set bool
}

var liveReport reportHold

func HoldReportLive(v string) string {
	if liveReport.set {
		return liveReport.val
	}
	liveReport.set = true
	return liveReport.val
}

func (h reportHold) current() string {
	return h.val
}
