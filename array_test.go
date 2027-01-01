package zerolog

import (
	"context"
	"fmt"
	"io"
	"net"
	"testing"
	"time"
)

func TestArray(t *testing.T) {
	a := Arr().
		Bool(true).
		Int(1).
		Int8(2).
		Int16(3).
		Int32(4).
		Int64(5).
		Uint(6).
		Uint8(7).
		Uint16(8).
		Uint32(9).
		Uint64(10).
		Float32(11.98122).
		Float64(12.987654321).
		Str("a").
		Bytes([]byte("b")).
		Hex([]byte{0x1f}).
		RawJSON([]byte(`{"some":"json"}`)).
		RawJSON([]byte(`{"longer":[1111,2222,3333,4444,5555]}`)).
		Time(time.Time{}).
		IPAddr(net.IP{192, 168, 0, 10}).
		IPPrefix(net.IPNet{IP: net.IP{127, 0, 0, 0}, Mask: net.CIDRMask(24, 32)}).
		MACAddr(net.HardwareAddr{0x01, 0x23, 0x45, 0x67, 0x89, 0xab}).
		Interface(struct {
			Pub  string
			Tag  string `json:"tag"`
			priv int
		}{"A", "j", -5}).
		Interface(logObjectMarshalerImpl{
			name: "ZOT",
			age:  35,
		}).
		Dur(0).
		Dict(Dict().
			Str("bar", "baz").
			Int("n", 1),
		).
		Err(nil).
		Err(fmt.Errorf("failure")).
		Err(loggableError{fmt.Errorf("oops")}).
		Object(logObjectMarshalerImpl{
			name: "ZIT",
			age:  22,
		}).
		Type(3.14)

	want := `[true,1,2,3,4,5,6,7,8,9,10,11.98122,12.987654321,"a","b","1f",{"some":"json"},{"longer":[1111,2222,3333,4444,5555]},"0001-01-01T00:00:00Z","192.168.0.10","127.0.0.0/24","01:23:45:67:89:ab",{"Pub":"A","tag":"j"},{"name":"zot","age":-35},0,{"bar":"baz","n":1},null,"failure",{"l":"OOPS"},{"name":"zit","age":-22},"float64"]`
	if got := decodeObjectToStr(a.write([]byte{})); got != want {
		t.Errorf("Array.write()\ngot:  %s\nwant: %s", got, want)
	}
}

func TestArray_MarshalZerologArray(t *testing.T) {
	a := Arr()
	a.MarshalZerologArray(nil) // no-op method, should not panic
}

func TestArrayTypedNilErrors(t *testing.T) {
	var nilErr *net.OpError
	middle := fmt.Errorf("middle")
	const want = `[null,"middle",null]`

	for name, a := range map[string]*Array{
		"Err":  Arr().Err(nilErr).Err(middle).Err(nilErr),
		"Errs": Arr().Errs([]error{nilErr, middle, nilErr}),
	} {
		if got := decodeObjectToStr(a.write(nil)); got != want {
			t.Errorf("%s: got %s, want %s", name, got, want)
		}
	}
}

type inspectObjectMarshaler struct {
	fn func(e *Event)
}

func (m inspectObjectMarshaler) MarshalZerologObject(e *Event) {
	m.fn(e)
}

func TestArray_ObjectPreservesEventState(t *testing.T) {
	type ctxKey struct{}
	ctx := context.WithValue(context.Background(), ctxKey{}, "value")
	hook := HookFunc(func(*Event, Level, string) {})
	logger := New(io.Discard).With().Logger()

	var (
		gotWriterNil bool
		gotLevel     Level
		gotStack     bool
		gotCtxVal    interface{}
		gotHooksLen  int
	)
	e := logger.Info().Stack().Ctx(ctx)
	e.ch = []Hook{hook}
	arr := e.CreateArray().Object(inspectObjectMarshaler{
		fn: func(objEvent *Event) {
			gotWriterNil = objEvent.w == nil
			gotLevel = objEvent.level
			gotStack = objEvent.stack
			gotCtxVal = objEvent.GetCtx().Value(ctxKey{})
			gotHooksLen = len(objEvent.ch)
			objEvent.Str("k", "v")
		},
	})
	e.Array("objects", arr).Msg("test")

	if !gotWriterNil {
		t.Error("expected temporary object event writer to be nil")
	}
	if gotLevel != DebugLevel {
		t.Errorf("level = %v, want %v", gotLevel, DebugLevel)
	}
	if !gotStack {
		t.Error("expected stack flag to be preserved")
	}
	if gotCtxVal != "value" {
		t.Errorf("ctx value = %v, want %q", gotCtxVal, "value")
	}
	if gotHooksLen != 1 {
		t.Errorf("hooks len = %d, want 1", gotHooksLen)
	}
}
