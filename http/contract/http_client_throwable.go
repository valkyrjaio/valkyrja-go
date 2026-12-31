/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type HttpClientThrowable interface {
	HttpThrowable

	// IsHttpClientThrowable marks the error as one that the HTTP client raised.
	IsHttpClientThrowable() bool
}
