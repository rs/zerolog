package pkgerrors

import (
	stderrors "errors"
	"fmt"
	"testing"

	"github.com/pkg/errors"
)

type customAsError struct {
	cause error
}

func (e customAsError) Error() string { return e.cause.Error() }

func (e customAsError) As(target interface{}) bool {
	return stderrors.As(e.cause, target)
}

func TestMarshalStackJoinedErrors(t *testing.T) {
	t.Run("errors.Join with stack tracer", func(t *testing.T) {
		err := stderrors.Join(stderrors.New("plain"), errors.New("with stack"))
		got := MarshalStack(err)
		frames, ok := got.([]map[string]string)
		if !ok || len(frames) == 0 {
			t.Fatalf("expected non-empty stack frames, got %#v", got)
		}
		if frames[0][StackSourceFileName] != "stacktrace_join_test.go" {
			t.Errorf("got source %q, want %q", frames[0][StackSourceFileName], "stacktrace_join_test.go")
		}
	})

	t.Run("fmt.Errorf multiple %w with stack tracer", func(t *testing.T) {
		err := fmt.Errorf("multi: %w, %w", stderrors.New("first"), errors.New("second"))
		got := MarshalStack(err)
		frames, ok := got.([]map[string]string)
		if !ok || len(frames) == 0 {
			t.Fatalf("expected non-empty stack frames, got %#v", got)
		}
		if frames[0][StackSourceFileName] != "stacktrace_join_test.go" {
			t.Errorf("got source %q, want %q", frames[0][StackSourceFileName], "stacktrace_join_test.go")
		}
	})

	t.Run("nested joined and wrapped error", func(t *testing.T) {
		inner := fmt.Errorf("wrapped: %w", errors.New("deep"))
		err := stderrors.Join(stderrors.New("a"), stderrors.Join(stderrors.New("b"), inner))
		got := MarshalStack(err)
		frames, ok := got.([]map[string]string)
		if !ok || len(frames) == 0 {
			t.Fatalf("expected non-empty stack frames, got %#v", got)
		}
		if frames[0][StackSourceFileName] != "stacktrace_join_test.go" {
			t.Errorf("got source %q, want %q", frames[0][StackSourceFileName], "stacktrace_join_test.go")
		}
	})

	t.Run("joined errors without stack tracer", func(t *testing.T) {
		err := stderrors.Join(stderrors.New("a"), stderrors.New("b"))
		if got := MarshalStack(err); got != nil {
			t.Fatalf("expected nil stack, got %#v", got)
		}
	})

	t.Run("custom As error forwarding", func(t *testing.T) {
		err := customAsError{cause: errors.New("via As")}
		got := MarshalStack(err)
		frames, ok := got.([]map[string]string)
		if !ok || len(frames) == 0 {
			t.Fatalf("expected non-empty stack frames, got %#v", got)
		}
		if frames[0][StackSourceFileName] != "stacktrace_join_test.go" {
			t.Errorf("got source %q, want %q", frames[0][StackSourceFileName], "stacktrace_join_test.go")
		}
	})

	t.Run("nil error", func(t *testing.T) {
		if got := MarshalStack(nil); got != nil {
			t.Fatalf("expected nil stack, got %#v", got)
		}
	})
}
