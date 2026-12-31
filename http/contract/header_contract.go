/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type HeaderContract interface {
	// GetName returns the name of the header, as the sender wrote it.
	GetName() string

	// GetNormalizedName returns the name of the header in lower case, which is
	// the form that the collection keys on.
	GetNormalizedName() string

	// WithName returns a copy of the header under another name.
	WithName(name string) HeaderContract

	// GetValues returns each value of the header.
	GetValues() []ValueContract

	// WithValues returns a copy of the header with other values.
	WithValues(values ...ValueContract) HeaderContract

	// WithAddedValues returns a copy of the header with the values added after
	// the ones it holds.
	WithAddedValues(values ...ValueContract) HeaderContract

	// GetHeaderLine returns every value of the header as one comma-separated
	// string.
	GetHeaderLine() string

	// String returns the whole header as a string.
	String() string
}
