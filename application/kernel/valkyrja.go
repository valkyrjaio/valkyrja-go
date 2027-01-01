/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

// Package kernel holds the application and the child application.
package kernel

import (
	"os"
	"reflect"
	"slices"

	"github.com/valkyrjaio/valkyrja-go/v26/application/contract"
	"github.com/valkyrjaio/valkyrja-go/v26/application/throwable/exception"
	clicontract "github.com/valkyrjaio/valkyrja-go/v26/cli/contract"
	containerconstant "github.com/valkyrjaio/valkyrja-go/v26/container/constant"
	containercontract "github.com/valkyrjaio/valkyrja-go/v26/container/contract"
	eventcontract "github.com/valkyrjaio/valkyrja-go/v26/event/contract"
	httpcontract "github.com/valkyrjaio/valkyrja-go/v26/http/contract"
)

// timezoneEnvName is the environment variable that the Go runtime reads a
// timezone from, the same one that the TypeScript port writes.
const timezoneEnvName = "TZ"

type Valkyrja struct {
	container containercontract.ContainerContract
	config    contract.ConfigContract

	providers          []contract.ComponentProviderContract
	providersError     error
	serviceProviders   []containercontract.ServiceProviderContract
	eventProviders     []eventcontract.ListenerProviderContract
	cliRouteProviders  []clicontract.CliRouteProviderContract
	httpRouteProviders []httpcontract.HttpRouteProviderContract
}

// NewValkyrja builds the application over a container and a config, and sets the
// timezone that the config names.
func NewValkyrja(
	container containercontract.ContainerContract,
	config contract.ConfigContract,
) *Valkyrja {
	app := &Valkyrja{
		container: container,
		config:    config,
	}

	app.bootstrapTimezone()

	return app
}

// GetContainer returns the container of the application.
func (a *Valkyrja) GetContainer() containercontract.ContainerContract {
	return a.container
}

// PublishProviderCallbacks runs each callback that the config holds, and then
// walks the provider tree unless the container holds the container data. It
// returns an error where a component provider names itself through its
// dependencies.
func (a *Valkyrja) PublishProviderCallbacks() error {
	for _, callback := range a.config.GetCallbacks() {
		callback(a)
	}

	// The container data replaces the walk, and a callback can set it. A walk
	// that failed before this point built that data from no provider.
	if a.providersError == nil && a.container.IsSingleton(containerconstant.ContainerDataServiceID) {
		return nil
	}

	return a.walkProviders()
}

// GetProviders returns every component provider, including the ones that a
// component provider names. It returns none where the tree holds a cycle, which
// PublishProviderCallbacks reports.
func (a *Valkyrja) GetProviders() []contract.ComponentProviderContract {
	_ = a.walkProviders()

	return a.providers
}

// GetContainerProviders returns every service provider of every component.
func (a *Valkyrja) GetContainerProviders() []containercontract.ServiceProviderContract {
	if len(a.serviceProviders) > 0 {
		return a.serviceProviders
	}

	for _, provider := range a.GetProviders() {
		a.serviceProviders = append(a.serviceProviders, provider.GetContainerProviders(a)...)
	}

	return a.serviceProviders
}

// GetEventProviders returns every listener provider of every component.
func (a *Valkyrja) GetEventProviders() []eventcontract.ListenerProviderContract {
	if len(a.eventProviders) > 0 {
		return a.eventProviders
	}

	for _, provider := range a.GetProviders() {
		a.eventProviders = append(a.eventProviders, provider.GetEventProviders(a)...)
	}

	return a.eventProviders
}

// GetCliProviders returns every CLI route provider of every component.
func (a *Valkyrja) GetCliProviders() []clicontract.CliRouteProviderContract {
	if len(a.cliRouteProviders) > 0 {
		return a.cliRouteProviders
	}

	for _, provider := range a.GetProviders() {
		a.cliRouteProviders = append(a.cliRouteProviders, provider.GetCliProviders(a)...)
	}

	return a.cliRouteProviders
}

// GetHttpProviders returns every HTTP route provider of every component.
func (a *Valkyrja) GetHttpProviders() []httpcontract.HttpRouteProviderContract {
	if len(a.httpRouteProviders) > 0 {
		return a.httpRouteProviders
	}

	for _, provider := range a.GetProviders() {
		a.httpRouteProviders = append(a.httpRouteProviders, provider.GetHttpProviders(a)...)
	}

	return a.httpRouteProviders
}

// GetDebugMode reports whether the application runs in debug mode.
func (a *Valkyrja) GetDebugMode() bool {
	return a.config.GetDebugMode()
}

// GetEnvironment returns the environment that the application runs in.
func (a *Valkyrja) GetEnvironment() string {
	return a.config.GetEnvironment()
}

// GetVersion returns the version of the application.
func (a *Valkyrja) GetVersion() string {
	return a.config.GetVersion()
}

// walkProviders walks the provider tree once. A walk that fails holds no partial
// list.
func (a *Valkyrja) walkProviders() error {
	if len(a.providers) > 0 || a.providersError != nil {
		return a.providersError
	}

	for _, provider := range a.config.GetProviders() {
		err := a.collectProviders(provider, nil)
		if err != nil {
			a.providers = nil
			a.providersError = err

			return err
		}
	}

	return nil
}

// collectProviders walks what the provider names, depth first, and records the
// provider after the ones it names. The path holds the types of the providers
// from the config to this one.
func (a *Valkyrja) collectProviders(
	provider contract.ComponentProviderContract,
	path []reflect.Type,
) error {
	// A provider list constructs a new instance each time it runs, so the path
	// compares types.
	providerType := reflect.TypeOf(provider)
	isCycle := slices.Contains(path, providerType)
	path = append(path, providerType)

	if isCycle {
		return exception.NewApplicationProviderCycleError(getTypeNames(path))
	}

	for _, subProvider := range provider.GetComponentProviders(a) {
		err := a.collectProviders(subProvider, path)
		if err != nil {
			return err
		}
	}

	a.providers = append(a.providers, provider)

	return nil
}

// bootstrapTimezone sets the timezone that the config names.
func (a *Valkyrja) bootstrapTimezone() {
	// The other ports assign the variable and read no result, so a failure
	// here changes nothing that the application can act on.
	_ = os.Setenv(timezoneEnvName, a.config.GetTimezone())
}

// getTypeNames returns the name of each type without its package.
func getTypeNames(types []reflect.Type) []string {
	names := make([]string, 0, len(types))

	for _, providerType := range types {
		if providerType.Kind() == reflect.Pointer {
			providerType = providerType.Elem()
		}

		names = append(names, providerType.Name())
	}

	return names
}
