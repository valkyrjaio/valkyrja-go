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

type MatcherContract interface {
	// Match returns the route that the path matches, and nil where none
	// matches.
	Match(path string, requestMethod constant.RequestMethod) RouteContract

	// MatchStatic returns the static route that the path matches, and nil where
	// none matches.
	MatchStatic(path string, requestMethod constant.RequestMethod) RouteContract

	// MatchDynamic returns the dynamic route that the path matches, and nil
	// where none matches.
	MatchDynamic(path string, requestMethod constant.RequestMethod) RouteContract
}
