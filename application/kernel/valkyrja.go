/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

// Package kernel holds the applications and the child applications.
package kernel

import (
	"os"

	"github.com/valkyrjaio/valkyrja-go/v26/application/contract"
	containercontract "github.com/valkyrjaio/valkyrja-go/v26/container/contract"
	eventcontract "github.com/valkyrjaio/valkyrja-go/v26/event/contract"
)

// timezoneEnvName is the environment variable that the Go runtime reads a
// timezone from, the same one that the TypeScript port writes.
const timezoneEnvName = "TZ"

type Valkyrja struct {
	// app is what each provider and each callback receives: the protocol
	// application that wraps this one, so a provider can assert its contract.
	app       contract.ApplicationContract
	container containercontract.ContainerContract
	config    contract.ConfigContract

	providers        []contract.ComponentProviderContract
	serviceProviders []containercontract.ServiceProviderContract
	eventProviders   []eventcontract.ListenerProviderContract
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

	app.app = app

	app.bootstrapTimezone()

	return app
}

// GetContainer returns the container of the application.
func (a *Valkyrja) GetContainer() containercontract.ContainerContract {
	return a.container
}

// PublishProviderCallbacks runs each callback that the config holds.
func (a *Valkyrja) PublishProviderCallbacks() {
	for _, callback := range a.config.GetCallbacks() {
		callback(a.app)
	}
}

// GetProviders returns every component provider, including the ones that a
// component provider names.
func (a *Valkyrja) GetProviders() []contract.ComponentProviderContract {
	if len(a.providers) > 0 {
		return a.providers
	}

	seen := map[contract.ComponentProviderContract]bool{}

	for _, provider := range a.config.GetProviders() {
		a.collectProviders(provider, seen)
	}

	return a.providers
}

// GetContainerProviders returns every service provider of every component.
func (a *Valkyrja) GetContainerProviders() []containercontract.ServiceProviderContract {
	if len(a.serviceProviders) > 0 {
		return a.serviceProviders
	}

	seen := map[containercontract.ServiceProviderContract]bool{}

	for _, provider := range a.GetProviders() {
		for _, serviceProvider := range provider.GetContainerProviders(a.app) {
			if seen[serviceProvider] {
				continue
			}

			seen[serviceProvider] = true

			a.serviceProviders = append(a.serviceProviders, serviceProvider)
		}
	}

	return a.serviceProviders
}

// GetEventProviders returns every listener provider of every component.
func (a *Valkyrja) GetEventProviders() []eventcontract.ListenerProviderContract {
	if len(a.eventProviders) > 0 {
		return a.eventProviders
	}

	seen := map[eventcontract.ListenerProviderContract]bool{}

	for _, provider := range a.GetProviders() {
		for _, eventProvider := range provider.GetEventProviders(a.app) {
			if seen[eventProvider] {
				continue
			}

			seen[eventProvider] = true

			a.eventProviders = append(a.eventProviders, eventProvider)
		}
	}

	return a.eventProviders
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

// collectProviders walks what the provider names, depth first, and records the
// provider after the ones it names.
func (a *Valkyrja) collectProviders(
	provider contract.ComponentProviderContract,
	seen map[contract.ComponentProviderContract]bool,
) {
	if seen[provider] {
		return
	}

	seen[provider] = true

	for _, subProvider := range provider.GetComponentProviders(a.app) {
		a.collectProviders(subProvider, seen)
	}

	a.providers = append(a.providers, provider)
}

// wrap sets the protocol application that wraps this one. It panics where a
// protocol application wraps this one already, or where the walk has run.
func (a *Valkyrja) wrap(protocolApp contract.ApplicationContract) {
	if a.app != contract.ApplicationContract(a) {
		panic("kernel: the application is wrapped by a protocol application already")
	}

	if len(a.providers) > 0 {
		panic("kernel: the application has walked its providers already")
	}

	a.app = protocolApp
}

// bootstrapTimezone sets the timezone that the config names.
func (a *Valkyrja) bootstrapTimezone() {
	// The other ports assign the variable and read no result, so a failure
	// here changes nothing that the application can act on.
	_ = os.Setenv(timezoneEnvName, a.config.GetTimezone())
}
