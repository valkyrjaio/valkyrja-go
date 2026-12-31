/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type UrlContract interface {
	// GetUrl returns the URL of the route, with the data filled into each
	// parameter of its path.
	GetUrl(name string, data map[string]string) string
}
