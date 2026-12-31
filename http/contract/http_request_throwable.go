/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type HttpRequestThrowable interface {
	HttpMessageThrowable

	// IsHttpRequestThrowable marks the error as one that a request raised.
	IsHttpRequestThrowable() bool
}
