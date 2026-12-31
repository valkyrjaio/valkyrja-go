/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type RouteCollectionContract interface {
	// GetData returns the collection's state.
	GetData() CliRoutingDataContract

	// SetFromData replaces the collection's state.
	SetFromData(data CliRoutingDataContract)

	// Add files each command under its own name.
	Add(commands ...RouteContract) RouteCollectionContract

	// Get returns the command under the name.
	Get(name string) RouteContract

	// Has reports whether the collection holds a command under the name.
	Has(name string) bool

	// All returns every command, keyed by its own name.
	All() map[string]RouteContract
}
