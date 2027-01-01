/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

// Package exception holds the two base errors that every framework error
// derives from.
//
// The other ports declare these two types abstract. Go has no abstract type, so
// each base is a struct that a component error embeds. A component never
// returns a base error on its own; it returns one of its own concrete errors.
package exception

import (
	"crypto/md5" //nolint:gosec // The code identifies a failure and protects nothing, and every port uses MD5.
	"encoding/hex"
	"runtime"
	"strconv"
	"strings"
)

// traceDepth is the number of call frames that an error records. The frames
// identify the code path that raised the error, so a shallow trace is sufficient.
const traceDepth = 32

// traceSkip drops the frames of runtime.Callers and newValkyrjaError. The
// constructor that called newValkyrjaError stays, because its name tells the
// type of the error.
const traceSkip = 2

type valkyrjaError struct {
	message string
	cause   error
	trace   []uintptr
}

// newValkyrjaError records the message, the cause, and the call site.
func newValkyrjaError(message string, cause error) valkyrjaError {
	programCounters := make([]uintptr, traceDepth)
	recorded := runtime.Callers(traceSkip, programCounters)

	return valkyrjaError{
		message: message,
		cause:   cause,
		trace:   programCounters[:recorded],
	}
}

// Error returns the message.
func (e *valkyrjaError) Error() string {
	return e.message
}

// Unwrap returns the cause, and nil where the error has no cause.
func (e *valkyrjaError) Unwrap() error {
	return e.cause
}

// GetTraceCode returns a stable identifier for the type of the error and the
// code path that raised it.
func (e *valkyrjaError) GetTraceCode() string {
	digest := md5.Sum([]byte(e.getTraceSignature())) //nolint:gosec // The code protects nothing.

	return hex.EncodeToString(digest[:])
}

// getTraceSignature renders the recorded frames as `function:line` lines.
func (e *valkyrjaError) getTraceSignature() string {
	frames := runtime.CallersFrames(e.trace)

	signature := &strings.Builder{}

	for {
		frame, more := frames.Next()

		signature.WriteString(frame.Function)
		signature.WriteByte(':')
		signature.WriteString(strconv.Itoa(frame.Line))
		signature.WriteByte('\n')

		if !more {
			break
		}
	}

	return signature.String()
}

type ValkyrjaRuntimeError struct {
	valkyrjaError
}

// NewValkyrjaRuntimeError builds the base runtime error that a component error
// embeds.
func NewValkyrjaRuntimeError(message string, cause error) ValkyrjaRuntimeError {
	return ValkyrjaRuntimeError{valkyrjaError: newValkyrjaError(message, cause)}
}

type ValkyrjaInvalidArgumentError struct {
	valkyrjaError
}

// NewValkyrjaInvalidArgumentError builds the base invalid-argument error that a
// component error embeds.
func NewValkyrjaInvalidArgumentError(message string, cause error) ValkyrjaInvalidArgumentError {
	return ValkyrjaInvalidArgumentError{valkyrjaError: newValkyrjaError(message, cause)}
}
