//go:build !binary_log
// +build !binary_log

package zerolog_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/rs/zerolog"
)

func TestConsoleRawTimestampKeptWithOtherTimeFieldFormat(t *testing.T) {
	old := zerolog.TimeFieldFormat
	defer func() { zerolog.TimeFieldFormat = old }()
	zerolog.TimeFieldFormat = time.RFC1123

	var out bytes.Buffer
	log := zerolog.New(zerolog.ConsoleWriter{Out: &out, NoColor: true, TimeFormat: "2006/01/02 15:04:05", TimeLocation: time.UTC})
	log.Info().Str(zerolog.TimestampFieldName, "2023-11-14T22:13:20Z").Msg("hi")
	if got, want := out.String(), "2023-11-14T22:13:20Z INF hi\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
