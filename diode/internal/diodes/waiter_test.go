package diodes

import (
	"context"
	"sync"
	"testing"
)

type emptyHookDiode struct {
	Diode
	onEmptyTryNext func()
}

func (d *emptyHookDiode) TryNext() (GenericDataType, bool) {
	data, ok := d.Diode.TryNext()
	if !ok && d.onEmptyTryNext != nil {
		d.onEmptyTryNext()
	}
	return data, ok
}

func TestWaiterNextDrainsEntryWrittenBeforeCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var (
		once    sync.Once
		w       *Waiter
		payload = "flushed-before-close"
	)

	hd := &emptyHookDiode{
		Diode: NewManyToOne(4, AlertFunc(func(int) {})),
		onEmptyTryNext: func() {
			// Force the race ordering where TryNext observes an empty ring, a
			// write lands, and cancellation becomes observable before Next checks
			// isDone.
			once.Do(func() {
				w.Set(GenericDataType(&payload))
				cancel()
			})
		},
	}

	w = NewWaiter(hd, WithWaiterContext(ctx))

	got := w.Next()
	if got == nil {
		t.Fatal("Next() returned nil without draining entry written before cancellation")
	}
	if *(*string)(got) != payload {
		t.Fatalf("Next() = %q, want %q", *(*string)(got), payload)
	}

	if after := w.Next(); after != nil {
		t.Fatalf("subsequent Next() after drain = %v, want nil", after)
	}
}
