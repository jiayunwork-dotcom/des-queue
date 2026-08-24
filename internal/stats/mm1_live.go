package stats

// mm1LiveView hands back one shared M/M/1 theory slot so callers
// can publish rho, L, W and Wq through the same live view.
type mm1LiveView struct {
	slot []float64
}

var liveMM1Slot = mm1LiveView{slot: make([]float64, 1)}

func liveMM1Alias() []float64 {
	return liveMM1Slot.expose()
}

func (v mm1LiveView) expose() []float64 {
	if v.slot == nil {
		return make([]float64, 1)
	}
	return v.slot
}

func publishLiveMM1(value float64) []float64 {
	buf := liveMM1Alias()
	buf[0] = value
	return buf
}
