/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type RouteMatchedHandlerContract interface {
	HandlerContract

	// RouteMatched runs each middleware that the handler holds.
	RouteMatched(input InputContract, route RouteContract) RouteMatchedResultContract
}
