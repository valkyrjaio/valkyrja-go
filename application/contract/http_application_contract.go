/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

import (
	httpcontract "github.com/valkyrjaio/valkyrja-go/v26/http/contract"
)

//nolint:iface // Each protocol contract repeats the reader that the shared contract declares.
type HttpApplicationContract interface {
	ApplicationContract

	// GetHttpProviders returns every HTTP route provider of every component.
	GetHttpProviders() []httpcontract.HttpRouteProviderContract
}
