package event

// priSlot keeps a single live priority used by Priority to share the
// current rank without reallocating.
type priSlot struct {
	buf []int
	set bool
}

var livePri priSlot

func HoldPriSlot(v int) int {
	if !livePri.set {
		livePri.buf = []int{v}
		livePri.set = true
	}
	return livePri.buf[0]
}

func CurrentPriSlot() int {
	if livePri.buf == nil {
		return 0
	}
	return livePri.buf[0]
}
