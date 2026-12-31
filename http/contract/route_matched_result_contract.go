/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type RouteMatchedResultContract interface {
	// GetRoute returns the route that the next middleware receives.
	GetRoute() RouteContract

	// GetResponse returns the response that ends the run, and nil where the run
	// continues.
	GetResponse() ResponseContract

	// IsResponse reports whether the result ends the run with a response.
	IsResponse() bool
}
