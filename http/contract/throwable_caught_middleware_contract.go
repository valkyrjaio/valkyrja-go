/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type ThrowableCaughtMiddlewareContract interface {
	// ThrowableCaught runs the middleware.
	ThrowableCaught(
		request ServerRequestContract,
		response ResponseContract,
		throwable error,
		handler ThrowableCaughtHandlerContract,
	) ResponseContract
}
