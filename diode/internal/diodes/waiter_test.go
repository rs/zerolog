package diodes

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type hookContext struct {
	context.Context
	onDone func()
}

func (h *hookContext) Done() <-chan struct{} {
	if h.onDone != nil {
		h.onDone()
	}
	return h.Context.Done()
}

type hookDiode struct {
	Diode
	onEmptyTryNext func(emptyCall int)
	emptyCalls     atomic.Int64
}

func (h *hookDiode) TryNext() (GenericDataType, bool) {
	data, ok := h.Diode.TryNext()
	if !ok && h.onEmptyTryNext != nil {
		n := int(h.emptyCalls.Add(1))
		h.onEmptyTryNext(n)
	}
	return data, ok
}

func TestWaiterSetDoesNotLoseWakeupOnHandoff(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var once sync.Once
	var w *Waiter

	payload := "hello"
	setDone := make(chan struct{})

	hd := &hookDiode{
		Diode: NewManyToOne(4, AlertFunc(func(int) {})),
		onEmptyTryNext: func(emptyCall int) {
			// Fire during the second empty TryNext (after state=waiterWaiting is
			// published and right before Next parks on w.wake).
			if emptyCall != 2 {
				return
			}
			once.Do(func() {
				go func() {
					w.Set(GenericDataType(&payload))
					close(setDone)
				}()
				// Wait for Set to finish completely before Next enters select,
				// verifying the handoff does not lose the wake signal and Set
				// never blocks waiting for Next.
				select {
				case <-setDone:
				case <-time.After(250 * time.Millisecond):
				}
			})
		},
	}

	w = NewWaiter(hd, WithWaiterContext(ctx))

	gotCh := make(chan GenericDataType, 1)
	go func() {
		gotCh <- w.Next()
	}()

	select {
	case <-setDone:
	case <-time.After(500 * time.Millisecond):
		cancel()
		t.Fatal("Waiter.Set() blocked during reader handoff")
	}

	select {
	case got := <-gotCh:
		if got == nil {
			t.Fatal("Next() returned nil instead of buffered payload")
		}
		if *(*string)(got) != payload {
			t.Fatalf("Next() = %q, want %q", *(*string)(got), payload)
		}
	case <-time.After(500 * time.Millisecond):
		cancel()
		<-gotCh
		t.Fatal("Waiter.Next() hung due to lost wakeup in Waiter.Set()")
	}
}

func TestWaiterSetDoesNotBlockDuringDropAlertCallback(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	alertEntered := make(chan struct{})
	releaseAlert := make(chan struct{})
	var alertOnce sync.Once

	d := NewManyToOne(2, AlertFunc(func(int) {
		alertOnce.Do(func() {
			close(alertEntered)
			<-releaseAlert
		})
	}))
	w := NewWaiter(d, WithWaiterContext(ctx))

	// Lap the ring buffer so the first Next() triggers the drop callback.
	msgs := []string{"m0", "m1", "m2", "m3"}
	for i := range msgs {
		w.Set(GenericDataType(&msgs[i]))
	}

	nextDone := make(chan GenericDataType, 1)
	go func() {
		nextDone <- w.Next()
	}()

	select {
	case <-alertEntered:
	case <-time.After(500 * time.Millisecond):
		close(releaseAlert)
		t.Fatal("expected drop alert callback to run during Next()")
	}

	// While Next() is blocked inside the caller's drop callback (and holding
	// the reader mutex), Set() must still complete immediately without blocking.
	extra := "nonblocking"
	setDone := make(chan struct{})
	go func() {
		w.Set(GenericDataType(&extra))
		close(setDone)
	}()

	select {
	case <-setDone:
	case <-time.After(200 * time.Millisecond):
		close(releaseAlert)
		t.Fatal("Waiter.Set() blocked while Next() was inside drop alert callback")
	}

	close(releaseAlert)
	select {
	case got := <-nextDone:
		if got == nil {
			t.Fatal("Next() returned nil after alert callback released")
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("Next() did not finish after alert callback released")
	}
}

func TestWaiterConcurrentHandoffStress(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	w := NewWaiter(NewManyToOne(1024, AlertFunc(func(int) {})), WithWaiterContext(ctx))

	const iterations = 2000
	payload := "ping"
	for i := 0; i < iterations; i++ {
		gotCh := make(chan GenericDataType, 1)
		go func() {
			gotCh <- w.Next()
		}()
		w.Set(GenericDataType(&payload))
		select {
		case got := <-gotCh:
			if got == nil || *(*string)(got) != payload {
				t.Fatalf("iter %d: unexpected payload %v", i, got)
			}
		case <-time.After(500 * time.Millisecond):
			cancel()
			t.Fatalf("iter %d: Waiter.Next() hung on concurrent Set/Next handoff", i)
		}
	}
}

func TestWaiterContextCancelWakesNext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	w := NewWaiter(NewManyToOne(4, AlertFunc(func(int) {})), WithWaiterContext(ctx))

	gotCh := make(chan GenericDataType, 1)
	go func() {
		gotCh <- w.Next()
	}()

	cancel()

	select {
	case got := <-gotCh:
		if got != nil {
			t.Fatalf("Next() after cancel = %v, want nil", got)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("Waiter.Next() did not wake up after context cancellation")
	}
}

func TestWaiterContextCancelBeforeWait(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	var once sync.Once
	hctx := &hookContext{
		Context: ctx,
		onDone: func() {
			once.Do(cancel)
		},
	}
	w := NewWaiter(NewManyToOne(4, AlertFunc(func(int) {})), WithWaiterContext(hctx))

	gotCh := make(chan GenericDataType, 1)
	go func() {
		gotCh <- w.Next()
	}()

	select {
	case got := <-gotCh:
		if got != nil {
			t.Fatalf("Next() after cancel = %v, want nil", got)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("Waiter.Next() hung when context cancelled right before parking")
	}
}
