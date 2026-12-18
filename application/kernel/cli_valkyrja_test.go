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

var _ contract.CliApplicationContract = (*kernel.CliValkyrja)(nil)

// newCliApplication builds a CLI application over an empty container and a
// config that holds the providers.
func newCliApplication(providers ...contract.ComponentProviderContract) *kernel.CliValkyrja {
	return kernel.NewCliValkyrja(newApplication(providers...))
}

func TestTheCliApplicationReadsOnlyCliComponentProviders(t *testing.T) {
	t.Parallel()

	cliProvider := &fixtures.CliRouteProviderFixture{Name: testName}

	app := newCliApplication(
		&fixtures.ComponentProviderFixture{},
		&fixtures.HttpComponentProviderFixture{
			HttpProviders: []httpcontract.HttpRouteProviderContract{&fixtures.HttpRouteProviderFixture{Name: testName}},
		},
		&fixtures.CliComponentProviderFixture{
			CliProviders: []clicontract.CliRouteProviderContract{cliProvider},
		},
	)

	providers := app.GetCliProviders()

	if len(providers) != 1 {
		t.Fatalf("GetCliProviders must read the CLI component only, but returned: %d", len(providers))
	}

	if providers[0] != clicontract.CliRouteProviderContract(cliProvider) {
		t.Errorf("GetCliProviders must return the CLI route provider, but returned: %T", providers[0])
	}
}

func TestTheCliApplicationCollectsAnCliRouteProviderOnce(t *testing.T) {
	t.Parallel()

	cliProvider := &fixtures.CliRouteProviderFixture{Name: testName}

	app := newCliApplication(
		&fixtures.CliComponentProviderFixture{
			CliProviders: []clicontract.CliRouteProviderContract{cliProvider},
		},
		&fixtures.CliComponentProviderFixture{
			CliProviders: []clicontract.CliRouteProviderContract{cliProvider},
		},
	)

	if len(app.GetCliProviders()) != 1 {
		t.Errorf("a CLI provider that two components name must be collected once, but got: %d",
			len(app.GetCliProviders()))
	}
}

func TestTheCliApplicationWalksOnlyOnce(t *testing.T) {
	t.Parallel()

	component := &fixtures.CliComponentProviderFixture{
		CliProviders: []clicontract.CliRouteProviderContract{&fixtures.CliRouteProviderFixture{Name: testName}},
	}

	app := newCliApplication(component)

	// Walk once, then give the component a second provider. A second walk would
	// find it; the held result does not.
	app.GetCliProviders()

	component.CliProviders = append(component.CliProviders, &fixtures.CliRouteProviderFixture{Name: testName})

	if len(app.GetCliProviders()) != 1 {
		t.Errorf("GetCliProviders must walk only once, but returned: %d", len(app.GetCliProviders()))
	}
}

func TestTheCliApplicationHandsItselfToEachProviderAndCallback(t *testing.T) {
	t.Parallel()

	var received contract.ApplicationContract

	component := &fixtures.CliComponentProviderFixture{}
	config := data.NewConfig(component)
	config.Callbacks = []contract.ApplicationCallbackFunc{
		func(app contract.ApplicationContract) { received = app },
	}

	app := kernel.NewCliValkyrja(kernel.NewValkyrja(manager.NewContainer(nil), config))

	app.GetCliProviders()
	app.PublishProviderCallbacks()

	if component.Application != contract.ApplicationContract(app) {
		t.Errorf("the walk must hand the provider the CLI application, but handed: %T", component.Application)
	}

	if component.CliApplication != contract.ApplicationContract(app) {
		t.Errorf("the CLI reader must hand the provider the CLI application, but handed: %T",
			component.CliApplication)
	}

	if received != contract.ApplicationContract(app) {
		t.Errorf("a callback must receive the CLI application, but received: %T", received)
	}
}

func TestTheCliApplicationPanicsOnAnApplicationThatIsWrappedAlready(t *testing.T) {
	t.Parallel()

	shared := newApplication()
	kernel.NewCliValkyrja(shared)

	defer func() {
		if recover() == nil {
			t.Error("wrapping a wrapped application must panic, but did not")
		}
	}()

	kernel.NewCliValkyrja(shared)
}

func TestTheCliApplicationPanicsOnAnApplicationThatHasWalked(t *testing.T) {
	t.Parallel()

	shared := newApplication(&fixtures.ComponentProviderFixture{})
	shared.GetProviders()

	defer func() {
		if recover() == nil {
			t.Error("wrapping an application that has walked must panic, but did not")
		}
	}()

	kernel.NewCliValkyrja(shared)
}
