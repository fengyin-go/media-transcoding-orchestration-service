package mediastate

import "sync"

type WorkerSession struct {
	WorkerID string
	Labels   []string
}
type WorkerPool struct{ pool sync.Pool }

func NewPool() *WorkerPool {
	return &WorkerPool{pool: sync.Pool{New: func() any { return &WorkerSession{} }}}
}
func (p *WorkerPool) Get() *WorkerSession {
	s := p.pool.Get().(*WorkerSession)
	// Reused sessions must not bleed the previous task's identity. Clear every
	// field before handing the object out so the new owner starts from a clean
	// slate, regardless of what the prior holder stamped on it.
	s.WorkerID = ""
	s.Labels = nil
	return s
}
func (p *WorkerPool) Put(value *WorkerSession) { p.pool.Put(value) }
