/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type HttpHeaderThrowable interface {
	HttpMessageThrowable

	// IsHttpHeaderThrowable marks the error as one that a header raised.
	IsHttpHeaderThrowable() bool
}
