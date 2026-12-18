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
	clicontract "github.com/valkyrjaio/valkyrja-go/v26/cli/contract"
)

type CliValkyrja struct {
	*Valkyrja

	cliRouteProviders []clicontract.CliRouteProviderContract
}

// NewCliValkyrja wraps the shared application, which then hands the CLI
// application to each provider and each callback. It panics where the shared
// application is wrapped already, or has walked its providers already.
func NewCliValkyrja(app *Valkyrja) *CliValkyrja {
	cliApp := &CliValkyrja{Valkyrja: app}

	app.wrap(cliApp)

	return cliApp
}

// GetCliProviders returns every CLI route provider of every component that
// implements the CLI component provider contract.
func (a *CliValkyrja) GetCliProviders() []clicontract.CliRouteProviderContract {
	if len(a.cliRouteProviders) > 0 {
		return a.cliRouteProviders
	}

	seen := map[clicontract.CliRouteProviderContract]bool{}

	for _, provider := range a.GetProviders() {
		cliProvider, isCli := provider.(contract.CliComponentProviderContract)
		if !isCli {
			continue
		}

		for _, routeProvider := range cliProvider.GetCliProviders(a) {
			if seen[routeProvider] {
				continue
			}

			seen[routeProvider] = true

			a.cliRouteProviders = append(a.cliRouteProviders, routeProvider)
		}
	}

	return a.cliRouteProviders
}
