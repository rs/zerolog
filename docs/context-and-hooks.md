---
title: Context and hooks
description: Request-scoped loggers, context.Context integration and hooks in zerolog.
---

# Context and hooks

## Deriving child loggers

A `Logger` is cheap to copy, so build a base logger once and derive children
with `.With()`:

```go
base := zerolog.New(os.Stdout).With().Timestamp().Logger()
reqLog := base.With().Str("request_id", id).Logger()
reqLog.Info().Msg("handling request")
```

`With()` returns a `Context` whose fields are copied into every event the child
logger writes.

## context.Context integration

Zerolog stores a logger inside a `context.Context` with
`logger.WithContext(ctx)` and reads it back with `zerolog.Ctx(ctx)`:

```go
ctx = logger.WithContext(ctx)
log := zerolog.Ctx(ctx).With().Str("component", "worker").Logger()
```

`Logger.WithContext` is a value method: it returns a new `context.Context`
that carries the logger. To read the logger back later, `zerolog.Ctx(ctx)`
looks the logger up in the context; if none is associated it tries
`DefaultContextLogger`, and only falls back to a disabled logger when that is
nil as well. Call sites stay free of nil checks, but a silently disabled
logger does not emit events, so log the store and the read at the same
request boundary.

## Hooks

A `Hook` runs on every event, letting you enrich, sample or route messages.
Implement the `Hook` interface:

```go
type Hook interface {
    Run(e *zerolog.Event, level zerolog.Level, message string)
}
```

Hooks attach to a logger with `Logger.Hook(...)` — there is no
`zerolog.AddGlobalHook`. Register the hook on the logger (or on
`DefaultContextLogger`) to make it apply to every event:

```go
log := zerolog.New(os.Stdout).Hook(pkgerrors.Hook{}).With().Timestamp().Logger()
```

If a hook needs the event's request-scoped Go `context.Context`, call
`Event.Ctx(ctx)` inside `Run`; `pkgerrors` ships a ready hook that records a
stack trace from a `github.com/pkg/errors` value on error events.

## HTTP middleware

The `hlog` package provides `net/http` middleware that injects a logger into
the request context and exposes helpers for request IDs and remote addresses:

```go
h := hlog.NewHandler(log.Logger)
a := hlog.AccessHandler(func(r *http.Request, status, size int, dur time.Duration) { /* ... */ })
r := hlog.RemoteAddrHandler("ip")
```

See the `hlog` package page in the **Go API** tab for the full handler set.
