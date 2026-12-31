/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type LogConfigContract interface {
	// GetDefaultLogger returns the binding key of the logger that the
	// application writes through.
	GetDefaultLogger() string
}
