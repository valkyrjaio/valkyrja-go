/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

//nolint:interfacebloat // Parity with the PHP reference implementation.
type ParameterContract interface {
	// GetName returns the name of the parameter.
	GetName() string

	// WithName returns a copy of the parameter under another name.
	WithName(name string) ParameterContract

	// GetRegex returns the regular expression that the parameter matches.
	//
	// Go's regular expressions are RE2, so the pattern carries no delimiter, it
	// spells a named group `(?P<name>…)`, and it holds no lookahead, no
	// lookbehind, and no backreference.
	GetRegex() string

	// WithRegex returns a copy of the parameter for another regular
	// expression.
	WithRegex(regex string) ParameterContract

	// HasCast reports whether the parameter casts its value to a type.
	HasCast() bool

	// GetCast returns what converts the value of the parameter, and nil where
	// the parameter casts nothing.
	GetCast() CastFunc

	// WithCast returns a copy of the parameter for another cast.
	WithCast(cast CastFunc) ParameterContract

	// IsOptional reports whether the path matches without the parameter.
	IsOptional() bool

	// WithIsOptional returns a copy of the parameter with another optional
	// flag.
	WithIsOptional(isOptional bool) ParameterContract

	// ShouldCapture reports whether the router passes the parameter to the
	// handler.
	ShouldCapture() bool

	// WithShouldCapture returns a copy of the parameter with another capture
	// flag.
	WithShouldCapture(shouldCapture bool) ParameterContract

	// GetDefault returns the value that the router uses where the path carries
	// none.
	GetDefault() any

	// WithDefault returns a copy of the parameter for another default value.
	WithDefault(defaultValue any) ParameterContract

	// GetValue returns the value that the path carried.
	GetValue() any

	// WithValue returns a copy of the parameter for another value.
	WithValue(value any) ParameterContract
}
