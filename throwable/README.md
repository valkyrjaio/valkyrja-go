# Throwable

## Introduction

The Throwable component holds the root contract that every framework error
satisfies, and the two base errors that every component error derives from.

Go has no exceptions. An error is a value, and a function returns it. This port
therefore spells a concrete error `*Error` rather than `*Exception`, which is
foreign to Go, and no component throws.

## The Root Contract

`throwable/contract.ValkyrjaThrowable` is the root contract:

```go
type ValkyrjaThrowable interface {
	error

	// GetTraceCode returns a stable identifier for the type of the error and the
	// site that raised it. Two errors of one type raised at the same site share
	// a trace code, and a reader quotes the code to locate the site.
	GetTraceCode() string
}
```

Each component declares a contract of its own that embeds this one, and each
concrete error satisfies the contract of its component.

A component contract adds a marker method, because Go compares an interface by
its method set. Without the marker, a component contract and the root contract
are the same type, and a caller cannot ask which component raised an error.

```go
// Right — the marker makes the contract a type of its own.
type HttpThrowable interface {
	throwablecontract.ValkyrjaThrowable

	IsHttpThrowable() bool
}
```

## The Two Base Errors

The other ports declare these two abstract. Go has no abstract type, so each base
is a struct that a component error embeds. A component never returns a base error
on its own.

| Type                           | Holds                                        |
| :----------------------------- | :------------------------------------------- |
| `ValkyrjaRuntimeError`         | A failure that the caller cannot correct     |
| `ValkyrjaInvalidArgumentError` | A failure that the caller's own value caused |

Each one records its message, its cause, and the call site that raised it.
`errors.Is` and `errors.As` read the cause, because every base implements
`Unwrap`.

```go
// Right — the concrete error embeds its component's base, which embeds one of
// these two.
type HttpUriInvalidPortError struct {
	HttpUriInvalidArgumentError

	port int
}
```

## The Trace Code

`GetTraceCode` returns a stable identifier for the type of an error and the site
that raised it. Two errors of one type raised at the same site share a code, and
a reader quotes the code to locate the site. The message does not change the
code.

The code is the MD5 hash of the recorded frames, written as 32 hexadecimal
digits. The first frame is the constructor of the base error. A component error
adds the frame of its own constructor, so two error types get two codes. The
hash makes a short identifier, and it protects nothing.

## Service Registration

The component registers no service. It holds contracts and base types alone.
