/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

//nolint:interfacebloat // Parity with the PHP reference implementation.
type HeaderCollectionContract interface {
	// Has reports whether the collection holds a header under the name.
	Has(name string) bool

	// Get returns the header under the name. It reports a failure where the
	// collection holds no header under the name.
	//
	// The other ports throw here. Go reports a failure with a returned error,
	// which the method naming rules require.
	Get(name string) (HeaderContract, error)

	// GetHeaderLine returns every value of the header as one comma-separated
	// string.
	GetHeaderLine(name string) string

	// GetAll returns every header, keyed by its normalized name.
	GetAll() map[string]HeaderContract

	// GetOnly returns the headers that the names identify.
	GetOnly(names ...string) map[string]HeaderContract

	// GetAllExcept returns every header that the names do not identify.
	GetAllExcept(names ...string) map[string]HeaderContract

	// WithHeader returns a copy of the collection with the header in it.
	WithHeader(header HeaderContract) HeaderCollectionContract

	// WithoutHeader returns a copy of the collection without the header.
	WithoutHeader(name string) HeaderCollectionContract

	// WithHeaders returns a copy of the collection with other headers.
	WithHeaders(headers ...HeaderContract) HeaderCollectionContract

	// WithAddedHeaders returns a copy of the collection with the headers added
	// to the ones it holds.
	WithAddedHeaders(headers ...HeaderContract) HeaderCollectionContract

	// WithoutHeaders returns a copy of the collection without the headers.
	WithoutHeaders(names ...string) HeaderCollectionContract
}
