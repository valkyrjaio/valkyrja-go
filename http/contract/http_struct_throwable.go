/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type HttpStructThrowable interface {
	HttpThrowable

	// IsHttpStructThrowable marks the error as one that a request struct or a response struct raised.
	IsHttpStructThrowable() bool
}
