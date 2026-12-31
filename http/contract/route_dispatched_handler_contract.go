/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type RouteDispatchedHandlerContract interface {
	HandlerContract

	// RouteDispatched runs each middleware that the handler holds.
	RouteDispatched(
		request ServerRequestContract,
		response ResponseContract,
		route RouteContract,
	) ResponseContract
}
