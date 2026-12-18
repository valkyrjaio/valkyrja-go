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
	"github.com/valkyrjaio/valkyrja-go/v26/application/fixtures"
	"github.com/valkyrjaio/valkyrja-go/v26/application/kernel"
	"github.com/valkyrjaio/valkyrja-go/v26/container/manager"
	httpcontract "github.com/valkyrjaio/valkyrja-go/v26/http/contract"
)

var _ contract.HttpApplicationContract = (*kernel.HttpChildApplication)(nil)

func TestTheHttpChildHoldsItsOwnContainer(t *testing.T) {
	t.Parallel()

	parent := newHttpApplication()
	child := kernel.NewHttpChildApplication(parent, manager.NewContainer(nil))

	if child.GetContainer() == parent.GetContainer() {
		t.Error("the HTTP child must hold its own container, but holds the parent's")
	}
}

func TestTheHttpChildReadsItsParentsHttpProviders(t *testing.T) {
	t.Parallel()

	httpProvider := &fixtures.HttpRouteProviderFixture{Name: testName}

	parent := newHttpApplication(&fixtures.HttpComponentProviderFixture{
		HttpProviders: []httpcontract.HttpRouteProviderContract{httpProvider},
	})
	child := kernel.NewHttpChildApplication(parent, manager.NewContainer(nil))

	providers := child.GetHttpProviders()

	if len(providers) != 1 || providers[0] != httpcontract.HttpRouteProviderContract(httpProvider) {
		t.Errorf("the HTTP child must read the parent's HTTP providers, but read: %d", len(providers))
	}

	if len(child.GetProviders()) != 1 {
		t.Errorf("the HTTP child must read the parent's providers, but read: %d", len(child.GetProviders()))
	}
}
