/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

// Package fixtures holds the reusable doubles that the application component's
// tests build on.
package fixtures

import (
	"github.com/valkyrjaio/valkyrja-go/v26/application/contract"
	clicontract "github.com/valkyrjaio/valkyrja-go/v26/cli/contract"
	containercontract "github.com/valkyrjaio/valkyrja-go/v26/container/contract"
	eventcontract "github.com/valkyrjaio/valkyrja-go/v26/event/contract"
	httpcontract "github.com/valkyrjaio/valkyrja-go/v26/http/contract"
)

// ComponentProviderFixture is a component provider that returns what the test
// gives it, and records the application that the walk hands it.
type ComponentProviderFixture struct {
	ComponentProviders []contract.ComponentProviderContract
	ContainerProviders []containercontract.ServiceProviderContract
	EventProviders     []eventcontract.ListenerProviderContract

	Application contract.ApplicationContract
}

// GetComponentProviders returns each component that the provider names.
func (p *ComponentProviderFixture) GetComponentProviders(
	app contract.ApplicationContract,
) []contract.ComponentProviderContract {
	p.Application = app

	return p.ComponentProviders
}

// GetContainerProviders returns each service provider that the provider names.
func (p *ComponentProviderFixture) GetContainerProviders(
	_ contract.ApplicationContract,
) []containercontract.ServiceProviderContract {
	return p.ContainerProviders
}

// GetEventProviders returns each listener provider that the provider names.
func (p *ComponentProviderFixture) GetEventProviders(
	_ contract.ApplicationContract,
) []eventcontract.ListenerProviderContract {
	return p.EventProviders
}

// CliComponentProviderFixture is a CLI component provider that returns the CLI
// route providers that the test gives it, and records the application it receives.
type CliComponentProviderFixture struct {
	ComponentProviderFixture

	CliProviders []clicontract.CliRouteProviderContract

	CliApplication contract.ApplicationContract
}

// GetCliProviders returns each CLI route provider that the provider names.
func (p *CliComponentProviderFixture) GetCliProviders(
	app contract.ApplicationContract,
) []clicontract.CliRouteProviderContract {
	p.CliApplication = app

	return p.CliProviders
}

// HttpComponentProviderFixture is an HTTP component provider that returns the
// HTTP route providers that the test gives it, and records the application it
// receives.
type HttpComponentProviderFixture struct {
	ComponentProviderFixture

	HttpProviders []httpcontract.HttpRouteProviderContract

	HttpApplication contract.ApplicationContract
}

// GetHttpProviders returns each HTTP route provider that the provider names.
func (p *HttpComponentProviderFixture) GetHttpProviders(
	app contract.ApplicationContract,
) []httpcontract.HttpRouteProviderContract {
	p.HttpApplication = app

	return p.HttpProviders
}

// ServiceProviderFixture is a service provider that publishes nothing.
type ServiceProviderFixture struct {
	Name string
}

// Publishers returns no publisher.
func (p *ServiceProviderFixture) Publishers() map[string]containercontract.PublishFunc {
	return map[string]containercontract.PublishFunc{}
}

// ListenerProviderFixture is a listener provider that registers no listener.
type ListenerProviderFixture struct {
	Name string
}

// GetListeners returns no listener.
func (p *ListenerProviderFixture) GetListeners() []eventcontract.ListenerContract {
	return []eventcontract.ListenerContract{}
}

// CliRouteProviderFixture is a CLI route provider that registers no command.
type CliRouteProviderFixture struct {
	Name string
}

// GetRoutes returns no command.
func (p *CliRouteProviderFixture) GetRoutes() []clicontract.RouteContract {
	return []clicontract.RouteContract{}
}

// HttpRouteProviderFixture is an HTTP route provider that registers no route.
type HttpRouteProviderFixture struct {
	Name string
}

// GetRoutes returns no route.
func (p *HttpRouteProviderFixture) GetRoutes() []httpcontract.RouteContract {
	return []httpcontract.RouteContract{}
}
