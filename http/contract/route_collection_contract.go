/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

import (
	"github.com/valkyrjaio/valkyrja-go/v26/http/message/constant"
)

//nolint:interfacebloat // Parity with the PHP reference implementation.
type RouteCollectionContract interface {
	// GetData returns the collection's state.
	GetData() HttpRoutingDataContract

	// SetFromData replaces the collection's state.
	SetFromData(data HttpRoutingDataContract)

	// Add files the route under its own name, its path, and each request
	// method that it matches.
	Add(route RouteContract)

	// HasPath reports whether a route matches the static path and the request
	// method.
	HasPath(path string, method constant.RequestMethod) bool

	// GetByPath returns the route at the static path.
	GetByPath(path string, method constant.RequestMethod) RouteContract

	// HasRegex reports whether a route matches the regular expression and the
	// request method.
	HasRegex(regex string, method constant.RequestMethod) bool

	// GetByRegex returns the route at the regular expression.
	GetByRegex(regex string, method constant.RequestMethod) DynamicRouteContract

	// GetPaths returns the name of the route at each static path.
	GetPaths(method constant.RequestMethod) map[string]string

	// GetRegexes returns the name of the route at each regular expression.
	GetRegexes(method constant.RequestMethod) map[string]string

	// HasName reports whether the collection holds a route under the name.
	HasName(name string) bool

	// GetByName returns the route under the name.
	GetByName(name string) RouteContract

	// GetAll returns every route that matches the request method, keyed by the
	// route name.
	GetAll(method constant.RequestMethod) map[string]RouteContract
}

// This port declares no route collector. The other ports give
// `RouteCollectorContract` a `getRoutes` that takes the controller classes to
// scan for a routing annotation, and Go has no annotation. Without the classes
// the contract is `getRoutes` alone, which is `HttpRouteProviderContract` — and
// Go compares an interface by its method set, so the two would be one type. A
// route reaches the collection through its provider.
