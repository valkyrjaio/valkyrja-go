/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type RouterContract interface {
	// Dispatch matches the request to a route and runs it.
	Dispatch(request ServerRequestContract) ResponseContract

	// DispatchRoute runs the route for the request.
	DispatchRoute(request ServerRequestContract, route RouteContract) ResponseContract
}
