//go:build binary_log
// +build binary_log

package zerolog_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/rs/zerolog"
)

func TestConsoleCBORTimestampIgnoresTimeFieldFormatLayout(t *testing.T) {
	old := zerolog.TimeFieldFormat
	defer func() { zerolog.TimeFieldFormat = old }()
	zerolog.TimeFieldFormat = "2006-01-02T15:04:05Z"

	var out bytes.Buffer
	log := zerolog.New(zerolog.ConsoleWriter{Out: &out, NoColor: true, TimeFormat: "2006-01-02T15:04:05", TimeLocation: time.FixedZone("Test", 3600)})
	log.Info().Time(zerolog.TimestampFieldName, time.Unix(1700000000, 0).UTC()).Msg("hi")
	if got, want := out.String(), "2023-11-14T23:13:20 INF hi\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
