/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type ValueContract interface {
	// GetComponents returns each component of the value.
	GetComponents() []ComponentContract

	// WithComponents returns a copy of the value with other components.
	WithComponents(components ...ComponentContract) ValueContract

	// WithAddedComponents returns a copy of the value with the components
	// added after the ones it holds.
	WithAddedComponents(components ...ComponentContract) ValueContract

	// String returns the whole value as a string.
	String() string
}
