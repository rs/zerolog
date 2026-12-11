package diodes

import (
	"context"
	"sync"
	"sync/atomic"
)

const (
	waiterRunning uint32 = 0
	waiterWaiting uint32 = 1
)

// Waiter notifies a reader when data is available without blocking or locking
// producers on Set.
type Waiter struct {
	Diode
	mu         sync.Mutex
	state      uint32
	wake       chan struct{}
	ctx        context.Context
	beforeWake func()
}

// WaiterConfigOption can be used to setup the waiter.
type WaiterConfigOption func(*Waiter)

// WithWaiterContext sets the context to cancel any retrieval (Next()). It
// will not change any results for adding data (Set()). Default is
// context.Background().
func WithWaiterContext(ctx context.Context) WaiterConfigOption {
	return func(c *Waiter) {
		c.ctx = ctx
	}
}

// NewWaiter returns a new Waiter that wraps the given diode.
func NewWaiter(d Diode, opts ...WaiterConfigOption) *Waiter {
	w := &Waiter{
		Diode: d,
		wake:  make(chan struct{}, 1),
		ctx:   context.Background(),
	}

	for _, opt := range opts {
		opt(w)
	}

	return w
}

// Set invokes the wrapped diode's Set with the given data and wakes a sleeping
// reader without acquiring the reader mutex or blocking the producer.
func (w *Waiter) Set(data GenericDataType) {
	w.Diode.Set(data)

	// Fast path: when the reader is not parked, a single atomic load avoids
	// channel operations and cache-line contention on the producer path.
	// Only Next clears waiterWaiting after waking, so a producer preempted
	// before sending on w.wake cannot suppress wakeups from other producers.
	if atomic.LoadUint32(&w.state) == waiterWaiting {
		if w.beforeWake != nil {
			w.beforeWake()
		}
		select {
		case w.wake <- struct{}{}:
		default:
		}
	}
}

// Next returns the next data point on the wrapped diode. If there is not any
// new data, it will wait for Set to be called or the context to be done.
// If the context is done, then nil will be returned.
func (w *Waiter) Next() GenericDataType {
	w.mu.Lock()
	defer w.mu.Unlock()

	for {
		if data, ok := w.Diode.TryNext(); ok {
			return data
		}
		if w.isDone() {
			// Re-check TryNext after observing ctx cancellation so writes
			// issued before Close() are drained before returning nil.
			if data, ok := w.Diode.TryNext(); ok {
				return data
			}
			return nil
		}

		// Publish the waiting state before re-checking TryNext so any concurrent
		// Set whose write was not yet visible to TryNext observes waiterWaiting
		// and delivers a wake signal.
		atomic.StoreUint32(&w.state, waiterWaiting)
		if data, ok := w.Diode.TryNext(); ok {
			atomic.StoreUint32(&w.state, waiterRunning)
			return data
		}

		select {
		case <-w.wake:
			atomic.StoreUint32(&w.state, waiterRunning)
		case <-w.ctx.Done():
			atomic.StoreUint32(&w.state, waiterRunning)
		}
	}
}

func (w *Waiter) isDone() bool {
	select {
	case <-w.ctx.Done():
		return true
	default:
		return false
	}
}
