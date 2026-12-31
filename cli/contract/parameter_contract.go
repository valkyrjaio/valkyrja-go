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

	// HasCast reports whether the parameter casts its values to a type.
	HasCast() bool

	// GetCast returns what converts the values of the parameter, and nil where
	// the parameter casts nothing.
	GetCast() CastFunc

	// WithCast returns a copy of the parameter for another cast.
	WithCast(cast CastFunc) ParameterContract

	// WithoutCast returns a copy of the parameter with no cast.
	WithoutCast() ParameterContract

	// GetDescription returns the description that the help text prints.
	GetDescription() string

	// WithDescription returns a copy of the parameter with another
	// description.
	WithDescription(description string) ParameterContract

	// GetCastValues returns each value, cast to the type that the parameter
	// names, and reports a failure where a value does not convert.
	GetCastValues() ([]any, error)

	// IsProvided reports whether the caller gave the parameter, with or
	// without a value.
	IsProvided() bool

	// HasFirstValue reports whether the caller gave the parameter a first
	// value that is not empty.
	HasFirstValue() bool

	// GetFirstValue returns the first value that the caller gave.
	GetFirstValue() string

	// AreValuesValid reports whether every value is one that the parameter
	// accepts.
	AreValuesValid() bool

	// ValidateValues reports a failure where a value is one that the parameter
	// does not accept.
	//
	// The other ports throw here and return the parameter, so a caller chains
	// the call. Go reports a failure with an error instead.
	ValidateValues() error
}
