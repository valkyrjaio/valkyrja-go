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
type HttpComponentProviderContract interface {
	ComponentProviderContract

	// GetHttpProviders returns each HTTP route provider of the component.
	GetHttpProviders(app ApplicationContract) []httpcontract.HttpRouteProviderContract
}
