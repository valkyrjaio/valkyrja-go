/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type ProvidersAwareContract interface {
	// Register records each publisher that the provider defers. It reports a
	// failure where a publisher is nil.
	Register(provider ServiceProviderContract) error

	// IsDeferred reports whether a provider defers the binding key, and the key
	// is not yet published.
	IsDeferred(id string) bool

	// IsPublished reports whether the binding key is published already.
	IsPublished(id string) bool

	// Publish runs the deferred publisher for the binding key. It does nothing
	// where no publisher defers the key.
	Publish(id string)
}
