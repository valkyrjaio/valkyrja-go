/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type ProcessorContract interface {
	// Route returns the route, prepared.
	Route(route RouteContract) RouteContract
}
