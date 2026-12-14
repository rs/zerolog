package zerolog

import (
	"bytes"
	"io"
	"strconv"
	"testing"
)

func TestFieldsMapOrder(t *testing.T) {
	for _, size := range []int{0, 1, 8, 9, 32} {
		t.Run(strconv.Itoa(size), func(t *testing.T) {
			fields, pairs := orderedMapFields(size)
			var got, want bytes.Buffer
			mapLogger, sliceLogger := New(&got), New(&want)
			mapLogger.Log().Str("first", "value").Fields(fields).Msg("test")
			sliceLogger.Log().Str("first", "value").Fields(pairs).Msg("test")
			if !bytes.Equal(got.Bytes(), want.Bytes()) {
				t.Fatalf("log with map = %q, want %q", got.Bytes(), want.Bytes())
			}
		})
	}
}

func BenchmarkLogMapFields(b *testing.B) {
	for _, size := range []int{4, 8, 9, 32} {
		b.Run(strconv.Itoa(size), func(b *testing.B) {
			fields, _ := orderedMapFields(size)
			logger := New(io.Discard)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				logger.Log().Fields(fields).Msg("test")
			}
		})
	}
}

func orderedMapFields(size int) (map[string]interface{}, []interface{}) {
	fields := make(map[string]interface{}, size)
	pairs := make([]interface{}, 0, 2*size)
	for i := 0; i < size; i++ {
		key := "k" + strconv.Itoa(100+i)
		fields[key] = i
		pairs = append(pairs, key, i)
	}
	return fields, pairs
}
