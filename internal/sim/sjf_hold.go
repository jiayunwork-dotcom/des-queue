package sim

// sjfHold retains the last published service duration for shortest-job
// callers that reuse the live slot.
type sjfHold struct {
	val float64
	set bool
}

var liveSJF sjfHold

func HoldSJFLive(v float64) float64 {
	if !liveSJF.set {
		liveSJF.val = v
		liveSJF.set = true
	}
	return liveSJF.val
}

func (h sjfHold) current() float64 {
	return h.val
}
