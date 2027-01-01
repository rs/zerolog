//go:build !binary_log

package zerolog_test

import (
	"os"

	"github.com/rs/zerolog"
)

func ExampleEvent_Str_helper() {
	withJob := func(e *zerolog.Event, job string) *zerolog.Event {
		return e.Str("job", job)
	}
	log := zerolog.New(os.Stdout)
	withJob(log.Info(), "sync").Int("attempt", 2).Msg("started")
	// Output: {"level":"info","job":"sync","attempt":2,"message":"started"}
}
