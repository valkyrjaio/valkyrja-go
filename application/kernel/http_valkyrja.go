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
	httpcontract "github.com/valkyrjaio/valkyrja-go/v26/http/contract"
)

type HttpValkyrja struct {
	*Valkyrja

	httpRouteProviders []httpcontract.HttpRouteProviderContract
}

// NewHttpValkyrja wraps the shared application, which then hands the HTTP
// application to each provider and each callback.
func NewHttpValkyrja(app *Valkyrja) *HttpValkyrja {
	httpApp := &HttpValkyrja{Valkyrja: app}

	app.app = httpApp

	return httpApp
}

// GetHttpProviders returns every HTTP route provider of every component that
// implements the HTTP component provider contract.
func (a *HttpValkyrja) GetHttpProviders() []httpcontract.HttpRouteProviderContract {
	if len(a.httpRouteProviders) > 0 {
		return a.httpRouteProviders
	}

	seen := map[httpcontract.HttpRouteProviderContract]bool{}

	for _, provider := range a.GetProviders() {
		httpProvider, isHttp := provider.(contract.HttpComponentProviderContract)
		if !isHttp {
			continue
		}

		for _, routeProvider := range httpProvider.GetHttpProviders(a) {
			if seen[routeProvider] {
				continue
			}

			seen[routeProvider] = true

			a.httpRouteProviders = append(a.httpRouteProviders, routeProvider)
		}
	}

	return a.httpRouteProviders
}
