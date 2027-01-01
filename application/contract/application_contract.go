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
type ApplicationContract interface {
	// GetContainer returns the container of the application.
	GetContainer() containercontract.ContainerContract

	// PublishProviderCallbacks runs each callback that the config holds, and then
	// walks the provider tree unless the container holds the container data. It
	// returns an error where a component provider names itself through its
	// dependencies.
	PublishProviderCallbacks() error

	// GetProviders returns every component provider, including the ones that a
	// component provider names.
	GetProviders() []ComponentProviderContract

	// GetContainerProviders returns every service provider of every component.
	GetContainerProviders() []containercontract.ServiceProviderContract

	// GetEventProviders returns every listener provider of every component.
	GetEventProviders() []eventcontract.ListenerProviderContract

	// GetCliProviders returns every CLI route provider of every component.
	GetCliProviders() []clicontract.CliRouteProviderContract

	// GetHttpProviders returns every HTTP route provider of every component.
	GetHttpProviders() []httpcontract.HttpRouteProviderContract

	// GetDebugMode reports whether the application runs in debug mode.
	GetDebugMode() bool

	// GetEnvironment returns the environment that the application runs in.
	GetEnvironment() string

	// GetVersion returns the version of the application.
	GetVersion() string
}
