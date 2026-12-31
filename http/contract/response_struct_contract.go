/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type ResponseStructContract interface {
	StructContract

	// GetStructuredData returns the data in the shape that the struct names. It
	// keeps every field where includeAll is true.
	GetStructuredData(data map[string]any, includeAll bool) map[string]any
}
