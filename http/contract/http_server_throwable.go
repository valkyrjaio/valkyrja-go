/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type HttpServerThrowable interface {
	HttpThrowable

	// IsHttpServerThrowable marks the error as one that the HTTP server raised.
	IsHttpServerThrowable() bool
}
