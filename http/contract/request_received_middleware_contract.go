/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type RequestReceivedMiddlewareContract interface {
	// RequestReceived runs the middleware.
	RequestReceived(
		request ServerRequestContract,
		handler RequestReceivedHandlerContract,
	) RequestReceivedResultContract
}
