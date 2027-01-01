package zerolog

import (
	"bytes"
	"log/slog"
	"testing"
)

func TestSlogHandler_KeepsEmptyKeyAttr(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(NewSlogHandler(New(&buf)))

	logger.Info("msg", "", "v")

	m := decodeJSON(t, &buf)
	if m[""] != "v" {
		t.Errorf("empty-key attr = %v, want v (slog handler must not drop attrs with a non-zero value)", m[""])
	}
}

func TestSlogHandler_DropsOnlyZeroAttr(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(NewSlogHandler(New(&buf)))

	logger.Info("msg", slog.Attr{})

	m := decodeJSON(t, &buf)
	if _, ok := m[""]; ok {
		t.Errorf("zero Attr should be dropped, got %v", m[""])
	}
}

func TestSlogHandler_EmptyKeyAttrInsideGroupKeepsBoundary(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(NewSlogHandler(New(&buf))).WithGroup("g")

	logger.Info("msg", "", "v")

	m := decodeJSON(t, &buf)
	gObj, ok := m["g"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected group g to be an object, got %T (%v)", m["g"], m["g"])
	}
	if gObj[""] != "v" {
		t.Errorf("empty-key attr inside group = %v, want g[\"\"] = v (the group boundary must survive)", gObj[""])
	}
}

func TestSlogHandler_InlineGroupDoesNotGainALevel(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(NewSlogHandler(New(&buf))).WithGroup("g")

	logger.Info("msg", slog.Group("", slog.String("k", "v")))

	m := decodeJSON(t, &buf)
	gObj, ok := m["g"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected group g to be an object, got %T (%v)", m["g"], m["g"])
	}
	if gObj["k"] != "v" {
		t.Errorf("inline group field = %v, want g.k = v", gObj["k"])
	}
	if _, ok := gObj[""]; ok {
		t.Errorf("inline group must not gain an empty-key level, got %v", gObj[""])
	}
}
