/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type RouteNotMatchedMiddlewareContract interface {
	// RouteNotMatched runs the middleware.
	RouteNotMatched(
		request ServerRequestContract,
		response ResponseContract,
		handler RouteNotMatchedHandlerContract,
	) ResponseContract
}
