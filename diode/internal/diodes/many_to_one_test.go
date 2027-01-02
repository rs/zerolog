package diodes

import (
	"io"
	"log"
	"sync/atomic"
	"testing"
	"unsafe"
)

func TestManyToOneSetFirstLapCollisionDoesNotOverwriteNewer(t *testing.T) {
	origOut := log.Writer()
	log.SetOutput(io.Discard)
	defer log.SetOutput(origOut)

	tests := []struct {
		name          string
		size          int
		startWriteIdx uint64
		slot          int
		newerSeq      uint64
		wantStaleSlot int
		wantStaleSeq  uint64
	}{
		{
			name:          "writeIndex_zero",
			size:          4,
			startWriteIdx: ^uint64(0), // next AddUint64 yields 0
			slot:          0,
			newerSeq:      4,
			wantStaleSlot: 1,
			wantStaleSeq:  1,
		},
		{
			name:          "writeIndex_last_in_first_lap",
			size:          4,
			startWriteIdx: 2, // next AddUint64 yields 3
			slot:          3,
			newerSeq:      7,
			wantStaleSlot: 0,
			wantStaleSeq:  4,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d := NewManyToOne(tc.size, nil)
			d.writeIndex = tc.startWriteIdx

			newer := "newer"
			stale := "stale"

			// Simulate a faster writer that has already wrapped around and
			// stored a newer bucket in the slot a stalled first-lap writer is
			// about to target.
			newerBucket := &bucket{
				data: GenericDataType(&newer),
				seq:  tc.newerSeq,
			}
			atomic.StorePointer(&d.buffer[tc.slot], unsafe.Pointer(newerBucket))

			d.Set(GenericDataType(&stale))

			gotNewer := (*bucket)(atomic.LoadPointer(&d.buffer[tc.slot]))
			if gotNewer == nil || gotNewer.seq != tc.newerSeq || *(*string)(gotNewer.data) != newer {
				t.Fatalf("slot %d overwritten: got %+v, want seq=%d data=%q", tc.slot, gotNewer, tc.newerSeq, newer)
			}

			gotStale := (*bucket)(atomic.LoadPointer(&d.buffer[tc.wantStaleSlot]))
			if gotStale == nil || gotStale.seq != tc.wantStaleSeq || *(*string)(gotStale.data) != stale {
				t.Fatalf("slot %d = %+v, want seq=%d data=%q", tc.wantStaleSlot, gotStale, tc.wantStaleSeq, stale)
			}
		})
	}
}

func TestManyToOneSetOverwriteAndSecondLapCollision(t *testing.T) {
	origOut := log.Writer()
	log.SetOutput(io.Discard)
	defer log.SetOutput(origOut)

	t.Run("normal_overwrite_after_first_lap", func(t *testing.T) {
		var dropped int
		d := NewManyToOne(4, AlertFunc(func(missed int) {
			dropped += missed
		}))

		vals := [5]string{"v0", "v1", "v2", "v3", "v4"}
		for i := range vals {
			d.Set(GenericDataType(&vals[i]))
		}

		if got := atomic.LoadUint64(&d.writeIndex); got != 4 {
			t.Fatalf("writeIndex = %d, want 4 (no spurious collision)", got)
		}

		data, ok := d.TryNext()
		if !ok || *(*string)(data) != "v4" {
			t.Fatalf("TryNext() = (%v, %v), want %q", data, ok, "v4")
		}
		if dropped != 4 {
			t.Fatalf("dropped = %d, want 4", dropped)
		}
	})

	t.Run("second_lap_collision_preserves_newer", func(t *testing.T) {
		d := NewManyToOne(4, nil)
		d.writeIndex = 3 // next AddUint64 yields 4 (slot 0)

		newer := "newer"
		stale := "stale"
		atomic.StorePointer(&d.buffer[0], unsafe.Pointer(&bucket{
			data: GenericDataType(&newer),
			seq:  8,
		}))

		d.Set(GenericDataType(&stale))

		gotNewer := (*bucket)(atomic.LoadPointer(&d.buffer[0]))
		if gotNewer == nil || gotNewer.seq != 8 || *(*string)(gotNewer.data) != newer {
			t.Fatalf("slot 0 overwritten: got %+v, want seq=8 data=%q", gotNewer, newer)
		}
		gotStale := (*bucket)(atomic.LoadPointer(&d.buffer[1]))
		if gotStale == nil || gotStale.seq != 5 || *(*string)(gotStale.data) != stale {
			t.Fatalf("slot 1 = %+v, want seq=5 data=%q", gotStale, stale)
		}
	})
}
