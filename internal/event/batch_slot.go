package event

// batchSlot keeps a single live interarrival used by Batch to share
// the current gap without reallocating.
type batchSlot struct {
	buf []float64
	set bool
}

var liveBatch batchSlot

func HoldBatchSlot(v float64) float64 {
	if !liveBatch.set {
		liveBatch.buf = []float64{v}
		liveBatch.set = true
	}
	return liveBatch.buf[0]
}

func CurrentBatchSlot() float64 {
	if liveBatch.buf == nil {
		return 0
	}
	return liveBatch.buf[0]
}
