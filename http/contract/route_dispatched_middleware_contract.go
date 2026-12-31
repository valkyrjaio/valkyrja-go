/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type RouteDispatchedMiddlewareContract interface {
	// RouteDispatched runs the middleware.
	RouteDispatched(
		request ServerRequestContract,
		response ResponseContract,
		route RouteContract,
		handler RouteDispatchedHandlerContract,
	) ResponseContract
}
