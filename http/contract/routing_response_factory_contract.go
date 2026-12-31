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

type RoutingResponseFactoryContract interface {
	// CreateRouteRedirectResponse builds a response that sends the client to
	// the route.
	CreateRouteRedirectResponse(
		name string,
		data map[string]string,
		statusCode constant.StatusCode,
		headers HeaderCollectionContract,
	) RedirectResponseContract
}
