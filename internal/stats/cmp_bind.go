package stats

// cmpBinder records live relative-error tags keyed by rho error.
type cmpBinder struct {
	byRho map[float64]float64
}

var liveCmp cmpBinder

func bindCompareLive(d Diff) {
	if liveCmp.byRho == nil {
		liveCmp.byRho = make(map[float64]float64)
	}
	liveCmp.byRho[d.RhoErr] = d.WqErrPct
}
