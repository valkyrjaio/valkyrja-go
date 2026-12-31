/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

import (
	"github.com/valkyrjaio/valkyrja-go/v26/http/message/constant"
)

type HttpRoutingDataContract interface {
	// GetRoutes returns each route, keyed by its own name.
	GetRoutes() map[string]RouteFactory

	// GetPaths returns the name of the route at each static path, keyed by
	// request method and then by path.
	GetPaths() map[constant.RequestMethod]map[string]string

	// GetRegexes returns the name of the route at each dynamic path, keyed by
	// request method and then by regular expression.
	GetRegexes() map[constant.RequestMethod]map[string]string
}
