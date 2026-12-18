/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package kernel

import (
	"github.com/valkyrjaio/valkyrja-go/v26/application/contract"
	containercontract "github.com/valkyrjaio/valkyrja-go/v26/container/contract"
	httpcontract "github.com/valkyrjaio/valkyrja-go/v26/http/contract"
)

type HttpChildApplication struct {
	*ChildApplication

	httpParent contract.HttpApplicationContract
}

// NewHttpChildApplication builds a child of the HTTP parent, over its own
// container.
func NewHttpChildApplication(
	parent contract.HttpApplicationContract,
	container containercontract.ContainerContract,
) *HttpChildApplication {
	return &HttpChildApplication{
		ChildApplication: NewChildApplication(parent, container),
		httpParent:       parent,
	}
}

// GetHttpProviders returns the parent's HTTP route providers.
func (a *HttpChildApplication) GetHttpProviders() []httpcontract.HttpRouteProviderContract {
	return a.httpParent.GetHttpProviders()
}
