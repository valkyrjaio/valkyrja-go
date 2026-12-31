/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type CliRoutingDataContract interface {
	// GetRoutes returns each route, keyed by its own name.
	GetRoutes() map[string]RouteFactory
}
