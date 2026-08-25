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
func (p *WorkerPool) Get() *WorkerSession      { return p.pool.Get().(*WorkerSession) }
func (p *WorkerPool) Put(value *WorkerSession) { p.pool.Put(value) }
