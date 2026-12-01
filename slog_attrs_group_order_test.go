package zerolog_test

import (
	"bytes"
	"log/slog"
	"testing"

	"github.com/rs/zerolog"
)

func TestSlogHandler_WithAttrsBeforeWithGroupStaysOutsideGroup(t *testing.T) {
	var buf bytes.Buffer
	handler := zerolog.NewSlogHandler(zerolog.New(&buf)).
		WithAttrs([]slog.Attr{slog.String("component", "auth")}).
		WithGroup("request")

	slog.New(handler).Info("handled", "method", "GET")

	m := decodeJSON(t, &buf)
	if m["component"] != "auth" {
		t.Errorf("component = %v, want auth (attr added before WithGroup must stay outside the group)", m["component"])
	}
	if _, ok := m["request.component"]; ok {
		t.Errorf("request.component = %v, want absent", m["request.component"])
	}
	if m["request.method"] != "GET" {
		t.Errorf("request.method = %v, want GET", m["request.method"])
	}
}

func TestSlogHandler_WithGroupBetweenWithAttrsCalls(t *testing.T) {
	var buf bytes.Buffer
	handler := zerolog.NewSlogHandler(zerolog.New(&buf)).
		WithAttrs([]slog.Attr{slog.String("outer", "1")}).
		WithGroup("inner").
		WithAttrs([]slog.Attr{slog.String("inside", "2")})

	slog.New(handler).Info("handled")

	m := decodeJSON(t, &buf)
	if m["outer"] != "1" {
		t.Errorf("outer = %v, want 1", m["outer"])
	}
	if m["inner.inside"] != "2" {
		t.Errorf("inner.inside = %v, want 2", m["inner.inside"])
	}
	if _, ok := m["inner.outer"]; ok {
		t.Errorf("inner.outer = %v, want absent", m["inner.outer"])
	}
}
