/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type ArgumentContract interface {
	// GetValue returns the value of the argument.
	GetValue() string

	// WithValue returns a copy of the argument with another value.
	WithValue(value string) ArgumentContract
}
