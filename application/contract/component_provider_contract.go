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
	containercontract "github.com/valkyrjaio/valkyrja-go/v26/container/contract"
	eventcontract "github.com/valkyrjaio/valkyrja-go/v26/event/contract"
	httpcontract "github.com/valkyrjaio/valkyrja-go/v26/http/contract"
)

//nolint:iface // Each protocol contract repeats the reader that the shared contract declares.
type ComponentProviderContract interface {
	// GetComponentProviders returns each component that this component needs.
	GetComponentProviders(app ApplicationContract) []ComponentProviderContract

	// GetContainerProviders returns each service provider of the component.
	GetContainerProviders(app ApplicationContract) []containercontract.ServiceProviderContract

	// GetEventProviders returns each listener provider of the component.
	GetEventProviders(app ApplicationContract) []eventcontract.ListenerProviderContract

	// GetCliProviders returns each CLI route provider of the component.
	GetCliProviders(app ApplicationContract) []clicontract.CliRouteProviderContract

	// GetHttpProviders returns each HTTP route provider of the component.
	GetHttpProviders(app ApplicationContract) []httpcontract.HttpRouteProviderContract
}
