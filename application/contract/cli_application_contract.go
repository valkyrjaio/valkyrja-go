/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

import (
	clicontract "github.com/valkyrjaio/valkyrja-go/v26/cli/contract"
)

//nolint:iface // Each protocol contract repeats the reader that the shared contract declares.
type CliApplicationContract interface {
	ApplicationContract

	// GetCliProviders returns every CLI route provider of every component.
	GetCliProviders() []clicontract.CliRouteProviderContract
}
