package zerolog

import (
	"bytes"
	"testing"
)

func TestEventDictNil(t *testing.T) {
	var nilEvent *Event
	nilEvent.Dict("dict", nil)

	var buf bytes.Buffer
	logger := New(&buf)
	logger.Info().Dict("dict", nil).Msg("msg")

	got := decodeIfBinaryToString(buf.Bytes())
	want := `{"level":"info","dict":null,"message":"msg"}` + "\n"
	if got != want {
		t.Fatalf("Event.Dict(nil) = %q, want %q", got, want)
	}
}

func TestContextDictNil(t *testing.T) {
	var buf bytes.Buffer
	logger := New(&buf).With().Dict("dict", nil).Logger()
	logger.Info().Msg("msg")

	got := decodeIfBinaryToString(buf.Bytes())
	want := `{"level":"info","dict":null,"message":"msg"}` + "\n"
	if got != want {
		t.Fatalf("Context.Dict(nil) = %q, want %q", got, want)
	}
}

func TestArrayDictNil(t *testing.T) {
	got := decodeObjectToStr(Arr().Dict(nil).write(nil))
	want := `[null]`
	if got != want {
		t.Fatalf("Array.Dict(nil) = %q, want %q", got, want)
	}
}
