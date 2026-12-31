/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type UploadedFileCollectionContract interface {
	// Has reports whether the collection holds a file under the key.
	Has(key string) bool

	// Get returns the file under the key.
	Get(key string) UploadedFileContract

	// GetAll returns every file, keyed by its own key.
	GetAll() map[string]UploadedFileContract

	// GetOnly returns the files that the keys identify.
	GetOnly(keys ...string) map[string]UploadedFileContract

	// GetAllExcept returns every file that the keys do not identify.
	GetAllExcept(keys ...string) map[string]UploadedFileContract

	// With returns a copy of the collection with other files.
	With(collection map[string]UploadedFileContract) UploadedFileCollectionContract

	// WithAdded returns a copy of the collection with the files added to the
	// ones it holds.
	WithAdded(collection map[string]UploadedFileContract) UploadedFileCollectionContract
}
