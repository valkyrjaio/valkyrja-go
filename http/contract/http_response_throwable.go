/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type HttpResponseThrowable interface {
	HttpMessageThrowable

	// IsHttpResponseThrowable marks the error as one that a response raised.
	IsHttpResponseThrowable() bool
}
