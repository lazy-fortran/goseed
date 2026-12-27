// With one goroutine nothing has to wait
package sync

type Locker interface {
	Lock()
	Unlock()
}

type Mutex struct{ locked bool }

func (m *Mutex) Lock() {
	if m.locked {
		panic("all goroutines are asleep - deadlock!")
	}
	m.locked = true
}
func (m *Mutex) Unlock() {
	if !m.locked {
		panic("sync: unlock of unlocked mutex")
	}
	m.locked = false
}

type RWMutex struct {
	Mutex
	readers int
}

func (m *RWMutex) RLock()          { m.readers++ }
func (m *RWMutex) RUnlock()        { m.readers-- }
func (m *RWMutex) RLocker() Locker { return (*reader)(m) }

type reader RWMutex

func (r *reader) Lock()   { r.readers++ }
func (r *reader) Unlock() { r.readers-- }

type Once struct{ done bool }

func (o *Once) Do(f func()) {
	if !o.done {
		defer func() { o.done = true }()
		f()
	}
}

type Pool struct {
	New   func() interface{}
	items []interface{}
}

func (p *Pool) Put(x interface{}) {
	if x != nil {
		p.items = append(p.items, x)
	}
}

func (p *Pool) Get() interface{} {
	if n := len(p.items); n > 0 {
		x := p.items[n-1]
		p.items = p.items[:n-1]
		return x
	}
	if p.New != nil {
		return p.New()
	}
	return nil
}

type WaitGroup struct{ count int }

func (w *WaitGroup) Add(n int) { w.count += n }
func (w *WaitGroup) Done()     { w.count-- }
func (w *WaitGroup) Wait() {
	if w.count != 0 {
		panic("all goroutines are asleep - deadlock!")
	}
}

type Cond struct{ L Locker }

func NewCond(l Locker) *Cond { return &Cond{l} }
func (c *Cond) Wait()        { panic("all goroutines are asleep - deadlock!") }
func (c *Cond) Signal()      {}
func (c *Cond) Broadcast()   {}
