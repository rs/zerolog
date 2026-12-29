package diodes

import (
	"context"
	"testing"
)

func TestPollerNextDrainsEntriesWrittenBeforeCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ring := &emptyHookDiode{Diode: NewManyToOne(4, AlertFunc(func(int) {}))}
	p := NewPoller(ring, WithPollingContext(ctx))
	first, second := "first", "second"
	ring.onEmptyTryNext = func() {
		// Both writes finish after the empty read but before Close cancels the poller.
		ring.onEmptyTryNext = nil
		p.Set(GenericDataType(&first))
		p.Set(GenericDataType(&second))
		cancel()
	}

	for _, want := range []*string{&first, &second} {
		if got := p.Next(); got != GenericDataType(want) {
			t.Fatalf("Next() = %v, want entry %q", got, *want)
		}
	}
	if got := p.Next(); got != nil {
		t.Fatalf("Next() after drain = %v, want nil", got)
	}
}
