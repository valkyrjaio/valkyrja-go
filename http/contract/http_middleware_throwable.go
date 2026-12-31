/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type HttpMiddlewareThrowable interface {
	HttpThrowable

	// IsHttpMiddlewareThrowable marks the error as one that the HTTP middleware raised.
	IsHttpMiddlewareThrowable() bool
}
