package zerolog_test

import (
	"bytes"
	"log/slog"
	"testing"

	"github.com/rs/zerolog"
)

func TestSlogHandler_KeepsEmptyKeyAttr(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(zerolog.NewSlogHandler(zerolog.New(&buf)))

	logger.Info("msg", "", "v")

	m := decodeJSON(t, &buf)
	if m[""] != "v" {
		t.Errorf("empty-key attr = %v, want v (slog handler must not drop attrs with a non-zero value)", m[""])
	}
}

func TestSlogHandler_DropsOnlyZeroAttr(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(zerolog.NewSlogHandler(zerolog.New(&buf)))

	logger.Info("msg", slog.Attr{})

	m := decodeJSON(t, &buf)
	if _, ok := m[""]; ok {
		t.Errorf("zero Attr should be dropped, got %v", m[""])
	}
}

func TestSlogHandler_EmptyKeyAttrInsideGroupKeepsBoundary(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(zerolog.NewSlogHandler(zerolog.New(&buf))).WithGroup("g")

	logger.Info("msg", "", "v")

	m := decodeJSON(t, &buf)
	if m["g."] != "v" {
		t.Errorf("empty-key attr inside group = %v, want g. = v (the group boundary must survive)", m["g."])
	}
	if _, ok := m["g"]; ok {
		t.Errorf("empty-key attr must not collapse onto the group name, got %v", m["g"])
	}
}

func TestSlogHandler_InlineGroupDoesNotGainALevel(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(zerolog.NewSlogHandler(zerolog.New(&buf))).WithGroup("g")

	logger.Info("msg", slog.Group("", slog.String("k", "v")))

	m := decodeJSON(t, &buf)
	if m["g.k"] != "v" {
		t.Errorf("inline group field = %v, want g.k = v", m["g.k"])
	}
}
