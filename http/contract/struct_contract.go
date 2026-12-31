/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type StructContract interface {
	// GetName returns the name of the field.
	GetName() string

	// GetValue returns the value of the field.
	GetValue() any
}
