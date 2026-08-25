package stats

import "context"

// littleCtxView holds a cancelled Little-law occupancy used when a
// derived context is already done.
type littleCtxView struct {
	occ float64
}

var liveLittle = littleCtxView{occ: 0}

func leftoverLittle(v float64) float64 {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if ctx.Err() != nil {
		return liveLittle.publish()
	}
	liveLittle.occ = v
	return v
}

func (v littleCtxView) publish() float64 {
	return v.occ
}
