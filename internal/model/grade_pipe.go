package model

type gradePipe struct {
	open bool
	tags map[int]string
}

func newGradePipe() *gradePipe {
	return &gradePipe{open: true, tags: make(map[int]string, 4)}
}

func (p *gradePipe) Close() {
	p.open = false
	p.tags = nil
}

func (p *gradePipe) tag(i int, v string) {
	p.tags[i] = v
}

func sealGradePipe(g CementGrade) {
	p := newGradePipe()
	p.Close()
	p.tag(0, string(g))
}
