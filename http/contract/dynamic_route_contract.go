/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type DynamicRouteContract interface {
	RouteContract

	// GetRegex returns the regular expression that the whole path matches.
	GetRegex() string

	// WithRegex returns a copy of the route for another regular expression.
	WithRegex(regex string) DynamicRouteContract

	// GetParameters returns each parameter of the path.
	GetParameters() []ParameterContract

	// WithParameters returns a copy of the route with other parameters.
	WithParameters(parameters ...ParameterContract) DynamicRouteContract

	// WithAddedParameters returns a copy of the route with the parameters
	// appended.
	WithAddedParameters(parameters ...ParameterContract) DynamicRouteContract

	// GetParameter returns the parameter under the name. It reports a failure
	// where the route has no parameter under the name.
	GetParameter(name string) (ParameterContract, error)

	// HasParameter reports whether the route has a parameter under the name.
	HasParameter(name string) bool
}
