/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type RequestStructContract interface {
	StructContract

	// GetDataFromRequest returns the fields that the struct names, read from
	// the request.
	GetDataFromRequest(request ServerRequestContract) map[string]any

	// DetermineIfRequestContainsExtraData reports whether the request carries a
	// field that the struct does not name.
	DetermineIfRequestContainsExtraData(request ServerRequestContract) bool
}
