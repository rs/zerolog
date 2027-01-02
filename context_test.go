package zerolog

import (
	"bytes"
	"errors"
	"fmt"
	"runtime"
	"testing"
)

type myError struct{}

func (e *myError) Error() string { return "test" }

func TestContext_StringerNil(t *testing.T) {
	var got, want bytes.Buffer
	withContext := New(&got).With().Stringer("id", nil).Logger()
	withContext.Log().Send()

	log := New(&want)
	log.Log().Stringer("id", nil).Send()

	// Decoding to JSON would hide the difference between CBOR null and embedded JSON.
	if !bytes.Equal(got.Bytes(), want.Bytes()) {
		t.Errorf("Context.Stringer(nil) = % x, want % x", got.Bytes(), want.Bytes())
	}
}

func TestContext_ErrWithStackMarshaler(t *testing.T) {
	// Save original
	original := ErrorStackMarshaler
	defer func() { ErrorStackMarshaler = original }()

	// Set a mock marshaler
	ErrorStackMarshaler = func(err error) interface{} {
		return "stack-trace"
	}

	var buf bytes.Buffer
	log := New(&buf).With().Stack().Err(errors.New("test error")).Logger()

	log.Info().Msg("test message")

	got := decodeIfBinaryToString(buf.Bytes())
	want := `{"level":"info","stack":"stack-trace","error":"test error","message":"test message"}` + "\n"
	if got != want {
		t.Errorf("Context.Err() with stack marshaler = %q, want %q", got, want)
	}
}

func TestContext_AnErrWithNilErrorMarshal(t *testing.T) {
	// Save original
	original := ErrorMarshalFunc
	defer func() { ErrorMarshalFunc = original }()

	// Set marshaler to return a nil error pointer
	ErrorMarshalFunc = func(err error) interface{} {
		return (*myError)(nil) // nil pointer of error type
	}

	var buf bytes.Buffer
	log := New(&buf).With().AnErr("test", errors.New("some error")).Logger()

	log.Info().Msg("test message")

	got := decodeIfBinaryToString(buf.Bytes())
	want := `{"level":"info","message":"test message"}` + "\n" // No "test" field because isNilValue returned true
	if got != want {
		t.Errorf("Context.AnErr() with nil error marshal = %q, want %q", got, want)
	}
}

func TestContext_ErrWithNilStackMarshaler(t *testing.T) {
	// Save original
	original := ErrorStackMarshaler
	defer func() { ErrorStackMarshaler = original }()

	// Set marshaler to return nil
	ErrorStackMarshaler = func(err error) interface{} {
		return nil
	}

	var buf bytes.Buffer
	log := New(&buf).With().Stack().Err(errors.New("test error")).Logger()

	log.Info().Msg("test message")

	got := decodeIfBinaryToString(buf.Bytes())
	// When ErrorStackMarshaler returns nil (no stack trace available for this
	// error), Err() must still log the error value via AnErr. Without a stack
	// field, the output is the same as if Stack() had not been called.
	want := `{"level":"info","error":"test error","message":"test message"}` + "\n"
	if got != want {
		t.Errorf("Context.Err() with nil stack marshaler = %q, want %q", got, want)
	}
}

func TestContext_ErrWithStackMarshalerObject(t *testing.T) {
	// Save original
	original := ErrorStackMarshaler
	defer func() { ErrorStackMarshaler = original }()

	// Set a mock marshaler that returns LogObjectMarshaler
	ErrorStackMarshaler = func(err error) interface{} {
		return logObjectMarshalerImpl{name: "user", age: 30}
	}

	var buf bytes.Buffer
	log := New(&buf).With().Stack().Err(errors.New("test error")).Logger()

	log.Info().Msg("test message")

	got := decodeIfBinaryToString(buf.Bytes())
	want := `{"level":"info","stack":{"name":"user","age":-30},"error":"test error","message":"test message"}` + "\n"
	if got != want {
		t.Errorf("Context.Err() with stack marshaler object = %q, want %q", got, want)
	}
}

func TestContext_ErrWithStackMarshalerError(t *testing.T) {
	// Save original
	original := ErrorStackMarshaler
	defer func() { ErrorStackMarshaler = original }()

	// Set a mock marshaler that returns an error
	ErrorStackMarshaler = func(err error) interface{} {
		return errors.New("stack error")
	}

	var buf bytes.Buffer
	log := New(&buf).With().Stack().Err(errors.New("test error")).Logger()

	log.Info().Msg("test message")

	got := decodeIfBinaryToString(buf.Bytes())
	want := `{"level":"info","stack":"stack error","error":"test error","message":"test message"}` + "\n"
	if got != want {
		t.Errorf("Context.Err() with stack marshaler error = %q, want %q", got, want)
	}
}

func TestContext_ErrWithStackMarshalerInterface(t *testing.T) {
	// Save original
	original := ErrorStackMarshaler
	defer func() { ErrorStackMarshaler = original }()

	// Set a mock marshaler that returns an int
	ErrorStackMarshaler = func(err error) interface{} {
		return 42
	}

	var buf bytes.Buffer
	log := New(&buf).With().Stack().Err(errors.New("test error")).Logger()

	log.Info().Msg("test message")

	got := decodeIfBinaryToString(buf.Bytes())
	want := `{"level":"info","stack":42,"error":"test error","message":"test message"}` + "\n"
	if got != want {
		t.Errorf("Context.Err() with stack marshaler interface = %q, want %q", got, want)
	}
}

func TestContext_CallerWithSkipFrameCountGlobal(t *testing.T) {
	var buf bytes.Buffer
	log := New(&buf).With().CallerWithSkipFrameCount(-1).Logger()

	_, file, line, _ := runtime.Caller(0)
	wantCaller := fmt.Sprintf("%s:%d", file, line+2)
	log.Log().Msg("")

	got := decodeIfBinaryToString(buf.Bytes())
	want := `{"caller":"` + wantCaller + `"}` + "\n"
	if got != want {
		t.Errorf("CallerWithSkipFrameCount(-1) = %q, want %q", got, want)
	}

	origSkip := CallerSkipFrameCount
	defer func() { CallerSkipFrameCount = origSkip }()
	CallerSkipFrameCount = 3

	buf.Reset()
	_, file, line, _ = runtime.Caller(0)
	wantCaller = fmt.Sprintf("%s:%d", file, line+4)
	func() {
		log.Log().Msg("")
	}()

	got = decodeIfBinaryToString(buf.Bytes())
	want = `{"caller":"` + wantCaller + `"}` + "\n"
	if got != want {
		t.Errorf("CallerWithSkipFrameCount(-1) with CallerSkipFrameCount=3 = %q, want %q", got, want)
	}
}
