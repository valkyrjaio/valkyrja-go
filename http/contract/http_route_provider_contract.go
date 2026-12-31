/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type HttpRouteProviderContract interface {
	// GetRoutes returns each route that the component registers.
	GetRoutes() []RouteContract
}
