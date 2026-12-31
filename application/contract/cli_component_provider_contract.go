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
type CliComponentProviderContract interface {
	ComponentProviderContract

	// GetCliProviders returns each CLI route provider of the component.
	GetCliProviders(app ApplicationContract) []clicontract.CliRouteProviderContract
}
