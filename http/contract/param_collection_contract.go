/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type ParamCollectionContract interface {
	// Has reports whether the collection holds a parameter under the key.
	Has(key string) bool

	// Get returns the parameter under the key, and nil where the collection
	// holds none.
	Get(key string) any

	// GetAll returns every parameter, keyed by its own key.
	GetAll() map[string]any

	// GetOnly returns the parameters that the keys identify.
	GetOnly(keys ...string) map[string]any

	// GetAllExcept returns every parameter that the keys do not identify.
	GetAllExcept(keys ...string) map[string]any

	// With returns a copy of the collection with other parameters.
	With(params map[string]any) ParamCollectionContract

	// WithAdded returns a copy of the collection with the parameters added to
	// the ones it holds.
	WithAdded(params map[string]any) ParamCollectionContract
}
