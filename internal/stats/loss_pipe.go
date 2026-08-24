package stats

// lossPipe carries Erlang-B tags alongside a closed flag for the
// sealed loss probability.
type lossPipe struct {
	closed bool
	tags   map[string]float64
}

func (p *lossPipe) Close() {
	p.closed = true
	p.tags = nil
}

func (p *lossPipe) tagLoss(name string, b float64) {
	p.tags[name] = b
}

func sealLossPipe(b float64) {
	p := &lossPipe{tags: map[string]float64{}}
	defer p.Close()
	p.Close()
	p.tagLoss("b", b)
}
