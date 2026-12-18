/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package kernel_test

import (
	"testing"

	"github.com/valkyrjaio/valkyrja-go/v26/application/contract"
	"github.com/valkyrjaio/valkyrja-go/v26/application/data"
	"github.com/valkyrjaio/valkyrja-go/v26/application/fixtures"
	"github.com/valkyrjaio/valkyrja-go/v26/application/kernel"
	clicontract "github.com/valkyrjaio/valkyrja-go/v26/cli/contract"
	"github.com/valkyrjaio/valkyrja-go/v26/container/manager"
	httpcontract "github.com/valkyrjaio/valkyrja-go/v26/http/contract"
)

var _ contract.HttpApplicationContract = (*kernel.HttpValkyrja)(nil)

// newHttpApplication builds an HTTP application over an empty container and a
// config that holds the providers.
func newHttpApplication(providers ...contract.ComponentProviderContract) *kernel.HttpValkyrja {
	return kernel.NewHttpValkyrja(newApplication(providers...))
}

func TestTheHttpApplicationReadsOnlyHttpComponentProviders(t *testing.T) {
	t.Parallel()

	httpProvider := &fixtures.HttpRouteProviderFixture{Name: testName}

	app := newHttpApplication(
		&fixtures.ComponentProviderFixture{},
		&fixtures.CliComponentProviderFixture{
			CliProviders: []clicontract.CliRouteProviderContract{&fixtures.CliRouteProviderFixture{Name: testName}},
		},
		&fixtures.HttpComponentProviderFixture{
			HttpProviders: []httpcontract.HttpRouteProviderContract{httpProvider},
		},
	)

	providers := app.GetHttpProviders()

	if len(providers) != 1 {
		t.Fatalf("GetHttpProviders must read the HTTP component only, but returned: %d", len(providers))
	}

	if providers[0] != httpcontract.HttpRouteProviderContract(httpProvider) {
		t.Errorf("GetHttpProviders must return the HTTP route provider, but returned: %T", providers[0])
	}
}

func TestTheHttpApplicationCollectsAnHttpRouteProviderOnce(t *testing.T) {
	t.Parallel()

	httpProvider := &fixtures.HttpRouteProviderFixture{Name: testName}

	app := newHttpApplication(
		&fixtures.HttpComponentProviderFixture{
			HttpProviders: []httpcontract.HttpRouteProviderContract{httpProvider},
		},
		&fixtures.HttpComponentProviderFixture{
			HttpProviders: []httpcontract.HttpRouteProviderContract{httpProvider},
		},
	)

	if len(app.GetHttpProviders()) != 1 {
		t.Errorf("an HTTP provider that two components name must be collected once, but got: %d",
			len(app.GetHttpProviders()))
	}
}

func TestTheHttpApplicationWalksOnlyOnce(t *testing.T) {
	t.Parallel()

	component := &fixtures.HttpComponentProviderFixture{
		HttpProviders: []httpcontract.HttpRouteProviderContract{&fixtures.HttpRouteProviderFixture{Name: testName}},
	}

	app := newHttpApplication(component)

	// Walk once, then give the component a second provider. A second walk would
	// find it; the held result does not.
	app.GetHttpProviders()

	component.HttpProviders = append(component.HttpProviders, &fixtures.HttpRouteProviderFixture{Name: testName})

	if len(app.GetHttpProviders()) != 1 {
		t.Errorf("GetHttpProviders must walk only once, but returned: %d", len(app.GetHttpProviders()))
	}
}

func TestTheHttpApplicationHandsItselfToEachProviderAndCallback(t *testing.T) {
	t.Parallel()

	var received contract.ApplicationContract

	component := &fixtures.HttpComponentProviderFixture{}
	config := data.NewConfig(component)
	config.Callbacks = []contract.ApplicationCallbackFunc{
		func(app contract.ApplicationContract) { received = app },
	}

	app := kernel.NewHttpValkyrja(kernel.NewValkyrja(manager.NewContainer(nil), config))

	app.GetHttpProviders()
	app.PublishProviderCallbacks()

	if component.Application != contract.ApplicationContract(app) {
		t.Errorf("the walk must hand the provider the HTTP application, but handed: %T", component.Application)
	}

	if component.HttpApplication != contract.ApplicationContract(app) {
		t.Errorf("the HTTP reader must hand the provider the HTTP application, but handed: %T",
			component.HttpApplication)
	}

	if received != contract.ApplicationContract(app) {
		t.Errorf("a callback must receive the HTTP application, but received: %T", received)
	}
}

func TestTheHttpApplicationPanicsOnAnApplicationThatIsWrappedAlready(t *testing.T) {
	t.Parallel()

	shared := newApplication()
	kernel.NewHttpValkyrja(shared)

	defer func() {
		if recover() == nil {
			t.Error("wrapping a wrapped application must panic, but did not")
		}
	}()

	kernel.NewHttpValkyrja(shared)
}

func TestTheHttpApplicationPanicsOnAnApplicationThatHasWalked(t *testing.T) {
	t.Parallel()

	shared := newApplication(&fixtures.ComponentProviderFixture{})
	shared.GetProviders()

	defer func() {
		if recover() == nil {
			t.Error("wrapping an application that has walked must panic, but did not")
		}
	}()

	kernel.NewHttpValkyrja(shared)
}
