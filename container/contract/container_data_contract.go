/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type ContainerDataContract interface {
	// GetAliases returns each alias, keyed by the alias, valued by the binding
	// key that it points to.
	GetAliases() map[string]string

	// GetCallbacks returns each deferred publisher, keyed by the binding key
	// that it publishes.
	GetCallbacks() map[string]PublishFunc

	// GetServices returns each service factory, keyed by the binding key.
	GetServices() map[string]ServiceFactory

	// GetSingletons returns each singleton binding, keyed by the binding key.
	GetSingletons() map[string]string
}
