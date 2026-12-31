/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type HttpMessageThrowable interface {
	HttpThrowable

	// IsHttpMessageThrowable marks the error as one that the HTTP message sub-component raised.
	IsHttpMessageThrowable() bool
}
