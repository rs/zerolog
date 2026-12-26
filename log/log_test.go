package log_test

import (
	"io"
	"testing"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

type countingStringer struct{ calls int }

func (s *countingStringer) String() string {
	s.calls++
	return "message"
}

func TestPrintSkipsDisabledFormatting(t *testing.T) {
	previous := log.Logger
	t.Cleanup(func() { log.Logger = previous })

	var s countingStringer
	log.Logger = zerolog.New(io.Discard).Level(zerolog.InfoLevel)
	log.Print(&s)
	if s.calls != 0 {
		t.Fatalf("String calls with debug disabled = %d, want 0", s.calls)
	}

	log.Logger = log.Logger.Level(zerolog.DebugLevel)
	log.Print(&s)
	if s.calls != 1 {
		t.Fatalf("String calls with debug enabled = %d, want 1", s.calls)
	}
}
