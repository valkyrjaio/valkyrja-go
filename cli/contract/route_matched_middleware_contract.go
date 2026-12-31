/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type RouteMatchedMiddlewareContract interface {
	// RouteMatched runs the middleware.
	RouteMatched(
		input InputContract,
		route RouteContract,
		handler RouteMatchedHandlerContract,
	) RouteMatchedResultContract
}
